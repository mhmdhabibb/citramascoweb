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

	allOps := middlewares.RoleMiddleware("admin", "manager", "reception", "housekeeping")
	supervisors := middlewares.RoleMiddleware("admin", "manager")
	deskAndSup := middlewares.RoleMiddleware("admin", "manager", "reception")
	hkAndSup := middlewares.RoleMiddleware("admin", "manager", "housekeeping")
	engAndSup := middlewares.RoleMiddleware("admin", "manager", "engineer", "housekeeping")

	// Overview Dashboard
	hk.GET("/dashboard", allOps, m.Handler.GetDashboard)

	// Existing Room Queue, Staff & Tasks
	hk.GET("/dirty-rooms", allOps, m.Handler.GetDirtyRooms)
	hk.GET("/available-staff", allOps, m.Handler.GetAvailableStaff)
	hk.GET("/tasks", allOps, m.Handler.GetTasks)
	hk.GET("/tasks/:id", allOps, m.Handler.GetTaskById)
	hk.POST("/assign", deskAndSup, m.Handler.AssignDirtyRoom)
	hk.PATCH("/tasks/:id/start", hkAndSup, m.Handler.StartTask)
	hk.PATCH("/tasks/:id/complete", hkAndSup, m.Handler.CompleteTask)
	hk.POST("/rooms/:roomUnitId/clean", hkAndSup, m.Handler.CleanRoomUnit)
	hk.PATCH("/tasks/:id/cancel", deskAndSup, m.Handler.CancelTask)

	// Supervisor Room Actions
	hk.POST("/rooms/:roomUnitId/inspect", supervisors, m.Handler.InspectRoomUnit)
	hk.POST("/rooms/:roomUnitId/override", supervisors, m.Handler.OverrideRoomStatus)
	hk.POST("/rooms/:roomUnitId/priority", deskAndSup, m.Handler.RequestRoomPriority)

	// Settings
	hk.GET("/settings", allOps, m.Handler.GetSettings)
	hk.PUT("/settings", supervisors, m.Handler.UpdateSettings)

	// Attendants Shift Roster
	hk.GET("/attendants", allOps, m.Handler.GetAttendants)
	hk.POST("/attendants", supervisors, m.Handler.CreateAttendant)
	hk.PUT("/attendants/:id", supervisors, m.Handler.UpdateAttendant)
	hk.DELETE("/attendants/:id", supervisors, m.Handler.DeleteAttendant)

	// Out-of-Order (OOO) Tickets
	hk.GET("/ooo-tickets", engAndSup, m.Handler.GetOOOTickets)
	hk.POST("/ooo-tickets", engAndSup, m.Handler.CreateOOOTicket)
	hk.PATCH("/ooo-tickets/:id/close", middlewares.RoleMiddleware("admin", "manager", "engineer"), m.Handler.CloseOOOTicket)

	// Audit Trail
	hk.GET("/audit-logs", deskAndSup, m.Handler.GetAuditLogs)

	// Manager HK Room & Supply Approvals
	hk.GET("/approvals", allOps, m.Handler.GetRoomApprovals)
	hk.GET("/approvals/:id", allOps, m.Handler.GetRoomApprovalById)
	hk.POST("/approvals", hkAndSup, m.Handler.CreateRoomApproval)
	hk.PATCH("/approvals/:id/decision", supervisors, m.Handler.DecideRoomApproval)

	// Homestay Area Checklist (Daily + Monthly + Submissions)
	hk.GET("/area-checklist/areas", allOps, m.Handler.GetChecklistAreas)
	hk.GET("/area-checklist", allOps, m.Handler.GetAreaChecklistDaily)
	hk.GET("/area-checklist/monthly", deskAndSup, m.Handler.GetAreaChecklistMonthly)
	hk.PUT("/area-checklist/entries", hkAndSup, m.Handler.UpsertAreaCheck)
	hk.DELETE("/area-checklist/entries", hkAndSup, m.Handler.DeleteAreaCheck)
	hk.POST("/area-checklist/mark-remaining-done", hkAndSup, m.Handler.MarkRemainingAreasDone)
	hk.GET("/area-checklist/submissions", allOps, m.Handler.GetAreaSubmissions)
	hk.POST("/area-checklist/submissions", hkAndSup, m.Handler.CreateAreaSubmission)

	// Lost & Found Reports
	hk.GET("/lost-and-found", deskAndSup, m.Handler.GetLostAndFoundItems)
	hk.GET("/lost-and-found/:id", deskAndSup, m.Handler.GetLostAndFoundById)
	hk.POST("/lost-and-found", allOps, m.Handler.CreateLostAndFound)
	hk.PUT("/lost-and-found/:id", deskAndSup, m.Handler.UpdateLostAndFound)
	hk.PATCH("/lost-and-found/:id/return", deskAndSup, m.Handler.ReturnLostAndFound)
	hk.PATCH("/lost-and-found/:id/email-log", deskAndSup, m.Handler.LogLostAndFoundEmail)
	hk.DELETE("/lost-and-found/:id", deskAndSup, m.Handler.DeleteLostAndFound)
}
