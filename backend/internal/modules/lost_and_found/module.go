package lost_and_found

import (
	"citramascoweb-backend/internal/middlewares"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type LostAndFoundModule struct {
	Handler *Handler
	Service Service
	Repo    Repository
}

func NewLostAndFoundModule(db *gorm.DB) *LostAndFoundModule {
	repo := NewRepository(db)
	service := NewService(repo)
	handler := NewHandler(service)
	return &LostAndFoundModule{
		Handler: handler,
		Service: service,
		Repo:    repo,
	}
}

func (m *LostAndFoundModule) RegisterRoutes(r *gin.RouterGroup) {
	lf := r.Group("/lost-and-found")
	lf.Use(middlewares.AuthMiddleware())

	submitters := middlewares.RoleMiddleware("admin", "manager", "reception", "housekeeping")
	frontDesk := middlewares.RoleMiddleware("admin", "manager", "reception")

	// Housekeeping & Front Desk can submit found items (Image #1)
	lf.POST("", submitters, m.Handler.Create)

	// Front Desk / Manager / Admin manage the reports log & return disposition (Image #2)
	lf.GET("", frontDesk, m.Handler.List)
	lf.GET("/summary", frontDesk, m.Handler.GetSummary)
	lf.GET("/owners", frontDesk, m.Handler.SearchOwners)
	lf.GET("/:id", frontDesk, m.Handler.GetById)
	lf.PUT("/:id", frontDesk, m.Handler.Update)
	lf.PATCH("/:id/return", frontDesk, m.Handler.ReturnItem)
	lf.PATCH("/:id/email-log", frontDesk, m.Handler.LogEmail)
	lf.DELETE("/:id", frontDesk, m.Handler.Delete)
}
