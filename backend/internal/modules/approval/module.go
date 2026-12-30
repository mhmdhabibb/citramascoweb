package approval

import (
	"citramascoweb-backend/internal/middlewares"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type ApprovalModule struct {
	Handler *Handler
	Service Service
	Repo    Repository
}

func NewApprovalModule(db *gorm.DB) *ApprovalModule {
	repo := NewRepository(db)
	service := NewService(repo)
	handler := NewHandler(service)
	return &ApprovalModule{
		Handler: handler,
		Service: service,
		Repo:    repo,
	}
}

func (m *ApprovalModule) RegisterRoutes(r *gin.RouterGroup) {
	g := r.Group("/approvals")
	g.Use(middlewares.AuthMiddleware())

	admins := middlewares.RoleMiddleware("admin", "manager")

	// Selectable modules dropdown
	g.GET("/modules", m.Handler.ListModules)

	// Configurable multi-level approval workflows (unlimited levels)
	g.GET("/workflows", m.Handler.ListWorkflows)
	g.GET("/workflows/module/:module", m.Handler.GetWorkflowByModule)
	g.GET("/workflows/module/:module/:subModule", m.Handler.GetWorkflowByModule)
	g.GET("/workflows/:id", m.Handler.GetWorkflowById)
	g.POST("/workflows", admins, m.Handler.CreateWorkflow)
	g.PUT("/workflows/:id", admins, m.Handler.UpdateWorkflow)
	g.DELETE("/workflows/:id", admins, m.Handler.DeleteWorkflow)

	// Manage levels individually or in bulk (no level cap)
	g.PUT("/workflows/:id/levels", admins, m.Handler.ReplaceLevels)
	g.POST("/workflows/:id/levels", admins, m.Handler.AddLevel)
	g.PUT("/workflows/:id/levels/:levelId", admins, m.Handler.UpdateLevel)
	g.DELETE("/workflows/:id/levels/:levelId", admins, m.Handler.DeleteLevel)

	// Runtime approval requests & approver inbox
	g.GET("/requests", m.Handler.ListRequests)
	g.GET("/requests/pending-for-me", m.Handler.ListPendingForMe)
	g.GET("/requests/:id", m.Handler.GetRequestById)
	g.POST("/requests", m.Handler.SubmitRequest)
	g.POST("/requests/:id/action", m.Handler.ActOnRequest)
	g.PATCH("/requests/:id/cancel", m.Handler.CancelRequest)
}
