package finance

import (
	"citramascoweb-backend/internal/dto"
	"citramascoweb-backend/internal/testutil"
	"database/sql/driver"
	"errors"
	"testing"
)

func TestFinanceRepository(t *testing.T) {
	db, state, err := testutil.NewStubDB()
	if err != nil {
		t.Fatalf("NewStubDB failed: %v", err)
	}
	repo := NewFinanceRepository(db)

	// COA methods
	state.SetResult([]string{"code", "name", "type"}, [][]driver.Value{{"1-100", "Kas", "Asset"}})
	if coas, err := repo.GetAllCOA(); err != nil || len(coas) != 1 {
		t.Fatalf("GetAllCOA failed: %v", err)
	}
	if coa, err := repo.GetCOAByCode("1-100"); err != nil || coa.Code != "1-100" {
		t.Fatalf("GetCOAByCode failed: %v", err)
	}
	if err := repo.CreateCOA(&ChartOfAccount{Code: "1-200", Name: "Bank", Type: "Asset"}); err != nil {
		t.Fatalf("CreateCOA failed: %v", err)
	}
	if err := repo.UpdateCOA(&ChartOfAccount{Name: "Bank Baru"}, "1-200"); err != nil {
		t.Fatalf("UpdateCOA failed: %v", err)
	}
	if err := repo.DeleteCOA("1-200"); err != nil {
		t.Fatalf("DeleteCOA failed: %v", err)
	}
	if err := repo.BulkUpsertCOA([]ChartOfAccount{{Code: "1-300", Name: "Piutang", Type: "Asset"}}); err != nil {
		t.Fatalf("BulkUpsertCOA failed: %v", err)
	}

	// Cash Transactions
	state.Reset()
	state.QueueResult([]string{"id", "description", "type", "amount", "account_id"}, [][]driver.Value{{"ct-1", "Test", "in", int64(5000), "1-100"}})
	state.QueueResult([]string{"code", "name", "type"}, [][]driver.Value{{"1-100", "Kas", "Asset"}})
	if _, err := repo.GetAllCashTransactions(); err != nil {
		t.Fatalf("GetAllCashTransactions failed: %v", err)
	}
	state.QueueResult([]string{"id", "description", "type", "amount", "account_id"}, [][]driver.Value{{"ct-1", "Test", "in", int64(5000), "1-100"}})
	state.QueueResult([]string{"code", "name", "type"}, [][]driver.Value{{"1-100", "Kas", "Asset"}})
	if ct, err := repo.GetCashTransactionById("ct-1"); err != nil || ct.Id != "ct-1" {
		t.Fatalf("GetCashTransactionById failed: %v", err)
	}
	if err := repo.CreateCashTransaction(&CashTransaction{Id: "ct-2", AccountId: "1-100"}); err != nil {
		t.Fatalf("CreateCashTransaction failed: %v", err)
	}
	if err := repo.DeleteCashTransaction("ct-2"); err != nil {
		t.Fatalf("DeleteCashTransaction failed: %v", err)
	}

	// General Journals
	state.Reset()
	state.QueueResult([]string{"id", "description", "account_code", "debit", "credit"}, [][]driver.Value{{"j-1", "J", "1-100", int64(100), int64(0)}})
	state.QueueResult([]string{"code", "name", "type"}, [][]driver.Value{{"1-100", "Kas", "Asset"}})
	if _, err := repo.GetAllGeneralJournals(); err != nil {
		t.Fatalf("GetAllGeneralJournals failed: %v", err)
	}
	if err := repo.CreateGeneralJournal(&GeneralJournal{Id: "j-2", AccountCode: "1-100"}); err != nil {
		t.Fatalf("CreateGeneralJournal failed: %v", err)
	}
	if err := repo.CreateJournalEntries([]GeneralJournal{{Id: "j-3", AccountCode: "1-100"}}); err != nil {
		t.Fatalf("CreateJournalEntries failed: %v", err)
	}

	// VerifyPayment - confirmed with deposit
	state.Reset()
	state.QueueResult([]string{"total_price", "deposit", "code"}, [][]driver.Value{{int64(1000000), int64(300000), "RSV-01"}})
	if err := repo.VerifyPayment(&dto.VerifyPaymentRequest{ReservationId: "r-1", Status: "confirmed"}); err != nil {
		t.Fatalf("VerifyPayment confirmed deposit failed: %v", err)
	}

	// VerifyPayment - confirmed without deposit (full payment)
	state.Reset()
	state.QueueResult([]string{"total_price", "deposit", "code"}, [][]driver.Value{{int64(1000000), nil, nil}})
	if err := repo.VerifyPayment(&dto.VerifyPaymentRequest{ReservationId: "r-2", Status: "confirmed"}); err != nil {
		t.Fatalf("VerifyPayment confirmed full failed: %v", err)
	}

	// VerifyPayment - rejected
	state.Reset()
	state.QueueResult([]string{"total_price", "deposit", "code"}, [][]driver.Value{{int64(1000000), int64(0), "RSV-03"}})
	if err := repo.VerifyPayment(&dto.VerifyPaymentRequest{ReservationId: "r-3", Status: "rejected"}); err != nil {
		t.Fatalf("VerifyPayment rejected failed: %v", err)
	}

	// Invoices
	state.Reset()
	state.SetResult([]string{"id", "invoice_number", "type", "amount", "status"}, [][]driver.Value{{"inv-1", "INV-1", "AP", int64(100), "Unpaid"}})
	if _, err := repo.GetAllInvoices(); err != nil {
		t.Fatalf("GetAllInvoices failed: %v", err)
	}
	if inv, err := repo.GetInvoiceById("inv-1"); err != nil || inv.Id != "inv-1" {
		t.Fatalf("GetInvoiceById failed: %v", err)
	}
	if err := repo.CreateInvoice(&Invoice{Id: "inv-2", InvoiceNumber: "INV-2"}); err != nil {
		t.Fatalf("CreateInvoice failed: %v", err)
	}
	if err := repo.UpdateInvoice(&Invoice{Id: "inv-2", Status: "Paid"}); err != nil {
		t.Fatalf("UpdateInvoice failed: %v", err)
	}
	if err := repo.DeleteInvoice("inv-2"); err != nil {
		t.Fatalf("DeleteInvoice failed: %v", err)
	}

	// Error paths
	state.SetError(errors.New("db down"))
	if _, err := repo.GetCOAByCode("x"); err == nil {
		t.Errorf("expected error from GetCOAByCode")
	}
	if _, err := repo.GetCashTransactionById("x"); err == nil {
		t.Errorf("expected error from GetCashTransactionById")
	}
	if _, err := repo.GetInvoiceById("x"); err == nil {
		t.Errorf("expected error from GetInvoiceById")
	}
	if err := repo.CreateJournalEntries([]GeneralJournal{{Id: "j-err"}}); err == nil {
		t.Errorf("expected error from CreateJournalEntries")
	}
	if err := repo.VerifyPayment(&dto.VerifyPaymentRequest{ReservationId: "r-x", Status: "confirmed"}); err == nil {
		t.Errorf("expected error from VerifyPayment")
	}
}
