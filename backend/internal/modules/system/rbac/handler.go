package rbac

import (
	"citramascoweb-backend/internal/dto"
	"net/http"

	"github.com/gin-gonic/gin"
)

type rbacHandler struct {
	service RbacService
}

// NewRbacHandler creates a new rbacHandler backed by the provided RbacService.
func NewRbacHandler(service RbacService) *rbacHandler {
	return &rbacHandler{service: service}
}

// GetAllRoles handles GET requests to list all roles, returning 200 with the roles
// or 500 on service failure.
func (h *rbacHandler) GetAllRoles(c *gin.Context) {
	roles, err := h.service.GetAllRoles()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": roles})
}

// GetRoleById handles GET requests for a single role by path parameter "id",
// returning 200 with the role or 404 if not found.
func (h *rbacHandler) GetRoleById(c *gin.Context) {
	role, err := h.service.GetRoleById(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": role})
}

// CreateRole handles POST requests to create a new role from a JSON CreateRoleRequest,
// returning 201 on success or 400 on binding/service error.
func (h *rbacHandler) CreateRole(c *gin.Context) {
	var req dto.CreateRoleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	role, err := h.service.CreateRole(&req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"success": true, "message": "Role created successfully", "data": role})
}

// UpdateRole handles PUT/PATCH requests to update the role identified by path parameter "id"
// using a JSON UpdateRoleRequest, returning 200 on success or 400 on error.
func (h *rbacHandler) UpdateRole(c *gin.Context) {
	var req dto.UpdateRoleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	role, err := h.service.UpdateRole(c.Param("id"), &req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Role updated successfully", "data": role})
}

// DeleteRole handles DELETE requests to remove the role identified by path parameter "id",
// returning 200 on success or 400 on error.
func (h *rbacHandler) DeleteRole(c *gin.Context) {
	if err := h.service.DeleteRole(c.Param("id")); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Role deleted successfully"})
}

// SyncRolePermissions handles requests to replace the permissions assigned to the role
// identified by path parameter "id" using a JSON SyncRolePermissionsRequest, returning 200 or 400.
func (h *rbacHandler) SyncRolePermissions(c *gin.Context) {
	var req dto.SyncRolePermissionsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	if err := h.service.SyncRolePermissions(c.Param("id"), &req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Role permissions synchronized successfully"})
}
