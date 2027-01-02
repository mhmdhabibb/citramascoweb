package member

import (
	"citramascoweb-backend/internal/middlewares"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type MemberModule struct {
	handler *MemberHandler
}

func NewMemberModule(db *gorm.DB) *MemberModule {
	repo := NewMemberRepository(db)
	service := NewMemberService(repo)
	handler := NewMemberHandler(service)
	return &MemberModule{handler: handler}
}

func (m *MemberModule) RegisterRoutes(r *gin.RouterGroup) {
	members := r.Group("/members")

	// Public member onboarding & sign-in
	members.POST("/register", m.handler.Register)
	members.POST("/login", m.handler.Login)

	// Authenticated member portal endpoints
	authed := members.Group("", MemberAuthMiddleware())
	authed.GET("/me", m.handler.Me)
	authed.PATCH("/me", m.handler.UpdateMe)
	authed.GET("/me/stays", m.handler.MyStays)

	// Staff overview
	members.GET("", middlewares.AuthMiddleware(), middlewares.RoleMiddleware("admin", "manager"), m.handler.ListAll)
}
