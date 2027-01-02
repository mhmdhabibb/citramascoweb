package inventory

import (
	"time"

	"citramascoweb-backend/internal/dto"

	"github.com/gin-gonic/gin"
)

type inventoryHandler struct {
	service *inventoryService
}

// NewInventoryHandler constructs an inventory handler backed by the given inventoryService.
func NewInventoryHandler(service *inventoryService) *inventoryHandler {
	return &inventoryHandler{service: service}
}

// ListItems handles GET /inventory/items and returns all inventory items sorted by name.
func (h *inventoryHandler) ListItems(c *gin.Context) {
	items, err := h.service.ListItems()
	if err != nil {
		c.JSON(400, gin.H{"success": false, "message": "Error getting inventory items!", "error": err.Error()})
		return
	}
	c.JSON(200, gin.H{"success": true, "message": "List of inventory items", "data": items})
}

// CreateItem handles POST /inventory/items, binding dto.CreateItemRequest and returning
// the newly created item on success or HTTP 400 on validation/service error.
func (h *inventoryHandler) CreateItem(c *gin.Context) {
	var req dto.CreateItemRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"success": false, "message": err.Error()})
		return
	}
	item, err := h.service.CreateItem(&req)
	if err != nil {
		c.JSON(400, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(200, gin.H{"success": true, "message": "Item created successfully!", "data": item})
}

// UpdateItem handles PATCH /inventory/items/:id, binding dto.UpdateItemRequest and
// applying partial updates to the specified inventory item.
func (h *inventoryHandler) UpdateItem(c *gin.Context) {
	id := c.Param("id")
	var req dto.UpdateItemRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"success": false, "message": err.Error()})
		return
	}
	if err := h.service.UpdateItem(&req, id); err != nil {
		c.JSON(400, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(200, gin.H{"success": true, "message": "Item updated successfully!"})
}

// DeleteItem handles DELETE /inventory/items/:id and removes the specified inventory item.
func (h *inventoryHandler) DeleteItem(c *gin.Context) {
	id := c.Param("id")
	if err := h.service.DeleteItem(id); err != nil {
		c.JSON(400, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(200, gin.H{"success": true, "message": "Item deleted successfully!"})
}

// StockIn handles POST /inventory/items/:id/stock-in, adding stock to the item and
// recording a stock-in transaction attributed to the authenticated user.
func (h *inventoryHandler) StockIn(c *gin.Context) {
	id := c.Param("id")
	actor := actorFrom(c)
	var req dto.StockInRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"success": false, "message": err.Error()})
		return
	}
	if err := h.service.StockIn(id, &req, actor); err != nil {
		c.JSON(400, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(200, gin.H{"success": true, "message": "Stock added successfully!"})
}

// Usage handles POST /inventory/items/:id/usage, deducting stock from the item and
// recording a usage transaction attributed to the authenticated user.
func (h *inventoryHandler) Usage(c *gin.Context) {
	id := c.Param("id")
	actor := actorFrom(c)
	var req dto.UsageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"success": false, "message": err.Error()})
		return
	}
	if err := h.service.Usage(id, &req, actor); err != nil {
		c.JSON(400, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(200, gin.H{"success": true, "message": "Usage recorded successfully!"})
}

// StockTake handles POST /inventory/stock-take, reconciling system stock against actual
// stock and recording any variance as an adjustment transaction.
func (h *inventoryHandler) StockTake(c *gin.Context) {
	actor := actorFrom(c)
	var req dto.StockTakeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"success": false, "message": err.Error()})
		return
	}
	if err := h.service.StockTake(&req, actor); err != nil {
		c.JSON(400, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(200, gin.H{"success": true, "message": "Stock take recorded and reconciled!"})
}

// Transactions handles GET /inventory/transactions, returning inventory transactions
// optionally filtered by "from" and "to" YYYY-MM-DD query parameters.
func (h *inventoryHandler) Transactions(c *gin.Context) {
	from := parseDate(c.Query("from"))
	to := parseDateEndOfDay(c.Query("to"))
	txs, err := h.service.ListTransactions(from, to)
	if err != nil {
		c.JSON(400, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(200, gin.H{"success": true, "message": "Inventory transactions", "data": txs})
}

// Report handles GET /inventory/report, returning the inventory summary and low-stock
// report optionally bounded by "from" and "to" YYYY-MM-DD query parameters.
func (h *inventoryHandler) Report(c *gin.Context) {
	from := parseDate(c.Query("from"))
	to := parseDateEndOfDay(c.Query("to"))
	report, err := h.service.Report(from, to)
	if err != nil {
		c.JSON(400, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(200, gin.H{"success": true, "message": "Inventory report", "data": report})
}

// actorFrom extracts the authenticated user_id string from the Gin context, or "" if absent.
func actorFrom(c *gin.Context) string {
	if v, ok := c.Get("user_id"); ok {
		if s, ok := v.(string); ok {
			return s
		}
	}
	return ""
}

// parseDate parses a YYYY-MM-DD date string, returning the zero time on empty or invalid input.
func parseDate(raw string) time.Time {
	if raw == "" {
		return time.Time{}
	}
	t, err := time.Parse("2006-01-02", raw)
	if err != nil {
		return time.Time{}
	}
	return t
}

// parseDateEndOfDay parses a YYYY-MM-DD date string and adjusts it to 23:59:59 of that day.
// Returns the zero time on empty or invalid input.
func parseDateEndOfDay(raw string) time.Time {
	if raw == "" {
		return time.Time{}
	}
	t, err := time.Parse("2006-01-02", raw)
	if err != nil {
		return time.Time{}
	}
	return t.Add(24*time.Hour - time.Second)
}