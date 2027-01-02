package rooms

import (
	"citramascoweb-backend/internal/middlewares"
	"citramascoweb-backend/internal/modules/system/notification"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type Module struct {
	Handler *roomHandler
}

func InitModule(db *gorm.DB) *Module {
	repo := NewRoomRepository(db)
	notifier := notification.NewNotificationService(notification.NewNotificationRepository(db))
	service := NewRoomService(repo, notifier)
	handler := NewRoomHandler(service)

	return &Module{
		Handler: handler,
	}
}

func (m *Module) RoomRoutes(router *gin.RouterGroup) {
	router.GET("/rooms", m.Handler.GetAll)
	router.GET("/rooms/window-types", m.Handler.GetWindowTypes)
	router.PATCH("/rooms/sync-names", middlewares.AuthMiddleware(), middlewares.RoleMiddleware("admin", "manager"), m.Handler.SyncNamesFromCategory)
	router.GET("/room/:id", m.Handler.GetById)

	room := router.Group("/room")
	room.POST("", middlewares.AuthMiddleware(), middlewares.RoleMiddleware("admin"), m.Handler.Store)
	room.PATCH("/:id", middlewares.AuthMiddleware(), middlewares.RoleMiddleware("admin"), m.Handler.Update)
	room.DELETE("/:id", middlewares.AuthMiddleware(), middlewares.RoleMiddleware("admin"), m.Handler.Delete)
	room.GET("/filter/category/:id", m.Handler.FilerByCategory)
	room.GET("/filter/type/:id", m.Handler.FilterByType)
	room.GET("/filter", m.Handler.Filter)
	room.PATCH("/status/:id", middlewares.AuthMiddleware(), middlewares.RoleMiddleware("admin", "manager", "reception", "housekeeping"), m.Handler.UpdateStatus)

	// Room Facilities & Photos
	room.GET("/:id/facilities", m.Handler.GetFacilities)
	room.POST("/:id/facilities", middlewares.AuthMiddleware(), middlewares.RoleMiddleware("admin", "manager"), m.Handler.SyncFacilities)
	room.GET("/:id/photos", m.Handler.GetPhotos)
	room.POST("/:id/photos", middlewares.AuthMiddleware(), middlewares.RoleMiddleware("admin", "manager"), m.Handler.AddPhotos)
	room.DELETE("/:id/photos/:photoId", middlewares.AuthMiddleware(), middlewares.RoleMiddleware("admin", "manager"), m.Handler.DeletePhoto)
	room.PATCH("/:id/photos/:photoId/primary", middlewares.AuthMiddleware(), middlewares.RoleMiddleware("admin", "manager"), m.Handler.SetPrimaryPhoto)
}
