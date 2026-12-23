package rbac

import (
	"citramascoweb-backend/internal/dto"
	"net/http"

	"github.com/gin-gonic/gin"
)

// GetAllPermissions handles GET requests to list permissions, optionally filtered by the
// "module" query parameter, returning 200 with results or 500 on error.
func (h *rbacHandler) GetAllPermissions(c *gin.Context) {
	permissions, err := h.service.GetAllPermissions(c.Query("module"))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": permissions})
}

// GetPermissionById handles GET requests for a single permission by path parameter "id",
// returning 200 with the permission or 404 if not found.
func (h *rbacHandler) GetPermissionById(c *gin.Context) {
	permission, err := h.service.GetPermissionById(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": permission})
}

// CreatePermission handles POST requests to create a permission from a JSON
// CreatePermissionRequest, returning 201 on success or 400 on error.
func (h *rbacHandler) CreatePermission(c *gin.Context) {
	var req dto.CreatePermissionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	permission, err := h.service.CreatePermission(&req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"success": true, "message": "Permission created successfully", "data": permission})
}

// UpdatePermission handles PUT/PATCH requests to update the permission identified by
// path parameter "id" using a JSON UpdatePermissionRequest, returning 200 or 400.
func (h *rbacHandler) UpdatePermission(c *gin.Context) {
	var req dto.UpdatePermissionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	permission, err := h.service.UpdatePermission(c.Param("id"), &req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Permission updated successfully", "data": permission})
}

// DeletePermission handles DELETE requests to remove the permission identified by
// path parameter "id", returning 200 on success or 400 on error.
func (h *rbacHandler) DeletePermission(c *gin.Context) {
	if err := h.service.DeletePermission(c.Param("id")); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Permission deleted successfully"})
}

// GetModules handles GET requests to list distinct permission module names,
// returning 200 on success or 500 on error.
func (h *rbacHandler) GetModules(c *gin.Context) {
	modules, err := h.service.GetModules()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": modules})
}

// GetUserRoles handles GET requests to list roles assigned to path parameter "userId",
// returning 200 on success or 500 on error.
func (h *rbacHandler) GetUserRoles(c *gin.Context) {
	roles, err := h.service.GetUserRoles(c.Param("userId"))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": roles})
}

// GetUsersByRole handles GET requests to list user-role assignments for path parameter "roleId",
// returning 200 on success or 500 on error.
func (h *rbacHandler) GetUsersByRole(c *gin.Context) {
	users, err := h.service.GetUsersByRole(c.Param("roleId"))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": users})
}

// AssignUserRole handles POST requests to assign a role to a user using a JSON
// AssignUserRoleRequest and the caller's "user_id" from context, returning 200 or 400.
func (h *rbacHandler) AssignUserRole(c *gin.Context) {
	var req dto.AssignUserRoleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	if err := h.service.AssignUserRole(&req, c.GetString("user_id")); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Role assigned to user successfully"})
}

// RevokeUserRole handles DELETE requests to revoke path parameter "roleId" from "userId",
// returning 200 on success or 400 on error.
func (h *rbacHandler) RevokeUserRole(c *gin.Context) {
	req := dto.RevokeUserRoleRequest{
		UserId: c.Param("userId"),
		RoleId: c.Param("roleId"),
	}
	if err := h.service.RevokeUserRole(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Role revoked from user successfully"})
}

// GetUserPermissions handles GET requests to list effective permissions for path parameter
// "userId", returning 200 on success or 500 on error.
func (h *rbacHandler) GetUserPermissions(c *gin.Context) {
	permissions, err := h.service.GetUserPermissions(c.Param("userId"))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": permissions})
}
