package reservation

import (
	"citramascoweb-backend/internal/middlewares"
	"citramascoweb-backend/internal/modules/system/notification"
	"citramascoweb-backend/internal/modules/rooms/room"
	"citramascoweb-backend/pkg/email"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type Module struct {
	Handler *reservationHandler
}

func InitModule(db *gorm.DB) *Module {
	repo := NewReservationRepository(db)
	roomRepo := rooms.NewRoomRepository(db)
	notifier := notification.NewNotificationService(notification.NewNotificationRepository(db))
	emailService := email.NewEmailService()

	service := NewReservationService(repo, roomRepo, notifier, emailService)
	handler := NewReservationHandler(service)

	return &Module{
		Handler: handler,
	}
}

func (m *Module) ReservationRoutes(router *gin.RouterGroup) {
	router.GET("/reservations", m.Handler.GetAll)
	router.GET("/reservations/member/:memberId", m.Handler.GetByMemberId)
	router.POST("/reservations", m.Handler.Store)
	router.GET("/reservations/form-options", m.Handler.GetFormOptions)
	router.GET("/reservations/availability", m.Handler.CheckAvailability)
	router.GET("/reservations/available-units", m.Handler.GetAvailableUnits)
	router.GET("/reservations/current-by-room-unit", m.Handler.GetCurrentByRoomUnit)
	router.GET("/reservations/current-by-room-unit/:roomUnitId", m.Handler.GetCurrentByRoomUnit)
	router.POST("/reservations/quote", m.Handler.CalculateQuote)
	router.POST("/reservations/validate-offer", m.Handler.ValidateOffer)
	router.GET("/reservation/:id", m.Handler.GetById)

	res := router.Group("/reservation")
	res.POST("", m.Handler.Store)
	res.PATCH("/:id", middlewares.AuthMiddleware(), middlewares.RoleMiddleware("admin", "manager", "reception"), m.Handler.Update)
	res.DELETE("/:id", middlewares.AuthMiddleware(), middlewares.RoleMiddleware("admin", "manager"), m.Handler.Delete)
	res.PATCH("/approve/:id", middlewares.AuthMiddleware(), middlewares.RoleMiddleware("admin", "manager", "reception"), m.Handler.ApproveReservation)
	res.PATCH("/cancel/:id", middlewares.AuthMiddleware(), middlewares.RoleMiddleware("admin", "manager", "reception"), m.Handler.CancelReservation)
	res.PATCH("/reject/:id", middlewares.AuthMiddleware(), middlewares.RoleMiddleware("admin", "manager", "reception"), m.Handler.RejectReservation)
	res.PATCH("/check-in/:id", middlewares.AuthMiddleware(), middlewares.RoleMiddleware("admin", "manager", "reception"), m.Handler.CheckIn)
	res.PATCH("/check-out/:id", middlewares.AuthMiddleware(), middlewares.RoleMiddleware("admin", "manager", "reception"), m.Handler.CheckOut)
	res.GET("/:id/check-in-form", middlewares.AuthMiddleware(), middlewares.RoleMiddleware("admin", "manager", "reception"), m.Handler.GetCheckInForm)
	res.GET("/:id/check-in-form/docx", middlewares.AuthMiddleware(), middlewares.RoleMiddleware("admin", "manager", "reception"), m.Handler.DownloadCheckInDocx)

	// Reservation Logs
	res.GET("/:id/logs", middlewares.AuthMiddleware(), m.Handler.GetLogs)
	res.POST("/:id/logs", middlewares.AuthMiddleware(), middlewares.RoleMiddleware("admin", "manager", "reception"), m.Handler.CreateLog)
	res.DELETE("/logs/:logId", middlewares.AuthMiddleware(), middlewares.RoleMiddleware("admin", "manager"), m.Handler.DeleteLog)

	// Reservation Items
	res.GET("/:id/items", middlewares.AuthMiddleware(), m.Handler.GetItems)
	res.POST("/:id/items", middlewares.AuthMiddleware(), middlewares.RoleMiddleware("admin", "manager", "reception"), m.Handler.CreateItem)
	res.DELETE("/items/:itemId", middlewares.AuthMiddleware(), middlewares.RoleMiddleware("admin", "manager"), m.Handler.DeleteItem)

	// Reservation Extras & Inclusions
	res.GET("/:id/extras", middlewares.AuthMiddleware(), m.Handler.GetExtras)
	res.POST("/:id/extras", middlewares.AuthMiddleware(), middlewares.RoleMiddleware("admin", "manager", "reception"), m.Handler.AddExtra)
	res.DELETE("/:id/extras/:extraId", middlewares.AuthMiddleware(), middlewares.RoleMiddleware("admin", "manager", "reception"), m.Handler.DeleteExtra)
	res.GET("/:id/inclusions", middlewares.AuthMiddleware(), m.Handler.GetExtras)
	res.POST("/:id/inclusions", middlewares.AuthMiddleware(), middlewares.RoleMiddleware("admin", "manager", "reception"), m.Handler.AddExtra)
	res.DELETE("/:id/inclusions/:inclusionId", middlewares.AuthMiddleware(), middlewares.RoleMiddleware("admin", "manager", "reception"), m.Handler.DeleteExtra)

	// Reservation Guests
	res.GET("/:id/guests", middlewares.AuthMiddleware(), m.Handler.GetGuests)
	res.POST("/:id/guests", middlewares.AuthMiddleware(), middlewares.RoleMiddleware("admin", "manager", "reception"), m.Handler.AddGuest)
	res.DELETE("/guests/:guestRowId", middlewares.AuthMiddleware(), middlewares.RoleMiddleware("admin", "manager", "reception"), m.Handler.DeleteGuest)

	// Reservation Payments
	res.GET("/:id/payments", middlewares.AuthMiddleware(), m.Handler.GetPayments)
	res.POST("/:id/payments", middlewares.AuthMiddleware(), middlewares.RoleMiddleware("admin", "manager", "reception", "finance"), m.Handler.AddPayment)
	res.DELETE("/payments/:paymentId", middlewares.AuthMiddleware(), middlewares.RoleMiddleware("admin", "manager", "finance"), m.Handler.DeletePayment)

	// Inclusions Master Catalog
	inclusions := router.Group("/inclusions")
	inclusions.GET("", m.Handler.GetInclusions)
	inclusions.POST("", middlewares.AuthMiddleware(), middlewares.RoleMiddleware("admin", "manager", "reception"), m.Handler.CreateInclusion)
	inclusions.PATCH("/:id", middlewares.AuthMiddleware(), middlewares.RoleMiddleware("admin", "manager", "reception"), m.Handler.UpdateInclusion)
	inclusions.PUT("/:id", middlewares.AuthMiddleware(), middlewares.RoleMiddleware("admin", "manager", "reception"), m.Handler.UpdateInclusion)
	inclusions.DELETE("/:id", middlewares.AuthMiddleware(), middlewares.RoleMiddleware("admin", "manager"), m.Handler.DeleteInclusion)
}
