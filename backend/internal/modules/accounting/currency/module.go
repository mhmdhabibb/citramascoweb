package currency

import (
	"citramascoweb-backend/internal/middlewares"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type Module struct {
	Handler *Handler
	Service Service
	Repo    Repository
}

func NewModule(db *gorm.DB) *Module {
	repo := NewRepository(db)
	provider := NewLiveRateProvider()
	service := NewService(repo, provider)
	handler := NewHandler(service)
	return &Module{Handler: handler, Service: service, Repo: repo}
}

func (m *Module) RegisterRoutes(r *gin.RouterGroup) {
	financeWrite := middlewares.RoleMiddleware("admin", "manager", "finance")
	financeAdmin := middlewares.RoleMiddleware("admin", "manager")

	currencies := r.Group("/currencies")
	currencies.Use(middlewares.AuthMiddleware())
	currencies.GET("/rates", m.Handler.GetLiveRates)
	currencies.GET("/live-rate", m.Handler.GetLivePairRate)
	currencies.GET("", m.Handler.List)
	currencies.GET("/:id", m.Handler.GetById)
	currencies.POST("", financeWrite, m.Handler.Create)
	currencies.POST("/sync-rates", financeWrite, m.Handler.SyncAllRates)
	currencies.POST("/:id/sync-rate", financeWrite, m.Handler.SyncCurrencyRate)
	currencies.PUT("/:id", financeWrite, m.Handler.Update)
	currencies.PATCH("/:id", financeWrite, m.Handler.Update)
	currencies.DELETE("/:id", financeAdmin, m.Handler.Delete)
}
