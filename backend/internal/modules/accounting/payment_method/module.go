package payment_method

import (
	"citramascoweb-backend/internal/middlewares"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type PaymentMethodModule struct {
	handler *PaymentMethodHandler
}

func NewPaymentMethodModule(db *gorm.DB) *PaymentMethodModule {
	repo := NewPaymentMethodRepository(db)
	service := NewPaymentMethodService(repo)
	handler := NewPaymentMethodHandler(service)
	return &PaymentMethodModule{handler: handler}
}

func (m *PaymentMethodModule) RegisterRoutes(r *gin.RouterGroup) {
	methods := r.Group("/payment-methods")
	methods.GET("", m.handler.GetAll)
	methods.GET("/:id", m.handler.GetById)
	methods.POST("", middlewares.AuthMiddleware(), middlewares.RoleMiddleware("admin", "manager"), m.handler.Create)
	methods.PUT("/:id", middlewares.AuthMiddleware(), middlewares.RoleMiddleware("admin", "manager"), m.handler.Update)
	methods.PATCH("/:id", middlewares.AuthMiddleware(), middlewares.RoleMiddleware("admin", "manager"), m.handler.Update)
	methods.PATCH("/:id/status", middlewares.AuthMiddleware(), middlewares.RoleMiddleware("admin", "manager"), m.handler.UpdateStatus)
	methods.DELETE("/:id", middlewares.AuthMiddleware(), middlewares.RoleMiddleware("admin", "manager"), m.handler.Delete)
}
