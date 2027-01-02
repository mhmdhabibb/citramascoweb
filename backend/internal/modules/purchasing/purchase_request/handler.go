package purchase_request

import (
	"citramascoweb-backend/internal/modules/purchasing/common"
	"net/http"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	service Service
}

func NewHandler(service Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) List(c *gin.Context) {
	list, err := h.service.List(Filter{
		WarehouseId: c.Query("warehouse_id"),
		Status:      c.Query("status"),
		Search:      c.Query("search"),
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": list})
}

func (h *Handler) GetById(c *gin.Context) {
	pr, err := h.service.GetById(c.Param("id"))
	if err != nil {
		c.JSON(common.StatusForErr(err), gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": pr})
}

func (h *Handler) Create(c *gin.Context) {
	var req CreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	pr, err := h.service.Create(common.CallerActor(c), &req)
	if err != nil {
		c.JSON(common.StatusForErr(err), gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"success": true, "message": "Purchase request created", "data": pr})
}

func (h *Handler) Update(c *gin.Context) {
	var req UpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	pr, err := h.service.Update(c.Param("id"), &req)
	if err != nil {
		c.JSON(common.StatusForErr(err), gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Purchase request updated", "data": pr})
}

func (h *Handler) Submit(c *gin.Context) {
	pr, err := h.service.Submit(c.Param("id"), common.CallerActor(c))
	if err != nil {
		c.JSON(common.StatusForErr(err), gin.H{"success": false, "message": err.Error()})
		return
	}
	msg := "Purchase request submitted for approval"
	if pr.Status == common.StatusApproved {
		msg = "Purchase request auto-approved (workflow inactive or 0 levels)"
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": msg, "data": pr})
}

func (h *Handler) ActOnApproval(c *gin.Context) {
	var req common.ApprovalActionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	pr, err := h.service.ActOnApproval(c.Param("id"), common.CallerActor(c), &req)
	if err != nil {
		c.JSON(common.StatusForErr(err), gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Purchase request approval updated", "data": pr})
}

func (h *Handler) Cancel(c *gin.Context) {
	pr, err := h.service.Cancel(c.Param("id"))
	if err != nil {
		c.JSON(common.StatusForErr(err), gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Purchase request cancelled", "data": pr})
}

func (h *Handler) Delete(c *gin.Context) {
	if err := h.service.Delete(c.Param("id")); err != nil {
		c.JSON(common.StatusForErr(err), gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Purchase request deleted"})
}
