package finance

import (
	"citramascoweb-backend/internal/middlewares"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type FinanceModule struct {
	Handler FinanceHandlerInterface
}

func InitModule(db *gorm.DB) *FinanceModule {
	repo := NewFinanceRepository(db)
	service := NewFinanceService(repo)
	handler := NewFinanceHandler(service)

	return &FinanceModule{
		Handler: handler,
	}
}

func (m *FinanceModule) FinanceRoutes(api *gin.RouterGroup) {
	financeAccess := middlewares.RoleMiddleware("admin", "manager", "finance")
	financeAdmin := middlewares.RoleMiddleware("admin", "manager")

	financeGroup := api.Group("/finance")
	financeGroup.Use(middlewares.AuthMiddleware())
	{
		// COA
		financeGroup.GET("/coa", financeAccess, m.Handler.GetAllCOA)
		financeGroup.POST("/coa", financeAccess, m.Handler.CreateCOA)
		financeGroup.POST("/coa/import", financeAccess, m.Handler.ImportCOA)
		financeGroup.PUT("/coa/:code", financeAccess, m.Handler.UpdateCOA)
		financeGroup.DELETE("/coa/:code", financeAdmin, m.Handler.DeleteCOA)

		// Cash Transactions
		financeGroup.GET("/cash", financeAccess, m.Handler.GetAllCashTransactions)
		financeGroup.POST("/cash", financeAccess, m.Handler.CreateCashTransaction)
		financeGroup.DELETE("/cash/:id", financeAdmin, m.Handler.DeleteCashTransaction)

		// General Journal
		financeGroup.GET("/journal", financeAccess, m.Handler.GetAllGeneralJournals)
		financeGroup.POST("/journal", financeAccess, m.Handler.CreateGeneralJournal)

		// Verify Payment
		financeGroup.POST("/verify-payment", financeAccess, m.Handler.VerifyPayment)

		// Invoices
		financeGroup.GET("/invoices", financeAccess, m.Handler.GetAllInvoices)
		financeGroup.POST("/invoices", financeAccess, m.Handler.CreateInvoice)
		financeGroup.POST("/invoices/:id/pay", financeAccess, m.Handler.PayInvoice)
	}
}
