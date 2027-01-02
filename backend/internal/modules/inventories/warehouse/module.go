package warehouse

import (
	"citramascoweb-backend/internal/middlewares"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type WarehouseModule struct {
	Handler *Handler
	Service Service
	Repo    Repository
}

func NewWarehouseModule(db *gorm.DB) *WarehouseModule {
	repo := NewRepository(db)
	service := NewService(repo)
	handler := NewHandler(service)
	return &WarehouseModule{
		Handler: handler,
		Service: service,
		Repo:    repo,
	}
}

func (m *WarehouseModule) RegisterRoutes(r *gin.RouterGroup) {
	// Master Gudang — strictly gated by role permissions (warehouses.*)
	wh := r.Group("/warehouses")
	wh.Use(middlewares.AuthMiddleware())
	wh.GET("/movements", middlewares.PermissionMiddleware("warehouses.view", "warehouses.read", "warehouse_transfers.view", "warehouse_transfers.read"), m.Handler.ListMovements)
	wh.GET("", middlewares.PermissionMiddleware("warehouses.view", "warehouses.read"), m.Handler.ListWarehouses)
	wh.GET("/:id", middlewares.PermissionMiddleware("warehouses.read", "warehouses.view"), m.Handler.GetWarehouseById)
	wh.POST("", middlewares.PermissionMiddleware("warehouses.create"), m.Handler.CreateWarehouse)
	wh.PUT("/:id", middlewares.PermissionMiddleware("warehouses.update"), m.Handler.UpdateWarehouse)
	wh.PATCH("/:id", middlewares.PermissionMiddleware("warehouses.update"), m.Handler.UpdateWarehouse)
	wh.DELETE("/:id", middlewares.PermissionMiddleware("warehouses.delete"), m.Handler.DeleteWarehouse)

	// Per-Warehouse Stock Balances & Movement History
	wh.GET("/:id/stocks", middlewares.PermissionMiddleware("warehouses.read", "warehouses.view"), m.Handler.GetWarehouseStocks)
	wh.GET("/:id/movements", middlewares.PermissionMiddleware("warehouses.read", "warehouses.view"), m.Handler.ListMovements)
	wh.POST("/:id/stock-adjust", middlewares.PermissionMiddleware("warehouses.update"), m.Handler.AdjustStock)

	// Transfer Gudang — strictly gated by role permissions (warehouse_transfers.*)
	tr := r.Group("/warehouse-transfers")
	tr.Use(middlewares.AuthMiddleware())
	tr.GET("", middlewares.PermissionMiddleware("warehouse_transfers.view", "warehouse_transfers.read"), m.Handler.ListTransfers)
	tr.GET("/:id", middlewares.PermissionMiddleware("warehouse_transfers.read", "warehouse_transfers.view"), m.Handler.GetTransferById)
	tr.GET("/:id/movements", middlewares.PermissionMiddleware("warehouse_transfers.read", "warehouse_transfers.view"), m.Handler.ListMovements)
	tr.POST("", middlewares.PermissionMiddleware("warehouse_transfers.create"), m.Handler.CreateTransfer)
	tr.PUT("/:id", middlewares.PermissionMiddleware("warehouse_transfers.update"), m.Handler.UpdateTransfer)
	tr.PATCH("/:id", middlewares.PermissionMiddleware("warehouse_transfers.update"), m.Handler.UpdateTransfer)
	tr.POST("/:id/complete", middlewares.PermissionMiddleware("warehouse_transfers.update"), m.Handler.CompleteTransfer)
	tr.PATCH("/:id/cancel", middlewares.PermissionMiddleware("warehouse_transfers.update"), m.Handler.CancelTransfer)
	tr.DELETE("/:id", middlewares.PermissionMiddleware("warehouse_transfers.delete"), m.Handler.DeleteTransfer)
}
