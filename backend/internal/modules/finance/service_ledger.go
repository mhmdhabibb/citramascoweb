package finance

import (
	"citramascoweb-backend/internal/dto"
	"time"

	"github.com/google/uuid"
)

// GetAllCashTransactions returns all cash transaction records from the repository.
func (s *financeService) GetAllCashTransactions() ([]CashTransaction, error) {
	return s.repo.GetAllCashTransactions()
}

// GetCashTransactionById retrieves a single cash transaction by its ID.
func (s *financeService) GetCashTransactionById(id string) (*CashTransaction, error) {
	return s.repo.GetCashTransactionById(id)
}

// CreateCashTransaction parses req.Date (falling back to now if invalid), assigns a UUID, and creates a cash transaction.
func (s *financeService) CreateCashTransaction(req *dto.CreateCashTransactionRequest) (*CashTransaction, error) {
	date, err := time.Parse("2006-01-02", req.Date)
	if err != nil {
		date = time.Now()
	}

	transaction := &CashTransaction{
		Id:          uuid.New().String(),
		Date:        date,
		Description: req.Description,
		Type:        req.Type,
		Amount:      req.Amount,
		AccountId:   req.AccountId,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}
	if err := s.repo.CreateCashTransaction(transaction); err != nil {
		return nil, err
	}
	return transaction, nil
}

// DeleteCashTransaction removes the cash transaction identified by id.
func (s *financeService) DeleteCashTransaction(id string) error {
	return s.repo.DeleteCashTransaction(id)
}

// GetAllGeneralJournals returns all general journal entries from the repository.
func (s *financeService) GetAllGeneralJournals() ([]GeneralJournal, error) {
	return s.repo.GetAllGeneralJournals()
}

// CreateGeneralJournal parses req.Date (falling back to now if invalid), assigns a UUID, and persists a general journal entry.
func (s *financeService) CreateGeneralJournal(req *dto.CreateGeneralJournalRequest) (*GeneralJournal, error) {
	date, err := time.Parse("2006-01-02", req.Date)
	if err != nil {
		date = time.Now()
	}

	journal := &GeneralJournal{
		Id:            uuid.New().String(),
		Date:          date,
		Description:   req.Description,
		AccountCode:   req.AccountCode,
		Debit:         req.Debit,
		Credit:        req.Credit,
		ReservationId: req.ReservationId,
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}
	if err := s.repo.CreateGeneralJournal(journal); err != nil {
		return nil, err
	}
	return journal, nil
}

// CreateJournalEntries populates missing IDs and timestamps on each entry before persisting them in a transaction.
func (s *financeService) CreateJournalEntries(entries []GeneralJournal) error {
	for i := range entries {
		if entries[i].Id == "" {
			entries[i].Id = uuid.New().String()
		}
		if entries[i].CreatedAt.IsZero() {
			entries[i].CreatedAt = time.Now()
			entries[i].UpdatedAt = time.Now()
		}
	}
	return s.repo.CreateJournalEntries(entries)
}

// GetAllInvoices returns all AP/AR invoice records from the repository.
func (s *financeService) GetAllInvoices() ([]Invoice, error) {
	return s.repo.GetAllInvoices()
}

// CreateInvoice parses date and due date (falling back to now if invalid), generates an INV- prefixed number, and creates an unpaid invoice.
func (s *financeService) CreateInvoice(req *dto.CreateInvoiceRequest) (*Invoice, error) {
	date, err := time.Parse("2006-01-02", req.Date)
	if err != nil {
		date = time.Now()
	}
	dueDate, err := time.Parse("2006-01-02", req.DueDate)
	if err != nil {
		dueDate = time.Now()
	}

	invoice := &Invoice{
		Id:            uuid.New().String(),
		InvoiceNumber: "INV-" + uuid.New().String()[:6],
		Type:          req.Type,
		PartnerName:   req.PartnerName,
		Date:          date,
		DueDate:       dueDate,
		Amount:        req.Amount,
		Status:        "Unpaid",
		Description:   req.Description,
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}
	if err := s.repo.CreateInvoice(invoice); err != nil {
		return nil, err
	}
	return invoice, nil
}

// PayInvoice settles an unpaid invoice by posting debit/credit journal entries based on AP or AR type and marking the invoice as Paid; it is a no-op if already Paid.
func (s *financeService) PayInvoice(id string, req *dto.PayInvoiceRequest) error {
	invoice, err := s.repo.GetInvoiceById(id)
	if err != nil {
		return err
	}
	if invoice.Status == "Paid" {
		return nil
	}

	var journals []GeneralJournal
	if invoice.Type == "AP" {
		journals = append(journals,
			GeneralJournal{
				Date:        time.Now(),
				Description: "Pelunasan Hutang - " + invoice.InvoiceNumber,
				AccountCode: "2-200",
				Debit:       invoice.Amount,
				Credit:      0,
			},
			GeneralJournal{
				Date:        time.Now(),
				Description: "Pembayaran Hutang - " + invoice.InvoiceNumber,
				AccountCode: req.AccountId,
				Debit:       0,
				Credit:      invoice.Amount,
			},
		)
	} else {
		journals = append(journals,
			GeneralJournal{
				Date:        time.Now(),
				Description: "Penerimaan Piutang - " + invoice.InvoiceNumber,
				AccountCode: req.AccountId,
				Debit:       invoice.Amount,
				Credit:      0,
			},
			GeneralJournal{
				Date:        time.Now(),
				Description: "Pelunasan Piutang - " + invoice.InvoiceNumber,
				AccountCode: "1-200",
				Debit:       0,
				Credit:      invoice.Amount,
			},
		)
	}

	if err := s.repo.CreateJournalEntries(journals); err != nil {
		return err
	}

	invoice.Status = "Paid"
	invoice.UpdatedAt = time.Now()
	return s.repo.UpdateInvoice(invoice)
}
