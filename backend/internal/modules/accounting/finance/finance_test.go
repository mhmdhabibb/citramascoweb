package finance

import (
	"bytes"
	"citramascoweb-backend/config"
	"citramascoweb-backend/internal/dto"
	"citramascoweb-backend/internal/middlewares"
	"citramascoweb-backend/internal/testutil"
	"citramascoweb-backend/pkg/utils"
	"database/sql/driver"
	"errors"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/xuri/excelize/v2"
)

type mockFinanceRepo struct {
	coas        []ChartOfAccount
	coaByCode   map[string]*ChartOfAccount
	txs         []CashTransaction
	txById      map[string]*CashTransaction
	journals    []GeneralJournal
	invoices    []Invoice
	invoiceById map[string]*Invoice
	bulkCOAs    []ChartOfAccount
	journaled   []GeneralJournal
	err         error
	verifyCalls int
}

func newMockFinanceRepo() *mockFinanceRepo {
	return &mockFinanceRepo{
		coaByCode:   make(map[string]*ChartOfAccount),
		txById:      make(map[string]*CashTransaction),
		invoiceById: make(map[string]*Invoice),
	}
}

func (m *mockFinanceRepo) GetAllCOA() ([]ChartOfAccount, error) { return m.coas, m.err }
func (m *mockFinanceRepo) GetCOAByCode(code string) (*ChartOfAccount, error) {
	if m.err != nil {
		return nil, m.err
	}
	c, ok := m.coaByCode[code]
	if !ok {
		return nil, errors.New("not found")
	}
	return c, nil
}
func (m *mockFinanceRepo) CreateCOA(coa *ChartOfAccount) error {
	if m.err != nil {
		return m.err
	}
	m.coas = append(m.coas, *coa)
	m.coaByCode[coa.Code] = coa
	return nil
}
func (m *mockFinanceRepo) UpdateCOA(coa *ChartOfAccount, code string) error {
	if m.err != nil {
		return m.err
	}
	if existing, ok := m.coaByCode[code]; ok {
		if coa.Name != "" {
			existing.Name = coa.Name
		}
		if coa.Type != "" {
			existing.Type = coa.Type
		}
	}
	return nil
}
func (m *mockFinanceRepo) DeleteCOA(code string) error {
	if m.err != nil {
		return m.err
	}
	delete(m.coaByCode, code)
	return nil
}
func (m *mockFinanceRepo) BulkUpsertCOA(coas []ChartOfAccount) error {
	if m.err != nil {
		return m.err
	}
	m.bulkCOAs = append(m.bulkCOAs, coas...)
	return nil
}
func (m *mockFinanceRepo) GetAllCashTransactions() ([]CashTransaction, error) {
	return m.txs, m.err
}
func (m *mockFinanceRepo) GetCashTransactionById(id string) (*CashTransaction, error) {
	if m.err != nil {
		return nil, m.err
	}
	tx, ok := m.txById[id]
	if !ok {
		return nil, errors.New("not found")
	}
	return tx, nil
}
func (m *mockFinanceRepo) CreateCashTransaction(tx *CashTransaction) error {
	if m.err != nil {
		return m.err
	}
	m.txs = append(m.txs, *tx)
	m.txById[tx.Id] = tx
	return nil
}
func (m *mockFinanceRepo) DeleteCashTransaction(id string) error {
	if m.err != nil {
		return m.err
	}
	delete(m.txById, id)
	return nil
}
func (m *mockFinanceRepo) GetAllGeneralJournals() ([]GeneralJournal, error) {
	return m.journals, m.err
}
func (m *mockFinanceRepo) CreateGeneralJournal(j *GeneralJournal) error {
	if m.err != nil {
		return m.err
	}
	m.journals = append(m.journals, *j)
	return nil
}
func (m *mockFinanceRepo) CreateJournalEntries(js []GeneralJournal) error {
	if m.err != nil {
		return m.err
	}
	m.journaled = append(m.journaled, js...)
	return nil
}
func (m *mockFinanceRepo) VerifyPayment(req *dto.VerifyPaymentRequest) error {
	m.verifyCalls++
	return m.err
}
func (m *mockFinanceRepo) GetAllInvoices() ([]Invoice, error) { return m.invoices, m.err }
func (m *mockFinanceRepo) GetInvoiceById(id string) (*Invoice, error) {
	if m.err != nil {
		return nil, m.err
	}
	inv, ok := m.invoiceById[id]
	if !ok {
		return nil, errors.New("not found")
	}
	return inv, nil
}
func (m *mockFinanceRepo) CreateInvoice(inv *Invoice) error {
	if m.err != nil {
		return m.err
	}
	m.invoices = append(m.invoices, *inv)
	m.invoiceById[inv.Id] = inv
	return nil
}
func (m *mockFinanceRepo) UpdateInvoice(inv *Invoice) error {
	if m.err != nil {
		return m.err
	}
	m.invoiceById[inv.Id] = inv
	return nil
}
func (m *mockFinanceRepo) DeleteInvoice(id string) error {
	if m.err != nil {
		return m.err
	}
	delete(m.invoiceById, id)
	return nil
}

func makeExcelBuffer(t *testing.T, rows [][]interface{}) *bytes.Buffer {
	t.Helper()
	f := excelize.NewFile()
	for i, row := range rows {
		cell, _ := excelize.CoordinatesToCellName(1, i+1)
		if err := f.SetSheetRow("Sheet1", cell, &row); err != nil {
			t.Fatalf("SetSheetRow failed: %v", err)
		}
	}
	var buf bytes.Buffer
	if err := f.Write(&buf); err != nil {
		t.Fatalf("excel write failed: %v", err)
	}
	return &buf
}

type nopCloserReader struct{ io.Reader }

func (nopCloserReader) Close() error { return nil }
func (n nopCloserReader) ReadAt(p []byte, off int64) (int, error) {
	return 0, errors.New("not supported")
}
func (n nopCloserReader) Seek(offset int64, whence int) (int64, error) {
	return 0, errors.New("not supported")
}

func TestFinanceService_COA(t *testing.T) {
	repo := newMockFinanceRepo()
	svc := NewFinanceService(repo)

	coa, err := svc.CreateCOA(&dto.CreateCOARequest{Code: "1-100", Name: "Kas", Type: "Asset"})
	if err != nil || coa.Code != "1-100" {
		t.Fatalf("CreateCOA failed: %v", err)
	}
	got, err := svc.GetCOAByCode("1-100")
	if err != nil || got.Name != "Kas" {
		t.Fatalf("GetCOAByCode failed: %v", err)
	}
	all, err := svc.GetAllCOA()
	if err != nil || len(all) != 1 {
		t.Fatalf("GetAllCOA failed: %v", err)
	}
	if err := svc.UpdateCOA("1-100", &dto.UpdateCOARequest{Name: "Kas Besar", Type: "Asset"}); err != nil {
		t.Fatalf("UpdateCOA failed: %v", err)
	}
	if repo.coaByCode["1-100"].Name != "Kas Besar" {
		t.Errorf("expected updated name Kas Besar, got %s", repo.coaByCode["1-100"].Name)
	}

	// ImportCOA happy path
	buf := makeExcelBuffer(t, [][]interface{}{
		{"Code", "Name", "Type", "Parent"},
		{"2-100", "Titipan", "Liability", ""},
		{"", "SkipEmpty", "Asset", ""},
		{"short", "row"},
		{"2-110", "Sub", "Liability", "2-100"},
	})
	if err := svc.ImportCOA(nopCloserReader{bytes.NewReader(buf.Bytes())}); err != nil {
		t.Fatalf("ImportCOA failed: %v", err)
	}
	if len(repo.bulkCOAs) != 2 || repo.bulkCOAs[1].ParentCode == nil || *repo.bulkCOAs[1].ParentCode != "2-100" {
		t.Fatalf("unexpected imported COAs: %+v", repo.bulkCOAs)
	}

	// ImportCOA empty sheet rows -> nil
	emptyBuf := makeExcelBuffer(t, [][]interface{}{{"Code", "Name", "Type"}})
	if err := svc.ImportCOA(nopCloserReader{bytes.NewReader(emptyBuf.Bytes())}); err != nil {
		t.Fatalf("ImportCOA empty should return nil, got: %v", err)
	}

	// ImportCOA invalid file
	if err := svc.ImportCOA(nopCloserReader{bytes.NewReader([]byte("not-xlsx"))}); err == nil {
		t.Fatalf("expected ImportCOA error for invalid xlsx")
	}

	if err := svc.DeleteCOA("1-100"); err != nil {
		t.Fatalf("DeleteCOA failed: %v", err)
	}

	// Error paths
	repo.err = errors.New("db error")
	if _, err := svc.CreateCOA(&dto.CreateCOARequest{Code: "9-999"}); err == nil {
		t.Errorf("expected error from CreateCOA")
	}
}

func TestFinanceService_Ledger(t *testing.T) {
	repo := newMockFinanceRepo()
	svc := NewFinanceService(repo)

	// Cash transactions (valid + invalid date fallback)
	tx, err := svc.CreateCashTransaction(&dto.CreateCashTransactionRequest{
		Date: "2026-01-10", Description: "In", Type: "in", Amount: 50000, AccountId: "1-100",
	})
	if err != nil || tx.Id == "" {
		t.Fatalf("CreateCashTransaction failed: %v", err)
	}
	if _, err := svc.CreateCashTransaction(&dto.CreateCashTransactionRequest{
		Date: "invalid", Description: "Fallback", Type: "out", Amount: 1000, AccountId: "1-100",
	}); err != nil {
		t.Fatalf("CreateCashTransaction fallback date failed: %v", err)
	}
	if got, err := svc.GetCashTransactionById(tx.Id); err != nil || got.Id != tx.Id {
		t.Fatalf("GetCashTransactionById failed: %v", err)
	}
	if txs, err := svc.GetAllCashTransactions(); err != nil || len(txs) != 2 {
		t.Fatalf("GetAllCashTransactions failed: %v", err)
	}
	if err := svc.DeleteCashTransaction(tx.Id); err != nil {
		t.Fatalf("DeleteCashTransaction failed: %v", err)
	}

	// General journals
	if _, err := svc.CreateGeneralJournal(&dto.CreateGeneralJournalRequest{
		Date: "bad-date", Description: "J1", AccountCode: "1-100", Debit: 100,
	}); err != nil {
		t.Fatalf("CreateGeneralJournal failed: %v", err)
	}
	if js, err := svc.GetAllGeneralJournals(); err != nil || len(js) != 1 {
		t.Fatalf("GetAllGeneralJournals failed: %v", err)
	}
	if err := svc.CreateJournalEntries([]GeneralJournal{{AccountCode: "1-100", Debit: 50}}); err != nil {
		t.Fatalf("CreateJournalEntries failed: %v", err)
	}
	if repo.journaled[0].Id == "" || repo.journaled[0].CreatedAt.IsZero() {
		t.Errorf("expected generated ID and CreatedAt")
	}

	// VerifyPayment
	if err := svc.VerifyPayment(&dto.VerifyPaymentRequest{ReservationId: "res-1", Status: "confirmed"}); err != nil || repo.verifyCalls != 1 {
		t.Fatalf("VerifyPayment failed: %v", err)
	}

	// Invoices & PayInvoice (AP, AR, already Paid, not found)
	ap, err := svc.CreateInvoice(&dto.CreateInvoiceRequest{
		Type: "AP", PartnerName: "Vendor", Date: "bad", DueDate: "bad", Amount: 200000, Description: "Laundry",
	})
	if err != nil || ap.Status != "Unpaid" {
		t.Fatalf("CreateInvoice AP failed: %v", err)
	}
	ar, _ := svc.CreateInvoice(&dto.CreateInvoiceRequest{
		Type: "AR", PartnerName: "Corp", Date: "2026-01-01", DueDate: "2026-01-31", Amount: 300000, Description: "Stay",
	})
	if invs, err := svc.GetAllInvoices(); err != nil || len(invs) != 2 {
		t.Fatalf("GetAllInvoices failed: %v", err)
	}
	if err := svc.PayInvoice(ap.Id, &dto.PayInvoiceRequest{AccountId: "1-100"}); err != nil {
		t.Fatalf("PayInvoice AP failed: %v", err)
	}
	if repo.invoiceById[ap.Id].Status != "Paid" {
		t.Errorf("expected AP invoice Paid")
	}
	// Idempotent no-op when already Paid
	if err := svc.PayInvoice(ap.Id, &dto.PayInvoiceRequest{AccountId: "1-100"}); err != nil {
		t.Fatalf("PayInvoice already Paid failed: %v", err)
	}
	if err := svc.PayInvoice(ar.Id, &dto.PayInvoiceRequest{AccountId: "1-100"}); err != nil {
		t.Fatalf("PayInvoice AR failed: %v", err)
	}
	if err := svc.PayInvoice("missing", &dto.PayInvoiceRequest{AccountId: "1-100"}); err == nil {
		t.Errorf("expected error for missing invoice")
	}

	// Repo error propagation
	repo.err = errors.New("boom")
	if _, err := svc.CreateCashTransaction(&dto.CreateCashTransactionRequest{Date: "2026-01-01"}); err == nil {
		t.Errorf("expected error")
	}
	if _, err := svc.CreateGeneralJournal(&dto.CreateGeneralJournalRequest{Date: "2026-01-01"}); err == nil {
		t.Errorf("expected error")
	}
	if _, err := svc.CreateInvoice(&dto.CreateInvoiceRequest{Date: "2026-01-01", DueDate: "2026-01-02"}); err == nil {
		t.Errorf("expected error")
	}
}

func setupFinanceRouter(h FinanceHandlerInterface) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.GET("/coa", h.GetAllCOA)
	r.POST("/coa", h.CreateCOA)
	r.PUT("/coa/:code", h.UpdateCOA)
	r.DELETE("/coa/:code", h.DeleteCOA)
	r.POST("/coa/import", h.ImportCOA)
	r.GET("/cash", h.GetAllCashTransactions)
	r.POST("/cash", h.CreateCashTransaction)
	r.DELETE("/cash/:id", h.DeleteCashTransaction)
	r.GET("/journals", h.GetAllGeneralJournals)
	r.POST("/journals", h.CreateGeneralJournal)
	r.POST("/verify", h.VerifyPayment)
	r.GET("/invoices", h.GetAllInvoices)
	r.POST("/invoices", h.CreateInvoice)
	r.POST("/invoices/:id/pay", h.PayInvoice)
	return r
}

func doJSON(r *gin.Engine, method, path, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func TestFinanceHandler_AllEndpoints(t *testing.T) {
	repo := newMockFinanceRepo()
	h := NewFinanceHandler(NewFinanceService(repo))
	r := setupFinanceRouter(h)

	// Happy paths
	if w := doJSON(r, "POST", "/coa", `{"code":"1-100","name":"Kas","type":"Asset"}`); w.Code != http.StatusCreated {
		t.Fatalf("CreateCOA expected 201, got %d: %s", w.Code, w.Body.String())
	}
	if w := doJSON(r, "GET", "/coa", ""); w.Code != http.StatusOK {
		t.Fatalf("GetAllCOA expected 200, got %d", w.Code)
	}
	if w := doJSON(r, "PUT", "/coa/1-100", `{"name":"Kas2"}`); w.Code != http.StatusOK {
		t.Fatalf("UpdateCOA expected 200, got %d", w.Code)
	}
	if w := doJSON(r, "DELETE", "/coa/1-100", ""); w.Code != http.StatusOK {
		t.Fatalf("DeleteCOA expected 200, got %d", w.Code)
	}

	// ImportCOA happy path
	xlsxBuf := makeExcelBuffer(t, [][]interface{}{{"Code", "Name", "Type"}, {"3-100", "Modal", "Equity"}})
	mpBody := &bytes.Buffer{}
	mw := multipart.NewWriter(mpBody)
	fw, _ := mw.CreateFormFile("file", "coa.xlsx")
	_, _ = fw.Write(xlsxBuf.Bytes())
	_ = mw.Close()
	req := httptest.NewRequest("POST", "/coa/import", mpBody)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("ImportCOA expected 200, got %d: %s", w.Code, w.Body.String())
	}
	// ImportCOA missing file
	if w := doJSON(r, "POST", "/coa/import", ""); w.Code != http.StatusBadRequest {
		t.Fatalf("ImportCOA missing file expected 400, got %d", w.Code)
	}

	if w := doJSON(r, "POST", "/cash", `{"date":"2026-01-01","description":"Cash","type":"in","amount":1000,"account_id":"1-100"}`); w.Code != http.StatusCreated {
		t.Fatalf("CreateCashTransaction expected 201, got %d", w.Code)
	}
	if w := doJSON(r, "GET", "/cash", ""); w.Code != http.StatusOK {
		t.Fatalf("GetAllCashTransactions expected 200, got %d", w.Code)
	}
	if w := doJSON(r, "DELETE", "/cash/id1", ""); w.Code != http.StatusOK {
		t.Fatalf("DeleteCashTransaction expected 200, got %d", w.Code)
	}
	if w := doJSON(r, "POST", "/journals", `{"date":"2026-01-01","description":"J","account_code":"1-100","debit":10}`); w.Code != http.StatusCreated {
		t.Fatalf("CreateGeneralJournal expected 201, got %d", w.Code)
	}
	if w := doJSON(r, "GET", "/journals", ""); w.Code != http.StatusOK {
		t.Fatalf("GetAllGeneralJournals expected 200, got %d", w.Code)
	}
	if w := doJSON(r, "POST", "/verify", `{"reservation_id":"r1","status":"confirmed"}`); w.Code != http.StatusOK {
		t.Fatalf("VerifyPayment expected 200, got %d", w.Code)
	}
	if w := doJSON(r, "POST", "/invoices", `{"type":"AP","partner_name":"V","date":"2026-01-01","due_date":"2026-01-02","amount":100,"description":"D"}`); w.Code != http.StatusCreated {
		t.Fatalf("CreateInvoice expected 201, got %d", w.Code)
	}
	if w := doJSON(r, "GET", "/invoices", ""); w.Code != http.StatusOK {
		t.Fatalf("GetAllInvoices expected 200, got %d", w.Code)
	}
	invId := repo.invoices[0].Id
	if w := doJSON(r, "POST", "/invoices/"+invId+"/pay", `{"account_id":"1-100"}`); w.Code != http.StatusOK {
		t.Fatalf("PayInvoice expected 200, got %d", w.Code)
	}

	// Bad JSON (400) checks
	for _, tc := range []struct{ method, path string }{
		{"POST", "/coa"}, {"PUT", "/coa/1"}, {"POST", "/cash"},
		{"POST", "/journals"}, {"POST", "/verify"}, {"POST", "/invoices"}, {"POST", "/invoices/1/pay"},
	} {
		if w := doJSON(r, tc.method, tc.path, `{bad`); w.Code != http.StatusBadRequest {
			t.Errorf("%s %s bad json expected 400, got %d", tc.method, tc.path, w.Code)
		}
	}

	// Internal error (500) checks
	repo.err = errors.New("db fail")
	for _, tc := range []struct{ method, path, body string }{
		{"GET", "/coa", ""},
		{"POST", "/coa", `{"code":"1","name":"n","type":"Asset"}`},
		{"PUT", "/coa/1", `{"name":"n"}`},
		{"DELETE", "/coa/1", ""},
		{"GET", "/cash", ""},
		{"POST", "/cash", `{"date":"2026-01-01","description":"d","type":"in","amount":1,"account_id":"1"}`},
		{"DELETE", "/cash/1", ""},
		{"GET", "/journals", ""},
		{"POST", "/journals", `{"date":"2026-01-01","description":"d","account_code":"1"}`},
		{"POST", "/verify", `{"reservation_id":"r1","status":"confirmed"}`},
		{"GET", "/invoices", ""},
		{"POST", "/invoices", `{"type":"AP","partner_name":"v","date":"2026-01-01","due_date":"2026-01-02","amount":1,"description":"d"}`},
		{"POST", "/invoices/1/pay", `{"account_id":"1"}`},
	} {
		if w := doJSON(r, tc.method, tc.path, tc.body); w.Code != http.StatusInternalServerError {
			t.Errorf("%s %s db error expected 500, got %d", tc.method, tc.path, w.Code)
		}
	}
}

func TestFinanceRoutes_AuthAndRoleAuthorization(t *testing.T) {
	gin.SetMode(gin.TestMode)
	utils.SetJWTSecret([]byte("finance-test-secret"))

	origDB := config.DB
	db, state, err := testutil.NewStubDB()
	if err != nil {
		t.Fatalf("NewStubDB failed: %v", err)
	}
	config.DB = db
	middlewares.ClearUserProfileCache()
	middlewares.SetCachedUserProfile("user-1", middlewares.UserProfile{Name: "Finance Tester", Username: "fin_tester"})
	t.Cleanup(func() {
		config.DB = origDB
		middlewares.ClearUserProfileCache()
	})

	repo := newMockFinanceRepo()
	mod := &FinanceModule{Handler: NewFinanceHandler(NewFinanceService(repo))}
	r := gin.New()
	api := r.Group("/api")
	mod.FinanceRoutes(api)

	doAuthReq := func(method, path, body, token string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, path, bytes.NewBufferString(body))
		req.Header.Set("Content-Type", "application/json")
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		return w
	}

	// 1. All /api/finance/* endpoints must reject unauthenticated requests (401).
	routes := []struct{ method, path, body string }{
		{"GET", "/api/finance/coa", ""},
		{"POST", "/api/finance/coa", `{"code":"1-100","name":"Kas","type":"Asset"}`},
		{"POST", "/api/finance/coa/import", ""},
		{"PUT", "/api/finance/coa/1-100", `{"name":"Kas2"}`},
		{"DELETE", "/api/finance/coa/1-100", ""},
		{"GET", "/api/finance/cash", ""},
		{"POST", "/api/finance/cash", `{"date":"2026-01-01","description":"d","type":"in","amount":100,"account_id":"1-100"}`},
		{"DELETE", "/api/finance/cash/1", ""},
		{"GET", "/api/finance/journal", ""},
		{"POST", "/api/finance/journal", `{"date":"2026-01-01","description":"j","account_code":"1-100","debit":10}`},
		{"POST", "/api/finance/verify-payment", `{"reservation_id":"r1","status":"confirmed"}`},
		{"GET", "/api/finance/invoices", ""},
		{"POST", "/api/finance/invoices", `{"type":"AP","partner_name":"v","date":"2026-01-01","due_date":"2026-01-02","amount":10,"description":"d"}`},
		{"POST", "/api/finance/invoices/1/pay", `{"account_id":"1-100"}`},
	}
	for _, tc := range routes {
		if w := doAuthReq(tc.method, tc.path, tc.body, ""); w.Code != http.StatusUnauthorized {
			t.Errorf("unauth %s %s expected 401, got %d", tc.method, tc.path, w.Code)
		}
		if w := doAuthReq(tc.method, tc.path, tc.body, "invalid.jwt.token"); w.Code != http.StatusUnauthorized {
			t.Errorf("invalid token %s %s expected 401, got %d", tc.method, tc.path, w.Code)
		}
	}

	token, err := utils.GenerateToken("user-1", "finance")
	if err != nil {
		t.Fatalf("GenerateToken failed: %v", err)
	}

	// 2. Unauthorized role (reception) must get 403.
	state.SetResult([]string{"slug"}, [][]driver.Value{{"reception"}})
	for _, tc := range []struct{ method, path, body string }{
		{"GET", "/api/finance/coa", ""},
		{"POST", "/api/finance/verify-payment", `{"reservation_id":"r1","status":"confirmed"}`},
		{"GET", "/api/finance/invoices", ""},
	} {
		if w := doAuthReq(tc.method, tc.path, tc.body, token); w.Code != http.StatusForbidden {
			t.Errorf("reception %s %s expected 403, got %d", tc.method, tc.path, w.Code)
		}
	}

	// 3. Finance role can read/write, but cannot delete.
	state.SetResult([]string{"slug"}, [][]driver.Value{{"finance"}})
	if w := doAuthReq("GET", "/api/finance/coa", "", token); w.Code != http.StatusOK {
		t.Errorf("finance GET /coa expected 200, got %d", w.Code)
	}
	if w := doAuthReq("POST", "/api/finance/verify-payment", `{"reservation_id":"r1","status":"confirmed"}`, token); w.Code != http.StatusOK {
		t.Errorf("finance POST /verify-payment expected 200, got %d", w.Code)
	}
	if w := doAuthReq("DELETE", "/api/finance/coa/1-100", "", token); w.Code != http.StatusForbidden {
		t.Errorf("finance DELETE /coa expected 403, got %d", w.Code)
	}
	if w := doAuthReq("DELETE", "/api/finance/cash/1", "", token); w.Code != http.StatusForbidden {
		t.Errorf("finance DELETE /cash expected 403, got %d", w.Code)
	}

	// 4. Manager / Admin roles can delete.
	state.SetResult([]string{"slug"}, [][]driver.Value{{"manager"}})
	if w := doAuthReq("DELETE", "/api/finance/coa/1-100", "", token); w.Code != http.StatusOK {
		t.Errorf("manager DELETE /coa expected 200, got %d", w.Code)
	}
	state.SetResult([]string{"slug"}, [][]driver.Value{{"admin"}})
	if w := doAuthReq("DELETE", "/api/finance/cash/1", "", token); w.Code != http.StatusOK {
		t.Errorf("admin DELETE /cash expected 200, got %d", w.Code)
	}
}
