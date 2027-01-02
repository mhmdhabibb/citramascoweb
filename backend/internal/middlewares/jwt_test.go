package middlewares

import (
	"citramascoweb-backend/config"
	"citramascoweb-backend/internal/testutil"
	"citramascoweb-backend/pkg/utils"
	"database/sql/driver"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestAuthMiddleware(t *testing.T) {
	gin.SetMode(gin.TestMode)
	utils.SetJWTSecret([]byte("test-secret-key"))

	t.Run("missing authorization header", func(t *testing.T) {
		w := httptest.NewRecorder()
		c, r := gin.CreateTestContext(w)

		r.Use(AuthMiddleware())
		r.GET("/test", func(ctx *gin.Context) {
			ctx.Status(http.StatusOK)
		})

		req, _ := http.NewRequest(http.MethodGet, "/test", nil)
		c.Request = req
		r.ServeHTTP(w, req)

		if w.Code != http.StatusUnauthorized {
			t.Errorf("expected status 401, got %d", w.Code)
		}
	})

	t.Run("invalid token format", func(t *testing.T) {
		w := httptest.NewRecorder()
		c, r := gin.CreateTestContext(w)

		r.Use(AuthMiddleware())
		r.GET("/test", func(ctx *gin.Context) {
			ctx.Status(http.StatusOK)
		})

		req, _ := http.NewRequest(http.MethodGet, "/test", nil)
		req.Header.Set("Authorization", "InvalidFormat tokenhere")
		c.Request = req
		r.ServeHTTP(w, req)

		if w.Code != http.StatusUnauthorized {
			t.Errorf("expected status 401, got %d", w.Code)
		}
	})

	t.Run("valid token", func(t *testing.T) {
		token, err := utils.GenerateToken("user-123", "admin")
		if err != nil {
			t.Fatalf("failed to generate token: %v", err)
		}

		w := httptest.NewRecorder()
		c, r := gin.CreateTestContext(w)

		r.Use(AuthMiddleware())
		r.GET("/test", func(ctx *gin.Context) {
			userID, _ := ctx.Get("user_id")
			role, _ := ctx.Get("role")
			ctx.JSON(http.StatusOK, gin.H{
				"user_id": userID,
				"role":    role,
			})
		})

		req, _ := http.NewRequest(http.MethodGet, "/test", nil)
		req.Header.Set("Authorization", "Bearer "+token)
		c.Request = req
		r.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Errorf("expected status 200, got %d", w.Code)
		}
	})

	t.Run("options method bypass", func(t *testing.T) {
		w := httptest.NewRecorder()
		c, r := gin.CreateTestContext(w)

		r.Use(AuthMiddleware())
		r.OPTIONS("/test", func(ctx *gin.Context) {
			ctx.Status(http.StatusOK)
		})

		req, _ := http.NewRequest(http.MethodOptions, "/test", nil)
		c.Request = req
		r.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Errorf("expected status 200, got %d", w.Code)
		}
	})
}

func TestAuthMiddleware_ResolvesAndCachesUserName(t *testing.T) {
	gin.SetMode(gin.TestMode)
	utils.SetJWTSecret([]byte("test-secret-key"))
	origDB := config.DB
	t.Cleanup(func() {
		config.DB = origDB
		ClearUserProfileCache()
	})

	t.Run("loads display profile from user_roles columns and warms cache", func(t *testing.T) {
		ClearUserProfileCache()
		db, state, err := testutil.NewStubDB()
		if err != nil {
			t.Fatalf("NewStubDB failed: %v", err)
		}
		config.DB = db
		state.SetResult(
			[]string{"slug", "user_name", "user_username", "user_email"},
			[][]driver.Value{{"manager", "Budi Santoso", "budi", "budi@example.com"}},
		)

		token, _ := utils.GenerateToken("u-db-1", "manager")
		r := gin.New()
		r.Use(AuthMiddleware())
		r.GET("/test", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{
				"role":     c.GetString("role"),
				"name":     c.GetString("name"),
				"username": c.GetString("username"),
				"email":    c.GetString("email"),
			})
		})

		req := httptest.NewRequest(http.MethodGet, "/test", nil)
		req.Header.Set("Authorization", "Bearer "+token)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d", w.Code)
		}
		var body map[string]string
		_ = json.Unmarshal(w.Body.Bytes(), &body)
		if body["name"] != "Budi Santoso" || body["username"] != "budi" || body["email"] != "budi@example.com" || body["role"] != "manager" {
			t.Fatalf("unexpected context values: %+v", body)
		}
		prof, found, hit := getCachedUserProfile("u-db-1")
		if !hit || !found || prof.Name != "Budi Santoso" {
			t.Fatalf("expected cached profile Budi Santoso, got hit=%v found=%v prof=%+v", hit, found, prof)
		}
	})

	t.Run("fetches from HRIS /api/auth/me once on miss and caches result", func(t *testing.T) {
		ClearUserProfileCache()
		var calls int32
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			atomic.AddInt32(&calls, 1)
			if r.URL.Path != "/api/auth/me" {
				http.NotFound(w, r)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"data":{"id":"u-hr-1","name":"Siti Aminah","username":"siti","email":"siti@example.com"}}`))
		}))
		defer srv.Close()
		t.Setenv("EXTERNAL_AUTH_URL", srv.URL)

		db, state, err := testutil.NewStubDB()
		if err != nil {
			t.Fatalf("NewStubDB failed: %v", err)
		}
		config.DB = db
		state.SetResult([]string{"slug"}, [][]driver.Value{{"warehouse"}})

		token, _ := utils.GenerateToken("u-hr-1", "warehouse")
		r := gin.New()
		r.Use(AuthMiddleware())
		r.GET("/test", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{"name": c.GetString("name"), "role": c.GetString("role")})
		})

		for i := 0; i < 2; i++ {
			req := httptest.NewRequest(http.MethodGet, "/test", nil)
			req.Header.Set("Authorization", "Bearer "+token)
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)
			if w.Code != http.StatusOK {
				t.Fatalf("call %d expected 200, got %d", i+1, w.Code)
			}
			var body map[string]string
			_ = json.Unmarshal(w.Body.Bytes(), &body)
			if body["name"] != "Siti Aminah" || body["role"] != "warehouse" {
				t.Fatalf("call %d unexpected body: %+v", i+1, body)
			}
		}

		if got := atomic.LoadInt32(&calls); got != 1 {
			t.Fatalf("expected HRIS /api/auth/me to be called once due to cache, got %d", got)
		}
	})
}
