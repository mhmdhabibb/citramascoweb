package rbac

import (
	"citramascoweb-backend/internal/dto"
	"net/http"

	"github.com/gin-gonic/gin"
)

func (h *rbacHandler) GetAllPermissions(c *gin.Context) {
	permissions, err := h.service.GetAllPermissions(c.Query("module"))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": permissions})
}

func (h *rbacHandler) GetPermissionById(c *gin.Context) {
	permission, err := h.service.GetPermissionById(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": permission})
}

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

func (h *rbacHandler) DeletePermission(c *gin.Context) {
	if err := h.service.DeletePermission(c.Param("id")); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Permission deleted successfully"})
}

func (h *rbacHandler) GetModules(c *gin.Context) {
	modules, err := h.service.GetModules()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": modules})
}

func (h *rbacHandler) GetUserRoles(c *gin.Context) {
	roles, err := h.service.GetUserRoles(c.Param("userId"))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": roles})
}

func (h *rbacHandler) GetUsersByRole(c *gin.Context) {
	users, err := h.service.GetUsersByRole(c.Param("roleId"))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": users})
}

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

func (h *rbacHandler) GetUserPermissions(c *gin.Context) {
	permissions, err := h.service.GetUserPermissions(c.Param("userId"))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": permissions})
}
