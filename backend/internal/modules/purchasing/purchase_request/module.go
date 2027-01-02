package purchase_request

import (
	"citramascoweb-backend/internal/middlewares"
	"citramascoweb-backend/internal/modules/system/approval"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type Module struct {
	Handler *Handler
	Service Service
	Repo    Repository
}

func NewModule(db *gorm.DB, approvalSvc approval.Service) *Module {
	repo := NewRepository(db)
	service := NewService(repo, approvalSvc)
	handler := NewHandler(service)
	return &Module{Handler: handler, Service: service, Repo: repo}
}

func (m *Module) RegisterRoutes(r *gin.RouterGroup) {
	pr := r.Group("/purchase-requests")
	pr.Use(middlewares.AuthMiddleware())
	pr.GET("", middlewares.PermissionMiddleware("purchase_requests.view", "purchase_requests.read"), m.Handler.List)
	pr.GET("/:id", middlewares.PermissionMiddleware("purchase_requests.read", "purchase_requests.view"), m.Handler.GetById)
	pr.POST("", middlewares.PermissionMiddleware("purchase_requests.create"), m.Handler.Create)
	pr.PUT("/:id", middlewares.PermissionMiddleware("purchase_requests.update"), m.Handler.Update)
	pr.PATCH("/:id", middlewares.PermissionMiddleware("purchase_requests.update"), m.Handler.Update)
	pr.POST("/:id/submit", middlewares.PermissionMiddleware("purchase_requests.update", "purchase_requests.create"), m.Handler.Submit)
	pr.POST("/:id/approval", middlewares.PermissionMiddleware("purchase_requests.update", "approval.update", "approval.read"), m.Handler.ActOnApproval)
	pr.PATCH("/:id/cancel", middlewares.PermissionMiddleware("purchase_requests.update"), m.Handler.Cancel)
	pr.DELETE("/:id", middlewares.PermissionMiddleware("purchase_requests.delete"), m.Handler.Delete)
}
