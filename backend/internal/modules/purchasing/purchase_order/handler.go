package purchase_order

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
		PurchaseRequestId: c.Query("purchase_request_id"),
		WarehouseId:       c.Query("warehouse_id"),
		Status:            c.Query("status"),
		Currency:          c.Query("currency"),
		Search:            c.Query("search"),
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": list})
}

func (h *Handler) GetById(c *gin.Context) {
	po, err := h.service.GetById(c.Param("id"))
	if err != nil {
		c.JSON(common.StatusForErr(err), gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": po})
}

func (h *Handler) Create(c *gin.Context) {
	var req CreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	po, err := h.service.Create(common.CallerActor(c), &req)
	if err != nil {
		c.JSON(common.StatusForErr(err), gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"success": true, "message": "Purchase order created", "data": po})
}

func (h *Handler) Update(c *gin.Context) {
	var req UpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	po, err := h.service.Update(c.Param("id"), &req)
	if err != nil {
		c.JSON(common.StatusForErr(err), gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Purchase order updated", "data": po})
}

func (h *Handler) Submit(c *gin.Context) {
	po, err := h.service.Submit(c.Param("id"), common.CallerActor(c))
	if err != nil {
		c.JSON(common.StatusForErr(err), gin.H{"success": false, "message": err.Error()})
		return
	}
	msg := "Purchase order submitted for approval"
	if po.Status == common.StatusApproved {
		msg = "Purchase order auto-approved (workflow inactive or 0 levels)"
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": msg, "data": po})
}

func (h *Handler) ActOnApproval(c *gin.Context) {
	var req common.ApprovalActionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	po, err := h.service.ActOnApproval(c.Param("id"), common.CallerActor(c), &req)
	if err != nil {
		c.JSON(common.StatusForErr(err), gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Purchase order approval updated", "data": po})
}

func (h *Handler) Cancel(c *gin.Context) {
	po, err := h.service.Cancel(c.Param("id"))
	if err != nil {
		c.JSON(common.StatusForErr(err), gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Purchase order cancelled", "data": po})
}

func (h *Handler) Delete(c *gin.Context) {
	if err := h.service.Delete(c.Param("id")); err != nil {
		c.JSON(common.StatusForErr(err), gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Purchase order deleted"})
}
