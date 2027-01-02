package purchase_invoice

import (
	"citramascoweb-backend/internal/middlewares"
	"citramascoweb-backend/internal/modules/system/approval"
	"citramascoweb-backend/internal/modules/purchasing/purchase_order"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type Module struct {
	Handler *Handler
	Service Service
	Repo    Repository
}

func NewModule(db *gorm.DB, poSvc purchase_order.Service, approvalSvc approval.Service) *Module {
	repo := NewRepository(db)
	service := NewService(repo, poSvc, approvalSvc)
	handler := NewHandler(service)
	return &Module{Handler: handler, Service: service, Repo: repo}
}

func (m *Module) RegisterRoutes(r *gin.RouterGroup) {
	pi := r.Group("/purchase-invoices")
	pi.Use(middlewares.AuthMiddleware())
	pi.GET("", middlewares.PermissionMiddleware("purchase_invoices.view", "purchase_invoices.read"), m.Handler.List)
	pi.GET("/:id", middlewares.PermissionMiddleware("purchase_invoices.read", "purchase_invoices.view"), m.Handler.GetById)
	pi.GET("/:id/print", middlewares.PermissionMiddleware("purchase_invoices.read", "purchase_invoices.view"), m.Handler.Print)
	pi.POST("", middlewares.PermissionMiddleware("purchase_invoices.create"), m.Handler.Create)
	pi.PUT("/:id", middlewares.PermissionMiddleware("purchase_invoices.update"), m.Handler.Update)
	pi.PATCH("/:id", middlewares.PermissionMiddleware("purchase_invoices.update"), m.Handler.Update)
	pi.POST("/:id/submit", middlewares.PermissionMiddleware("purchase_invoices.update", "purchase_invoices.create"), m.Handler.Submit)
	pi.POST("/:id/approval", middlewares.PermissionMiddleware("purchase_invoices.update", "approval.update", "approval.read"), m.Handler.ActOnApproval)
	pi.PATCH("/:id/cancel", middlewares.PermissionMiddleware("purchase_invoices.update"), m.Handler.Cancel)
	pi.DELETE("/:id", middlewares.PermissionMiddleware("purchase_invoices.delete"), m.Handler.Delete)
}
