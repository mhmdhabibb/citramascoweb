package reservation

import (
	"citramascoweb-backend/internal/dto"
	"citramascoweb-backend/internal/modules/crm/guest"
	"citramascoweb-backend/internal/modules/rooms/offer"
	"citramascoweb-backend/internal/modules/rooms/room"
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

func TestPerNightPromoPricing(t *testing.T) {
	resRepo := newMockReservationRepo()
	roomId := "room-conn"
	room := &rooms.Room{
		Id:       roomId,
		Name:     "Connecting Room",
		Price:    700000,
		Capacity: 2,
		Status:   rooms.RoomStatusActive,
	}
	resRepo.availRooms = []rooms.Room{*room}

	start, _ := dto.ParseCustomDate("2026-12-20")
	end, _ := dto.ParseCustomDate("2026-12-23")
	promoCode := "CHRISTMAS2026"
	fixedCode := "FIXED50K"
	roomRepo := &mockRoomRepo{
		rooms: map[string]*rooms.Room{roomId: room},
		offers: map[string]*offer.Offer{
			promoCode: {
				Id:            "offer-xmas",
				Code:          promoCode,
				Title:         "Christmas 2026 10%",
				DiscountType:  "percentage",
				DiscountValue: 10,
				ValidStart:    start,
				ValidEnd:      end,
				IsActive:      true,
			},
			fixedCode: {
				Id:            "offer-fixed",
				Code:          fixedCode,
				Title:         "Fixed 50k per night",
				DiscountType:  "fixed",
				DiscountValue: 50000,
				ValidStart:    start,
				ValidEnd:      end,
				IsActive:      true,
			},
		},
	}

	svc := NewReservationService(resRepo, roomRepo, nil, nil)
	includeTax := false

	// 1. Exact scenario: Dec 23 to Dec 26 (3 billed nights: Dec 23, Dec 24, Dec 25)
	// Only Dec 23 is inside Dec 20..Dec 23 -> 630,000 + 700,000 + 700,000 = 2,030,000
	quote, err := svc.CalculateQuote(&dto.CalculateQuoteRequest{
		CheckInDate:  "2026-12-23",
		CheckOutDate: "2026-12-26",
		OfferCode:    &promoCode,
		IncludeTax:   &includeTax,
		Rooms:        []dto.ReservationRoomInput{{RoomId: roomId, Adults: 2}},
	})
	if err != nil {
		t.Fatalf("CalculateQuote failed: %v", err)
	}
	if quote.RoomTotal != 2100000 || quote.DiscountTotal != 70000 || quote.GrandTotal != 2030000 {
		t.Fatalf("unexpected quote totals: room=%.0f disc=%.0f grand=%.0f", quote.RoomTotal, quote.DiscountTotal, quote.GrandTotal)
	}
	nights := quote.Rooms[0].NightlyBreakdown
	if len(nights) != 3 {
		t.Fatalf("expected 3 nights, got %d", len(nights))
	}
	if nights[0].Date != "2026-12-23" || !nights[0].PromoApplied || nights[0].PromoDiscount != 70000 || nights[0].FinalRate != 630000 {
		t.Errorf("Dec 23 unexpected: %+v", nights[0])
	}
	if nights[1].Date != "2026-12-24" || nights[1].PromoApplied || nights[1].PromoDiscount != 0 || nights[1].FinalRate != 700000 {
		t.Errorf("Dec 24 unexpected: %+v", nights[1])
	}
	if nights[2].Date != "2026-12-25" || nights[2].PromoApplied || nights[2].PromoDiscount != 0 || nights[2].FinalRate != 700000 {
		t.Errorf("Dec 25 unexpected: %+v", nights[2])
	}

	// 2. ValidateOfferCode matches per-night breakdown
	valResp, err := svc.ValidateOfferCode(&dto.ValidateOfferRequest{
		Code:         promoCode,
		RoomId:       roomId,
		CheckInDate:  "2026-12-23",
		CheckOutDate: "2026-12-26",
	})
	if err != nil {
		t.Fatalf("ValidateOfferCode failed: %v", err)
	}
	if !valResp.Valid || valResp.EligibleNights != 1 || valResp.TotalNights != 3 || valResp.DiscountAmount != 70000 {
		t.Fatalf("unexpected ValidateOfferCode response: %+v", valResp)
	}

	// 3. Store persists per-night promo discount (2,030,000 total without tax)
	created, err := svc.Store(&dto.CreateReservationRequest{
		CheckInDate:  "2026-12-23",
		CheckOutDate: "2026-12-26",
		FirstName:    "Guest",
		Phone:        "08123456789",
		OfferCode:    &promoCode,
		IncludeTax:   &includeTax,
		Rooms:        []dto.ReservationRoomInput{{RoomId: roomId, Adults: 2}},
	}, "staff-1")
	if err != nil {
		t.Fatalf("Store failed: %v", err)
	}
	if created.DiscountAmount != 70000 || created.TotalAmount != 2030000 {
		t.Fatalf("unexpected stored totals: disc=%.0f total=%.0f", created.DiscountAmount, created.TotalAmount)
	}

	// 4. Partial overlap at start of promo (check-in Dec 19, check-out Dec 22 -> Dec 20 & Dec 21 eligible)
	partial, err := svc.CalculateQuote(&dto.CalculateQuoteRequest{
		CheckInDate:  "2026-12-19",
		CheckOutDate: "2026-12-22",
		OfferCode:    &promoCode,
		IncludeTax:   &includeTax,
		Rooms:        []dto.ReservationRoomInput{{RoomId: roomId, Adults: 2}},
	})
	if err != nil {
		t.Fatalf("partial overlap quote failed: %v", err)
	}
	if partial.DiscountTotal != 140000 || partial.GrandTotal != 1960000 {
		t.Fatalf("expected 140000 disc & 1960000 grand, got disc=%.0f grand=%.0f", partial.DiscountTotal, partial.GrandTotal)
	}

	// 5. Fixed discount applies once across eligible nights (Dec 22 & Dec 23 eligible out of Dec 22..Dec 25)
	fixedQuote, err := svc.CalculateQuote(&dto.CalculateQuoteRequest{
		CheckInDate:  "2026-12-22",
		CheckOutDate: "2026-12-25",
		OfferCode:    &fixedCode,
		IncludeTax:   &includeTax,
		Rooms:        []dto.ReservationRoomInput{{RoomId: roomId, Adults: 2}},
	})
	if err != nil {
		t.Fatalf("fixed promo quote failed: %v", err)
	}
	if fixedQuote.DiscountTotal != 50000 || fixedQuote.GrandTotal != 2050000 {
		t.Fatalf("expected 50000 fixed disc & 2050000 grand, got disc=%.0f grand=%.0f", fixedQuote.DiscountTotal, fixedQuote.GrandTotal)
	}

	// 6. Zero overlap (Dec 24..Dec 26) -> offer rejected / Valid=false
	noOverlap, err := svc.ValidateOfferCode(&dto.ValidateOfferRequest{
		Code:         promoCode,
		RoomId:       roomId,
		CheckInDate:  "2026-12-24",
		CheckOutDate: "2026-12-26",
	})
	if err != nil {
		t.Fatalf("no-overlap ValidateOfferCode unexpected err: %v", err)
	}
	if noOverlap.Valid {
		t.Fatalf("expected Valid=false when no stay nights fall in promo period, got %+v", noOverlap)
	}

	// 7. StartTime/EndTime enforcement on today's date + unlimited quota (MaxQuota == nil)
	loc, lErr := time.LoadLocation("Asia/Jakarta")
	if lErr != nil {
		loc = time.FixedZone("WIB", 7*3600)
	}
	now := time.Now().In(loc)
	todayStr := now.Format("2006-01-02")
	todayCustom, _ := dto.ParseCustomDate(todayStr)
	futureTime := now.Add(2 * time.Hour).Format("15:04")
	pastTime := now.Add(-2 * time.Hour).Format("15:04")
	if now.Hour() < 22 {
		roomRepo.offers["LATER_TODAY"] = &offer.Offer{
			Id: "offer-later", Code: "LATER_TODAY", DiscountType: "percentage", DiscountValue: 10,
			ValidStart: todayCustom, StartTime: futureTime, MaxQuota: nil, IsActive: true,
		}
		resp, err := svc.ValidateOfferCode(&dto.ValidateOfferRequest{
			Code: "LATER_TODAY", RoomId: roomId, CheckInDate: todayStr, CheckOutDate: now.AddDate(0, 0, 1).Format("2006-01-02"),
		})
		if err != nil || resp.Valid {
			t.Fatalf("expected LATER_TODAY to be rejected before StartTime, got resp=%+v err=%v", resp, err)
		}
	}
	if now.Hour() >= 2 {
		roomRepo.offers["ENDED_TODAY"] = &offer.Offer{
			Id: "offer-ended", Code: "ENDED_TODAY", DiscountType: "percentage", DiscountValue: 10,
			ValidEnd: todayCustom, EndTime: pastTime, MaxQuota: nil, IsActive: true,
		}
		resp, err := svc.ValidateOfferCode(&dto.ValidateOfferRequest{
			Code: "ENDED_TODAY", RoomId: roomId, CheckInDate: todayStr, CheckOutDate: now.AddDate(0, 0, 1).Format("2006-01-02"),
		})
		if err != nil || resp.Valid {
			t.Fatalf("expected ENDED_TODAY to be rejected after EndTime, got resp=%+v err=%v", resp, err)
		}
	}
}
