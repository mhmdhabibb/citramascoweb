package reservation

import (
	"bytes"
	"citramascoweb-backend/internal/dto"
	"citramascoweb-backend/internal/modules/crm/guest"
	"citramascoweb-backend/internal/modules/rooms/offer"
	"citramascoweb-backend/internal/modules/rooms/room"
	"citramascoweb-backend/internal/modules/rooms/unit"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

func setupTestRouter(h *reservationHandler) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(func(c *gin.Context) {
		if uid := c.GetHeader("X-User-Id"); uid != "" {
			c.Set("user_id", uid)
		}
		c.Next()
	})
	return r
}

func doJSONRequest(r *gin.Engine, method, path string, body interface{}, headers ...map[string]string) *httptest.ResponseRecorder {
	var buf bytes.Buffer
	if body != nil {
		switch v := body.(type) {
		case string:
			buf.WriteString(v)
		default:
			_ = json.NewEncoder(&buf).Encode(v)
		}
	}
	req := httptest.NewRequest(method, path, &buf)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	for _, hm := range headers {
		for k, v := range hm {
			req.Header.Set(k, v)
		}
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

type failingResRepo struct {
	*mockReservationRepo
	getAllErr          error
	deleteErr          error
	approveErr         error
	cancelErr          error
	rejectErr          error
	checkAvailErr      error
	getAllUnitsErr     error
	formOptionsErr     error
	getLogsErr         error
	createLogErr       error
	deleteLogErr       error
	getItemsErr        error
	createItemErr      error
	deleteItemErr      error
	getExtrasErr       error
	deleteExtraErr     error
	getGuestsErr       error
	deleteGuestErr     error
	getPaymentsErr     error
	listInclusionsErr  error
	deleteInclusionErr error
}

func (f *failingResRepo) GetAll() ([]Reservation, error) {
	if f.getAllErr != nil {
		return nil, f.getAllErr
	}
	return f.mockReservationRepo.GetAll()
}
func (f *failingResRepo) Delete(id string) error {
	if f.deleteErr != nil {
		return f.deleteErr
	}
	return f.mockReservationRepo.Delete(id)
}
func (f *failingResRepo) ApproveReservation(id string) error {
	if f.approveErr != nil {
		return f.approveErr
	}
	return f.mockReservationRepo.ApproveReservation(id)
}
func (f *failingResRepo) CancelReservation(id string) error {
	if f.cancelErr != nil {
		return f.cancelErr
	}
	return f.mockReservationRepo.CancelReservation(id)
}
func (f *failingResRepo) RejectReservation(id string) error {
	if f.rejectErr != nil {
		return f.rejectErr
	}
	return f.mockReservationRepo.RejectReservation(id)
}
func (f *failingResRepo) CheckAvailability(ci, co time.Time) ([]rooms.Room, error) {
	if f.checkAvailErr != nil {
		return nil, f.checkAvailErr
	}
	return f.mockReservationRepo.CheckAvailability(ci, co)
}
func (f *failingResRepo) GetAllRoomUnitsWithStatus(roomId string, ci, co time.Time, excludeId string) ([]unit.RoomUnit, error) {
	if f.getAllUnitsErr != nil {
		return nil, f.getAllUnitsErr
	}
	return f.mockReservationRepo.GetAllRoomUnitsWithStatus(roomId, ci, co, excludeId)
}
func (f *failingResRepo) GetFormOptions() (*ReservationFormOptions, error) {
	if f.formOptionsErr != nil {
		return nil, f.formOptionsErr
	}
	return f.mockReservationRepo.GetFormOptions()
}
func (f *failingResRepo) GetLogsByReservationId(id string) ([]ReservationLog, error) {
	if f.getLogsErr != nil {
		return nil, f.getLogsErr
	}
	return f.mockReservationRepo.GetLogsByReservationId(id)
}
func (f *failingResRepo) CreateLog(log *ReservationLog) error {
	if f.createLogErr != nil {
		return f.createLogErr
	}
	return f.mockReservationRepo.CreateLog(log)
}
func (f *failingResRepo) DeleteLog(id string) error {
	if f.deleteLogErr != nil {
		return f.deleteLogErr
	}
	return f.mockReservationRepo.DeleteLog(id)
}
func (f *failingResRepo) GetItemsByReservationId(id string) ([]ReservationItem, error) {
	if f.getItemsErr != nil {
		return nil, f.getItemsErr
	}
	return f.mockReservationRepo.GetItemsByReservationId(id)
}
func (f *failingResRepo) CreateItem(item *ReservationItem) error {
	if f.createItemErr != nil {
		return f.createItemErr
	}
	return f.mockReservationRepo.CreateItem(item)
}
func (f *failingResRepo) DeleteItem(id string) error {
	if f.deleteItemErr != nil {
		return f.deleteItemErr
	}
	return f.mockReservationRepo.DeleteItem(id)
}
func (f *failingResRepo) GetExtrasByReservationId(id string) ([]ReservationExtra, error) {
	if f.getExtrasErr != nil {
		return nil, f.getExtrasErr
	}
	return f.mockReservationRepo.GetExtrasByReservationId(id)
}
func (f *failingResRepo) DeleteExtra(id string) error {
	if f.deleteExtraErr != nil {
		return f.deleteExtraErr
	}
	return f.mockReservationRepo.DeleteExtra(id)
}
func (f *failingResRepo) GetGuestsByReservationId(id string) ([]ReservationGuest, error) {
	if f.getGuestsErr != nil {
		return nil, f.getGuestsErr
	}
	return f.mockReservationRepo.GetGuestsByReservationId(id)
}
func (f *failingResRepo) DeleteReservationGuest(id string) error {
	if f.deleteGuestErr != nil {
		return f.deleteGuestErr
	}
	return f.mockReservationRepo.DeleteReservationGuest(id)
}
func (f *failingResRepo) GetPaymentsByReservationId(id string) ([]ReservationPayment, error) {
	if f.getPaymentsErr != nil {
		return nil, f.getPaymentsErr
	}
	return f.mockReservationRepo.GetPaymentsByReservationId(id)
}
func (f *failingResRepo) ListInclusions(activeOnly bool) ([]Inclusion, error) {
	if f.listInclusionsErr != nil {
		return nil, f.listInclusionsErr
	}
	return f.mockReservationRepo.ListInclusions(activeOnly)
}
func (f *failingResRepo) DeleteInclusion(id string) error {
	if f.deleteInclusionErr != nil {
		return f.deleteInclusionErr
	}
	return f.mockReservationRepo.DeleteInclusion(id)
}

func newHandlerTestFixture() (*failingResRepo, *mockRoomRepo, *reservationHandler, *gin.Engine) {
	baseRepo := newMockReservationRepo()
	resRepo := &failingResRepo{mockReservationRepo: baseRepo}
	room := &rooms.Room{Id: "room-1", Name: "Deluxe", Price: 500000, WeekendPrice: 600000, Capacity: 2, Status: rooms.RoomStatusActive}
	resRepo.availRooms = []rooms.Room{*room}
	unitID := "unit-1"
	resRepo.roomUnits[unitID] = &unit.RoomUnit{Id: unitID, RoomId: "room-1", RoomNumber: "101", IsActive: true, Status: unit.StatusVacantClean, IsAvailable: true}
	resRepo.availUnits = []unit.RoomUnit{*resRepo.roomUnits[unitID]}
	ci, _ := dto.ParseCustomDate("2026-12-10")
	co, _ := dto.ParseCustomDate("2026-12-12")
	resRepo.reservations["res-1"] = &Reservation{
		Id:           "res-1",
		Code:         "123456",
		RoomId:       "room-1",
		Room:         *room,
		RoomUnitId:   &unitID,
		FullName:     "Test Guest",
		Email:        "guest@example.com",
		Phone:        "08123456789",
		Status:       ReservationStatusPending,
		CheckinDate:  ci,
		CheckoutDate: co,
		TotalNight:   2,
		Price:        500000,
		RoomTotal:    1000000,
		TotalAmount:  1000000,
		TotalPrice:   1000000,
	}
	resRepo.reservations["res-ci"] = &Reservation{
		Id:           "res-ci",
		Code:         "654321",
		RoomId:       "room-1",
		Room:         *room,
		RoomUnitId:   &unitID,
		FullName:     "Checked In Guest",
		Status:       ReservationStatusCheckedIn,
		CheckinDate:  ci,
		CheckoutDate: co,
		TotalNight:   2,
		TotalAmount:  1000000,
	}
	resRepo.guests["guest-1"] = &guest.Guest{Id: "guest-1", FirstName: "Jane", LastName: "Doe", Email: "jane@example.com", Phone: "081111111"}
	resRepo.inclusions["inc-1"] = &Inclusion{Id: "inc-1", Name: "Breakfast", Price: 100000, Unit: "per_person", IsActive: true}
	resRepo.payments["res-1"] = []ReservationPayment{{Id: "pay-1", ReservationId: "res-1", Amount: 250000, Status: "received"}}

	pct := 10
	start, _ := dto.ParseCustomDate("2020-01-01")
	end, _ := dto.ParseCustomDate("2030-12-31")
	roomRepo := &mockRoomRepo{
		rooms:  map[string]*rooms.Room{"room-1": room},
		offers: map[string]*offer.Offer{"PROMO10": {Code: "PROMO10", Title: "10% Off", Discount: &pct, ValidStart: start, ValidEnd: end, MinNights: 1}},
	}
	svc := NewReservationService(resRepo, roomRepo, nil, nil)
	h := NewReservationHandler(svc)
	return resRepo, roomRepo, h, setupTestRouter(h)
}

func TestReservationHandlerCRUDAndLifecycle(t *testing.T) {
	resRepo, _, h, r := newHandlerTestFixture()
	r.GET("/reservations", h.GetAll)
	r.GET("/reservations/:id", h.GetById)
	r.GET("/reservations/current/:roomUnitId", h.GetCurrentByRoomUnit)
	r.GET("/reservations/current", h.GetCurrentByRoomUnit)
	r.POST("/reservations", h.Store)
	r.PUT("/reservations/:id", h.Update)
	r.DELETE("/reservations/:id", h.Delete)
	r.POST("/reservations/:id/approve", h.ApproveReservation)
	r.POST("/reservations/:id/cancel", h.CancelReservation)
	r.POST("/reservations/:id/reject", h.RejectReservation)

	// GetAll happy & error
	if w := doJSONRequest(r, "GET", "/reservations", nil); w.Code != http.StatusOK {
		t.Fatalf("GetAll expected 200, got %d: %s", w.Code, w.Body.String())
	}
	resRepo.getAllErr = errors.New("db error")
	if w := doJSONRequest(r, "GET", "/reservations", nil); w.Code != http.StatusBadRequest {
		t.Fatalf("GetAll error expected 400, got %d", w.Code)
	}
	resRepo.getAllErr = nil

	// GetById happy & 404
	if w := doJSONRequest(r, "GET", "/reservations/res-1", nil); w.Code != http.StatusOK {
		t.Fatalf("GetById expected 200, got %d", w.Code)
	}
	if w := doJSONRequest(r, "GET", "/reservations/missing", nil); w.Code != http.StatusNotFound {
		t.Fatalf("GetById missing expected 404, got %d", w.Code)
	}

	// GetCurrentByRoomUnit via path, query room_unit_id, query room_number, and 404
	if w := doJSONRequest(r, "GET", "/reservations/current/unit-1", nil); w.Code != http.StatusOK {
		t.Fatalf("GetCurrentByRoomUnit path expected 200, got %d: %s", w.Code, w.Body.String())
	}
	if w := doJSONRequest(r, "GET", "/reservations/current?room_unit_id=unit-1", nil); w.Code != http.StatusOK {
		t.Fatalf("GetCurrentByRoomUnit query expected 200, got %d", w.Code)
	}
	if w := doJSONRequest(r, "GET", "/reservations/current?room_number=101", nil); w.Code != http.StatusOK {
		t.Fatalf("GetCurrentByRoomUnit room_number expected 200, got %d", w.Code)
	}
	if w := doJSONRequest(r, "GET", "/reservations/current?room_number=999", nil); w.Code != http.StatusNotFound {
		t.Fatalf("GetCurrentByRoomUnit missing expected 404, got %d", w.Code)
	}

	// Store invalid json, service error, happy
	if w := doJSONRequest(r, "POST", "/reservations", "{bad"); w.Code != http.StatusBadRequest {
		t.Fatalf("Store bad json expected 400, got %d", w.Code)
	}
	if w := doJSONRequest(r, "POST", "/reservations", dto.CreateReservationRequest{RoomId: "room-1"}); w.Code != http.StatusBadRequest {
		t.Fatalf("Store missing dates expected 400, got %d", w.Code)
	}
	if w := doJSONRequest(r, "POST", "/reservations", dto.CreateReservationRequest{
		RoomId: "room-1", FullName: "Alice", Email: "alice@example.com",
		CheckInDate: "2026-12-20", CheckOutDate: "2026-12-22", NumberOfAdult: 1,
	}, map[string]string{"X-User-Id": "staff-1"}); w.Code != http.StatusOK {
		t.Fatalf("Store happy expected 200, got %d: %s", w.Code, w.Body.String())
	}

	// Update invalid json, service error, happy
	if w := doJSONRequest(r, "PUT", "/reservations/res-1", "{bad"); w.Code != http.StatusBadRequest {
		t.Fatalf("Update bad json expected 400, got %d", w.Code)
	}
	if w := doJSONRequest(r, "PUT", "/reservations/missing", dto.UpdateReservationRequest{Notes: "hi"}); w.Code != http.StatusBadRequest {
		t.Fatalf("Update missing expected 400, got %d", w.Code)
	}
	if w := doJSONRequest(r, "PUT", "/reservations/res-1", dto.UpdateReservationRequest{Notes: "updated"}); w.Code != http.StatusOK {
		t.Fatalf("Update happy expected 200, got %d: %s", w.Code, w.Body.String())
	}

	// Approve, Cancel, Reject happy & error
	if w := doJSONRequest(r, "POST", "/reservations/res-1/approve", nil); w.Code != http.StatusOK {
		t.Fatalf("Approve expected 200, got %d: %s", w.Code, w.Body.String())
	}
	if w := doJSONRequest(r, "POST", "/reservations/missing/approve", nil); w.Code != http.StatusBadRequest {
		t.Fatalf("Approve missing expected 400, got %d", w.Code)
	}
	if w := doJSONRequest(r, "POST", "/reservations/res-1/cancel", nil); w.Code != http.StatusOK {
		t.Fatalf("Cancel expected 200, got %d: %s", w.Code, w.Body.String())
	}
	if w := doJSONRequest(r, "POST", "/reservations/missing/cancel", nil); w.Code != http.StatusBadRequest {
		t.Fatalf("Cancel missing expected 400, got %d", w.Code)
	}
	if w := doJSONRequest(r, "POST", "/reservations/res-1/reject", nil); w.Code != http.StatusOK {
		t.Fatalf("Reject expected 200, got %d: %s", w.Code, w.Body.String())
	}
	if w := doJSONRequest(r, "POST", "/reservations/missing/reject", nil); w.Code != http.StatusBadRequest {
		t.Fatalf("Reject missing expected 400, got %d", w.Code)
	}

	// Delete error & happy
	resRepo.deleteErr = errors.New("delete failed")
	if w := doJSONRequest(r, "DELETE", "/reservations/res-1", nil); w.Code != http.StatusBadRequest {
		t.Fatalf("Delete error expected 400, got %d", w.Code)
	}
	resRepo.deleteErr = nil
	if w := doJSONRequest(r, "DELETE", "/reservations/res-1", nil); w.Code != http.StatusOK {
		t.Fatalf("Delete happy expected 200, got %d", w.Code)
	}
}

func TestReservationHandlerCheckInAndPricing(t *testing.T) {
	resRepo, _, h, r := newHandlerTestFixture()
	r.GET("/availability", h.CheckAvailability)
	r.POST("/quote", h.CalculateQuote)
	r.GET("/units", h.GetAvailableUnits)
	r.POST("/reservations/:id/checkin", h.CheckIn)
	r.POST("/reservations/:id/checkout", h.CheckOut)
	r.GET("/reservations/:id/checkin-form", h.GetCheckInForm)
	r.GET("/reservations/:id/checkin-docx", h.DownloadCheckInDocx)
	r.GET("/form-options", h.GetFormOptions)
	r.POST("/validate-offer", h.ValidateOffer)
	r.GET("/validate-offer", h.ValidateOffer)

	// CheckAvailability
	if w := doJSONRequest(r, "GET", "/availability", nil); w.Code != http.StatusBadRequest {
		t.Fatalf("CheckAvailability missing params expected 400, got %d", w.Code)
	}
	if w := doJSONRequest(r, "GET", "/availability?check_in_date=bad&check_out_date=bad", nil); w.Code != http.StatusBadRequest {
		t.Fatalf("CheckAvailability invalid dates expected 400, got %d", w.Code)
	}
	if w := doJSONRequest(r, "GET", "/availability?check_in_date=2026-12-10&check_out_date=2026-12-12", nil); w.Code != http.StatusOK {
		t.Fatalf("CheckAvailability happy expected 200, got %d: %s", w.Code, w.Body.String())
	}

	// CalculateQuote
	if w := doJSONRequest(r, "POST", "/quote", "{bad"); w.Code != http.StatusBadRequest {
		t.Fatalf("CalculateQuote bad json expected 400, got %d", w.Code)
	}
	if w := doJSONRequest(r, "POST", "/quote", dto.CalculateQuoteRequest{CheckInDate: "bad", CheckOutDate: "2026-12-12"}); w.Code != http.StatusBadRequest {
		t.Fatalf("CalculateQuote service err expected 400, got %d", w.Code)
	}
	if w := doJSONRequest(r, "POST", "/quote", dto.CalculateQuoteRequest{CheckInDate: "2026-12-10", CheckOutDate: "2026-12-12", RoomId: "room-1"}); w.Code != http.StatusOK {
		t.Fatalf("CalculateQuote happy expected 200, got %d: %s", w.Code, w.Body.String())
	}

	// GetAvailableUnits
	if w := doJSONRequest(r, "GET", "/units", nil); w.Code != http.StatusBadRequest {
		t.Fatalf("GetAvailableUnits missing params expected 400, got %d", w.Code)
	}
	if w := doJSONRequest(r, "GET", "/units?check_in_date=2026-12-12&check_out_date=2026-12-10", nil); w.Code != http.StatusBadRequest {
		t.Fatalf("GetAvailableUnits bad range expected 400, got %d", w.Code)
	}
	if w := doJSONRequest(r, "GET", "/units?check_in_date=2026-12-10&check_out_date=2026-12-12&room_id=room-1", nil); w.Code != http.StatusOK {
		t.Fatalf("GetAvailableUnits happy expected 200, got %d: %s", w.Code, w.Body.String())
	}

	// CheckIn (no body, bad json, service err, with body)
	if w := doJSONRequest(r, "POST", "/reservations/missing/checkin", nil); w.Code != http.StatusBadRequest {
		t.Fatalf("CheckIn missing expected 400, got %d", w.Code)
	}
	if w := doJSONRequest(r, "POST", "/reservations/res-1/checkin", "{bad"); w.Code != http.StatusBadRequest {
		t.Fatalf("CheckIn bad json expected 400, got %d", w.Code)
	}
	if w := doJSONRequest(r, "POST", "/reservations/missing/checkin", dto.CheckInRequest{FrontDeskName: "A"}); w.Code != http.StatusBadRequest {
		t.Fatalf("CheckIn with body missing expected 400, got %d", w.Code)
	}
	if w := doJSONRequest(r, "POST", "/reservations/res-1/checkin", dto.CheckInRequest{FrontDeskName: "Desk"}, map[string]string{"X-User-Id": "desk-1"}); w.Code != http.StatusOK {
		t.Fatalf("CheckIn with body happy expected 200, got %d: %s", w.Code, w.Body.String())
	}
	// Reset res-1 status and test CheckIn without body
	resRepo.reservations["res-1"].Status = ReservationStatusConfirmed
	resRepo.roomUnits["unit-1"].Status = unit.StatusVacantClean
	if w := doJSONRequest(r, "POST", "/reservations/res-1/checkin", nil, map[string]string{"X-User-Id": "desk-1"}); w.Code != http.StatusOK {
		t.Fatalf("CheckIn no body happy expected 200, got %d: %s", w.Code, w.Body.String())
	}

	// CheckOut (bad json, service err, happy with body)
	if w := doJSONRequest(r, "POST", "/reservations/res-ci/checkout", "{bad"); w.Code != http.StatusBadRequest {
		t.Fatalf("CheckOut bad json expected 400, got %d", w.Code)
	}
	if w := doJSONRequest(r, "POST", "/reservations/missing/checkout", nil); w.Code != http.StatusBadRequest {
		t.Fatalf("CheckOut missing expected 400, got %d", w.Code)
	}
	if w := doJSONRequest(r, "POST", "/reservations/res-ci/checkout", dto.CheckOutRequest{CheckedOutBy: "Desk"}); w.Code != http.StatusOK {
		t.Fatalf("CheckOut happy expected 200, got %d: %s", w.Code, w.Body.String())
	}

	// GetCheckInForm & DownloadCheckInDocx
	if w := doJSONRequest(r, "GET", "/reservations/missing/checkin-form", nil); w.Code != http.StatusNotFound {
		t.Fatalf("GetCheckInForm missing expected 404, got %d", w.Code)
	}
	if w := doJSONRequest(r, "GET", "/reservations/res-1/checkin-form", nil); w.Code != http.StatusOK {
		t.Fatalf("GetCheckInForm happy expected 200, got %d", w.Code)
	}
	if w := doJSONRequest(r, "GET", "/reservations/missing/checkin-docx", nil); w.Code != http.StatusNotFound {
		t.Fatalf("DownloadCheckInDocx missing expected 404, got %d", w.Code)
	}
	if w := doJSONRequest(r, "GET", "/reservations/res-1/checkin-docx", nil); w.Code != http.StatusOK {
		t.Fatalf("DownloadCheckInDocx happy expected 200, got %d", w.Code)
	}

	// GetFormOptions
	if w := doJSONRequest(r, "GET", "/form-options?check_in_date=2026-12-10&check_out_date=2026-12-12", nil); w.Code != http.StatusOK {
		t.Fatalf("GetFormOptions happy expected 200, got %d", w.Code)
	}
	resRepo.formOptionsErr = errors.New("opts error")
	if w := doJSONRequest(r, "GET", "/form-options", nil); w.Code != http.StatusInternalServerError {
		t.Fatalf("GetFormOptions err expected 500, got %d", w.Code)
	}
	resRepo.formOptionsErr = nil

	// ValidateOffer (POST bad json, POST happy, GET missing code, GET happy)
	if w := doJSONRequest(r, "POST", "/validate-offer", "{bad"); w.Code != http.StatusBadRequest {
		t.Fatalf("ValidateOffer bad json expected 400, got %d", w.Code)
	}
	if w := doJSONRequest(r, "POST", "/validate-offer", dto.ValidateOfferRequest{Code: "PROMO10", CheckInDate: "2026-12-10", CheckOutDate: "2026-12-12", RoomTotal: 1000000}); w.Code != http.StatusOK {
		t.Fatalf("ValidateOffer POST happy expected 200, got %d: %s", w.Code, w.Body.String())
	}
	if w := doJSONRequest(r, "GET", "/validate-offer", nil); w.Code != http.StatusBadRequest {
		t.Fatalf("ValidateOffer GET missing code expected 400, got %d", w.Code)
	}
	if w := doJSONRequest(r, "GET", "/validate-offer?code=PROMO10&room_id=room-1&room_rate_id=r1&check_in_date=2026-12-10&check_out_date=2026-12-12&room_total=500000", nil); w.Code != http.StatusOK {
		t.Fatalf("ValidateOffer GET happy expected 200, got %d: %s", w.Code, w.Body.String())
	}
}

func TestReservationHandlerSubresources(t *testing.T) {
	resRepo, _, h, r := newHandlerTestFixture()
	r.GET("/reservations/:id/logs", h.GetLogs)
	r.POST("/reservations/:id/logs", h.CreateLog)
	r.DELETE("/logs/:logId", h.DeleteLog)
	r.GET("/reservations/:id/items", h.GetItems)
	r.POST("/reservations/:id/items", h.CreateItem)
	r.DELETE("/items/:itemId", h.DeleteItem)
	r.GET("/reservations/:id/extras", h.GetExtras)
	r.POST("/reservations/:id/extras", h.AddExtra)
	r.DELETE("/reservations/:id/extras/:extraId", h.DeleteExtra)
	r.DELETE("/reservations/:id/inclusions/:inclusionId", h.DeleteExtra)
	r.GET("/reservations/:id/guests", h.GetGuests)
	r.POST("/reservations/:id/guests", h.AddGuest)
	r.DELETE("/guests/:guestRowId", h.DeleteGuest)
	r.GET("/reservations/:id/payments", h.GetPayments)
	r.POST("/reservations/:id/payments", h.AddPayment)
	r.DELETE("/payments/:paymentId", h.DeletePayment)
	r.GET("/inclusions", h.GetInclusions)
	r.POST("/inclusions", h.CreateInclusion)
	r.PUT("/inclusions/:id", h.UpdateInclusion)
	r.DELETE("/inclusions/:id", h.DeleteInclusion)

	// Logs
	if w := doJSONRequest(r, "GET", "/reservations/res-1/logs", nil); w.Code != http.StatusOK {
		t.Fatalf("GetLogs expected 200, got %d", w.Code)
	}
	resRepo.getLogsErr = errors.New("err")
	if w := doJSONRequest(r, "GET", "/reservations/res-1/logs", nil); w.Code != http.StatusInternalServerError {
		t.Fatalf("GetLogs err expected 500, got %d", w.Code)
	}
	resRepo.getLogsErr = nil
	if w := doJSONRequest(r, "POST", "/reservations/res-1/logs", "{bad"); w.Code != http.StatusBadRequest {
		t.Fatalf("CreateLog bad json expected 400, got %d", w.Code)
	}
	if w := doJSONRequest(r, "POST", "/reservations/res-1/logs", dto.CreateReservationLogRequest{ReservationId: "res-1", Action: "note", Notes: "ok"}, map[string]string{"X-User-Id": "u1"}); w.Code != http.StatusCreated {
		t.Fatalf("CreateLog happy expected 201, got %d: %s", w.Code, w.Body.String())
	}
	resRepo.createLogErr = errors.New("err")
	if w := doJSONRequest(r, "POST", "/reservations/res-1/logs", dto.CreateReservationLogRequest{ReservationId: "res-1", Action: "note"}); w.Code != http.StatusInternalServerError {
		t.Fatalf("CreateLog err expected 500, got %d", w.Code)
	}
	resRepo.createLogErr = nil
	if w := doJSONRequest(r, "DELETE", "/logs/log-1", nil); w.Code != http.StatusOK {
		t.Fatalf("DeleteLog happy expected 200, got %d", w.Code)
	}
	resRepo.deleteLogErr = errors.New("err")
	if w := doJSONRequest(r, "DELETE", "/logs/log-1", nil); w.Code != http.StatusInternalServerError {
		t.Fatalf("DeleteLog err expected 500, got %d", w.Code)
	}
	resRepo.deleteLogErr = nil

	// Items
	if w := doJSONRequest(r, "GET", "/reservations/res-1/items", nil); w.Code != http.StatusOK {
		t.Fatalf("GetItems expected 200, got %d", w.Code)
	}
	resRepo.getItemsErr = errors.New("err")
	if w := doJSONRequest(r, "GET", "/reservations/res-1/items", nil); w.Code != http.StatusInternalServerError {
		t.Fatalf("GetItems err expected 500, got %d", w.Code)
	}
	resRepo.getItemsErr = nil
	if w := doJSONRequest(r, "POST", "/reservations/res-1/items", "{bad"); w.Code != http.StatusBadRequest {
		t.Fatalf("CreateItem bad json expected 400, got %d", w.Code)
	}
	if w := doJSONRequest(r, "POST", "/reservations/res-1/items", dto.CreateReservationItemRequest{ReservationId: "res-1", RoomUnitId: "unit-1", StayDate: "2026-12-10", RateApplied: 500000}); w.Code != http.StatusCreated {
		t.Fatalf("CreateItem happy expected 201, got %d: %s", w.Code, w.Body.String())
	}
	if w := doJSONRequest(r, "POST", "/reservations/res-1/items", dto.CreateReservationItemRequest{ReservationId: "res-1", RoomUnitId: "unit-1", StayDate: "bad-date", RateApplied: 500000}); w.Code != http.StatusInternalServerError {
		t.Fatalf("CreateItem bad date expected 500, got %d: %s", w.Code, w.Body.String())
	}
	if w := doJSONRequest(r, "DELETE", "/items/item-1", nil); w.Code != http.StatusOK {
		t.Fatalf("DeleteItem happy expected 200, got %d", w.Code)
	}
	resRepo.deleteItemErr = errors.New("err")
	if w := doJSONRequest(r, "DELETE", "/items/item-1", nil); w.Code != http.StatusInternalServerError {
		t.Fatalf("DeleteItem err expected 500, got %d", w.Code)
	}
	resRepo.deleteItemErr = nil

	// Extras
	if w := doJSONRequest(r, "GET", "/reservations/res-1/extras", nil); w.Code != http.StatusOK {
		t.Fatalf("GetExtras expected 200, got %d", w.Code)
	}
	resRepo.getExtrasErr = errors.New("err")
	if w := doJSONRequest(r, "GET", "/reservations/res-1/extras", nil); w.Code != http.StatusInternalServerError {
		t.Fatalf("GetExtras err expected 500, got %d", w.Code)
	}
	resRepo.getExtrasErr = nil
	if w := doJSONRequest(r, "POST", "/reservations/res-1/extras", "{bad"); w.Code != http.StatusBadRequest {
		t.Fatalf("AddExtra bad json expected 400, got %d", w.Code)
	}
	if w := doJSONRequest(r, "POST", "/reservations/res-1/extras", dto.ReservationExtraInput{Name: ""}); w.Code != http.StatusBadRequest {
		t.Fatalf("AddExtra empty name expected 400, got %d", w.Code)
	}
	if w := doJSONRequest(r, "POST", "/reservations/res-1/extras", dto.ReservationExtraInput{Name: "Bed", Quantity: 1, UnitPrice: 100000}); w.Code != http.StatusCreated {
		t.Fatalf("AddExtra happy expected 201, got %d", w.Code)
	}
	if w := doJSONRequest(r, "DELETE", "/reservations/res-1/extras/ex-1", nil); w.Code != http.StatusOK {
		t.Fatalf("DeleteExtra expected 200, got %d", w.Code)
	}
	if w := doJSONRequest(r, "DELETE", "/reservations/res-1/inclusions/inc-1", nil); w.Code != http.StatusOK {
		t.Fatalf("DeleteExtra via inclusionId expected 200, got %d", w.Code)
	}
	resRepo.deleteExtraErr = errors.New("err")
	if w := doJSONRequest(r, "DELETE", "/reservations/res-1/extras/ex-1", nil); w.Code != http.StatusInternalServerError {
		t.Fatalf("DeleteExtra err expected 500, got %d", w.Code)
	}
	resRepo.deleteExtraErr = nil

	// Guests
	if w := doJSONRequest(r, "GET", "/reservations/res-1/guests", nil); w.Code != http.StatusOK {
		t.Fatalf("GetGuests expected 200, got %d", w.Code)
	}
	resRepo.getGuestsErr = errors.New("err")
	if w := doJSONRequest(r, "GET", "/reservations/res-1/guests", nil); w.Code != http.StatusInternalServerError {
		t.Fatalf("GetGuests err expected 500, got %d", w.Code)
	}
	resRepo.getGuestsErr = nil
	if w := doJSONRequest(r, "POST", "/reservations/res-1/guests", "{bad"); w.Code != http.StatusBadRequest {
		t.Fatalf("AddGuest bad json expected 400, got %d", w.Code)
	}
	if w := doJSONRequest(r, "POST", "/reservations/res-1/guests?reservation_room_id=rr-1", dto.ReservationGuestInput{FirstName: "Bob"}); w.Code != http.StatusCreated {
		t.Fatalf("AddGuest happy expected 201, got %d", w.Code)
	}
	if w := doJSONRequest(r, "DELETE", "/guests/g-1", nil); w.Code != http.StatusOK {
		t.Fatalf("DeleteGuest happy expected 200, got %d", w.Code)
	}
	resRepo.deleteGuestErr = errors.New("err")
	if w := doJSONRequest(r, "DELETE", "/guests/g-1", nil); w.Code != http.StatusInternalServerError {
		t.Fatalf("DeleteGuest err expected 500, got %d", w.Code)
	}
	resRepo.deleteGuestErr = nil

	// Payments
	if w := doJSONRequest(r, "GET", "/reservations/res-1/payments", nil); w.Code != http.StatusOK {
		t.Fatalf("GetPayments expected 200, got %d", w.Code)
	}
	resRepo.getPaymentsErr = errors.New("err")
	if w := doJSONRequest(r, "GET", "/reservations/res-1/payments", nil); w.Code != http.StatusInternalServerError {
		t.Fatalf("GetPayments err expected 500, got %d", w.Code)
	}
	resRepo.getPaymentsErr = nil
	if w := doJSONRequest(r, "POST", "/reservations/res-1/payments", "{bad"); w.Code != http.StatusBadRequest {
		t.Fatalf("AddPayment bad json expected 400, got %d", w.Code)
	}
	if w := doJSONRequest(r, "POST", "/reservations/res-1/payments", dto.CreateReservationPaymentRequest{Amount: 0}); w.Code != http.StatusBadRequest {
		t.Fatalf("AddPayment zero expected 400, got %d", w.Code)
	}
	if w := doJSONRequest(r, "POST", "/reservations/res-1/payments", dto.CreateReservationPaymentRequest{Amount: 100000, PaymentMethod: "cash"}); w.Code != http.StatusCreated {
		t.Fatalf("AddPayment happy expected 201, got %d: %s", w.Code, w.Body.String())
	}
	if w := doJSONRequest(r, "DELETE", "/payments/pay-1", nil); w.Code != http.StatusOK {
		t.Fatalf("DeletePayment happy expected 200, got %d", w.Code)
	}
	if w := doJSONRequest(r, "DELETE", "/payments/missing", nil); w.Code != http.StatusInternalServerError {
		t.Fatalf("DeletePayment missing expected 500, got %d", w.Code)
	}

	// Inclusions
	if w := doJSONRequest(r, "GET", "/inclusions?active_only=true", nil); w.Code != http.StatusOK {
		t.Fatalf("GetInclusions expected 200, got %d", w.Code)
	}
	resRepo.listInclusionsErr = errors.New("err")
	if w := doJSONRequest(r, "GET", "/inclusions", nil); w.Code != http.StatusInternalServerError {
		t.Fatalf("GetInclusions err expected 500, got %d", w.Code)
	}
	resRepo.listInclusionsErr = nil
	if w := doJSONRequest(r, "POST", "/inclusions", "{bad"); w.Code != http.StatusBadRequest {
		t.Fatalf("CreateInclusion bad json expected 400, got %d", w.Code)
	}
	if w := doJSONRequest(r, "POST", "/inclusions", dto.CreateInclusionRequest{Name: ""}); w.Code != http.StatusBadRequest {
		t.Fatalf("CreateInclusion empty name expected 400, got %d", w.Code)
	}
	if w := doJSONRequest(r, "POST", "/inclusions", dto.CreateInclusionRequest{Name: "Spa", Price: 150000}); w.Code != http.StatusCreated {
		t.Fatalf("CreateInclusion happy expected 201, got %d", w.Code)
	}
	if w := doJSONRequest(r, "PUT", "/inclusions/inc-1", "{bad"); w.Code != http.StatusBadRequest {
		t.Fatalf("UpdateInclusion bad json expected 400, got %d", w.Code)
	}
	if w := doJSONRequest(r, "PUT", "/inclusions/missing", dto.UpdateInclusionRequest{Name: "X"}); w.Code != http.StatusBadRequest {
		t.Fatalf("UpdateInclusion missing expected 400, got %d", w.Code)
	}
	if w := doJSONRequest(r, "PUT", "/inclusions/inc-1", dto.UpdateInclusionRequest{Name: "Deluxe Breakfast"}); w.Code != http.StatusOK {
		t.Fatalf("UpdateInclusion happy expected 200, got %d", w.Code)
	}
	if w := doJSONRequest(r, "DELETE", "/inclusions/inc-1", nil); w.Code != http.StatusOK {
		t.Fatalf("DeleteInclusion happy expected 200, got %d", w.Code)
	}
	resRepo.deleteInclusionErr = errors.New("err")
	if w := doJSONRequest(r, "DELETE", "/inclusions/inc-1", nil); w.Code != http.StatusInternalServerError {
		t.Fatalf("DeleteInclusion err expected 500, got %d", w.Code)
	}
}

func TestReservationFilterByMemberId(t *testing.T) {
	resRepo := newMockReservationRepo()
	mem1 := "mem-1"
	mem2 := "mem-2"
	resRepo.reservations["r1"] = &Reservation{Id: "r1", MemberId: &mem1, FullName: "Nadiya"}
	resRepo.reservations["r2"] = &Reservation{Id: "r2", MemberId: &mem2, FullName: "Budi"}

	svc := NewReservationService(resRepo, &mockRoomRepo{}, nil, nil)
	h := NewReservationHandler(svc)
	r := setupTestRouter(h)
	r.GET("/reservations", h.GetAll)
	r.GET("/reservations/member/:memberId", h.GetByMemberId)

	// Filter via ?member_id=mem-1
	w := doJSONRequest(r, http.MethodGet, "/reservations?member_id=mem-1", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("GET /reservations?member_id=mem-1 got %d: %s", w.Code, w.Body.String())
	}
	var resp struct {
		Success bool          `json:"success"`
		Data    []Reservation `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}
	if len(resp.Data) != 1 || resp.Data[0].Id != "r1" {
		t.Fatalf("expected only reservation r1 for mem-1, got %+v", resp.Data)
	}

	// Filter via path param /reservations/member/mem-2
	w = doJSONRequest(r, http.MethodGet, "/reservations/member/mem-2", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("GET /reservations/member/mem-2 got %d: %s", w.Code, w.Body.String())
	}
	resp.Data = nil
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}
	if len(resp.Data) != 1 || resp.Data[0].Id != "r2" {
		t.Fatalf("expected only reservation r2 for mem-2, got %+v", resp.Data)
	}
}
