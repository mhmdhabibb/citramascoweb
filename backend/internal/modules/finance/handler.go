package finance

import (
	"citramascoweb-backend/internal/dto"
	"net/http"

	"github.com/gin-gonic/gin"
)

type FinanceHandlerInterface interface {
	// COA
	GetAllCOA(c *gin.Context)
	CreateCOA(c *gin.Context)
	UpdateCOA(c *gin.Context)
	DeleteCOA(c *gin.Context)
	ImportCOA(c *gin.Context)

	// Cash Transactions
	GetAllCashTransactions(c *gin.Context)
	CreateCashTransaction(c *gin.Context)
	DeleteCashTransaction(c *gin.Context)

	// General Journal
	GetAllGeneralJournals(c *gin.Context)
	CreateGeneralJournal(c *gin.Context)

	// Verify Payment
	VerifyPayment(c *gin.Context)

	// Invoices
	GetAllInvoices(c *gin.Context)
	CreateInvoice(c *gin.Context)
	PayInvoice(c *gin.Context)
}

type financeHandler struct {
	service FinanceServiceInterface
}

func NewFinanceHandler(service FinanceServiceInterface) FinanceHandlerInterface {
	return &financeHandler{service: service}
}

func (h *financeHandler) GetAllCOA(c *gin.Context) {
	coas, err := h.service.GetAllCOA()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "successfully retrieved coa list", "data": coas})
}

func (h *financeHandler) CreateCOA(c *gin.Context) {
	var req dto.CreateCOARequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	coa, err := h.service.CreateCOA(&req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"success": true, "message": "successfully created coa", "data": coa})
}

func (h *financeHandler) UpdateCOA(c *gin.Context) {
	var req dto.UpdateCOARequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	if err := h.service.UpdateCOA(c.Param("code"), &req); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "successfully updated coa"})
}

func (h *financeHandler) DeleteCOA(c *gin.Context) {
	if err := h.service.DeleteCOA(c.Param("code")); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "successfully deleted coa"})
}

func (h *financeHandler) ImportCOA(c *gin.Context) {
	fileHeader, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "Failed to get file: " + err.Error()})
		return
	}
	file, err := fileHeader.Open()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "Failed to open file: " + err.Error()})
		return
	}
	defer file.Close()

	if err := h.service.ImportCOA(file); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "Failed to import COA: " + err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "successfully imported coa"})
}
