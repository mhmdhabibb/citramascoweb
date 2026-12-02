package rate

import (
	"citramascoweb-backend/internal/middlewares"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type Module struct {
	Handler *rateHandler
	Service RateServiceInterface
	Repo    RateRepositoryInterface
}

func InitModule(db *gorm.DB) *Module {
	repo := NewRateRepository(db)
	service := NewRateService(repo)
	handler := NewRoomRateHandler(service)

	return &Module{Handler: handler, Service: service, Repo: repo}
}

func (m *Module) RoomRateRoutes(router *gin.RouterGroup) {
	router.GET("/room-rates", m.Handler.GetAll)
	router.GET("/room-rate/status", m.Handler.GetByStatus)
	router.GET("/room-rate/:id", m.Handler.GetById)
	router.POST("/room-rate", middlewares.AuthMiddleware(), middlewares.RoleMiddleware("admin"), m.Handler.Create)
	router.PATCH("/room-rate/:id", middlewares.AuthMiddleware(), middlewares.RoleMiddleware("admin"), m.Handler.Update)
	router.PATCH("/room-rate/:id/status", middlewares.AuthMiddleware(), middlewares.RoleMiddleware("admin", "manager"), m.Handler.UpdateStatus)
	router.DELETE("/room-rate/:id", middlewares.AuthMiddleware(), middlewares.RoleMiddleware("admin"), m.Handler.Delete)
}
