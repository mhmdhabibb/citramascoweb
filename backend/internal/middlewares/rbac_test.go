package middlewares

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestRoleMiddleware(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("missing role in context", func(t *testing.T) {
		w := httptest.NewRecorder()
		c, r := gin.CreateTestContext(w)

		r.Use(RoleMiddleware("admin"))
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

	t.Run("user has forbidden role", func(t *testing.T) {
		w := httptest.NewRecorder()
		c, r := gin.CreateTestContext(w)

		// Create a middleware to inject a non-allowed role first
		r.Use(func(ctx *gin.Context) {
			ctx.Set("role", "user")
			ctx.Next()
		})
		r.Use(RoleMiddleware("admin"))
		r.GET("/test", func(ctx *gin.Context) {
			ctx.Status(http.StatusOK)
		})

		req, _ := http.NewRequest(http.MethodGet, "/test", nil)
		c.Request = req
		r.ServeHTTP(w, req)

		if w.Code != http.StatusForbidden {
			t.Errorf("expected status 403, got %d", w.Code)
		}
	})

	t.Run("user has allowed role", func(t *testing.T) {
		w := httptest.NewRecorder()
		c, r := gin.CreateTestContext(w)

		// Create a middleware to inject an allowed role first
		r.Use(func(ctx *gin.Context) {
			ctx.Set("role", "admin")
			ctx.Next()
		})
		r.Use(RoleMiddleware("admin", "superadmin"))
		r.GET("/test", func(ctx *gin.Context) {
			ctx.Status(http.StatusOK)
		})

		req, _ := http.NewRequest(http.MethodGet, "/test", nil)
		c.Request = req
		r.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Errorf("expected status 200, got %d", w.Code)
		}
	})
}

func TestPermissionMiddleware(t *testing.T) {
	gin.SetMode(gin.TestMode)

	run := func(userId, role string, perms []string, required ...string) int {
		w := httptest.NewRecorder()
		r := gin.New()
		r.Use(func(ctx *gin.Context) {
			if userId != "" {
				ctx.Set("user_id", userId)
			}
			if role != "" {
				ctx.Set("role", role)
			}
			if perms != nil {
				ctx.Set("permissions", perms)
			}
			ctx.Next()
		})
		r.GET("/check", PermissionMiddleware(required...), func(ctx *gin.Context) {
			ctx.Status(http.StatusOK)
		})
		req := httptest.NewRequest(http.MethodGet, "/check", nil)
		r.ServeHTTP(w, req)
		return w.Code
	}

	if code := run("", "", nil, "warehouses.view"); code != http.StatusUnauthorized {
		t.Errorf("expected 401 when unauthenticated, got %d", code)
	}
	if code := run("u-1", "admin", []string{}, "warehouses.delete"); code != http.StatusOK {
		t.Errorf("expected 200 for admin bypass, got %d", code)
	}
	if code := run("u-2", "staff", []string{"warehouses.view"}, "warehouses.delete"); code != http.StatusForbidden {
		t.Errorf("expected 403 when missing permission, got %d", code)
	}
	if code := run("u-3", "inventory", []string{"warehouses.read"}, "warehouses.view", "warehouses.read"); code != http.StatusOK {
		t.Errorf("expected 200 when matching one of required permissions, got %d", code)
	}
}
