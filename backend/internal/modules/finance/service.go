package finance

import (
	"citramascoweb-backend/internal/dto"
	"mime/multipart"
)

type FinanceServiceInterface interface {
	// COA
	GetAllCOA() ([]ChartOfAccount, error)
	GetCOAByCode(code string) (*ChartOfAccount, error)
	CreateCOA(req *dto.CreateCOARequest) (*ChartOfAccount, error)
	UpdateCOA(code string, req *dto.UpdateCOARequest) error
	DeleteCOA(code string) error
	ImportCOA(file multipart.File) error

	// Cash Transactions
	GetAllCashTransactions() ([]CashTransaction, error)
	GetCashTransactionById(id string) (*CashTransaction, error)
	CreateCashTransaction(req *dto.CreateCashTransactionRequest) (*CashTransaction, error)
	DeleteCashTransaction(id string) error

	// General Journal
	GetAllGeneralJournals() ([]GeneralJournal, error)
	CreateGeneralJournal(req *dto.CreateGeneralJournalRequest) (*GeneralJournal, error)
	CreateJournalEntries(entries []GeneralJournal) error

	// Verify Payment
	VerifyPayment(req *dto.VerifyPaymentRequest) error

	// Invoices
	GetAllInvoices() ([]Invoice, error)
	CreateInvoice(req *dto.CreateInvoiceRequest) (*Invoice, error)
	PayInvoice(id string, req *dto.PayInvoiceRequest) error
}

type financeService struct {
	repo FinanceRepositoryInterface
}

// NewFinanceService creates a new FinanceServiceInterface backed by the given repository.
func NewFinanceService(repo FinanceRepositoryInterface) FinanceServiceInterface {
	return &financeService{repo: repo}
}

// VerifyPayment delegates reservation payment confirmation or rejection to the repository.
func (s *financeService) VerifyPayment(req *dto.VerifyPaymentRequest) error {
	return s.repo.VerifyPayment(req)
}
