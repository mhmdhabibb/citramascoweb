package purchase_order

import (
	"citramascoweb-backend/internal/middlewares"
	"citramascoweb-backend/internal/modules/system/approval"
	"citramascoweb-backend/internal/modules/purchasing/purchase_request"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type Module struct {
	Handler *Handler
	Service Service
	Repo    Repository
}

func NewModule(db *gorm.DB, prSvc purchase_request.Service, approvalSvc approval.Service) *Module {
	repo := NewRepository(db)
	service := NewService(repo, prSvc, approvalSvc)
	handler := NewHandler(service)
	return &Module{Handler: handler, Service: service, Repo: repo}
}

func (m *Module) RegisterRoutes(r *gin.RouterGroup) {
	po := r.Group("/purchase-orders")
	po.Use(middlewares.AuthMiddleware())
	po.GET("", middlewares.PermissionMiddleware("purchase_orders.view", "purchase_orders.read"), m.Handler.List)
	po.GET("/:id", middlewares.PermissionMiddleware("purchase_orders.read", "purchase_orders.view"), m.Handler.GetById)
	po.POST("", middlewares.PermissionMiddleware("purchase_orders.create"), m.Handler.Create)
	po.PUT("/:id", middlewares.PermissionMiddleware("purchase_orders.update"), m.Handler.Update)
	po.PATCH("/:id", middlewares.PermissionMiddleware("purchase_orders.update"), m.Handler.Update)
	po.POST("/:id/submit", middlewares.PermissionMiddleware("purchase_orders.update", "purchase_orders.create"), m.Handler.Submit)
	po.POST("/:id/approval", middlewares.PermissionMiddleware("purchase_orders.update", "approval.update", "approval.read"), m.Handler.ActOnApproval)
	po.PATCH("/:id/cancel", middlewares.PermissionMiddleware("purchase_orders.update"), m.Handler.Cancel)
	po.DELETE("/:id", middlewares.PermissionMiddleware("purchase_orders.delete"), m.Handler.Delete)
}
