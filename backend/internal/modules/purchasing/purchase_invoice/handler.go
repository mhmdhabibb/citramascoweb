package purchase_invoice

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
		PurchaseOrderId: c.Query("purchase_order_id"),
		WarehouseId:     c.Query("warehouse_id"),
		Status:          c.Query("status"),
		Currency:        c.Query("currency"),
		Search:          c.Query("search"),
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": list})
}

func (h *Handler) GetById(c *gin.Context) {
	pi, err := h.service.GetById(c.Param("id"))
	if err != nil {
		c.JSON(common.StatusForErr(err), gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": pi})
}

func (h *Handler) Create(c *gin.Context) {
	var req CreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	pi, err := h.service.Create(common.CallerActor(c), &req)
	if err != nil {
		c.JSON(common.StatusForErr(err), gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"success": true, "message": "Purchase invoice created", "data": pi})
}

func (h *Handler) Update(c *gin.Context) {
	var req UpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	pi, err := h.service.Update(c.Param("id"), &req)
	if err != nil {
		c.JSON(common.StatusForErr(err), gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Purchase invoice updated", "data": pi})
}

func (h *Handler) Submit(c *gin.Context) {
	pi, err := h.service.Submit(c.Param("id"), common.CallerActor(c))
	if err != nil {
		c.JSON(common.StatusForErr(err), gin.H{"success": false, "message": err.Error()})
		return
	}
	msg := "Purchase invoice submitted for approval"
	if pi.Status == common.StatusApproved {
		msg = "Purchase invoice auto-approved (workflow inactive or 0 levels)"
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": msg, "data": pi})
}

func (h *Handler) ActOnApproval(c *gin.Context) {
	var req common.ApprovalActionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	pi, err := h.service.ActOnApproval(c.Param("id"), common.CallerActor(c), &req)
	if err != nil {
		c.JSON(common.StatusForErr(err), gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Purchase invoice approval updated", "data": pi})
}

func (h *Handler) Print(c *gin.Context) {
	pi, err := h.service.Print(c.Param("id"))
	if err != nil {
		c.JSON(common.StatusForErr(err), gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Purchase invoice ready to print", "data": pi})
}

func (h *Handler) Cancel(c *gin.Context) {
	pi, err := h.service.Cancel(c.Param("id"))
	if err != nil {
		c.JSON(common.StatusForErr(err), gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Purchase invoice cancelled", "data": pi})
}

func (h *Handler) Delete(c *gin.Context) {
	if err := h.service.Delete(c.Param("id")); err != nil {
		c.JSON(common.StatusForErr(err), gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Purchase invoice deleted"})
}
