package reservation

import (
	"archive/zip"
	"bytes"
	"citramascoweb-backend/internal/dto"
	"citramascoweb-backend/internal/modules/crm/guest"
	"citramascoweb-backend/internal/modules/rooms/offer"
	"citramascoweb-backend/internal/modules/rooms/pricing"
	"citramascoweb-backend/internal/modules/rooms/room"
	"citramascoweb-backend/internal/modules/rooms/category"
	"citramascoweb-backend/internal/modules/rooms/rate"
	"citramascoweb-backend/internal/modules/rooms/types"
	"citramascoweb-backend/internal/modules/rooms/unit"
	"citramascoweb-backend/internal/modules/rooms/smartlock"
	"encoding/xml"
	"errors"
	"io"
	"strings"
	"testing"
	"time"
)

type mockReservationRepo struct {
	reservations  map[string]*Reservation
	roomRates     map[string]*rate.RoomRate
	roomUnits     map[string]*unit.RoomUnit
	guests        map[string]*guest.Guest
	identityTypes map[string]*guest.IdentityType
	inclusions    map[string]*Inclusion
	availUnits    []unit.RoomUnit
	availRooms    []rooms.Room
	extras        map[string][]ReservationExtra
	payments      map[string][]ReservationPayment
	guestRows     map[string][]ReservationGuest
	credentials   map[string][]smartlock.RoomAccessCredential
}

func newMockReservationRepo() *mockReservationRepo {
	return &mockReservationRepo{
		reservations:  make(map[string]*Reservation),
		roomRates:     make(map[string]*rate.RoomRate),
		roomUnits:     make(map[string]*unit.RoomUnit),
		guests:        make(map[string]*guest.Guest),
		identityTypes: make(map[string]*guest.IdentityType),
		inclusions:    make(map[string]*Inclusion),
		extras:        make(map[string][]ReservationExtra),
		payments:      make(map[string][]ReservationPayment),
		guestRows:     make(map[string][]ReservationGuest),
		credentials:   make(map[string][]smartlock.RoomAccessCredential),
	}
}

func (m *mockReservationRepo) GetAll() ([]Reservation, error) {
	var out []Reservation
	for _, r := range m.reservations {
		out = append(out, *r)
	}
	return out, nil
}
func (m *mockReservationRepo) GetById(id string) (*Reservation, error) {
	r, ok := m.reservations[id]
	if !ok {
		return nil, errors.New("not found")
	}
	cp := *r
	cp.Guests = m.guestRows[id]
	cp.Extras = m.extras[id]
	cp.Payments = m.payments[id]
	cp.AccessCredentials = m.credentials[id]
	populateTransactionSummary(&cp)
	return &cp, nil
}
func (m *mockReservationRepo) GetCurrentByRoomUnitId(roomUnitId string) (*Reservation, error) {
	for _, r := range m.reservations {
		if r.Status == ReservationStatusCheckedIn && r.RoomUnitId != nil && *r.RoomUnitId == roomUnitId {
			cp := *r
			populateTransactionSummary(&cp)
			return &cp, nil
		}
		for _, rm := range r.Rooms {
			if r.Status == ReservationStatusCheckedIn && rm.RoomUnitId != nil && *rm.RoomUnitId == roomUnitId {
				cp := *r
				populateTransactionSummary(&cp)
				return &cp, nil
			}
		}
	}
	return nil, errors.New("not found")
}
func (m *mockReservationRepo) GetCurrentByRoomNumber(roomNumber string) (*Reservation, error) {
	for _, u := range m.roomUnits {
		if u.RoomNumber == roomNumber {
			return m.GetCurrentByRoomUnitId(u.Id)
		}
	}
	return nil, errors.New("not found")
}
func (m *mockReservationRepo) Create(res *Reservation) error {
	m.reservations[res.Id] = res
	if len(res.Guests) > 0 {
		m.guestRows[res.Id] = res.Guests
	}
	if len(res.Extras) > 0 {
		m.extras[res.Id] = res.Extras
	}
	if len(res.Payments) > 0 {
		m.payments[res.Id] = res.Payments
	}
	return nil
}
func (m *mockReservationRepo) Update(res *Reservation, id string) error {
	m.reservations[id] = res
	return nil
}
func (m *mockReservationRepo) ReplaceRooms(id string, rms []ReservationRoom) error {
	if r, ok := m.reservations[id]; ok {
		r.Rooms = rms
	}
	return nil
}
func (m *mockReservationRepo) ReplaceGuests(id string, gs []ReservationGuest) error {
	m.guestRows[id] = gs
	return nil
}
func (m *mockReservationRepo) ReplaceExtras(id string, ex []ReservationExtra) error {
	m.extras[id] = ex
	return nil
}
func (m *mockReservationRepo) Delete(id string) error {
	delete(m.reservations, id)
	return nil
}
func (m *mockReservationRepo) GetByStatus(status string) ([]Reservation, error) { return nil, nil }
func (m *mockReservationRepo) GetByMemberId(memberId string) ([]Reservation, error) {
	var out []Reservation
	for _, r := range m.reservations {
		if r.MemberId != nil && *r.MemberId == memberId {
			out = append(out, *r)
		}
	}
	return out, nil
}
func (m *mockReservationRepo) FindMemberIdByGuestOrEmail(guestId *string, email string) (*string, error) {
	return nil, nil
}
func (m *mockReservationRepo) ApproveReservation(id string) error               { return nil }
func (m *mockReservationRepo) CancelReservation(id string) error                { return nil }
func (m *mockReservationRepo) RejectReservation(id string) error                { return nil }
func (m *mockReservationRepo) CheckAvailability(ci, co time.Time) ([]rooms.Room, error) {
	return m.availRooms, nil
}
func (m *mockReservationRepo) GetAvailableRoomUnits(roomId string, ci, co time.Time, excludeId string) ([]unit.RoomUnit, error) {
	return m.availUnits, nil
}
func (m *mockReservationRepo) GetAllRoomUnitsWithStatus(roomId string, ci, co time.Time, excludeId string) ([]unit.RoomUnit, error) {
	return m.availUnits, nil
}
func (m *mockReservationRepo) GetRoomUnitById(id string) (*unit.RoomUnit, error) {
	if u, ok := m.roomUnits[id]; ok {
		return u, nil
	}
	for i := range m.availUnits {
		if m.availUnits[i].Id == id {
			u := m.availUnits[i]
			return &u, nil
		}
	}
	return nil, errors.New("room unit not found")
}
func (m *mockReservationRepo) IsRoomUnitAvailable(unitId string, ci, co time.Time, excludeId string) (bool, error) {
	return true, nil
}
func (m *mockReservationRepo) CheckIn(id, roomId, userId string) error {
	if r, ok := m.reservations[id]; ok {
		r.Status = ReservationStatusCheckedIn
		if r.RoomUnitId != nil {
			if u, exists := m.roomUnits[*r.RoomUnitId]; exists {
				u.Status = unit.StatusOccupied
			}
		}
		for _, rm := range r.Rooms {
			if rm.RoomUnitId != nil {
				if u, exists := m.roomUnits[*rm.RoomUnitId]; exists {
					u.Status = unit.StatusOccupied
				}
			}
		}
	}
	return nil
}
func (m *mockReservationRepo) CheckOut(id, roomId, userId string) error {
	if r, ok := m.reservations[id]; ok {
		r.Status = ReservationStatusCheckedOut
		if r.RoomUnitId != nil {
			if u, exists := m.roomUnits[*r.RoomUnitId]; exists {
				u.Status = unit.StatusDirty
			}
		}
		for _, rm := range r.Rooms {
			if rm.RoomUnitId != nil {
				if u, exists := m.roomUnits[*rm.RoomUnitId]; exists {
					u.Status = unit.StatusDirty
				}
			}
		}
	}
	return nil
}
func (m *mockReservationRepo) GetRoomRateById(id string) (*rate.RoomRate, error) {
	rr, ok := m.roomRates[id]
	if !ok {
		return nil, errors.New("rate not found")
	}
	return rr, nil
}
func (m *mockReservationRepo) GetDailyRatesByRoomAndRange(roomTypeId string, start, end time.Time) ([]pricing.DailyRoomRate, error) {
	return nil, nil
}
func (m *mockReservationRepo) GetGuestById(id string) (*guest.Guest, error) {
	g, ok := m.guests[id]
	if !ok {
		return nil, errors.New("guest not found")
	}
	return g, nil
}
func (m *mockReservationRepo) FindGuestByEmailOrPhone(email, phone string) (*guest.Guest, error) {
	return nil, errors.New("not found")
}
func (m *mockReservationRepo) CreateGuestProfile(g *guest.Guest) error {
	m.guests[g.Id] = g
	return nil
}
func (m *mockReservationRepo) UpdateGuestProfile(g *guest.Guest) error {
	m.guests[g.Id] = g
	return nil
}
func (m *mockReservationRepo) GetIdentityTypeByName(name string) (*guest.IdentityType, error) {
	for _, it := range m.identityTypes {
		if strings.EqualFold(it.Name, name) {
			return it, nil
		}
	}
	return nil, errors.New("identity type not found")
}
func (m *mockReservationRepo) GetFormOptions() (*ReservationFormOptions, error) {
	var incs []Inclusion
	for _, inc := range m.inclusions {
		if inc.IsActive {
			incs = append(incs, *inc)
		}
	}
	var idTypes []guest.IdentityType
	for _, it := range m.identityTypes {
		idTypes = append(idTypes, *it)
	}
	return &ReservationFormOptions{
		Rooms:               m.availRooms,
		IdentityTypes:       idTypes,
		Inclusions:          incs,
		RatePlans:           []string{"Standard Rate", "Promo Rate", "Corporate Rate"},
		PaymentTypes:        []string{"Credit Card", "Debit Card", "Cash", "Bank Transfer", "QRIS", "Virtual Account"},
		CardBrands:          []string{"Visa", "Mastercard", "JCB", "Amex"},
		BookingStatuses:     []string{"confirmed", "pending", "checked-in"},
		Sources:             []string{"Personal", "Direct / Walk-In", "Corporate", "Website", "OTA", "Agent"},
		StandardCheckInTime: "14:00",
		DefaultTaxRate:      11.0,
	}, nil
}
func (m *mockReservationRepo) ListInclusions(activeOnly bool) ([]Inclusion, error) {
	var out []Inclusion
	for _, inc := range m.inclusions {
		if activeOnly && !inc.IsActive {
			continue
		}
		out = append(out, *inc)
	}
	return out, nil
}
func (m *mockReservationRepo) GetInclusionById(id string) (*Inclusion, error) {
	inc, ok := m.inclusions[id]
	if !ok {
		return nil, errors.New("inclusion not found")
	}
	cp := *inc
	return &cp, nil
}
func (m *mockReservationRepo) CreateInclusion(inc *Inclusion) error {
	cp := *inc
	m.inclusions[inc.Id] = &cp
	return nil
}
func (m *mockReservationRepo) UpdateInclusion(inc *Inclusion, id string) error {
	cp := *inc
	m.inclusions[id] = &cp
	return nil
}
func (m *mockReservationRepo) DeleteInclusion(id string) error {
	delete(m.inclusions, id)
	return nil
}
func (m *mockReservationRepo) GetExtrasByReservationId(id string) ([]ReservationExtra, error) {
	return m.extras[id], nil
}
func (m *mockReservationRepo) CreateExtra(ex *ReservationExtra) error {
	m.extras[ex.ReservationId] = append(m.extras[ex.ReservationId], *ex)
	return nil
}
func (m *mockReservationRepo) DeleteExtra(id string) error {
	for resId, list := range m.extras {
		var kept []ReservationExtra
		for _, item := range list {
			if item.Id != id {
				kept = append(kept, item)
			}
		}
		m.extras[resId] = kept
	}
	return nil
}
func (m *mockReservationRepo) GetGuestsByReservationId(id string) ([]ReservationGuest, error) {
	return m.guestRows[id], nil
}
func (m *mockReservationRepo) CreateReservationGuest(g *ReservationGuest) error {
	m.guestRows[g.ReservationId] = append(m.guestRows[g.ReservationId], *g)
	return nil
}
func (m *mockReservationRepo) DeleteReservationGuest(id string) error { return nil }
func (m *mockReservationRepo) GetPaymentsByReservationId(id string) ([]ReservationPayment, error) {
	return m.payments[id], nil
}
func (m *mockReservationRepo) GetPaymentById(id string) (*ReservationPayment, error) {
	for _, list := range m.payments {
		for _, p := range list {
			if p.Id == id {
				cp := p
				return &cp, nil
			}
		}
	}
	return nil, errors.New("not found")
}
func (m *mockReservationRepo) CreatePayment(p *ReservationPayment) error {
	m.payments[p.ReservationId] = append(m.payments[p.ReservationId], *p)
	return nil
}
func (m *mockReservationRepo) DeletePayment(id string) error { return nil }
func (m *mockReservationRepo) EnsureAccessCredential(reservationId, roomUnitId string, guestId *string, validFrom, validUntil time.Time) (*smartlock.RoomAccessCredential, error) {
	for _, c := range m.credentials[reservationId] {
		if c.RoomUnitId == roomUnitId && c.Status == "active" {
			cp := c
			return &cp, nil
		}
	}
	cred := smartlock.RoomAccessCredential{
		Id:              "cred-" + roomUnitId,
		ReservationId:   &reservationId,
		RoomUnitId:      roomUnitId,
		GuestId:         guestId,
		CredentialType:  "passcode",
		CredentialValue: "123456",
		ValidFrom:       validFrom,
		ValidUntil:      validUntil,
		Status:          "active",
		SyncStatus:      "synced",
	}
	m.credentials[reservationId] = append(m.credentials[reservationId], cred)
	return &cred, nil
}
func (m *mockReservationRepo) RevokeReservationCredentials(reservationId string) error {
	for i := range m.credentials[reservationId] {
		m.credentials[reservationId][i].Status = "revoked"
	}
	return nil
}
func (m *mockReservationRepo) GetLogsByReservationId(id string) ([]ReservationLog, error) {
	return nil, nil
}
func (m *mockReservationRepo) CreateLog(log *ReservationLog) error { return nil }
func (m *mockReservationRepo) DeleteLog(id string) error           { return nil }
func (m *mockReservationRepo) GetItemsByReservationId(id string) ([]ReservationItem, error) {
	return nil, nil
}
func (m *mockReservationRepo) CreateItem(item *ReservationItem) error { return nil }
func (m *mockReservationRepo) DeleteItem(id string) error             { return nil }

type mockRoomRepo struct {
	rooms  map[string]*rooms.Room
	offers map[string]*offer.Offer
}

func (m *mockRoomRepo) GetAll() ([]rooms.Room, error) {
	var out []rooms.Room
	for _, r := range m.rooms {
		out = append(out, *r)
	}
	return out, nil
}
func (m *mockRoomRepo) GetById(id string) (*rooms.Room, error) {
	r, ok := m.rooms[id]
	if !ok {
		return nil, errors.New("room not found")
	}
	return r, nil
}
func (m *mockRoomRepo) Create(room *rooms.Room) error                  { return nil }
func (m *mockRoomRepo) Update(room *rooms.Room, id string) error       { return nil }
func (m *mockRoomRepo) Delete(id string) error                         { return nil }
func (m *mockRoomRepo) GetLastRoom() (*rooms.Room, error)              { return nil, nil }
func (m *mockRoomRepo) FilerByCategory(c string) ([]rooms.Room, error) { return nil, nil }
func (m *mockRoomRepo) FilterByType(t string) ([]rooms.Room, error)    { return nil, nil }
func (m *mockRoomRepo) Filter(s, a string, ci, co time.Time) ([]rooms.Room, error) {
	return nil, nil
}
func (m *mockRoomRepo) GetOfferByCode(code string) (*offer.Offer, error) {
	if m.offers != nil {
		if o, ok := m.offers[code]; ok {
			return o, nil
		}
	}
	return nil, errors.New("not found")
}
func (m *mockRoomRepo) CountRoomsWithOfferCode(c, e string) (int64, error) { return 0, nil }
func (m *mockRoomRepo) DecrementOfferQuota(code string) error              { return nil }
func (m *mockRoomRepo) IncrementOfferQuota(code string) error              { return nil }
func (m *mockRoomRepo) UpdateStatus(id string, s rooms.RoomStatus) error   { return nil }
func (m *mockRoomRepo) GetRoomRateById(id string) (*rate.RoomRate, error) {
	return nil, errors.New("not found")
}
func (m *mockRoomRepo) GetCategoryById(id string) (*category.Category, error) {
	return nil, errors.New("not found")
}
func (m *mockRoomRepo) GetTypeById(id string) (*types.Types, error) {
	return nil, errors.New("not found")
}
func (m *mockRoomRepo) GetFacilities(roomId string) ([]rooms.RoomFacility, error) {
	return nil, nil
}
func (m *mockRoomRepo) SyncFacilities(roomId string, ids []string) error { return nil }
func (m *mockRoomRepo) GetPhotos(roomId string) ([]rooms.RoomPhoto, error) {
	return nil, nil
}
func (m *mockRoomRepo) AddPhotos(roomId string, photos []rooms.RoomPhoto) error { return nil }
func (m *mockRoomRepo) DeletePhoto(roomId, photoId string) error                { return nil }
func (m *mockRoomRepo) SetPrimaryPhoto(roomId, photoId string) error            { return nil }

func TestScreenshotQuoteCalculation(t *testing.T) {
	resRepo := newMockReservationRepo()
	rateId := "rate-1"
	resRepo.roomRates[rateId] = &rate.RoomRate{
		Id:          rateId,
		Name:        "Rate 1",
		BaseRate:    700000,
		WeekendRate: 760000,
		IsActive:    true,
	}

	roomId := "room-connecting"
	room := &rooms.Room{
		Id:           roomId,
		Name:         "Connecting Room",
		Price:        700000,
		WeekendPrice: 760000,
		RoomRateId:   &rateId,
		Capacity:     2,
		Status:       rooms.RoomStatusActive,
	}
	roomRepo := &mockRoomRepo{rooms: map[string]*rooms.Room{roomId: room}}
	resRepo.availRooms = []rooms.Room{*room}

	svc := NewReservationService(resRepo, roomRepo, nil, nil)

	// 12/06/2026 (Sun = weekend 760k) + 12/07/2026 (Mon = 700k) + 12/08/2026 (Tue = 700k) = 2,160,000
	quote, err := svc.CalculateQuote(&dto.CalculateQuoteRequest{
		CheckInDate:  "12/06/2026",
		CheckOutDate: "12/09/2026",
		Rooms: []dto.ReservationRoomInput{
			{
				RoomId:     roomId,
				RoomRateId: &rateId,
				RatePlan:   "Standard Rate",
				Adults:     2,
				Children:   0,
				Infants:    0,
			},
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if quote.TotalNight != 3 {
		t.Fatalf("expected 3 nights, got %d", quote.TotalNight)
	}
	if !quote.WeekendRateActive {
		t.Fatalf("expected WeekendRateActive to be true")
	}
	if quote.RoomTotal != 2160000 {
		t.Fatalf("expected RoomTotal 2160000, got %.2f", quote.RoomTotal)
	}
	if quote.TaxAmount != 237600 {
		t.Fatalf("expected TaxAmount 237600, got %.2f", quote.TaxAmount)
	}
	if quote.GrandTotal != 2397600 {
		t.Fatalf("expected GrandTotal 2397600, got %.2f", quote.GrandTotal)
	}
	if quote.BalanceDue != 2397600 {
		t.Fatalf("expected BalanceDue 2397600, got %.2f", quote.BalanceDue)
	}
}

func TestMultiRoomStoreAutofillAndPayments(t *testing.T) {
	resRepo := newMockReservationRepo()
	guestId := "guest-1"
	resRepo.guests[guestId] = &guest.Guest{
		Id:           guestId,
		FirstName:    "Budi",
		LastName:     "Santoso",
		Email:        "budi@example.com",
		Phone:        "+628123456789",
		Organization: "PT Citra",
		City:         "Jakarta",
		Address:      "Jl. Sudirman No. 1",
		Country:      "Indonesia",
		PostalCode:   "10210",
	}

	roomId := "room-1"
	room := &rooms.Room{
		Id:              roomId,
		Name:            "Connecting Room",
		Price:           700000,
		WeekendPrice:    760000,
		ExtraPersonRate: 150000,
		Capacity:        2,
		Status:          rooms.RoomStatusActive,
	}
	roomRepo := &mockRoomRepo{rooms: map[string]*rooms.Room{roomId: room}}
	resRepo.availRooms = []rooms.Room{*room}

	svc := NewReservationService(resRepo, roomRepo, nil, nil)

	includeTax := true
	taxRate := 11.0
	created, err := svc.Store(&dto.CreateReservationRequest{
		CheckInDate:         "2026-12-06",
		CheckOutDate:        "2026-12-09",
		Status:              "confirmed",
		GuestId:             &guestId,
		CardType:            "Visa",
		CardNumber:          "4111222233331111",
		BookingSource:       "Direct / Walk-in",
		CreditCardSurcharge: ptrFloat(25000),
		IncludeTax:          &includeTax,
		TaxRate:             &taxRate,
		Rooms: []dto.ReservationRoomInput{
			{RoomId: roomId, Adults: 3, Children: 1, Infants: 1, Discount: 50000},
		},
		Extras: []dto.ReservationExtraInput{
			{Name: "Airport Pickup", Quantity: 1, UnitPrice: 200000},
		},
	}, "staff-1")
	if err != nil {
		t.Fatalf("Store failed: %v", err)
	}

	if created.Status != ReservationStatusConfirmed {
		t.Errorf("expected status confirmed, got %s", created.Status)
	}
	if created.FullName != "Budi Santoso" || created.Organization != "PT Citra" || created.City != "Jakarta" {
		t.Errorf("expected guest profile autofill, got %+v", created)
	}
	if created.CardNumberMasked != "XXXX-XXXX-XXXX-1111" {
		t.Errorf("expected masked card XXXX-XXXX-XXXX-1111, got %s", created.CardNumberMasked)
	}
	if created.NumberOfInfant != 1 {
		t.Errorf("expected NumberOfInfant 1, got %d", created.NumberOfInfant)
	}
	// RoomTotal: 2,160,000; ExtraPerson: 1 * 150,000 * 3 = 450,000; Extras: 200,000; Discount: 50,000; Surcharge: 25,000
	// Subtotal = 2,160,000 + 450,000 + 200,000 - 50,000 + 25,000 = 2,785,000
	// Tax 11% = 306,350; GrandTotal = 3,091,350
	if created.RoomTotal != 2160000 || created.ExtraPersonTotal != 450000 || created.ExtrasTotal != 200000 {
		t.Errorf("unexpected summary totals: room=%.0f extraPerson=%.0f extras=%.0f", created.RoomTotal, created.ExtraPersonTotal, created.ExtrasTotal)
	}
	if created.TotalAmount != 3091350 {
		t.Errorf("expected TotalAmount 3091350, got %.2f", created.TotalAmount)
	}

	// Record a partial payment
	_, err = svc.AddPayment(created.Id, &dto.CreateReservationPaymentRequest{
		Amount:        1000000,
		PaymentMethod: "Visa",
		CardType:      "Visa",
		CardNumber:    "4111222233331111",
	}, "staff-1")
	if err != nil {
		t.Fatalf("AddPayment failed: %v", err)
	}

	afterPay, _ := svc.GetById(created.Id)
	if afterPay.TotalReceived != 1000000 || afterPay.BalanceDue != 2091350 {
		t.Errorf("unexpected payment totals: received=%.0f due=%.0f", afterPay.TotalReceived, afterPay.BalanceDue)
	}
	if afterPay.TransactionStatus != TransactionStatusDownPayment {
		t.Errorf("expected down_payment status, got %s", afterPay.TransactionStatus)
	}

	// KeepCurrentRates on Update preserves RoomTotal even if dates shift
	keep := true
	updated, err := svc.Update(created.Id, &dto.UpdateReservationRequest{
		CheckInDate:      "2026-12-07",
		CheckOutDate:     "2026-12-10",
		KeepCurrentRates: &keep,
	})
	if err != nil {
		t.Fatalf("Update failed: %v", err)
	}
	if updated.RoomTotal != 2160000 {
		t.Errorf("expected RoomTotal preserved at 2160000 with KeepCurrentRates, got %.2f", updated.RoomTotal)
	}
}

func TestLegacySingleRoomBackwardCompatibility(t *testing.T) {
	resRepo := newMockReservationRepo()
	roomId := "room-legacy"
	room := &rooms.Room{
		Id:       roomId,
		Name:     "Standard Room",
		Price:    500000,
		Capacity: 2,
		Status:   rooms.RoomStatusActive,
	}
	roomRepo := &mockRoomRepo{rooms: map[string]*rooms.Room{roomId: room}}
	resRepo.availRooms = []rooms.Room{*room}

	svc := NewReservationService(resRepo, roomRepo, nil, nil)
	created, err := svc.Store(&dto.CreateReservationRequest{
		RoomId:        roomId,
		FullName:      "Andi Wijaya",
		Email:         "andi@example.com",
		CheckInDate:   "10-12-2026",
		CheckOutDate:  "12-12-2026",
		NumberOfAdult: 2,
	}, "")
	if err != nil {
		t.Fatalf("legacy Store failed: %v", err)
	}
	if created.TotalPrice != 1000000 {
		t.Errorf("expected legacy TotalPrice 1000000 without unexpected tax, got %d", created.TotalPrice)
	}
	if created.Status != ReservationStatusPending {
		t.Errorf("expected default pending status, got %s", created.Status)
	}
}

func ptrFloat(v float64) *float64 {
	return &v
}

func TestCheckInRegistrationFormAndDocxExport(t *testing.T) {
	resRepo := newMockReservationRepo()
	guestId := "guest-reg-1"
	resRepo.guests[guestId] = &guest.Guest{
		Id:        guestId,
		FirstName: "Siti",
		LastName:  "Rahma",
		Email:     "siti@example.com",
		Phone:     "081299988877",
	}

	roomId := "room-deluxe"
	room := &rooms.Room{
		Id:       roomId,
		Name:     "Deluxe Twin",
		Price:    650000,
		Capacity: 2,
		Status:   rooms.RoomStatusActive,
	}
	roomRepo := &mockRoomRepo{rooms: map[string]*rooms.Room{roomId: room}}
	resRepo.availRooms = []rooms.Room{*room}

	svc := NewReservationService(resRepo, roomRepo, nil, nil)
	created, err := svc.Store(&dto.CreateReservationRequest{
		CheckInDate:  "2026-12-10",
		CheckOutDate: "2026-12-12",
		Status:       "confirmed",
		GuestId:      &guestId,
		Rooms:        []dto.ReservationRoomInput{{RoomId: roomId, Adults: 2}},
	}, "desk-1")
	if err != nil {
		t.Fatalf("Store failed: %v", err)
	}
	created.Room = *room

	estOut := "12:00"
	terms := true
	noSmoke := true
	updated, err := svc.CheckInWithForm(created.Id, "desk-1", &dto.CheckInRequest{
		Title:                 "Mrs.",
		IdentityTypeName:      "KTP",
		IdentityNumber:        "3201123456780001",
		Nationality:           "Indonesia",
		DateOfBirth:           "15-05-1992",
		Address:               "Jl. Merdeka 10",
		City:                  "Bandung",
		Country:               "Indonesia",
		Organization:          "PT Maju",
		PurposeOfStay:         "Bisnis",
		EstimatedCheckoutTime: &estOut,
		BookedBy:              "HR Dept",
		BookingSource:         "Traveloka",
		PaymentMethod:         "Transfer",
		TransactionStatus:     "paid",
		CardLast4:             "1111",
		RoomPreferences:       []string{"Connecting room", "High floor"},
		SpecialRequests:       "Extra pillow",
		TermsAccepted:         &terms,
		NoSmokingAgreed:       &noSmoke,
		GuestSignature:        "signed-by-siti",
		FrontDeskName:         "Rina",
	})
	if err != nil {
		t.Fatalf("CheckInWithForm failed: %v", err)
	}
	if !updated.NoSmokingAgreed || updated.PurposeOfStay != "Bisnis" || updated.FrontDeskName != "Rina" {
		t.Errorf("unexpected updated check-in registration fields: %+v", updated)
	}
	if resRepo.guests[guestId].IdentityNumber != "3201123456780001" {
		t.Errorf("expected guest profile synced with identity number, got %s", resRepo.guests[guestId].IdentityNumber)
	}

	docxBytes, filename, err := svc.GenerateCheckInDocx(created.Id)
	if err != nil {
		t.Fatalf("GenerateCheckInDocx failed: %v", err)
	}
	if !strings.HasSuffix(filename, ".docx") {
		t.Errorf("expected .docx filename, got %s", filename)
	}

	zr, err := zip.NewReader(bytes.NewReader(docxBytes), int64(len(docxBytes)))
	if err != nil {
		t.Fatalf("generated docx is not a valid zip: %v", err)
	}

	var docXml string
	hasLogo := false
	hasDocRels := false
	for _, f := range zr.File {
		switch f.Name {
		case "word/document.xml":
			rc, err := f.Open()
			if err != nil {
				t.Fatalf("failed opening word/document.xml: %v", err)
			}
			b, _ := io.ReadAll(rc)
			_ = rc.Close()
			docXml = string(b)
		case "word/media/logo.png":
			hasLogo = true
		case "word/_rels/document.xml.rels":
			hasDocRels = true
		}
	}
	if !hasLogo || !hasDocRels {
		t.Fatalf("expected embedded CM LIVING logo and document rels in docx (hasLogo=%v, hasDocRels=%v)", hasLogo, hasDocRels)
	}
	if docXml == "" {
		t.Fatalf("word/document.xml not found in docx")
	}
	var v interface{}
	if err := xml.Unmarshal([]byte(docXml), &v); err != nil {
		t.Fatalf("word/document.xml is not valid XML: %v", err)
	}
	for _, mustContain := range []string{"FORMULIR CHECK-IN TAMU", "Siti Rahma", "3201123456780001", "Extra pillow", "Rp1.000.000", "Rina"} {
		if !strings.Contains(docXml, mustContain) {
			t.Errorf("expected document.xml to contain %q", mustContain)
		}
	}
}

func TestStoreSavesOrganizationCityPostalCodeAndCardWithAutofillGuest(t *testing.T) {
	resRepo := newMockReservationRepo()
	guestId := "guest-hansen"
	resRepo.guests[guestId] = &guest.Guest{
		Id:        guestId,
		FirstName: "Hansen",
		LastName:  "Jonatan",
		Email:     "hansenjonatann@gmail.com",
		Phone:     "+6289502630300",
	}
	roomId := "room-1"
	room := &rooms.Room{
		Id:       roomId,
		Name:     "Connecting Room",
		Price:    700000,
		Capacity: 2,
		Status:   rooms.RoomStatusActive,
	}
	roomRepo := &mockRoomRepo{rooms: map[string]*rooms.Room{roomId: room}}
	resRepo.availRooms = []rooms.Room{*room}

	svc := NewReservationService(resRepo, roomRepo, nil, nil)
	created, err := svc.Store(&dto.CreateReservationRequest{
		CheckInDate:      "2026-12-10",
		CheckOutDate:     "2026-12-12",
		GuestId:          &guestId,
		FirstName:        "Hansen",
		LastName:         "Jonatan",
		Email:            "hansenjonatann@gmail.com",
		Phone:            "+6289502630300",
		Company:          "PT Citra Masco",
		City:             "Batam",
		Address:          "Nagoya Street",
		Country:          "Indonesia",
		ZipCode:          "29432",
		CardType:         "Visa",
		CardNumberMasked: "4111-2222-3333-1111",
		Rooms:            []dto.ReservationRoomInput{{RoomId: roomId, Adults: 2}},
	}, "staff-1")
	if err != nil {
		t.Fatalf("Store failed: %v", err)
	}

	if created.Organization != "PT Citra Masco" || created.City != "Batam" || created.PostalCode != "29432" || created.CardNumberMasked != "XXXX-XXXX-XXXX-1111" {
		t.Errorf("expected fields saved on reservation, got org=%q city=%q postal=%q card=%q",
			created.Organization, created.City, created.PostalCode, created.CardNumberMasked)
	}
	g := resRepo.guests[guestId]
	if g.Organization != "PT Citra Masco" || g.City != "Batam" || g.PostalCode != "29432" {
		t.Errorf("expected guest profile synced with org/city/postal, got org=%q city=%q postal=%q",
			g.Organization, g.City, g.PostalCode)
	}
}

func TestNoAutoGenerateKeyAccessOnNewReservation(t *testing.T) {
	resRepo := newMockReservationRepo()
	resRepo.availUnits = []unit.RoomUnit{
		{Id: "unit-101", RoomId: "room-1", RoomNumber: "101", Status: "available", IsActive: true},
	}
	roomId := "room-1"
	room := &rooms.Room{
		Id:       roomId,
		Name:     "Connecting Room",
		Price:    700000,
		Capacity: 2,
		Status:   rooms.RoomStatusActive,
	}
	roomRepo := &mockRoomRepo{rooms: map[string]*rooms.Room{roomId: room}}
	resRepo.availRooms = []rooms.Room{*room}

	svc := NewReservationService(resRepo, roomRepo, nil, nil)
	created, err := svc.Store(&dto.CreateReservationRequest{
		CheckInDate:  "2026-12-10",
		CheckOutDate: "2026-12-12",
		FirstName:    "Hansen",
		Phone:        "+6289502630300",
		Status:       "confirmed",
		Rooms:        []dto.ReservationRoomInput{{RoomId: roomId, Adults: 2}},
	}, "staff-1")
	if err != nil {
		t.Fatalf("Store failed: %v", err)
	}

	if created.RoomUnitId == nil || *created.RoomUnitId != "unit-101" {
		t.Fatalf("expected auto-assigned unit-101, got %v", created.RoomUnitId)
	}
	if len(created.AccessCredentials) != 0 {
		t.Fatalf("expected 0 auto-generated access credentials on creation, got %d", len(created.AccessCredentials))
	}
	if created.TransactionSummary == nil || created.TransactionSummary.GrandTotal <= 0 {
		t.Errorf("expected populated TransactionSummary, got %+v", created.TransactionSummary)
	}
}

func TestPrintCheckInDocxRightAfterBookingPopulatesAllFields(t *testing.T) {
	resRepo := newMockReservationRepo()
	unit101 := unit.RoomUnit{Id: "unit-101", RoomId: "room-conn", RoomNumber: "101", Status: "available", IsActive: true}
	resRepo.availUnits = []unit.RoomUnit{unit101}

	roomId := "room-conn"
	room := &rooms.Room{
		Id:       roomId,
		Name:     "Connecting Room",
		Price:    700000,
		Capacity: 2,
		Status:   rooms.RoomStatusActive,
	}
	roomRepo := &mockRoomRepo{rooms: map[string]*rooms.Room{roomId: room}}
	resRepo.availRooms = []rooms.Room{*room}

	svc := NewReservationService(resRepo, roomRepo, nil, nil)
	arrival := "14:00 - 16:00"
	created, err := svc.Store(&dto.CreateReservationRequest{
		CheckInDate:          "2026-12-07",
		CheckOutDate:         "2026-12-09",
		Title:                "Mr.",
		FirstName:            "Hansen",
		LastName:             "Jonatan",
		Email:                "hansenjonatann@gmail.com",
		Phone:                "+6289502630300",
		Organization:         "PT Citra",
		City:                 "Batam",
		Address:              "Nagoya Street",
		Country:              "Indonesia",
		IdentityNumber:       "56432156121",
		Status:               "confirmed",
		CardType:             "Visa",
		CardNumber:           "4111222233331111",
		BookingSource:        "Direct / Walk-in",
		EstimatedArrivalTime: &arrival,
		Notes:                "Late check-out if possible",
		Rooms:                []dto.ReservationRoomInput{{RoomId: roomId, Adults: 2, Children: 0}},
	}, "staff-1")
	if err != nil {
		t.Fatalf("Store failed: %v", err)
	}

	// Simulate GORM Preload("Room") & Preload("RoomUnit") on GetById
	resRepo.reservations[created.Id].Room = *room
	resRepo.reservations[created.Id].RoomUnit = &unit101

	docxBytes, _, err := svc.GenerateCheckInDocx(created.Id)
	if err != nil {
		t.Fatalf("GenerateCheckInDocx failed: %v", err)
	}

	zr, err := zip.NewReader(bytes.NewReader(docxBytes), int64(len(docxBytes)))
	if err != nil {
		t.Fatalf("invalid docx zip: %v", err)
	}
	var docXml string
	for _, f := range zr.File {
		if f.Name == "word/document.xml" {
			rc, err := f.Open()
			if err != nil {
				t.Fatalf("failed opening document.xml: %v", err)
			}
			b, _ := io.ReadAll(rc)
			_ = rc.Close()
			docXml = string(b)
		}
	}

	var v interface{}
	if err := xml.Unmarshal([]byte(docXml), &v); err != nil {
		t.Fatalf("word/document.xml invalid XML: %v", err)
	}

	expectedValues := []string{
		"Hansen Jonatan",
		"hansenjonatann@gmail.com",
		"+6289502630300",
		"Nagoya Street",
		"Batam / Indonesia",
		"56432156121",
		"PT Citra",
		created.Code,
		"07-12-2026 14:00 - 16:00",
		"09-12-2026",
		"12:00",
		"Connecting Room",
		"101",
		"1.554.000", // 2 * 700,000 + 11% tax = 1,554,000
		"1111",
		"Late check-out if possible",
	}
	for _, exp := range expectedValues {
		if !strings.Contains(docXml, exp) {
			t.Errorf("expected document.xml to contain %q", exp)
		}
	}
}

func TestRoomFieldsFallbackOnStore(t *testing.T) {
	resRepo := newMockReservationRepo()
	resRepo.availUnits = []unit.RoomUnit{
		{Id: "unit-201", RoomId: "room-1", RoomNumber: "201", Status: "available", IsActive: true},
	}

	defaultRateId := "rate-default"
	resRepo.roomRates[defaultRateId] = &rate.RoomRate{
		Id:       defaultRateId,
		Name:     "Standard Room Rate",
		BaseRate: 700000,
	}

	roomId := "room-1"
	room := &rooms.Room{
		Id:         roomId,
		Name:       "Connecting Room",
		Price:      700000,
		RoomRateId: &defaultRateId,
		Capacity:   2,
		Status:     rooms.RoomStatusActive,
	}

	offerCode := "PROMO10"
	roomRepo := &mockRoomRepo{
		rooms: map[string]*rooms.Room{roomId: room},
		offers: map[string]*offer.Offer{
			offerCode: {
				Id:            "offer-1",
				Code:          offerCode,
				DiscountType:  "percentage",
				DiscountValue: 10,
				IsActive:      true,
			},
		},
	}
	resRepo.availRooms = []rooms.Room{*room}

	svc := NewReservationService(resRepo, roomRepo, nil, nil)
	created, err := svc.Store(&dto.CreateReservationRequest{
		CheckInDate:  "2026-12-10",
		CheckOutDate: "2026-12-12",
		FirstName:    "Hansen",
		Phone:        "+6289502630300",
		OfferCode:    &offerCode,
		Rooms: []dto.ReservationRoomInput{
			{RoomId: roomId, Adults: 2},
		},
	}, "staff-1")
	if err != nil {
		t.Fatalf("Store failed: %v", err)
	}

	if len(created.Rooms) != 1 {
		t.Fatalf("expected 1 reservation room, got %d", len(created.Rooms))
	}
	rm := created.Rooms[0]
	if rm.RoomRateId == nil || *rm.RoomRateId != defaultRateId {
		t.Errorf("expected reservation_rooms[0].RoomRateId = %q, got %v", defaultRateId, rm.RoomRateId)
	}
	if rm.RoomUnitId == nil || *rm.RoomUnitId != "unit-201" {
		t.Errorf("expected reservation_rooms[0].RoomUnitId = %q, got %v", "unit-201", rm.RoomUnitId)
	}
	if rm.OfferCode == nil || *rm.OfferCode != offerCode {
		t.Errorf("expected reservation_rooms[0].OfferCode = %q, got %v", offerCode, rm.OfferCode)
	}
}

func TestReservationCheckInCheckOutDirtyRoomBlockFlow(t *testing.T) {
	resRepo := newMockReservationRepo()
	unitId := "unit-101"
	unit101 := &unit.RoomUnit{
		Id:         unitId,
		RoomId:     "room-std",
		RoomNumber: "101",
		Status:     unit.StatusVacantClean,
		IsActive:   true,
	}
	resRepo.roomUnits[unitId] = unit101
	resRepo.availUnits = []unit.RoomUnit{*unit101}

	room := &rooms.Room{
		Id:       "room-std",
		Name:     "Standard Room",
		Price:    500000,
		Capacity: 2,
		Status:   rooms.RoomStatusActive,
	}
	roomRepo := &mockRoomRepo{rooms: map[string]*rooms.Room{room.Id: room}}
	resRepo.availRooms = []rooms.Room{*room}

	svc := NewReservationService(resRepo, roomRepo, nil, nil)

	// 1. Customer 1 books & checks in (1 Jan 08:00) -> checked-in, Room 101 becomes Occupied
	res1, err := svc.Store(&dto.CreateReservationRequest{
		CheckInDate:  "2026-01-01",
		CheckOutDate: "2026-01-03",
		FirstName:    "Customer 1",
		Phone:        "0811111111",
		Status:       "confirmed",
		Rooms:        []dto.ReservationRoomInput{{RoomId: room.Id, RoomUnitId: &unitId, Adults: 1}},
	}, "desk-1")
	if err != nil {
		t.Fatalf("Customer 1 Store failed: %v", err)
	}

	checkedIn1, err := svc.CheckInWithForm(res1.Id, "desk-1", nil)
	if err != nil {
		t.Fatalf("Customer 1 CheckIn failed: %v", err)
	}
	if checkedIn1.Status != ReservationStatusCheckedIn {
		t.Fatalf("expected Customer 1 status 'checked-in', got %q", checkedIn1.Status)
	}
	if unit101.Status != unit.StatusOccupied {
		t.Fatalf("expected Room 101 status 'occupied', got %q", unit101.Status)
	}

	// 2. Customer 1 checks out (3 Jan 10:00) -> checked-out, Room 101 becomes Dirty
	if err := svc.CheckOutWithDetails(res1.Id, "desk-1", nil); err != nil {
		t.Fatalf("Customer 1 CheckOut failed: %v", err)
	}
	if resRepo.reservations[res1.Id].Status != ReservationStatusCheckedOut {
		t.Fatalf("expected Customer 1 status 'checked-out', got %q", resRepo.reservations[res1.Id].Status)
	}
	if unit101.Status != unit.StatusDirty {
		t.Fatalf("expected Room 101 status 'dirty' after checkout, got %q", unit101.Status)
	}

	// 3. Customer 2 tries to check in (4 Jan 08:00) while Room 101 is Dirty -> MUST be rejected
	res2, err := svc.Store(&dto.CreateReservationRequest{
		CheckInDate:  "2026-01-04",
		CheckOutDate: "2026-01-06",
		FirstName:    "Customer 2",
		Phone:        "0822222222",
		Status:       "confirmed",
		Rooms:        []dto.ReservationRoomInput{{RoomId: room.Id, RoomUnitId: &unitId, Adults: 1}},
	}, "desk-1")
	if err != nil {
		t.Fatalf("Customer 2 Store failed: %v", err)
	}

	_, err = svc.CheckInWithForm(res2.Id, "desk-1", nil)
	if err == nil || !strings.Contains(strings.ToLower(err.Error()), "dirty") {
		t.Fatalf("expected dirty room check-in block error for Customer 2, got: %v", err)
	}

	// Also block immediate checked-in creation when assigned unit is dirty
	_, err = svc.Store(&dto.CreateReservationRequest{
		CheckInDate:  "2026-01-04",
		CheckOutDate: "2026-01-06",
		FirstName:    "Customer 2 Walk-In",
		Phone:        "0833333333",
		Status:       "checked-in",
		Rooms:        []dto.ReservationRoomInput{{RoomId: room.Id, RoomUnitId: &unitId, Adults: 1}},
	}, "desk-1")
	if err == nil || !strings.Contains(strings.ToLower(err.Error()), "dirty") {
		t.Fatalf("expected Store with checked-in status on dirty unit to fail, got: %v", err)
	}

	// 4. HK cleans Room 101 -> status becomes Vacant Clean -> Customer 2 can now check in
	unit101.Status = unit.StatusVacantClean
	checkedIn2, err := svc.CheckInWithForm(res2.Id, "desk-1", nil)
	if err != nil {
		t.Fatalf("Customer 2 CheckIn after Vacant Clean failed: %v", err)
	}
	if checkedIn2.Status != ReservationStatusCheckedIn {
		t.Fatalf("expected Customer 2 status 'checked-in', got %q", checkedIn2.Status)
	}
	if unit101.Status != unit.StatusOccupied {
		t.Fatalf("expected Room 101 status 'occupied' after Customer 2 check-in, got %q", unit101.Status)
	}
}

func TestScreenshotCreateReservationFlow(t *testing.T) {
	resRepo := newMockReservationRepo()
	roomRepo := &mockRoomRepo{
		rooms:  make(map[string]*rooms.Room),
		offers: make(map[string]*offer.Offer),
	}

	rateId := "rate-conn-1"
	unit101Id := "unit-101"
	room := rooms.Room{
		Id:         "room-conn-1",
		Name:       "Connecting Room",
		Price:      700000,
		RoomRateId: &rateId,
		Capacity:   2,
		Status:     rooms.RoomStatusActive,
	}
	roomRepo.rooms[room.Id] = &room
	resRepo.roomRates[rateId] = &rate.RoomRate{
		Id:       rateId,
		Name:     "Rate 1",
		BaseRate: 700000,
		IsActive: true,
	}
	resRepo.availRooms = []rooms.Room{room}

	unit101 := unit.RoomUnit{
		Id:         unit101Id,
		RoomId:     room.Id,
		RoomNumber: "101",
		Status:     unit.StatusVacantClean,
		IsActive:   true,
	}
	resRepo.roomUnits[unit101Id] = &unit101
	resRepo.availUnits = []unit.RoomUnit{unit101}

	resRepo.identityTypes["id-ktp"] = &guest.IdentityType{Id: "id-ktp", Name: "KTP"}
	resRepo.inclusions["inc-bfast"] = &Inclusion{
		Id:       "inc-bfast",
		Name:     "Breakfast Buffet",
		Price:    150000,
		Unit:     "per_night",
		IsActive: true,
	}

	svc := NewReservationService(resRepo, roomRepo, nil, nil)

	// 1. Check quote with MM/DD/YYYY dates, inclusion, and credit card surcharge
	incId := "inc-bfast"
	quote, err := svc.CalculateQuote(&dto.CalculateQuoteRequest{
		CheckInDate:         "12/22/2026",
		CheckOutDate:        "12/24/2026",
		CreditCardSurcharge: 25000,
		Rooms: []dto.ReservationRoomInput{
			{
				RoomId:     room.Id,
				RoomUnitId: &unit101Id,
				Adults:     2,
			},
		},
		Inclusions: []dto.ReservationExtraInput{
			{
				InclusionId: &incId,
				Name:        "Breakfast Buffet",
				Category:    "inclusion",
				Quantity:    2,
				UnitPrice:   150000,
			},
		},
	})
	if err != nil {
		t.Fatalf("CalculateQuote failed: %v", err)
	}
	if quote.TotalNight != 2 {
		t.Fatalf("expected 2 nights, got %d", quote.TotalNight)
	}
	if quote.RoomTotal != 1400000 {
		t.Fatalf("expected room total 1400000, got %.0f", quote.RoomTotal)
	}
	if quote.InclusionsTotal != 300000 {
		t.Fatalf("expected inclusions total 300000, got %.0f", quote.InclusionsTotal)
	}
	if quote.ExtrasTotal != 300000 {
		t.Fatalf("expected extras total 300000, got %.0f", quote.ExtrasTotal)
	}

	// 2. Create reservation using screenshot Create Reservation modal fields
	surcharge := 25000.0
	keepRates := true
	checkInTime := "02:00 PM"
	req := &dto.CreateReservationRequest{
		CheckInDate:         "12/22/2026",
		CheckOutDate:        "12/24/2026",
		BookingStatus:       "Confirmed",
		KeepCurrentRates:    &keepRates,
		FirstName:           "Hansen",
		LastName:            "Jonatan",
		Email:               "hansenjonatann@gmail.com",
		Phone:               "+6289502630300",
		Organization:        "Citramasco",
		Country:             "Indonesia",
		Address:             "Nagoya Street",
		City:                "Batam",
		PostalCode:          "29444",
		IdDocumentType:      "KTP",
		IdDocumentNumber:    "56432156121",
		PaymentType:         "Credit Card",
		CardNumber:          "4111 2222 3333 1111",
		CreditCardSurcharge: &surcharge,
		CheckInTime:         &checkInTime,
		ReservationSource:   "Personal",
		GuestComments:       "High floor preferred",
		Rooms: []dto.ReservationRoomInput{
			{
				RoomId:     room.Id,
				RoomUnitId: &unit101Id,
				Adults:     2,
				RatePlan:   "Standard rate",
			},
		},
		Inclusions: []dto.ReservationExtraInput{
			{
				InclusionId: &incId,
				Name:        "Breakfast Buffet",
				Category:    "inclusion",
				Quantity:    2,
				UnitPrice:   150000,
			},
		},
		Payments: []dto.CreateReservationPaymentRequest{
			{
				Amount:        500000,
				PaymentType:   "deposit",
				PaymentMethod: "credit_card",
			},
		},
	}

	created, err := svc.Store(req, "desk-1")
	if err != nil {
		t.Fatalf("Store failed: %v", err)
	}

	if created.Status != ReservationStatusConfirmed {
		t.Fatalf("expected status 'confirmed', got %q", created.Status)
	}
	if created.CardType != "Visa" {
		t.Fatalf("expected auto-detected CardType 'Visa', got %q", created.CardType)
	}
	if created.CardNumberMasked != "XXXX-XXXX-XXXX-1111" {
		t.Fatalf("expected masked card 'XXXX-XXXX-XXXX-1111', got %q", created.CardNumberMasked)
	}
	if created.PaymentType != "Credit Card" {
		t.Fatalf("expected PaymentType 'Credit Card', got %q", created.PaymentType)
	}
	if created.BookingSource != "Personal" {
		t.Fatalf("expected BookingSource 'Personal', got %q", created.BookingSource)
	}
	if created.SpecialRequests != "High floor preferred" {
		t.Fatalf("expected SpecialRequests from GuestComments, got %q", created.SpecialRequests)
	}
	if created.EstimatedArrivalTime == nil || *created.EstimatedArrivalTime != "02:00 PM" {
		t.Fatalf("expected EstimatedArrivalTime '02:00 PM', got %v", created.EstimatedArrivalTime)
	}
	if created.IdentityTypeId == nil || *created.IdentityTypeId != "id-ktp" {
		t.Fatalf("expected resolved IdentityTypeId 'id-ktp', got %v", created.IdentityTypeId)
	}
	if created.IdentityNumber != "56432156121" {
		t.Fatalf("expected IdentityNumber '56432156121', got %q", created.IdentityNumber)
	}
	if len(created.Inclusions) != 1 || created.Inclusions[0].Name != "Breakfast Buffet" {
		t.Fatalf("expected 1 persisted inclusion synced to created.Inclusions, got %+v", created.Inclusions)
	}
	if len(created.Payments) != 1 || created.Payments[0].Amount != 500000 {
		t.Fatalf("expected 1 persisted payment of 500000, got %+v", created.Payments)
	}
	if created.TransactionSummary == nil || created.TransactionSummary.InclusionsTotal != 300000 {
		t.Fatalf("expected TransactionSummary.InclusionsTotal = 300000, got %+v", created.TransactionSummary)
	}
}

func TestValidateOfferAndInclusionsFlow(t *testing.T) {
	resRepo := newMockReservationRepo()
	roomRepo := &mockRoomRepo{
		rooms:  make(map[string]*rooms.Room),
		offers: make(map[string]*offer.Offer),
	}

	roomId := "room-promo-1"
	room := rooms.Room{
		Id:       roomId,
		Name:     "Deluxe",
		Price:    1000000,
		Capacity: 2,
		Status:   rooms.RoomStatusActive,
	}
	roomRepo.rooms[roomId] = &room

	roomRepo.offers["WELCOME10"] = &offer.Offer{
		Id:            "offer-1",
		Code:          "WELCOME10",
		Title:         "Welcome 10%",
		DiscountType:  "percentage",
		DiscountValue: 10,
		IsActive:      true,
	}

	svc := NewReservationService(resRepo, roomRepo, nil, nil)

	// 1. Inclusions CRUD (zero seeding — starts empty)
	initialList, err := svc.ListInclusions(false)
	if err != nil {
		t.Fatalf("ListInclusions failed: %v", err)
	}
	if len(initialList) != 0 {
		t.Fatalf("expected empty unseeded inclusions catalog, got %d items", len(initialList))
	}

	createdInc, err := svc.CreateInclusion(&dto.CreateInclusionRequest{
		Name:  "Airport Transfer",
		Price: 250000,
		Unit:  "per_booking",
	})
	if err != nil {
		t.Fatalf("CreateInclusion failed: %v", err)
	}
	if createdInc.Name != "Airport Transfer" || !createdInc.IsActive {
		t.Fatalf("unexpected created inclusion: %+v", createdInc)
	}

	// 2. Validate offer code
	resp, err := svc.ValidateOfferCode(&dto.ValidateOfferRequest{
		Code:         "WELCOME10",
		CheckInDate:  "12/22/2026",
		CheckOutDate: "12/24/2026",
		RoomTotal:    2000000,
	})
	if err != nil {
		t.Fatalf("ValidateOfferCode failed: %v", err)
	}
	if !resp.Valid || resp.DiscountAmount != 200000 {
		t.Fatalf("expected valid offer with 200000 discount on 2 nights, got %+v", resp)
	}

	// 3. Invalid offer code
	invalidResp, err := svc.ValidateOfferCode(&dto.ValidateOfferRequest{
		Code:         "INVALID99",
		CheckInDate:  "12/22/2026",
		CheckOutDate: "12/24/2026",
		RoomTotal:    2000000,
	})
	if err != nil {
		t.Fatalf("ValidateOfferCode unexpected err: %v", err)
	}
	if invalidResp.Valid {
		t.Fatalf("expected Valid=false for invalid promo code, got %+v", invalidResp)
	}

	// 4. Form options
	opts, err := svc.GetFormOptions("12/22/2026", "12/24/2026")
	if err != nil {
		t.Fatalf("GetFormOptions failed: %v", err)
	}
	if len(opts.Inclusions) != 1 || len(opts.PaymentTypes) == 0 || len(opts.CardBrands) == 0 {
		t.Fatalf("unexpected form options: %+v", opts)
	}

	// 5. ValidateOfferCode resolves RoomTotal automatically from RoomId when RoomTotal == 0
	autoOfferResp, err := svc.ValidateOfferCode(&dto.ValidateOfferRequest{
		Code:         "WELCOME10",
		RoomId:       roomId,
		CheckInDate:  "12/22/2026",
		CheckOutDate: "12/24/2026",
	})
	if err != nil {
		t.Fatalf("ValidateOfferCode with RoomId failed: %v", err)
	}
	if !autoOfferResp.Valid || autoOfferResp.DiscountAmount != 200000 {
		t.Fatalf("expected 200000 discount via RoomId lookup, got %+v", autoOfferResp)
	}
}

func TestModalFlowInclusionsByIdPercentDiscountUnallocatedAndPrimaryGuest(t *testing.T) {
	resRepo := newMockReservationRepo()
	rateId := "rate-conn-1"
	unit101Id := "unit-101"
	room := rooms.Room{
		Id:         "room-conn-1",
		Name:       "Connecting Room",
		Price:      700000,
		RoomRateId: &rateId,
		Capacity:   2,
		Status:     rooms.RoomStatusActive,
	}
	roomRepo := &mockRoomRepo{rooms: map[string]*rooms.Room{room.Id: &room}}
	resRepo.roomRates[rateId] = &rate.RoomRate{Id: rateId, Name: "Rate 1", BaseRate: 700000, IsActive: true}
	resRepo.availRooms = []rooms.Room{room}
	resRepo.roomUnits[unit101Id] = &unit.RoomUnit{Id: unit101Id, RoomId: room.Id, RoomNumber: "101", Status: unit.StatusVacantClean, IsActive: true}
	resRepo.availUnits = []unit.RoomUnit{*resRepo.roomUnits[unit101Id]}

	incId := "inc-breakfast"
	resRepo.inclusions[incId] = &Inclusion{
		Id:       incId,
		Name:     "Breakfast Buffet",
		Category: "dining",
		Price:    150000,
		Unit:     "per_night",
		IsActive: true,
	}

	svc := NewReservationService(resRepo, roomRepo, nil, nil)

	// 1. Quote with inclusion_id only + 10% room discount
	quote, err := svc.CalculateQuote(&dto.CalculateQuoteRequest{
		CheckInDate:  "12/22/2026",
		CheckOutDate: "12/24/2026",
		Rooms: []dto.ReservationRoomInput{{
			RoomId:       room.Id,
			Adults:       2,
			Discount:     10,
			DiscountType: "%",
		}},
		Inclusions: []dto.ReservationExtraInput{{
			InclusionId: &incId,
		}},
	})
	if err != nil {
		t.Fatalf("CalculateQuote failed: %v", err)
	}
	if quote.DiscountTotal != 140000 {
		t.Fatalf("expected 10%% room discount = 140000, got %.0f", quote.DiscountTotal)
	}
	if quote.InclusionsTotal != 300000 {
		t.Fatalf("expected auto-resolved per_night inclusion total = 300000, got %.0f", quote.InclusionsTotal)
	}

	// 2. Store with Unallocated=true, % discount, bare inclusion_id, and primary contact
	created, err := svc.Store(&dto.CreateReservationRequest{
		CheckInDate:   "12/22/2026",
		CheckOutDate:  "12/24/2026",
		BookingStatus: "Confirmed",
		FirstName:     "Hansen",
		LastName:      "Jonatan",
		Phone:         "+6289502630300",
		Rooms: []dto.ReservationRoomInput{{
			RoomId:       room.Id,
			Adults:       2,
			Discount:     10,
			DiscountType: "percentage",
			Unallocated:  true,
		}},
		Inclusions: []dto.ReservationExtraInput{{
			InclusionId: &incId,
		}},
	}, "desk-1")
	if err != nil {
		t.Fatalf("Store failed: %v", err)
	}
	if created.RoomUnitId != nil || (len(created.Rooms) > 0 && created.Rooms[0].RoomUnitId != nil) {
		t.Fatalf("expected unallocated booking to keep RoomUnitId nil")
	}
	if created.DiscountAmount != 140000 {
		t.Fatalf("expected persisted DiscountAmount 140000, got %.0f", created.DiscountAmount)
	}
	if len(created.Inclusions) != 1 || created.Inclusions[0].Name != "Breakfast Buffet" || created.Inclusions[0].TotalPrice != 300000 {
		t.Fatalf("expected auto-hydrated inclusion, got %+v", created.Inclusions)
	}
	if len(created.Guests) != 1 || !created.Guests[0].IsPrimary || created.Guests[0].FirstName != "Hansen" {
		t.Fatalf("expected primary contact synced to Guests tab row, got %+v", created.Guests)
	}
}
