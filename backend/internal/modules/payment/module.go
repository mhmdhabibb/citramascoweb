package payment

import (
	"citramascoweb-backend/internal/middlewares"
	"citramascoweb-backend/internal/modules/notification"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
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

func SeedDefaultPaymentMethods(db *gorm.DB) {
	defaults := []PaymentMethodConfig{
		{Code: "cash", Name: "Cash", Category: "cash", SurchargeType: "none", SurchargeValue: 0, AccountCode: "1-101", IsActive: true, RequiresRef: false},
		{Code: "bank_transfer", Name: "Bank Transfer", Category: "bank_transfer", SurchargeType: "none", SurchargeValue: 0, AccountCode: "1-102", IsActive: true, RequiresRef: true},
		{Code: "visa", Name: "Visa", Category: "card", SurchargeType: "none", SurchargeValue: 0, AccountCode: "1-102", IsActive: true, RequiresRef: true},
		{Code: "mastercard", Name: "Mastercard", Category: "card", SurchargeType: "none", SurchargeValue: 0, AccountCode: "1-102", IsActive: true, RequiresRef: true},
		{Code: "qris", Name: "QRIS", Category: "ewallet", SurchargeType: "none", SurchargeValue: 0, AccountCode: "1-102", IsActive: true, RequiresRef: true},
		{Code: "ota_collect", Name: "OTA Collect", Category: "ota", SurchargeType: "none", SurchargeValue: 0, AccountCode: "1-102", IsActive: true, RequiresRef: true},
	}

	for _, item := range defaults {
		var count int64
		db.Model(&PaymentMethodConfig{}).Where("code = ?", item.Code).Count(&count)
		if count == 0 {
			item.Id = uuid.New().String()
			item.CreatedAt = time.Now()
			item.UpdatedAt = time.Now()
			db.Create(&item)
		}
	}
}
