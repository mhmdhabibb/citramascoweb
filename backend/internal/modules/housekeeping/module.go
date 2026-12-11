package housekeeping

import (
	"citramascoweb-backend/internal/middlewares"
	"citramascoweb-backend/internal/modules/notification"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type HousekeepingModule struct {
	Handler *HousekeepingHandler
	Service HousekeepingService
	Repo    HousekeepingRepository
}

func NewHousekeepingModule(db *gorm.DB) *HousekeepingModule {
	repo := NewHousekeepingRepository(db)
	notifier := notification.NewNotificationService(notification.NewNotificationRepository(db))
	service := NewHousekeepingService(repo, notifier)
	handler := NewHousekeepingHandler(service)
	return &HousekeepingModule{
		Handler: handler,
		Service: service,
		Repo:    repo,
	}
}

func (m *HousekeepingModule) RegisterRoutes(r *gin.RouterGroup) {
	hk := r.Group("/housekeeping")
	hk.Use(middlewares.AuthMiddleware())

	hk.GET("/dirty-rooms", middlewares.RoleMiddleware("admin", "manager", "reception", "housekeeping"), m.Handler.GetDirtyRooms)
	hk.GET("/available-staff", middlewares.RoleMiddleware("admin", "manager", "reception", "housekeeping"), m.Handler.GetAvailableStaff)
	hk.GET("/tasks", middlewares.RoleMiddleware("admin", "manager", "reception", "housekeeping"), m.Handler.GetTasks)
	hk.GET("/tasks/:id", middlewares.RoleMiddleware("admin", "manager", "reception", "housekeeping"), m.Handler.GetTaskById)
	hk.POST("/assign", middlewares.RoleMiddleware("admin", "manager", "reception"), m.Handler.AssignDirtyRoom)
	hk.PATCH("/tasks/:id/start", middlewares.RoleMiddleware("admin", "manager", "housekeeping"), m.Handler.StartTask)
	hk.PATCH("/tasks/:id/complete", middlewares.RoleMiddleware("admin", "manager", "housekeeping"), m.Handler.CompleteTask)
	hk.POST("/rooms/:roomUnitId/clean", middlewares.RoleMiddleware("admin", "manager", "housekeeping"), m.Handler.CleanRoomUnit)
	hk.PATCH("/tasks/:id/cancel", middlewares.RoleMiddleware("admin", "manager", "reception"), m.Handler.CancelTask)
}
