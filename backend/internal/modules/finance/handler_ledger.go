package finance

import (
	"citramascoweb-backend/internal/dto"
	"net/http"

	"github.com/gin-gonic/gin"
)

// GetAllCashTransactions handles GET requests to retrieve all cash transactions ordered by date descending.
func (h *financeHandler) GetAllCashTransactions(c *gin.Context) {
	transactions, err := h.service.GetAllCashTransactions()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "successfully retrieved cash transactions", "data": transactions})
}

// CreateCashTransaction handles POST requests to bind and record a new cash transaction.
func (h *financeHandler) CreateCashTransaction(c *gin.Context) {
	var req dto.CreateCashTransactionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	transaction, err := h.service.CreateCashTransaction(&req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"success": true, "message": "successfully created cash transaction", "data": transaction})
}

// DeleteCashTransaction handles DELETE requests to remove a cash transaction by its id path parameter.
func (h *financeHandler) DeleteCashTransaction(c *gin.Context) {
	if err := h.service.DeleteCashTransaction(c.Param("id")); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "successfully deleted cash transaction"})
}

// GetAllGeneralJournals handles GET requests to retrieve all general journal entries.
func (h *financeHandler) GetAllGeneralJournals(c *gin.Context) {
	journals, err := h.service.GetAllGeneralJournals()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "successfully retrieved general journals", "data": journals})
}

// CreateGeneralJournal handles POST requests to bind and create a new general journal entry.
func (h *financeHandler) CreateGeneralJournal(c *gin.Context) {
	var req dto.CreateGeneralJournalRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	journal, err := h.service.CreateGeneralJournal(&req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"success": true, "message": "successfully created general journal", "data": journal})
}

// VerifyPayment handles POST requests to confirm or reject a reservation payment and generate journal entries.
func (h *financeHandler) VerifyPayment(c *gin.Context) {
	var req dto.VerifyPaymentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	if err := h.service.VerifyPayment(&req); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "successfully verified payment"})
}

// GetAllInvoices handles GET requests to retrieve all AP/AR invoices.
func (h *financeHandler) GetAllInvoices(c *gin.Context) {
	invoices, err := h.service.GetAllInvoices()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": invoices})
}

// CreateInvoice handles POST requests to bind and create a new AP/AR invoice.
func (h *financeHandler) CreateInvoice(c *gin.Context) {
	var req dto.CreateInvoiceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	invoice, err := h.service.CreateInvoice(&req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"success": true, "data": invoice})
}

// PayInvoice handles POST requests to mark an invoice as paid and post corresponding journal entries.
func (h *financeHandler) PayInvoice(c *gin.Context) {
	var req dto.PayInvoiceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	if err := h.service.PayInvoice(c.Param("id"), &req); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Invoice paid successfully"})
}
