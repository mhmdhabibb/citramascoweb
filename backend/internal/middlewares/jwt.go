package middlewares

import (
	"citramascoweb-backend/config"
	"citramascoweb-backend/pkg/utils"
	"strings"

	"github.com/gin-gonic/gin"
)

func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.Request.Method == "OPTIONS" {
			c.Next()
			return
		}

		authHeader := c.GetHeader("Authorization")
		var tokenString string

		if authHeader != "" {
			parts := strings.Split(authHeader, " ")
			if len(parts) == 2 && parts[0] == "Bearer" {
				tokenString = parts[1]
			}
		}

		if tokenString == "" {
			tokenString = c.Query("token")
		}

		if tokenString == "" {
			c.AbortWithStatusJSON(401, gin.H{"error": "Unauthorized!"})
			return
		}

		claims, err := utils.VerifyJWT(tokenString)
		if err != nil {
			c.AbortWithStatusJSON(401, gin.H{"error": "Token was expired or invalid!"})
			return
		}

		role := ""
		var profile UserProfile
		cachedProfile, cacheFound, cacheHit := getCachedUserProfile(claims.UserId)
		if cacheHit && cacheFound {
			profile = cachedProfile
		}

		// Look up user role strictly from Citramasco's user_roles table
		// (also loads cached display profile columns when present).
		if config.DB != nil && claims.UserId != "" {
			var row struct {
				Slug         string `gorm:"column:slug"`
				UserName     string `gorm:"column:user_name"`
				UserUsername string `gorm:"column:user_username"`
				UserEmail    string `gorm:"column:user_email"`
			}
			err := config.DB.Table("user_roles").
				Select("roles.slug, user_roles.user_name, user_roles.user_username, user_roles.user_email").
				Joins("JOIN roles ON roles.id = user_roles.role_id").
				Where("user_roles.user_id = ? AND roles.deleted_at IS NULL", claims.UserId).
				Limit(1).
				Scan(&row).Error

			if err != nil {
				// Fallback if user_name/user_username/user_email columns are not migrated yet.
				var roleSlug string
				if err2 := config.DB.Table("user_roles").
					Select("roles.slug").
					Joins("JOIN roles ON roles.id = user_roles.role_id").
					Where("user_roles.user_id = ? AND roles.deleted_at IS NULL", claims.UserId).
					Limit(1).
					Pluck("roles.slug", &roleSlug).Error; err2 == nil {
					row.Slug = roleSlug
				}
			}

			if row.Slug != "" {
				role = row.Slug
			}

			if profile.Name == "" {
				dbName := strings.TrimSpace(row.UserName)
				dbUsername := strings.TrimSpace(row.UserUsername)
				dbEmail := strings.TrimSpace(row.UserEmail)
				if dbName == "" {
					dbName = dbUsername
				}
				if dbName == "" {
					dbName = dbEmail
				}
				if dbName != "" {
					profile = UserProfile{
						Name:     dbName,
						Username: dbUsername,
						Email:    dbEmail,
					}
					SetCachedUserProfile(claims.UserId, profile)
				}
			}

			// Self-heal display name from external HRIS on cache miss for already-logged-in users.
			if profile.Name == "" && !cacheHit {
				if fetched, ok := fetchExternalUserProfile(claims.UserId, tokenString); ok {
					profile = fetched
					SetCachedUserProfile(claims.UserId, profile)
					_ = config.DB.Table("user_roles").
						Where("user_id = ?", claims.UserId).
						Updates(map[string]interface{}{
							"user_name":     profile.Name,
							"user_username": profile.Username,
							"user_email":    profile.Email,
						}).Error
				} else {
					setNegativeUserProfileCache(claims.UserId)
				}
			}
		}

		c.Set("user_id", claims.UserId)
		c.Set("role", role)
		c.Set("claims", claims)
		if profile.Name != "" {
			c.Set("name", profile.Name)
		}
		if profile.Username != "" {
			c.Set("username", profile.Username)
		}
		if profile.Email != "" {
			c.Set("email", profile.Email)
		}

		c.Next()
	}
}
