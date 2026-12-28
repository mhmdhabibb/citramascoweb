package review

import (
	"citramascoweb-backend/internal/middlewares"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type ReviewModule struct {
	handler *ReviewHandler
}

func NewReviewModule(db *gorm.DB) *ReviewModule {
	repo := NewReviewRepository(db)
	service := NewReviewService(repo)
	handler := NewReviewHandler(service)
	return &ReviewModule{handler: handler}
}

func (m *ReviewModule) RegisterRoutes(r *gin.RouterGroup) {
	reviews := r.Group("/reviews")

	// Public endpoints (guest portal & room/category pages)
	reviews.GET("", m.handler.ListPublic)
	reviews.GET("/summary", m.handler.GetSummary)
	reviews.GET("/categories/:categoryId", m.handler.ListByCategory)
	reviews.GET("/rooms/:roomId", m.handler.ListByRoom)
	reviews.GET("/reservation/:reservationId", m.handler.GetByReservation)
	reviews.POST("", m.handler.Create)

	// Admin / manager moderation endpoints
	reviews.GET("/admin", middlewares.AuthMiddleware(), middlewares.RoleMiddleware("admin", "manager"), m.handler.ListAdmin)
	reviews.GET("/:id", middlewares.AuthMiddleware(), middlewares.RoleMiddleware("admin", "manager"), m.handler.GetById)
	reviews.PATCH("/:id/status", middlewares.AuthMiddleware(), middlewares.RoleMiddleware("admin", "manager"), m.handler.UpdateStatus)
	reviews.DELETE("/:id", middlewares.AuthMiddleware(), middlewares.RoleMiddleware("admin", "manager"), m.handler.Delete)
}
