package member

import (
	"errors"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

var (
	secretMu        sync.RWMutex
	memberJWTSecret []byte
)

// SetJWTSecret configures the signing secret used for member portal JWT tokens.
func SetJWTSecret(secret []byte) {
	secretMu.Lock()
	defer secretMu.Unlock()
	memberJWTSecret = append([]byte(nil), secret...)
}

func getJWTSecret() ([]byte, error) {
	secretMu.RLock()
	defer secretMu.RUnlock()
	if len(memberJWTSecret) == 0 {
		return nil, errors.New("JWT_SECRET is not configured")
	}
	return memberJWTSecret, nil
}

// MemberJWTClaims identifies an authenticated guest portal member.
type MemberJWTClaims struct {
	MemberId   string `json:"member_id"`
	MemberCode string `json:"member_code"`
	Email      string `json:"email"`
	Role       string `json:"role"`
	jwt.RegisteredClaims
}

// GenerateMemberToken signs an HS256 JWT strictly scoped to role "member".
func GenerateMemberToken(m *Member) (string, error) {
	secret, err := getJWTSecret()
	if err != nil {
		return "", err
	}
	now := time.Now()
	claims := MemberJWTClaims{
		MemberId:   m.Id,
		MemberCode: m.MemberCode,
		Email:      m.Email,
		Role:       "member",
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   m.Id,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(7 * 24 * time.Hour)),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(secret)
}

// VerifyMemberToken strictly verifies the HS256 signature, expiration, and
// ensures the token carries role == "member".
func VerifyMemberToken(tokenString string) (*MemberJWTClaims, error) {
	secret, err := getJWTSecret()
	if err != nil {
		return nil, err
	}
	token, err := jwt.ParseWithClaims(tokenString, &MemberJWTClaims{}, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method")
		}
		return secret, nil
	})
	if err != nil {
		return nil, err
	}
	claims, ok := token.Claims.(*MemberJWTClaims)
	if !ok || !token.Valid || claims.MemberId == "" || claims.Role != "member" {
		return nil, errors.New("invalid member token")
	}
	return claims, nil
}

// MemberAuthMiddleware protects member-only endpoints (profile and stays).
func MemberAuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.Request.Method == "OPTIONS" {
			c.Next()
			return
		}
		authHeader := c.GetHeader("Authorization")
		var tokenString string
		if authHeader != "" {
			parts := strings.SplitN(authHeader, " ", 2)
			if len(parts) == 2 && parts[0] == "Bearer" {
				tokenString = strings.TrimSpace(parts[1])
			}
		}
		if tokenString == "" {
			c.AbortWithStatusJSON(401, gin.H{"success": false, "message": "Unauthorized"})
			return
		}
		claims, err := VerifyMemberToken(tokenString)
		if err != nil {
			c.AbortWithStatusJSON(401, gin.H{"success": false, "message": "Token expired or invalid"})
			return
		}
		c.Set("member_id", claims.MemberId)
		c.Set("member_email", claims.Email)
		c.Next()
	}
}
