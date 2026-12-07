package payment

import (
	"citramascoweb-backend/internal/middlewares"
	"citramascoweb-backend/internal/modules/notification"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type PaymentModule struct {
	handler *PaymentHandler
}

func NewPaymentModule(db *gorm.DB) *PaymentModule {
	repo := NewPaymentRepository(db)
	notifier := notification.NewNotificationService(notification.NewNotificationRepository(db))
	service := NewPaymentService(repo, notifier)
	handler := NewPaymentHandler(service)
	return &PaymentModule{handler: handler}
}

func (m *PaymentModule) RegisterRoutes(r *gin.RouterGroup) {
	// Payment Methods
	methods := r.Group("/payment-methods")
	methods.GET("", m.handler.GetPaymentMethods)
	methods.POST("", middlewares.AuthMiddleware(), middlewares.RoleMiddleware("admin", "manager"), m.handler.CreatePaymentMethod)
	methods.PUT("/:id", middlewares.AuthMiddleware(), middlewares.RoleMiddleware("admin", "manager"), m.handler.UpdatePaymentMethod)
	methods.DELETE("/:id", middlewares.AuthMiddleware(), middlewares.RoleMiddleware("admin", "manager"), m.handler.DeletePaymentMethod)

	// Payments
	payments := r.Group("/payments")
	payments.POST("/webhook", m.handler.HandleWebhook)
	payments.Use(middlewares.AuthMiddleware())
	payments.GET("", middlewares.RoleMiddleware("admin", "manager", "reception", "finance"), m.handler.GetPayments)
	payments.GET("/summary", middlewares.RoleMiddleware("admin", "manager", "finance"), m.handler.GetSummaryStats)
	payments.GET("/reservation/:reservationId", middlewares.RoleMiddleware("admin", "manager", "reception", "finance"), m.handler.GetReservationPayments)
	payments.GET("/:id", middlewares.RoleMiddleware("admin", "manager", "reception", "finance"), m.handler.GetPaymentById)
	payments.POST("", middlewares.RoleMiddleware("admin", "manager", "reception", "finance"), m.handler.CreatePayment)
	payments.POST("/:id/verify", middlewares.RoleMiddleware("admin", "manager", "finance"), m.handler.VerifyPayment)
	payments.POST("/:id/refund", middlewares.RoleMiddleware("admin", "manager", "finance"), m.handler.RefundPayment)
	payments.DELETE("/:id", middlewares.RoleMiddleware("admin", "manager"), m.handler.DeletePayment)
}
