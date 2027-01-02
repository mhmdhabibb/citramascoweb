package main

import (
	"fmt"
	"time"

	"citramascoweb-backend/config"
	"citramascoweb-backend/internal/middlewares"
	"citramascoweb-backend/internal/modules/system/approval"
	"citramascoweb-backend/internal/modules/system/audit"
	"citramascoweb-backend/internal/modules/system/auth"
	"citramascoweb-backend/internal/modules/rooms/channel"
	"citramascoweb-backend/internal/modules/accounting/currency"
	"citramascoweb-backend/internal/modules/system/dashboard"
	"citramascoweb-backend/internal/modules/rooms/facility"
	"citramascoweb-backend/internal/modules/accounting/finance"
	"citramascoweb-backend/internal/modules/crm/guest"
	"citramascoweb-backend/internal/modules/operations/housekeeping"
	"citramascoweb-backend/internal/modules/inventories/inventory"
	"citramascoweb-backend/internal/modules/inventories/product"
	"citramascoweb-backend/internal/modules/inventories/warehouse"
	"citramascoweb-backend/internal/modules/operations/lost_and_found"
	"citramascoweb-backend/internal/modules/crm/member"
	"citramascoweb-backend/internal/modules/system/monitoring"
	"citramascoweb-backend/internal/modules/system/notification"
	"citramascoweb-backend/internal/modules/rooms/offer"
	"citramascoweb-backend/internal/modules/accounting/payment"
	"citramascoweb-backend/internal/modules/accounting/payment_method"
	"citramascoweb-backend/internal/modules/rooms/pricing"
	"citramascoweb-backend/internal/modules/purchasing/purchase_invoice"
	"citramascoweb-backend/internal/modules/purchasing/purchase_order"
	"citramascoweb-backend/internal/modules/purchasing/purchase_request"
	"citramascoweb-backend/internal/modules/system/rbac"
	"citramascoweb-backend/internal/modules/rooms/review"
	"citramascoweb-backend/internal/modules/rooms/room"
	"citramascoweb-backend/internal/modules/rooms/category"
	"citramascoweb-backend/internal/modules/rooms/floor"
	"citramascoweb-backend/internal/modules/rooms/rate"
	"citramascoweb-backend/internal/modules/rooms/reservation"
	"citramascoweb-backend/internal/modules/rooms/types"
	"citramascoweb-backend/internal/modules/rooms/unit"
	"citramascoweb-backend/internal/modules/operations/service_request"
	"citramascoweb-backend/internal/modules/operations/sla"
	"citramascoweb-backend/internal/modules/rooms/smartlock"
	"citramascoweb-backend/internal/modules/system/upload"
	"citramascoweb-backend/pkg/utils"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {

	app := gin.Default()

	db := config.ConnectDB()

	jwtSecret := config.Config("JWT_SECRET")
	if jwtSecret != "" {
		utils.SetJWTSecret([]byte(jwtSecret))
		member.SetJWTSecret([]byte(jwtSecret))
	}

	// Auto migrate all entities according to target ERD
	if config.IsEnvTrue("SKIP_STARTUP_MIGRATE") {
		fmt.Println("Skipping AutoMigrate (SKIP_STARTUP_MIGRATE=true)")
	} else {
		db.AutoMigrate(
			&rbac.Role{}, &rbac.Permission{}, &rbac.RolePermission{}, &rbac.UserRole{},
			&audit.StaffAuditLog{},
			&category.Category{},
			&types.Types{}, &types.BedType{},
			&facility.Facility{}, &facility.RoomTypeFacility{}, &facility.RoomTypeImage{},
			&floor.Floor{},
			&rate.RoomRate{},
			&rooms.Room{}, &rooms.RoomFacility{}, &rooms.RoomPhoto{},
			&unit.RoomStatus{}, &unit.RoomUnit{},
			&guest.IdentityType{}, &guest.Guest{},
			&channel.Channel{},
			&offer.Offer{}, &offer.OfferUsage{},
			&payment_method.PaymentMethod{}, &payment.Payment{}, &payment.PaymentWebhookLog{},
			&currency.Currency{},
			&reservation.Reservation{}, &reservation.ReservationRoom{}, &reservation.ReservationGuest{}, &reservation.ReservationExtra{}, &reservation.ReservationPayment{}, &reservation.ReservationItem{}, &reservation.ReservationLog{}, &reservation.Inclusion{},
			&smartlock.RoomAccessCredential{}, &smartlock.RoomAccessLog{},
			&sla.SLAPolicy{}, &sla.OperationalTask{}, &sla.StaffSLAPerformanceDaily{},
			&housekeeping.HousekeepingTask{}, &housekeeping.HousekeepingTaskAssignee{},
			&housekeeping.HousekeepingSettings{}, &housekeeping.HousekeepingAttendant{},
			&housekeeping.HousekeepingOOOTicket{}, &housekeeping.HousekeepingAuditLog{},
			&housekeeping.HousekeepingRoomApproval{}, &housekeeping.HousekeepingApprovalItem{},
			&housekeeping.HousekeepingArea{}, &housekeeping.HousekeepingAreaCheck{}, &housekeeping.HousekeepingAreaSubmission{},
			&lost_and_found.LostAndFoundReport{},
			&approval.ApprovalWorkflow{}, &approval.ApprovalWorkflowLevel{}, &approval.ApprovalRequest{}, &approval.ApprovalRequestStep{},
			&product.ProductCategory{}, &product.ProductUnit{}, &product.Product{},
			&warehouse.Warehouse{}, &warehouse.WarehouseStock{}, &warehouse.WarehouseStockMovement{}, &warehouse.WarehouseTransfer{}, &warehouse.WarehouseTransferItem{},
			&purchase_request.PurchaseRequest{}, &purchase_request.PurchaseRequestItem{},
			&purchase_order.PurchaseOrder{}, &purchase_order.PurchaseOrderItem{},
			&purchase_invoice.PurchaseInvoice{}, &purchase_invoice.PurchaseInvoiceItem{},
			&pricing.CalendarSeason{}, &pricing.DailyRoomRate{}, &pricing.DailyMarketSnapshot{}, &pricing.CompetitorRate{}, &pricing.MarketEvent{}, &pricing.MonthlyKPISummary{},
			&inventory.InventoryItem{}, &inventory.InventoryTransaction{}, &inventory.InventoryStockTake{},
			&service_request.ServiceRequest{},
			&notification.Notification{}, &notification.UserDeviceToken{},
			&member.Member{},
			&review.RoomReview{},
			&upload.UploadedFile{},
		)
	}

	upload.SetDB(db)

	if config.IsEnvTrue("SKIP_STARTUP_SEED") {
		fmt.Println("Skipping startup seed/backfill (SKIP_STARTUP_SEED=true)")
	} else {
		if err := upload.ImportExistingFromDisk(db); err != nil {
			fmt.Println("import existing uploads:", err)
		}
		if err := upload.NormalizeStoredUploadURLs(db); err != nil {
			fmt.Println("normalize stored upload urls:", err)
		}

		// Seed default RBAC roles and CRUD permissions for all modules
		rbac.SeedDefaultRoles(db)

		// Seed default room statuses (room_status table)
		unit.SeedDefaultRoomStatuses(db)

		// Seed default housekeeping settings and 11 homestay checklist areas
		housekeeping.SeedDefaultHousekeepingData(db)

		// Align existing room unit statuses with the room status table
		if err := unit.BackfillRoomUnitStatuses(db); err != nil {
			fmt.Println("backfill room unit statuses:", err)
		}

		// Align existing room names and slugs with their category name (Superior, Standard, Connecting)
		if err := rooms.SyncRoomNamesFromCategories(db); err != nil {
			fmt.Println("sync room names from categories:", err)
		}
	}

	corsConfig := cors.Config{
		AllowOrigins:     []string{"*"},
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           1 * time.Hour,
	}

	app.Use(cors.New(corsConfig))
	app.GET("/uploads/*filepath", upload.ServeHandler())
	app.HEAD("/uploads/*filepath", upload.ServeHandler())

	// Live API service monitoring and metrics collector
	monitoringModule := monitoring.InitModule(db)
	app.Use(monitoringModule.Middleware())

	port := config.Config("PORT")

	//  init modules
	categoryModule := category.InitModule(db)
	typeModule := types.InitModule(db)
	floorModule := floor.InitModule(db)
	unitModule := unit.InitModule(db)
	rateModule := rate.InitModule(db)
	roomModule := rooms.InitModule(db)
	reservationModule := reservation.InitModule(db)
	offerModule := offer.InitModule(db)
	dashboardModule := dashboard.InitModule(db)
	inventoryModule := inventory.InitModule(db)
	notificationModule := notification.InitModule(db)
	financeModule := finance.InitModule(db)
	channelModule := channel.InitModule(db)
	serviceRequestModule := service_request.InitModule(db)
	rbacModule := rbac.InitModule(db)
	authModule := auth.InitModule(db)

	// New modules from ERD
	guestModule := guest.NewGuestModule(db)
	facilityModule := facility.NewFacilityModule(db)
	smartLockModule := smartlock.NewSmartLockModule(db)
	slaModule := sla.NewSLAModule(db)
	housekeepingModule := housekeeping.NewHousekeepingModule(db)
	pricingModule := pricing.NewPricingModule(db)
	auditModule := audit.NewAuditModule(db)
	paymentMethodModule := payment_method.NewPaymentMethodModule(db)
	paymentModule := payment.NewPaymentModule(db)
	currencyModule := currency.NewModule(db)
	memberModule := member.NewMemberModule(db)
	reviewModule := review.NewReviewModule(db)
	lostAndFoundModule := lost_and_found.NewLostAndFoundModule(db)
	approvalModule := approval.NewApprovalModule(db)
	productModule := product.NewProductModule(db)
	warehouseModule := warehouse.NewWarehouseModule(db)
	prModule := purchase_request.NewModule(db, approvalModule.Service)
	poModule := purchase_order.NewModule(db, prModule.Service, approvalModule.Service)
	piModule := purchase_invoice.NewModule(db, poModule.Service, approvalModule.Service)

	api := app.Group("/api")
	api.POST("/uploads", middlewares.AuthMiddleware(), middlewares.RoleMiddleware("admin", "manager"), upload.BulkUploadHandler())

	authModule.AuthRoutes(api)
	categoryModule.CategoryRoutes(api)
	typeModule.TypeRoutes(api)
	floorModule.FloorRoutes(api)
	unitModule.RoomUnitRoutes(api)
	rateModule.RoomRateRoutes(api)
	roomModule.RoomRoutes(api)
	reservationModule.ReservationRoutes(api)
	offerModule.OfferRoutes(api)
	dashboardModule.DashboardRoutes(api)
	inventoryModule.InventoryRoutes(api)
	notificationModule.NotificationRoutes(api)
	financeModule.FinanceRoutes(api)
	channelModule.ChannelRoutes(api)
	serviceRequestModule.ServiceRequestRoutes(api)
	rbacModule.RbacRoutes(api)

	// Register routes for new modules
	guestModule.RegisterRoutes(api)
	facilityModule.RegisterRoutes(api)
	smartLockModule.RegisterRoutes(api)
	slaModule.RegisterRoutes(api)
	housekeepingModule.RegisterRoutes(api)
	pricingModule.RegisterRoutes(api)
	auditModule.RegisterRoutes(api)
	paymentMethodModule.RegisterRoutes(api)
	paymentModule.RegisterRoutes(api)
	currencyModule.RegisterRoutes(api)
	memberModule.RegisterRoutes(api)
	reviewModule.RegisterRoutes(api)
	lostAndFoundModule.RegisterRoutes(api)
	approvalModule.RegisterRoutes(api)
	productModule.RegisterRoutes(api)
	warehouseModule.RegisterRoutes(api)
	prModule.RegisterRoutes(api)
	poModule.RegisterRoutes(api)
	piModule.RegisterRoutes(api)

	// Register monitoring and metrics routes (/metrics, /api/metrics, /api/monitoring/services)
	monitoringModule.RegisterRoutes(app, api)

	api.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "OK",
		})
	})

	app.Run(":" + port)
}
