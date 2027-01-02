package reservation

import (
	"citramascoweb-backend/internal/dto"
	"citramascoweb-backend/internal/modules/crm/guest"
	"citramascoweb-backend/internal/testutil"
	"database/sql/driver"
	"errors"
	"testing"
	"time"
)

func newStubReservationRepo(t *testing.T) (ReservationRepositoryInterface, *reservationRepo, *testutil.StubState) {
	t.Helper()
	db, state, err := testutil.NewStubDB()
	if err != nil {
		t.Fatalf("NewStubDB failed: %v", err)
	}
	iface := NewReservationRepository(db)
	return iface, iface.(*reservationRepo), state
}

func TestRepositoryHelpersAndQueries(t *testing.T) {
	repo, raw, state := newStubReservationRepo(t)
	now := time.Now()
	ci := dto.CustomDate(now)
	co := dto.CustomDate(now.Add(48 * time.Hour))
	unitID := "unit-1"
	guestID := "guest-1"

	// populateTransactionSummary
	populateTransactionSummary(nil)
	sample := &Reservation{
		TotalPrice: 1000000, Deposit: 250000, Price: 500000, TotalNight: 2,
		Extras: []ReservationExtra{{Id: "ex-1", Name: "Breakfast"}},
	}
	populateTransactionSummary(sample)
	if sample.TransactionSummary == nil || sample.TransactionSummary.GrandTotal != 1000000 || sample.TransactionSummary.BalanceDue != 750000 {
		t.Fatalf("unexpected TransactionSummary: %+v", sample.TransactionSummary)
	}

	// buildUnifiedPaymentRecord
	u1 := buildUnifiedPaymentRecord(sample, ReservationPayment{ReservationId: "r1", Amount: 1000000, Status: "pending"}, "PAY-1")
	if u1.Status != "pending" {
		t.Fatalf("expected pending unified payment status, got %s", u1.Status)
	}
	u2 := buildUnifiedPaymentRecord(&Reservation{Id: "r1", TotalAmount: 1000000}, ReservationPayment{Amount: 200000, Status: "refunded"}, "PAY-2")
	if u2.Status != "refunded" {
		t.Fatalf("expected refunded unified payment status, got %s", u2.Status)
	}

	// activeBlockingStatuses & isCheckInTodayOrPastWIB
	if len(activeBlockingStatuses()) != 4 {
		t.Fatalf("expected 4 blocking statuses")
	}
	if !isCheckInTodayOrPastWIB(time.Time{}) || !isCheckInTodayOrPastWIB(now) {
		t.Fatalf("expected zero/now to be today or past WIB")
	}
	if isCheckInTodayOrPastWIB(now.Add(72 * time.Hour)) {
		t.Fatalf("expected +72h to be future WIB")
	}

	// GetAll & GetById
	state.QueueResult([]string{"id", "status", "total_price"}, [][]driver.Value{{"res-1", "pending", int64(500000)}})
	if list, err := repo.GetAll(); err != nil || len(list) != 1 {
		t.Fatalf("GetAll got %d err=%v", len(list), err)
	}
	state.QueueResult([]string{"id", "status", "total_price"}, [][]driver.Value{{"res-1", "pending", int64(500000)}})
	if _, err := repo.GetById("res-1"); err != nil {
		t.Fatalf("GetById failed: %v", err)
	}
	state.SetError(errors.New("db err"))
	if _, err := repo.GetAll(); err == nil {
		t.Error("GetAll expected error")
	}
	if _, err := repo.GetById("res-1"); err == nil {
		t.Error("GetById expected error")
	}
	state.Reset()

	// GetCurrentByRoomUnitId & GetCurrentByRoomNumber
	if _, err := repo.GetCurrentByRoomUnitId(""); err == nil {
		t.Error("GetCurrentByRoomUnitId empty expected error")
	}
	if _, err := repo.GetCurrentByRoomNumber(""); err == nil {
		t.Error("GetCurrentByRoomNumber empty expected error")
	}
	state.QueueResult([]string{"id"}, [][]driver.Value{{"unit-1"}})
	state.QueueResult([]string{"id", "status"}, [][]driver.Value{{"res-1", "checked-in"}})
	if _, err := repo.GetCurrentByRoomNumber("101"); err != nil {
		t.Fatalf("GetCurrentByRoomNumber failed: %v", err)
	}
	state.SetResult([]string{"id"}, nil)
	if _, err := repo.GetCurrentByRoomNumber("999"); err == nil {
		t.Error("GetCurrentByRoomNumber not found expected error")
	}
	state.Reset()

	// GetByStatus
	state.QueueResult([]string{"id", "status"}, [][]driver.Value{{"res-1", "confirmed"}})
	if list, err := repo.GetByStatus("confirmed"); err != nil || len(list) != 1 {
		t.Fatalf("GetByStatus got %d err=%v", len(list), err)
	}
	state.SetError(errors.New("db err"))
	if _, err := repo.GetByStatus("confirmed"); err == nil {
		t.Error("GetByStatus expected error")
	}
	state.Reset()

	// GetByMemberId (member lookup matches guest_id/email as well as direct member_id)
	state.QueueResult([]string{"id", "guest_id", "email"}, [][]driver.Value{{"mem-1", "guest-1", "nadiya@example.com"}})
	state.QueueResult([]string{"id", "member_id", "status"}, [][]driver.Value{{"res-1", "mem-1", "confirmed"}})
	if list, err := repo.GetByMemberId("mem-1"); err != nil || len(list) != 1 {
		t.Fatalf("GetByMemberId got %d err=%v", len(list), err)
	}
	state.Reset()
	if list, err := repo.GetByMemberId("   "); err != nil || len(list) != 0 {
		t.Fatalf("GetByMemberId empty expected (0, nil), got (%d, %v)", len(list), err)
	}
	state.Reset()

	// FindMemberIdByGuestOrEmail
	state.QueueResult([]string{"id"}, [][]driver.Value{{"mem-1"}})
	if found, err := repo.FindMemberIdByGuestOrEmail(&guestID, "nadiya@example.com"); err != nil || found == nil || *found != "mem-1" {
		t.Fatalf("FindMemberIdByGuestOrEmail got (%v, %v), want mem-1", found, err)
	}
	state.Reset()
	if found, err := repo.FindMemberIdByGuestOrEmail(nil, "  "); err != nil || found != nil {
		t.Fatalf("FindMemberIdByGuestOrEmail empty expected (nil, nil), got (%v, %v)", found, err)
	}
	state.Reset()

	// Create, Update, Replace*, Delete
	res := &Reservation{
		Id: "res-1", Code: "123456", RoomId: "room-1", RoomUnitId: &unitID, GuestId: &guestID,
		CheckinDate: &ci, CheckoutDate: &co, Status: ReservationStatusConfirmed,
		Rooms:    []ReservationRoom{{Id: "rr-1", RoomId: "room-1", RoomUnitId: &unitID, Guests: []ReservationGuest{{Id: "rg-1", FirstName: "A"}}}},
		Guests:   []ReservationGuest{{Id: "rg-2", FirstName: "B"}},
		Extras:   []ReservationExtra{{Id: "ex-1", Name: "Extra"}},
		Payments: []ReservationPayment{{Id: "pay-1", Amount: 100000}},
	}
	state.SetResult([]string{"id", "status"}, [][]driver.Value{{"unit-1", "vc"}})
	if err := repo.Create(res); err != nil {
		t.Fatalf("Create failed: %v", err)
	}
	if err := repo.Update(res, "res-1"); err != nil {
		t.Fatalf("Update failed: %v", err)
	}
	if err := repo.ReplaceRooms("res-1", res.Rooms); err != nil {
		t.Fatalf("ReplaceRooms failed: %v", err)
	}
	if err := repo.ReplaceGuests("res-1", res.Guests); err != nil {
		t.Fatalf("ReplaceGuests failed: %v", err)
	}
	if err := repo.ReplaceExtras("res-1", res.Extras); err != nil {
		t.Fatalf("ReplaceExtras failed: %v", err)
	}
	if err := repo.Delete("res-1"); err != nil {
		t.Fatalf("Delete failed: %v", err)
	}

	// Approve, Cancel, Reject
	state.Reset()
	state.QueueResult([]string{"id", "room_id", "room_unit_id", "status"}, [][]driver.Value{{"res-1", "room-1", "unit-1", "pending"}})
	if err := repo.ApproveReservation("res-1"); err != nil {
		t.Fatalf("ApproveReservation failed: %v", err)
	}
	state.QueueResult([]string{"id", "room_id", "room_unit_id", "status"}, [][]driver.Value{{"res-1", "room-1", "unit-1", "pending"}})
	if err := repo.CancelReservation("res-1"); err != nil {
		t.Fatalf("CancelReservation failed: %v", err)
	}
	state.QueueResult([]string{"id", "room_id", "room_unit_id", "status"}, [][]driver.Value{{"res-1", "room-1", "unit-1", "pending"}})
	if err := repo.RejectReservation("res-1"); err != nil {
		t.Fatalf("RejectReservation failed: %v", err)
	}

	// CheckAvailability, GetRoomUnitById, GetAvailableRoomUnits, GetAllRoomUnitsWithStatus, IsRoomUnitAvailable
	state.Reset()
	state.QueueResult([]string{"id", "name", "status"}, [][]driver.Value{{"room-1", "Deluxe", "active"}})
	if _, err := repo.CheckAvailability(now, now.Add(24*time.Hour)); err != nil {
		t.Fatalf("CheckAvailability failed: %v", err)
	}
	state.QueueResult([]string{"id", "room_number", "is_active", "status"}, [][]driver.Value{{"unit-1", "101", true, "vc"}})
	if _, err := repo.GetRoomUnitById("unit-1"); err != nil {
		t.Fatalf("GetRoomUnitById failed: %v", err)
	}
	state.QueueResult([]string{"id", "room_number", "is_active", "status"}, [][]driver.Value{{"unit-1", "101", true, "vc"}})
	if _, err := repo.GetAvailableRoomUnits("room-1", now, now.Add(24*time.Hour), "res-x"); err != nil {
		t.Fatalf("GetAvailableRoomUnits failed: %v", err)
	}
	state.QueueResult([]string{"id", "room_number", "is_active", "status"}, [][]driver.Value{{"unit-1", "101", true, "vc"}})
	if _, err := repo.GetAllRoomUnitsWithStatus("room-1", now, now.Add(24*time.Hour), "res-x"); err != nil {
		t.Fatalf("GetAllRoomUnitsWithStatus failed: %v", err)
	}
	if ok, err := repo.IsRoomUnitAvailable("", now, now.Add(24*time.Hour), ""); err != nil || !ok {
		t.Fatalf("IsRoomUnitAvailable empty expected true, got %v err=%v", ok, err)
	}
	state.QueueResult([]string{"id", "room_number", "is_active", "status"}, [][]driver.Value{{"unit-1", "101", true, "vc"}})
	state.QueueResult([]string{"room_unit_id"}, nil)
	state.QueueResult([]string{"room_unit_id"}, nil)
	if ok, err := repo.IsRoomUnitAvailable("unit-1", now, now.Add(24*time.Hour), ""); err != nil || !ok {
		t.Fatalf("IsRoomUnitAvailable happy expected true, got %v err=%v", ok, err)
	}
	if _, err := raw.getBookedUnitIds(now, now.Add(24*time.Hour), "res-1"); err != nil {
		t.Fatalf("getBookedUnitIds failed: %v", err)
	}

	// CheckIn & CheckOut
	state.Reset()
	state.QueueResult([]string{"id", "room_id", "room_unit_id", "status"}, [][]driver.Value{{"res-1", "room-1", "unit-1", "confirmed"}})
	state.QueueResult([]string{"id"}, nil)
	state.QueueResult([]string{"id", "room_number", "is_active", "status"}, [][]driver.Value{{"unit-1", "101", true, "vc"}})
	if err := repo.CheckIn("res-1", "room-1", "staff-1"); err != nil {
		t.Fatalf("CheckIn failed: %v", err)
	}
	state.QueueResult([]string{"id", "room_id", "room_unit_id", "status"}, [][]driver.Value{{"res-1", "room-1", "unit-1", "checked-in"}})
	if err := repo.CheckOut("res-1", "room-1", "staff-1"); err != nil {
		t.Fatalf("CheckOut failed: %v", err)
	}

	// Lookup helpers
	state.SetResult([]string{"id", "name"}, [][]driver.Value{{"id-1", "Sample"}})
	if _, err := repo.GetRoomRateById("rate-1"); err != nil {
		t.Fatalf("GetRoomRateById failed: %v", err)
	}
	if _, err := repo.GetDailyRatesByRoomAndRange("type-1", now, now.Add(24*time.Hour)); err != nil {
		t.Fatalf("GetDailyRatesByRoomAndRange failed: %v", err)
	}
	if _, err := repo.GetGuestById("g-1"); err != nil {
		t.Fatalf("GetGuestById failed: %v", err)
	}
	if _, err := repo.FindGuestByEmailOrPhone("", ""); err == nil {
		t.Error("FindGuestByEmailOrPhone empty expected error")
	}
	if _, err := repo.FindGuestByEmailOrPhone("a@b.com", "123"); err != nil {
		t.Fatalf("FindGuestByEmailOrPhone both failed: %v", err)
	}
	if _, err := repo.FindGuestByEmailOrPhone("", "123"); err != nil {
		t.Fatalf("FindGuestByEmailOrPhone phone failed: %v", err)
	}
	if _, err := repo.FindGuestByEmailOrPhone("a@b.com", ""); err != nil {
		t.Fatalf("FindGuestByEmailOrPhone email failed: %v", err)
	}
	if err := repo.CreateGuestProfile(&guest.Guest{Id: "g-1"}); err != nil {
		t.Fatalf("CreateGuestProfile failed: %v", err)
	}
	if err := repo.UpdateGuestProfile(&guest.Guest{Id: "g-1"}); err != nil {
		t.Fatalf("UpdateGuestProfile failed: %v", err)
	}
	if _, err := repo.GetIdentityTypeByName("  "); err == nil {
		t.Error("GetIdentityTypeByName empty expected error")
	}
	if _, err := repo.GetIdentityTypeByName("KTP"); err != nil {
		t.Fatalf("GetIdentityTypeByName failed: %v", err)
	}
	if opts, err := repo.GetFormOptions(); err != nil || opts == nil {
		t.Fatalf("GetFormOptions failed: %v", err)
	}

	// Inclusions
	inc := &Inclusion{Id: "inc-1", Name: "Breakfast", IsActive: true}
	if _, err := repo.ListInclusions(true); err != nil {
		t.Fatalf("ListInclusions failed: %v", err)
	}
	if _, err := repo.GetInclusionById("inc-1"); err != nil {
		t.Fatalf("GetInclusionById failed: %v", err)
	}
	if err := repo.CreateInclusion(inc); err != nil {
		t.Fatalf("CreateInclusion failed: %v", err)
	}
	if err := repo.UpdateInclusion(inc, "inc-1"); err != nil {
		t.Fatalf("UpdateInclusion failed: %v", err)
	}
	if err := repo.DeleteInclusion("inc-1"); err != nil {
		t.Fatalf("DeleteInclusion failed: %v", err)
	}

	// Extras, Guests, Payments
	if _, err := repo.GetExtrasByReservationId("res-1"); err != nil {
		t.Fatalf("GetExtrasByReservationId failed: %v", err)
	}
	if err := repo.CreateExtra(&ReservationExtra{Id: "ex-1", ReservationId: "res-1"}); err != nil {
		t.Fatalf("CreateExtra failed: %v", err)
	}
	if err := repo.DeleteExtra("ex-1"); err != nil {
		t.Fatalf("DeleteExtra failed: %v", err)
	}
	if _, err := repo.GetGuestsByReservationId("res-1"); err != nil {
		t.Fatalf("GetGuestsByReservationId failed: %v", err)
	}
	if err := repo.CreateReservationGuest(&ReservationGuest{Id: "rg-1", ReservationId: "res-1"}); err != nil {
		t.Fatalf("CreateReservationGuest failed: %v", err)
	}
	if err := repo.DeleteReservationGuest("rg-1"); err != nil {
		t.Fatalf("DeleteReservationGuest failed: %v", err)
	}
	if _, err := repo.GetPaymentsByReservationId("res-1"); err != nil {
		t.Fatalf("GetPaymentsByReservationId failed: %v", err)
	}
	if _, err := repo.GetPaymentById("pay-1"); err != nil {
		t.Fatalf("GetPaymentById failed: %v", err)
	}
	if err := repo.CreatePayment(&ReservationPayment{Id: "pay-1", ReservationId: "res-1", Amount: 100000}); err != nil {
		t.Fatalf("CreatePayment failed: %v", err)
	}
	if err := repo.DeletePayment("pay-1"); err != nil {
		t.Fatalf("DeletePayment failed: %v", err)
	}

	// SmartLock Credentials
	if cred, err := repo.EnsureAccessCredential("", "unit-1", nil, now, now.Add(24*time.Hour)); err != nil || cred != nil {
		t.Fatalf("EnsureAccessCredential empty expected nil, got %v err=%v", cred, err)
	}
	if _, err := repo.EnsureAccessCredential("res-1", "unit-1", &guestID, now, now.Add(24*time.Hour)); err != nil {
		t.Fatalf("EnsureAccessCredential existing failed: %v", err)
	}
	state.SetResult([]string{"id"}, nil)
	if cred, err := repo.EnsureAccessCredential("res-1", "unit-2", &guestID, now, now.Add(24*time.Hour)); err != nil || cred == nil {
		t.Fatalf("EnsureAccessCredential create failed: %v err=%v", cred, err)
	}
	if err := repo.RevokeReservationCredentials(""); err != nil {
		t.Fatalf("RevokeReservationCredentials empty failed: %v", err)
	}
	if err := repo.RevokeReservationCredentials("res-1"); err != nil {
		t.Fatalf("RevokeReservationCredentials failed: %v", err)
	}

	// Logs & Items
	if _, err := repo.GetLogsByReservationId("res-1"); err != nil {
		t.Fatalf("GetLogsByReservationId failed: %v", err)
	}
	if err := repo.CreateLog(&ReservationLog{Id: "log-1", ReservationId: "res-1"}); err != nil {
		t.Fatalf("CreateLog failed: %v", err)
	}
	if err := repo.DeleteLog("log-1"); err != nil {
		t.Fatalf("DeleteLog failed: %v", err)
	}
	if _, err := repo.GetItemsByReservationId("res-1"); err != nil {
		t.Fatalf("GetItemsByReservationId failed: %v", err)
	}
	if err := repo.CreateItem(&ReservationItem{Id: "item-1", ReservationId: "res-1"}); err != nil {
		t.Fatalf("CreateItem failed: %v", err)
	}
	if err := repo.DeleteItem("item-1"); err != nil {
		t.Fatalf("DeleteItem failed: %v", err)
	}
}
