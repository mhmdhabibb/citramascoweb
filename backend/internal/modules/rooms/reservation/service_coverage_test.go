package reservation

import (
	"citramascoweb-backend/internal/dto"
	"citramascoweb-backend/internal/modules/guest"
	"citramascoweb-backend/internal/modules/offer"
	"citramascoweb-backend/internal/modules/rooms"
	"citramascoweb-backend/internal/modules/rooms/unit"
	"errors"
	"testing"
	"time"
)

func TestServicePureHelpers(t *testing.T) {
	if got := firstNonEmpty("", "  ", "hello", "world"); got != "hello" {
		t.Fatalf("firstNonEmpty got %q", got)
	}
	if got := firstNonEmpty("", "  "); got != "" {
		t.Fatalf("firstNonEmpty empty got %q", got)
	}

	empty := "  "
	val := " abc "
	if got := trimNonEmptyPtr(nil, &empty, &val); got == nil || *got != "abc" {
		t.Fatalf("trimNonEmptyPtr got %v", got)
	}
	if got := trimNonEmptyPtr(nil, &empty); got != nil {
		t.Fatalf("trimNonEmptyPtr nil got %v", got)
	}

	vf, vu := accessWindow(time.Date(2026, 12, 10, 0, 0, 0, 0, time.UTC), time.Date(2026, 12, 12, 0, 0, 0, 0, time.UTC))
	if vf.Hour() != 14 || vu.Hour() != 12 {
		t.Fatalf("unexpected accessWindow: %v -> %v", vf, vu)
	}

	if got := maskCardNumber(""); got != "" {
		t.Fatalf("maskCardNumber empty got %q", got)
	}
	if got := maskCardNumber("123"); got != "123" {
		t.Fatalf("maskCardNumber short got %q", got)
	}
	if got := maskCardNumber("4111-2222-3333-4444"); got != "XXXX-XXXX-XXXX-4444" {
		t.Fatalf("maskCardNumber got %q", got)
	}

	cases := map[string]string{
		"":     "",
		"4111": "Visa",
		"3411": "Amex",
		"3511": "JCB",
		"5211": "Mastercard",
		"2225": "Mastercard",
		"9999": "",
	}
	for input, want := range cases {
		if got := detectCardBrand(input); got != want {
			t.Errorf("detectCardBrand(%q) = %q, want %q", input, got, want)
		}
	}

	if h, m, ok := parseArrivalHourMinute("02:30 PM - 03:30 PM"); !ok || h != 14 || m != 30 {
		t.Errorf("parseArrivalHourMinute 12h failed: %d:%d %v", h, m, ok)
	}
	if h, m, ok := parseArrivalHourMinute("09:15"); !ok || h != 9 || m != 15 {
		t.Errorf("parseArrivalHourMinute 24h failed: %d:%d %v", h, m, ok)
	}
	if _, _, ok := parseArrivalHourMinute(""); ok {
		t.Errorf("parseArrivalHourMinute empty should fail")
	}
	if _, _, ok := parseArrivalHourMinute("not-a-time"); ok {
		t.Errorf("parseArrivalHourMinute invalid should fail")
	}

	if mergeExtraInputs(nil, nil) != nil {
		t.Errorf("mergeExtraInputs nil expected nil")
	}
	if got := mergeExtraInputs([]dto.ReservationExtraInput{{Name: "A"}}, []dto.ReservationExtraInput{{Name: "B"}}); len(got) != 2 {
		t.Errorf("mergeExtraInputs expected 2, got %d", len(got))
	}

	if amt, typ := computeRoomDiscount(1000000, 10, "%"); amt != 100000 || typ != "percentage" {
		t.Errorf("computeRoomDiscount pct got %v %q", amt, typ)
	}
	if amt, typ := computeRoomDiscount(1000000, 0, "percentage"); amt != 0 || typ != "percentage" {
		t.Errorf("computeRoomDiscount zero pct got %v %q", amt, typ)
	}
	if amt, typ := computeRoomDiscount(1000000, 50000, "idr"); amt != 50000 || typ != "idr" {
		t.Errorf("computeRoomDiscount idr got %v %q", amt, typ)
	}

	if !isValidReservationStatus("confirmed") || !isValidReservationStatus("CHECKED-IN") || isValidReservationStatus("bogus") {
		t.Errorf("isValidReservationStatus mismatch")
	}

	ex := buildReservationExtra("r1", dto.ReservationExtraInput{Name: "Bed", UnitPrice: 100000})
	if ex.Quantity != 1 || ex.Category != "extra" || ex.TotalPrice != 100000 {
		t.Errorf("buildReservationExtra unexpected: %+v", ex)
	}
	gr := buildReservationGuestRow("r1", nil, dto.ReservationGuestInput{FirstName: "A"})
	if gr.GuestCategory != "adult" || gr.ReservationId != "r1" {
		t.Errorf("buildReservationGuestRow unexpected: %+v", gr)
	}

	if _, _, _, _, _, err := parseBookingDates("", "2026-12-12"); err == nil {
		t.Error("parseBookingDates expected error for empty checkin")
	}
	if _, _, _, _, _, err := parseBookingDates("bad", "2026-12-12"); err == nil {
		t.Error("parseBookingDates expected error for invalid checkin")
	}
	if _, _, _, _, _, err := parseBookingDates("2026-12-10", ""); err == nil {
		t.Error("parseBookingDates expected error for empty checkout")
	}
	if _, _, _, _, _, err := parseBookingDates("2026-12-10", "bad"); err == nil {
		t.Error("parseBookingDates expected error for invalid checkout")
	}
	if _, _, _, _, _, err := parseBookingDates("2026-12-12", "2026-12-10"); err == nil {
		t.Error("parseBookingDates expected error for checkout <= checkin")
	}
}

func TestServiceLifecycleAndAvailability(t *testing.T) {
	resRepo, roomRepo, _, _ := newHandlerTestFixture()
	svc := NewReservationService(resRepo, roomRepo, nil, nil)

	// Approve, Cancel, Reject state guards
	if err := svc.ApproveReservation("missing"); err == nil {
		t.Error("ApproveReservation missing expected error")
	}
	if err := svc.ApproveReservation("res-1"); err != nil {
		t.Fatalf("ApproveReservation happy failed: %v", err)
	}
	resRepo.reservations["res-1"].Status = ReservationStatusApproved
	if err := svc.ApproveReservation("res-1"); err == nil {
		t.Error("ApproveReservation already approved expected error")
	}
	if err := svc.CancelReservation("res-1"); err == nil {
		t.Error("CancelReservation approved expected error")
	}
	if err := svc.RejectReservation("res-1"); err == nil {
		t.Error("RejectReservation approved expected error")
	}

	resRepo.reservations["res-1"].Status = ReservationStatusRejected
	if err := svc.ApproveReservation("res-1"); err == nil {
		t.Error("ApproveReservation rejected expected error")
	}
	if err := svc.CancelReservation("res-1"); err == nil {
		t.Error("CancelReservation rejected expected error")
	}
	if err := svc.RejectReservation("res-1"); err == nil {
		t.Error("RejectReservation already rejected expected error")
	}

	resRepo.reservations["res-1"].Status = ReservationStatusCancel
	if err := svc.ApproveReservation("res-1"); err == nil {
		t.Error("ApproveReservation cancelled expected error")
	}
	if err := svc.CancelReservation("res-1"); err == nil {
		t.Error("CancelReservation already cancelled expected error")
	}
	if err := svc.RejectReservation("res-1"); err == nil {
		t.Error("RejectReservation cancelled expected error")
	}

	resRepo.reservations["res-1"].Status = ReservationStatusPending
	isOffer := true
	code := "PROMO10"
	resRepo.reservations["res-1"].IsOffer = &isOffer
	resRepo.reservations["res-1"].OfferCode = &code
	if err := svc.CancelReservation("res-1"); err != nil {
		t.Fatalf("CancelReservation happy failed: %v", err)
	}
	if err := svc.RejectReservation("res-1"); err != nil {
		t.Fatalf("RejectReservation happy failed: %v", err)
	}
	if err := svc.CancelReservation("missing"); err == nil {
		t.Error("CancelReservation missing expected error")
	}
	if err := svc.RejectReservation("missing"); err == nil {
		t.Error("RejectReservation missing expected error")
	}

	// CheckAvailability with RoomId and without RoomId
	if _, err := svc.CheckAvailability(&dto.CheckAvailabilityRequest{CheckInDate: "2026-12-10", CheckOutDate: "2026-12-10"}); err == nil {
		t.Error("CheckAvailability equal dates expected error")
	}
	availResp, err := svc.CheckAvailability(&dto.CheckAvailabilityRequest{CheckInDate: "2026-12-10", CheckOutDate: "2026-12-12", RoomId: "room-1"})
	if err != nil {
		t.Fatalf("CheckAvailability by RoomId failed: %v", err)
	}
	if m, ok := availResp.(map[string]interface{}); !ok || m["available"] != true {
		t.Fatalf("expected room-1 available, got %#v", availResp)
	}
	roomRepo.rooms["room-maint"] = &rooms.Room{Id: "room-maint", Name: "Maint", Status: "maintenance"}
	allResp, err := svc.CheckAvailability(&dto.CheckAvailabilityRequest{CheckInDate: "2026-12-10", CheckOutDate: "2026-12-12"})
	if err != nil {
		t.Fatalf("CheckAvailability all rooms failed: %v", err)
	}
	if len(allResp.([]rooms.Room)) != 2 {
		t.Fatalf("expected 2 rooms in availability response")
	}

	// GetAvailableUnits & GetUnitsWithStatus
	if _, err := svc.GetAvailableUnits(&dto.CheckAvailabilityRequest{CheckInDate: "bad", CheckOutDate: "2026-12-12"}, ""); err == nil {
		t.Error("GetAvailableUnits bad checkin expected error")
	}
	if _, err := svc.GetAvailableUnits(&dto.CheckAvailabilityRequest{CheckInDate: "2026-12-10", CheckOutDate: "bad"}, ""); err == nil {
		t.Error("GetAvailableUnits bad checkout expected error")
	}
	if _, err := svc.GetAvailableUnits(&dto.CheckAvailabilityRequest{CheckInDate: "2026-12-12", CheckOutDate: "2026-12-10"}, ""); err == nil {
		t.Error("GetAvailableUnits reversed dates expected error")
	}
	if units, err := svc.GetAvailableUnits(&dto.CheckAvailabilityRequest{CheckInDate: "2026-12-10", CheckOutDate: "2026-12-12", RoomId: "room-1"}, ""); err != nil || len(units) != 1 {
		t.Fatalf("GetAvailableUnits happy got %v, %v", units, err)
	}
	if _, _, err := svc.GetUnitsWithStatus(&dto.CheckAvailabilityRequest{CheckInDate: "bad", CheckOutDate: "2026-12-12"}, ""); err == nil {
		t.Error("GetUnitsWithStatus bad checkin expected error")
	}

	// validateUnitReadyForCheckIn
	if err := svc.validateUnitReadyForCheckIn(""); err != nil {
		t.Errorf("validateUnitReadyForCheckIn empty expected nil, got %v", err)
	}
	if err := svc.validateUnitReadyForCheckIn("missing"); err == nil {
		t.Error("validateUnitReadyForCheckIn missing expected error")
	}
	resRepo.roomUnits["u-dirty"] = &unit.RoomUnit{Id: "u-dirty", RoomNumber: "102", IsActive: true, Status: unit.StatusDirty}
	if err := svc.validateUnitReadyForCheckIn("u-dirty"); err == nil {
		t.Error("validateUnitReadyForCheckIn dirty expected error")
	}
	resRepo.roomUnits["u-maint"] = &unit.RoomUnit{Id: "u-maint", RoomNumber: "103", IsActive: false, Status: unit.StatusMaintenance}
	if err := svc.validateUnitReadyForCheckIn("u-maint"); err == nil {
		t.Error("validateUnitReadyForCheckIn maintenance expected error")
	}
	resRepo.roomUnits["u-occ"] = &unit.RoomUnit{Id: "u-occ", RoomNumber: "104", IsActive: true, Status: unit.StatusOccupied}
	if err := svc.validateUnitReadyForCheckIn("u-occ"); err == nil {
		t.Error("validateUnitReadyForCheckIn occupied expected error")
	}
}

func TestServiceSubresourcesPricingAndCheckIn(t *testing.T) {
	resRepo, roomRepo, _, _ := newHandlerTestFixture()
	svc := NewReservationService(resRepo, roomRepo, nil, nil)

	// Basic accessors
	if _, err := svc.GetAll(); err != nil {
		t.Fatalf("GetAll failed: %v", err)
	}
	if _, err := svc.GetById("res-1"); err != nil {
		t.Fatalf("GetById failed: %v", err)
	}
	if _, err := svc.GetCurrentByRoomUnitId("unit-1"); err != nil {
		t.Fatalf("GetCurrentByRoomUnitId failed: %v", err)
	}
	if _, err := svc.GetCurrentByRoomNumber("101"); err != nil {
		t.Fatalf("GetCurrentByRoomNumber failed: %v", err)
	}
	if opts, err := svc.GetFormOptions("2026-12-10", "2026-12-12"); err != nil || len(opts.Rooms) == 0 {
		t.Fatalf("GetFormOptions failed: %v", err)
	}

	// resolveIdentityType & resolveExtraInputs
	resRepo.identityTypes["it-1"] = &guest.IdentityType{Id: "it-1", Name: "KTP"}
	if id, other := svc.resolveIdentityType(nil, "ktp"); id == nil || *id != "it-1" || other != "" {
		t.Errorf("resolveIdentityType match got %v %q", id, other)
	}
	if id, other := svc.resolveIdentityType(nil, "SIM"); id != nil || other != "SIM" {
		t.Errorf("resolveIdentityType fallback got %v %q", id, other)
	}
	incID := "inc-1"
	resolved, err := svc.resolveExtraInputs([]dto.ReservationExtraInput{{InclusionId: &incID}}, 2, 3)
	if err != nil || resolved[0].Name != "Breakfast" || resolved[0].Quantity != 3 {
		t.Fatalf("resolveExtraInputs inclusion failed: %+v %v", resolved, err)
	}

	// Offer validation edges
	future, _ := dto.ParseCustomDate("2099-01-01")
	past, _ := dto.ParseCustomDate("2020-01-01")
	zero := 0
	roomRepo.offers["FUTURE"] = &offer.Offer{Code: "FUTURE", ValidStart: future}
	roomRepo.offers["EXPIRED"] = &offer.Offer{Code: "EXPIRED", ValidEnd: past}
	roomRepo.offers["EMPTY"] = &offer.Offer{Code: "EMPTY", MaxQuota: &zero}
	roomRepo.offers["MIN3"] = &offer.Offer{Code: "MIN3", MinNights: 3}
	roomRepo.offers["FIXED"] = &offer.Offer{Code: "FIXED", DiscountType: "fixed", DiscountValue: 75000}

	for _, c := range []string{"NOPE", "FUTURE", "EXPIRED", "EMPTY", "MIN3"} {
		resp, err := svc.ValidateOfferCode(&dto.ValidateOfferRequest{
			Code: c, CheckInDate: "2026-12-10", CheckOutDate: "2026-12-12", RoomTotal: 500000,
		})
		if err != nil || resp.Valid {
			t.Errorf("ValidateOfferCode(%s) expected invalid response, got %+v err=%v", c, resp, err)
		}
	}
	fixedResp, err := svc.ValidateOfferCode(&dto.ValidateOfferRequest{
		Code: "FIXED", CheckInDate: "2026-12-10", CheckOutDate: "2026-12-12", RoomTotal: 500000,
	})
	if err != nil || !fixedResp.Valid || fixedResp.DiscountAmount != 75000 {
		t.Errorf("ValidateOfferCode(FIXED) unexpected: %+v err=%v", fixedResp, err)
	}

	// Subresources: Extras, Guests, Payments, Logs, Items, Inclusions
	ex, err := svc.AddExtra("res-1", &dto.ReservationExtraInput{Name: "Laundry", Quantity: 2, UnitPrice: 25000})
	if err != nil {
		t.Fatalf("AddExtra failed: %v", err)
	}
	if err := svc.DeleteExtra("res-1", ex.Id); err != nil {
		t.Fatalf("DeleteExtra failed: %v", err)
	}
	if _, err := svc.GetGuests("res-1"); err != nil {
		t.Fatalf("GetGuests failed: %v", err)
	}
	if _, err := svc.AddGuest("res-1", &dto.ReservationGuestInput{FirstName: "G1"}, nil); err != nil {
		t.Fatalf("AddGuest failed: %v", err)
	}
	if err := svc.DeleteGuest("g1"); err != nil {
		t.Fatalf("DeleteGuest failed: %v", err)
	}
	if _, err := svc.AddPayment("res-1", &dto.CreateReservationPaymentRequest{Amount: -1}, "u1"); err == nil {
		t.Error("AddPayment negative expected error")
	}
	if _, err := svc.AddPayment("res-1", &dto.CreateReservationPaymentRequest{Amount: 500000, PaidAt: "2026-12-10"}, "u1"); err != nil {
		t.Fatalf("AddPayment date failed: %v", err)
	}
	if err := svc.DeletePayment("pay-1"); err != nil {
		t.Fatalf("DeletePayment failed: %v", err)
	}
	if err := svc.DeletePayment("missing"); err == nil {
		t.Error("DeletePayment missing expected error")
	}
	if _, err := svc.CreateLog(&dto.CreateReservationLogRequest{ReservationId: "res-1", Action: "check"}); err != nil {
		t.Fatalf("CreateLog failed: %v", err)
	}
	if err := svc.DeleteLog("log-1"); err != nil {
		t.Fatalf("DeleteLog failed: %v", err)
	}
	if _, err := svc.CreateItem(&dto.CreateReservationItemRequest{ReservationId: "res-1", StayDate: "10-12-2026"}); err != nil {
		t.Fatalf("CreateItem DD-MM-YYYY failed: %v", err)
	}
	if _, err := svc.CreateItem(&dto.CreateReservationItemRequest{ReservationId: "res-1", StayDate: "invalid"}); err == nil {
		t.Error("CreateItem invalid date expected error")
	}
	if err := svc.DeleteItem("item-1"); err != nil {
		t.Fatalf("DeleteItem failed: %v", err)
	}
	inc, err := svc.CreateInclusion(&dto.CreateInclusionRequest{Name: "Airport", Price: 200000})
	if err != nil {
		t.Fatalf("CreateInclusion failed: %v", err)
	}
	price := 250000.0
	active := false
	order := 5
	if _, err := svc.UpdateInclusion(inc.Id, &dto.UpdateInclusionRequest{Category: "transport", Description: "Pickup", Price: &price, Unit: "per_stay", IsActive: &active, SortOrder: &order}); err != nil {
		t.Fatalf("UpdateInclusion failed: %v", err)
	}
	if err := svc.DeleteInclusion(inc.Id); err != nil {
		t.Fatalf("DeleteInclusion failed: %v", err)
	}

	// CheckIn / CheckOut wrappers & error paths
	if err := svc.CheckOut("res-1", "u1"); err == nil {
		t.Error("CheckOut non-checked-in expected error")
	}
	if err := svc.CheckOut("res-ci", "u1"); err != nil {
		t.Fatalf("CheckOut happy failed: %v", err)
	}
	resRepo.reservations["res-1"].Status = ReservationStatusCheckedOut
	if err := svc.CheckIn("res-1", "u1"); err == nil {
		t.Error("CheckIn checked-out expected error")
	}
	resRepo.reservations["res-1"].Status = ReservationStatusPending
	resRepo.roomUnits["unit-1"].Status = unit.StatusVacantClean
	if err := svc.CheckIn("res-1", "u1"); err != nil {
		t.Fatalf("CheckIn happy failed: %v", err)
	}
	if err := svc.Delete("res-1"); err != nil {
		t.Fatalf("Delete failed: %v", err)
	}

	// Update with offer, rooms, extras, guests, payment card, and invalid status
	resRepo.reservations["res-upd"] = &Reservation{
		Id: "res-upd", RoomId: "room-1", Status: ReservationStatusPending,
		CheckinDate: resRepo.reservations["res-ci"].CheckinDate, CheckoutDate: resRepo.reservations["res-ci"].CheckoutDate,
		TotalNight: 2, NumberOfAdult: 1,
	}
	offerCode := "PROMO10"
	_, err = svc.Update("res-upd", &dto.UpdateReservationRequest{
		FirstName: "Updated", LastName: "User", OfferCode: &offerCode,
		Rooms:  []dto.ReservationRoomInput{{RoomId: "room-1", Adults: 2}},
		Extras: []dto.ReservationExtraInput{{Name: "Water", Quantity: 2, UnitPrice: 10000}},
		Guests: []dto.ReservationGuestInput{{FirstName: "CoGuest"}},
		CardNumber: "4111222233339999",
		Status: "confirmed",
	})
	if err != nil {
		t.Fatalf("Update full failed: %v", err)
	}
	if _, err := svc.Update("res-upd", &dto.UpdateReservationRequest{Status: "not_a_status"}); err == nil {
		t.Error("Update invalid status expected error")
	}
	resRepo.deleteInclusionErr = errors.New("unused")
}
