package warehouse

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	service Service
}

func NewHandler(service Service) *Handler {
	return &Handler{service: service}
}

func callerActor(c *gin.Context) ActorInfo {
	userId := c.GetString("user_id")
	role := c.GetString("role")
	name := strings.TrimSpace(c.GetString("name"))
	if name == "" {
		name = strings.TrimSpace(c.GetString("username"))
	}
	if name == "" {
		name = strings.TrimSpace(c.GetString("email"))
	}
	if name == "" {
		name = userId
	}
	return ActorInfo{UserId: userId, Name: name, Role: role}
}

func statusForErr(err error) int {
	msg := strings.ToLower(err.Error())
	switch {
	case strings.Contains(msg, "not found"):
		return http.StatusNotFound
	case strings.Contains(msg, "already in use"), strings.Contains(msg, "still holds stock"):
		return http.StatusConflict
	default:
		return http.StatusBadRequest
	}
}

// --- Warehouses ---

func (h *Handler) ListWarehouses(c *gin.Context) {
	activeOnly := strings.EqualFold(c.Query("active_only"), "true")
	list, err := h.service.ListWarehouses(WarehouseFilter{
		Search:     c.Query("search"),
		ActiveOnly: activeOnly,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": list})
}

func (h *Handler) GetWarehouseById(c *gin.Context) {
	w, err := h.service.GetWarehouseById(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": w})
}

func (h *Handler) CreateWarehouse(c *gin.Context) {
	var req CreateWarehouseRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	w, err := h.service.CreateWarehouse(&req, callerActor(c))
	if err != nil {
		c.JSON(statusForErr(err), gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"success": true, "message": "Warehouse created", "data": w})
}

func (h *Handler) UpdateWarehouse(c *gin.Context) {
	var req UpdateWarehouseRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	w, err := h.service.UpdateWarehouse(c.Param("id"), &req)
	if err != nil {
		c.JSON(statusForErr(err), gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Warehouse updated", "data": w})
}

func (h *Handler) DeleteWarehouse(c *gin.Context) {
	if err := h.service.DeleteWarehouse(c.Param("id")); err != nil {
		c.JSON(statusForErr(err), gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Warehouse deleted"})
}

// --- Warehouse Stocks ---

func (h *Handler) GetWarehouseStocks(c *gin.Context) {
	stocks, err := h.service.GetWarehouseStocks(c.Param("id"), c.Query("search"))
	if err != nil {
		c.JSON(statusForErr(err), gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": stocks})
}

func (h *Handler) AdjustStock(c *gin.Context) {
	var req AdjustStockRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	stock, err := h.service.AdjustStock(c.Param("id"), &req, callerActor(c))
	if err != nil {
		c.JSON(statusForErr(err), gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Warehouse stock updated", "data": stock})
}

func (h *Handler) ListMovements(c *gin.Context) {
	limit, _ := strconv.Atoi(c.Query("limit"))
	whId := c.Query("warehouse_id")
	if wid := c.Param("id"); wid != "" && strings.Contains(c.FullPath(), "/warehouses/:id/movements") {
		whId = wid
	}
	trId := c.Query("transfer_id")
	if tid := c.Param("id"); tid != "" && strings.Contains(c.FullPath(), "/warehouse-transfers/:id/movements") {
		trId = tid
	}
	list, err := h.service.ListMovements(MovementFilter{
		WarehouseId:  whId,
		ProductId:    c.Query("product_id"),
		TransferId:   trId,
		MovementType: c.Query("movement_type"),
		MovedById:    c.Query("moved_by_id"),
		Search:       c.Query("search"),
		Limit:        limit,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": list})
}

// --- Warehouse Transfers ---

func (h *Handler) ListTransfers(c *gin.Context) {
	list, err := h.service.ListTransfers(TransferFilter{
		FromWarehouseId: c.Query("from_warehouse_id"),
		ToWarehouseId:   c.Query("to_warehouse_id"),
		Status:          c.Query("status"),
		Search:          c.Query("search"),
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": list})
}

func (h *Handler) GetTransferById(c *gin.Context) {
	tr, err := h.service.GetTransferById(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": tr})
}

func (h *Handler) CreateTransfer(c *gin.Context) {
	var req CreateTransferRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	tr, err := h.service.CreateTransfer(callerActor(c), &req)
	if err != nil {
		c.JSON(statusForErr(err), gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"success": true, "message": "Warehouse transfer created", "data": tr})
}

func (h *Handler) UpdateTransfer(c *gin.Context) {
	var req UpdateTransferRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	tr, err := h.service.UpdateTransfer(c.Param("id"), &req)
	if err != nil {
		c.JSON(statusForErr(err), gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Warehouse transfer updated", "data": tr})
}

func (h *Handler) CompleteTransfer(c *gin.Context) {
	tr, err := h.service.CompleteTransfer(c.Param("id"), callerActor(c))
	if err != nil {
		c.JSON(statusForErr(err), gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Warehouse transfer completed and stock updated", "data": tr})
}

func (h *Handler) CancelTransfer(c *gin.Context) {
	tr, err := h.service.CancelTransfer(c.Param("id"))
	if err != nil {
		c.JSON(statusForErr(err), gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Warehouse transfer cancelled", "data": tr})
}

func (h *Handler) DeleteTransfer(c *gin.Context) {
	if err := h.service.DeleteTransfer(c.Param("id")); err != nil {
		c.JSON(statusForErr(err), gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Warehouse transfer deleted"})
}
