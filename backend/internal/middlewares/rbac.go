package middlewares

import (
	"citramascoweb-backend/config"
	"strings"

	"github.com/gin-gonic/gin"
)

func RoleMiddleware(allowedRoles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		userRole, exists := c.Get("role")

		if !exists {
			c.JSON(401, gin.H{"message": "Unathorized: Role Not Found!"})
			c.Abort()
			return
		}

		isAllowed := false
		for _, role := range allowedRoles {
			if userRole.(string) == role {
				isAllowed = true
				break
			}
		}

		if !isAllowed {
			c.JSON(403, gin.H{"error": "Forbidden: You don't have permission!"})
			c.Abort()
			return
		}

		c.Next()
	}
}

// PermissionMiddleware enforces access strictly from the user's assigned role permissions
// (user_roles -> roles -> role_permissions -> permissions).
// Pass one or more permission names (e.g. "warehouses.view", "warehouses.read"); access is
// granted when the user holds ANY of the listed permissions (or has the "admin" role).
func PermissionMiddleware(requiredPermissions ...string) gin.HandlerFunc {
	normalized := make([]string, 0, len(requiredPermissions))
	for _, p := range requiredPermissions {
		if trimmed := strings.ToLower(strings.TrimSpace(p)); trimmed != "" {
			normalized = append(normalized, trimmed)
		}
	}

	return func(c *gin.Context) {
		userId := strings.TrimSpace(c.GetString("user_id"))
		role := strings.ToLower(strings.TrimSpace(c.GetString("role")))

		if userId == "" && role == "" {
			c.JSON(401, gin.H{"success": false, "error": "Unauthorized: Authentication required!"})
			c.Abort()
			return
		}

		if role == "admin" || len(normalized) == 0 {
			c.Next()
			return
		}

		// Allow pre-loaded permissions in context (useful for caching or unit tests).
		if rawPerms, exists := c.Get("permissions"); exists {
			if perms, ok := rawPerms.([]string); ok {
				if hasAnyPermission(perms, normalized) {
					c.Next()
					return
				}
				c.JSON(403, gin.H{
					"success":              false,
					"error":                "Forbidden: You don't have the required role permission!",
					"required_permissions": normalized,
				})
				c.Abort()
				return
			}
		}

		if config.DB == nil || userId == "" {
			c.JSON(403, gin.H{
				"success":              false,
				"error":                "Forbidden: You don't have the required role permission!",
				"required_permissions": normalized,
			})
			c.Abort()
			return
		}

		var count int64
		err := config.DB.Table("role_permissions rp").
			Joins("JOIN user_roles ur ON ur.role_id = rp.role_id").
			Joins("JOIN roles r ON r.id = rp.role_id AND r.deleted_at IS NULL").
			Joins("JOIN permissions p ON p.id = rp.permission_id AND p.deleted_at IS NULL").
			Where("ur.user_id = ? AND LOWER(p.name) IN ?", userId, normalized).
			Count(&count).Error

		if err != nil || count == 0 {
			c.JSON(403, gin.H{
				"success":              false,
				"error":                "Forbidden: You don't have the required role permission!",
				"required_permissions": normalized,
			})
			c.Abort()
			return
		}

		c.Next()
	}
}

func hasAnyPermission(granted, required []string) bool {
	set := make(map[string]bool, len(granted))
	for _, g := range granted {
		set[strings.ToLower(strings.TrimSpace(g))] = true
	}
	for _, r := range required {
		if set[r] {
			return true
		}
	}
	return false
}
