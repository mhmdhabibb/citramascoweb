package reservation

import (
	"citramascoweb-backend/internal/dto"
	"citramascoweb-backend/internal/modules/rooms/offer"
	"citramascoweb-backend/internal/modules/rooms/room"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"
)

// dateOnlyUTC normalizes t to 00:00:00 UTC for inclusive calendar-date comparisons.
func dateOnlyUTC(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}

// isDateInOfferRange reports whether night falls inclusively within offerData's ValidStart..ValidEnd range.
// A nil bound is treated as unbounded on that side.
func isDateInOfferRange(night time.Time, offerData *offer.Offer) bool {
	if offerData == nil {
		return false
	}
	n := dateOnlyUTC(night)
	if offerData.ValidStart != nil && n.Before(dateOnlyUTC(time.Time(*offerData.ValidStart))) {
		return false
	}
	if offerData.ValidEnd != nil && n.After(dateOnlyUTC(time.Time(*offerData.ValidEnd))) {
		return false
	}
	return true
}

// applyOfferPerNight evaluates an offer independently on each billed night in breakdown.
// Percentage offers apply to every eligible night within offerData's inclusive date range;
// fixed offers consume discountFixed once across the eligible nights (capped per night at the night's rate).
func applyOfferPerNight(
	breakdown []dto.NightlyRateBreakdown,
	offerCode string,
	discountPct int,
	discountFixed float64,
	offerData *offer.Offer,
) ([]dto.NightlyRateBreakdown, float64, int) {
	updated := make([]dto.NightlyRateBreakdown, len(breakdown))
	totalDiscount := 0.0
	eligibleNights := 0
	remainingFixed := discountFixed

	for i, night := range breakdown {
		night.PromoApplied = false
		night.PromoCode = ""
		night.PromoDiscount = 0
		night.FinalRate = night.Rate

		nightDate, err := time.Parse("2006-01-02", night.Date)
		if err == nil && isDateInOfferRange(nightDate, offerData) {
			disc := 0.0
			if discountFixed > 0 {
				if remainingFixed > 0 {
					disc = math.Min(night.Rate, remainingFixed)
					remainingFixed -= disc
				}
			} else if discountPct > 0 {
				disc = math.Round(night.Rate * float64(discountPct) / 100.0)
			}
			night.PromoCode = offerCode
			night.PromoApplied = disc > 0
			night.PromoDiscount = disc
			night.FinalRate = math.Max(0, night.Rate-disc)
			totalDiscount += disc
			eligibleNights++
		}
		updated[i] = night
	}

	return updated, totalDiscount, eligibleNights
}

// calculateRoomPricing computes the nightly rate, weekend rate, rate plan name, whether a weekend rate applies,
// total rate, and per-night breakdown for a room over [checkinDate, checkoutDate).
// It prioritizes an explicit roomRateId, then room defaults, and applies dynamic daily rates when no explicit rate is selected.
func (s *reservationService) calculateRoomPricing(
	roomData *rooms.Room,
	roomRateId *string,
	checkinDate time.Time,
	checkoutDate time.Time,
	totalNight int,
) (nightlyRate float64, weekendRate float64, rateName string, weekendActive bool, totalRate float64, breakdown []dto.NightlyRateBreakdown) {
	baseRate := float64(roomData.Price)
	if baseRate <= 0 && roomData.BaseRate > 0 {
		baseRate = roomData.BaseRate
	}
	wkRate := float64(roomData.WeekendPrice)
	rateName = "Standard Rate"

	// Resolve RoomRate from explicit override or room default
	effectiveRateId := roomRateId
	if (effectiveRateId == nil || *effectiveRateId == "") && roomData.RoomRateId != nil && *roomData.RoomRateId != "" {
		effectiveRateId = roomData.RoomRateId
	}

	explicitRateSelected := false
	if effectiveRateId != nil && *effectiveRateId != "" {
		if rr, err := s.reservationRepo.GetRoomRateById(*effectiveRateId); err == nil && rr != nil {
			explicitRateSelected = true
			rateName = rr.Name
			if rr.BaseRate > 0 {
				baseRate = float64(rr.BaseRate)
			}
			if rr.WeekendRate > 0 {
				wkRate = float64(rr.WeekendRate)
			}
		}
	} else if roomData.RoomRate != nil {
		rateName = roomData.RoomRate.Name
		if roomData.RoomRate.BaseRate > 0 {
			baseRate = float64(roomData.RoomRate.BaseRate)
		}
		if roomData.RoomRate.WeekendRate > 0 {
			wkRate = float64(roomData.RoomRate.WeekendRate)
		}
	}

	if wkRate <= 0 {
		wkRate = baseRate
	}

	// Check dynamic daily rates from pricing module if no explicit RoomRate was chosen
	dailyRateMap := make(map[string]float64)
	if !explicitRateSelected && roomData.TypeId != "" {
		if dailyRates, err := s.reservationRepo.GetDailyRatesByRoomAndRange(roomData.TypeId, checkinDate, checkoutDate); err == nil {
			for _, dr := range dailyRates {
				if dr.FinalPrice > 0 {
					dailyRateMap[dr.Date.Format("2006-01-02")] = dr.FinalPrice
				}
			}
		}
	}

	breakdown = make([]dto.NightlyRateBreakdown, 0, totalNight)
	sum := 0.0
	for d := 0; d < totalNight; d++ {
		nightDate := checkinDate.AddDate(0, 0, d)
		wd := nightDate.Weekday()
		isWknd := wd == time.Saturday || wd == time.Sunday

		rateForNight := baseRate
		if customDaily, ok := dailyRateMap[nightDate.Format("2006-01-02")]; ok {
			rateForNight = customDaily
		} else if isWknd {
			rateForNight = wkRate
		}

		if isWknd && wkRate > 0 {
			weekendActive = true
		}

		sum += rateForNight
		breakdown = append(breakdown, dto.NightlyRateBreakdown{
			Date:      nightDate.Format("2006-01-02"),
			DayOfWeek: wd.String(),
			IsWeekend: isWknd,
			Rate:      rateForNight,
			FinalRate: rateForNight,
		})
	}

	// Display nightly rate: weekend rate when weekend is active and differs, else base rate
	nightlyRate = baseRate
	if weekendActive && wkRate > 0 {
		nightlyRate = wkRate
	}

	return nightlyRate, wkRate, rateName, weekendActive, sum, breakdown
}

// combineDateAndTime combines the calendar date from d with an optional "HH:MM" clock time
// in loc. When clockTime is empty or invalid, fallbackHour/fallbackMin/fallbackSec are used.
func combineDateAndTime(d time.Time, clockTime string, fallbackHour, fallbackMin, fallbackSec int, loc *time.Location) time.Time {
	h, m, sec := fallbackHour, fallbackMin, fallbackSec
	if s := strings.TrimSpace(clockTime); s != "" {
		if parsed, err := time.Parse("15:04", s); err == nil {
			h, m, sec = parsed.Hour(), parsed.Minute(), 0
		} else if parsed, err := time.Parse("15:04:05", s); err == nil {
			h, m, sec = parsed.Hour(), parsed.Minute(), parsed.Second()
		}
	}
	return time.Date(d.Year(), d.Month(), d.Day(), h, m, sec, 0, loc)
}

// validateOfferCode checks that offerCode exists, is active at the current date/time (respecting optional
// StartTime and EndTime), overlaps at least one night of the stay [checkinDate, checkinDate+totalNight),
// has remaining quota (nil MaxQuota means unlimited), and satisfies minimum stay rules.
// It returns either a percentage discount or fixed per-night/stay discount amount.
func (s *reservationService) validateOfferCode(offerCode string, checkinDate time.Time, totalNight int) (discountPct int, discountFixed float64, err error) {
	offerData, err := s.roomRepo.GetOfferByCode(offerCode)
	if err != nil {
		return 0, 0, errors.New("invalid offer code")
	}

	loc, lErr := time.LoadLocation("Asia/Jakarta")
	if lErr != nil {
		loc = time.FixedZone("WIB", 7*3600)
	}
	now := time.Now().In(loc)
	if offerData.ValidStart != nil {
		startAt := combineDateAndTime(time.Time(*offerData.ValidStart), offerData.StartTime, 0, 0, 0, loc)
		if now.Before(startAt) {
			return 0, 0, errors.New("offer code is not active yet")
		}
	}
	if offerData.ValidEnd != nil {
		endAt := combineDateAndTime(time.Time(*offerData.ValidEnd), offerData.EndTime, 23, 59, 59, loc)
		if now.After(endAt) {
			return 0, 0, errors.New("offer code has expired")
		}
	}

	nights := totalNight
	if nights < 1 {
		nights = 1
	}
	hasEligibleNight := false
	for d := 0; d < nights; d++ {
		if isDateInOfferRange(checkinDate.AddDate(0, 0, d), offerData) {
			hasEligibleNight = true
			break
		}
	}
	if !hasEligibleNight {
		return 0, 0, errors.New("offer code is not valid for the selected stay dates")
	}
	if offerData.MaxQuota != nil && *offerData.MaxQuota <= 0 {
		return 0, 0, errors.New("offer code has reached its usage limit")
	}
	if offerData.MinNights > 1 && totalNight < offerData.MinNights {
		return 0, 0, fmt.Errorf("offer code requires a minimum stay of %d nights", offerData.MinNights)
	}

	if strings.EqualFold(offerData.DiscountType, "fixed") && offerData.DiscountValue > 0 {
		return 0, offerData.DiscountValue, nil
	}
	if offerData.Discount != nil && *offerData.Discount > 0 {
		return *offerData.Discount, 0, nil
	}
	if offerData.DiscountValue > 0 {
		return int(offerData.DiscountValue), 0, nil
	}
	return 0, 0, nil
}

// CalculateQuote computes a detailed pricing quote for single-room or multi-room reservation requests,
// including nightly breakdowns, extra person charges, extras/inclusions, room/offer discounts, surcharge, tax, and balance due.
func (s *reservationService) CalculateQuote(req *dto.CalculateQuoteRequest) (*dto.QuoteResponse, error) {
	checkinCustom, err := dto.ParseCustomDate(req.CheckInDate)
	if err != nil || checkinCustom == nil {
		return nil, errors.New("invalid check-in date format")
	}
	checkinDate := time.Time(*checkinCustom)

	checkoutCustom, err := dto.ParseCustomDate(req.CheckOutDate)
	if err != nil || checkoutCustom == nil {
		return nil, errors.New("invalid check-out date format")
	}
	checkoutDate := time.Time(*checkoutCustom)

	totalNight := int(checkoutDate.Sub(checkinDate).Hours() / 24)
	if totalNight <= 0 {
		return nil, errors.New("check-out date must be after check-in date")
	}

	roomInputs := req.Rooms
	if len(roomInputs) == 0 && req.RoomId != "" {
		adults := req.Adults
		if adults <= 0 {
			adults = 1
		}
		roomInputs = []dto.ReservationRoomInput{
			{
				RoomId:          req.RoomId,
				RoomRateId:      req.RoomRateId,
				Adults:          adults,
				Children:        req.Children,
				Infants:         req.Infants,
				TotalRate:       req.TotalRate,
				KeepCurrentRate: req.KeepCurrentRates,
			},
		}
	}

	roomBreakdowns := make([]dto.RoomQuoteBreakdown, 0, len(roomInputs))
	roomTotal := 0.0
	extraPersonTotal := 0.0
	roomDiscountTotal := 0.0
	totalGuests := 0
	anyWeekendActive := false

	for _, rmInput := range roomInputs {
		roomData, err := s.roomRepo.GetById(rmInput.RoomId)
		if err != nil {
			return nil, fmt.Errorf("room not found: %v", err)
		}

		nightlyRate, wkRate, rateName, wkActive, computedTotalRate, nightlyList := s.calculateRoomPricing(
			roomData, rmInput.RoomRateId, checkinDate, checkoutDate, totalNight,
		)

		finalRoomRate := computedTotalRate
		if rmInput.TotalRate != nil && (*rmInput.TotalRate >= 0) && (rmInput.KeepCurrentRate || req.KeepCurrentRates || *rmInput.TotalRate > 0) {
			finalRoomRate = *rmInput.TotalRate
		}

		adults := rmInput.Adults
		if adults <= 0 {
			adults = 1
		}
		totalGuests += adults + rmInput.Children
		extraCount := 0
		if rmInput.ExtraPersonCount != nil {
			extraCount = *rmInput.ExtraPersonCount
		} else if roomData.Capacity > 0 && adults > roomData.Capacity {
			extraCount = adults - roomData.Capacity
		}

		extraCharge := 0.0
		if rmInput.ExtraPersonCharge != nil {
			extraCharge = *rmInput.ExtraPersonCharge
		} else if extraCount > 0 && roomData.ExtraPersonRate > 0 {
			extraCharge = float64(extraCount * roomData.ExtraPersonRate * totalNight)
		}

		ratePlan := rmInput.RatePlan
		if ratePlan == "" {
			ratePlan = "Standard Rate"
		}

		availUnits, _ := s.reservationRepo.GetAvailableRoomUnits(rmInput.RoomId, checkinDate, checkoutDate, "")

		if wkActive {
			anyWeekendActive = true
		}

		discAmount, discType := computeRoomDiscount(finalRoomRate, rmInput.Discount, rmInput.DiscountType)
		roomTotal += finalRoomRate
		extraPersonTotal += extraCharge
		roomDiscountTotal += discAmount

		roomBreakdowns = append(roomBreakdowns, dto.RoomQuoteBreakdown{
			RoomId:            rmInput.RoomId,
			RoomName:          roomData.Name,
			RoomRateId:        rmInput.RoomRateId,
			RateName:          rateName,
			RatePlan:          ratePlan,
			NightlyRate:       nightlyRate,
			WeekendRate:       wkRate,
			WeekendRateActive: wkActive,
			TotalNight:        totalNight,
			TotalRate:         finalRoomRate,
			Discount:          discAmount,
			DiscountType:      discType,
			ExtraPersonCount:  extraCount,
			ExtraPersonCharge: extraCharge,
			AvailableUnits:    len(availUnits),
			NightlyBreakdown:  nightlyList,
		})
	}

	if req.ExtraPersonTotal != nil {
		extraPersonTotal = *req.ExtraPersonTotal
	}

	mergedExtras, err := s.resolveExtraInputs(mergeExtraInputs(req.Extras, req.Inclusions), totalNight, totalGuests)
	if err != nil {
		return nil, err
	}
	extrasTotal := 0.0
	for _, ex := range mergedExtras {
		qty := ex.Quantity
		if qty <= 0 {
			qty = 1
		}
		extrasTotal += float64(qty) * ex.UnitPrice
	}

	offerDiscount := 0.0
	if req.OfferCode != nil && strings.TrimSpace(*req.OfferCode) != "" {
		codeTrimmed := strings.TrimSpace(*req.OfferCode)
		pct, fixed, err := s.validateOfferCode(codeTrimmed, checkinDate, totalNight)
		if err != nil {
			return nil, err
		}
		offerData, _ := s.roomRepo.GetOfferByCode(codeTrimmed)
		for i := range roomBreakdowns {
			updatedNights, roomOfferDisc, _ := applyOfferPerNight(roomBreakdowns[i].NightlyBreakdown, codeTrimmed, pct, fixed, offerData)
			roomBreakdowns[i].NightlyBreakdown = updatedNights
			offerDiscount += roomOfferDisc
		}
	}

	discountTotal := roomDiscountTotal + req.DiscountAmount + offerDiscount
	surcharge := req.CreditCardSurcharge

	includeTax := true
	if req.IncludeTax != nil {
		includeTax = *req.IncludeTax
	}
	taxRate := 11.0
	if req.TaxRate != nil {
		taxRate = *req.TaxRate
	}

	subtotal := roomTotal + extraPersonTotal + extrasTotal - discountTotal + surcharge
	if subtotal < 0 {
		subtotal = 0
	}

	taxAmount := 0.0
	if includeTax && taxRate > 0 {
		taxAmount = math.Round(subtotal * (taxRate / 100.0))
	}

	grandTotal := subtotal + taxAmount
	balanceDue := math.Max(0, grandTotal-req.TotalReceived)

	return &dto.QuoteResponse{
		CheckInDate:         checkinDate.Format("2006-01-02"),
		CheckOutDate:        checkoutDate.Format("2006-01-02"),
		TotalNight:          totalNight,
		WeekendRateActive:   anyWeekendActive,
		Rooms:               roomBreakdowns,
		RoomTotal:           roomTotal,
		ExtraPersonTotal:    extraPersonTotal,
		ExtrasTotal:         extrasTotal,
		InclusionsTotal:     extrasTotal,
		DiscountTotal:       discountTotal,
		CreditCardSurcharge: surcharge,
		IncludeTax:          includeTax,
		TaxRate:             taxRate,
		TaxAmount:           taxAmount,
		GrandTotal:          grandTotal,
		TotalReceived:       req.TotalReceived,
		BalanceDue:          balanceDue,
	}, nil
}

// recalculateSummary recomputes extras total, received payments, tax, grand total, balance due,
// and transaction status for the reservation identified by reservationId and persists the updated record.
func (s *reservationService) recalculateSummary(reservationId string) error {
	res, err := s.reservationRepo.GetById(reservationId)
	if err != nil {
		return err
	}

	extrasSum := 0.0
	for _, ex := range res.Extras {
		extrasSum += ex.TotalPrice
	}

	receivedSum := 0.0
	for _, p := range res.Payments {
		if strings.ToLower(p.Status) != "refunded" {
			receivedSum += p.Amount
		}
	}

	res.ExtrasTotal = extrasSum
	if len(res.Payments) > 0 {
		res.TotalReceived = receivedSum
		res.Deposit = int(math.Round(receivedSum))
	}

	roomTotal := res.RoomTotal
	if roomTotal == 0 {
		roomTotal = float64(res.Price * res.TotalNight)
	}

	subtotal := roomTotal + res.ExtraPersonTotal + res.ExtrasTotal - res.DiscountAmount + res.CreditCardSurcharge
	if subtotal < 0 {
		subtotal = 0
	}
	taxAmount := 0.0
	if res.IncludeTax && res.TaxRate > 0 {
		taxAmount = math.Round(subtotal * (res.TaxRate / 100.0))
	}
	grandTotal := subtotal + taxAmount

	res.TaxAmount = taxAmount
	res.TotalAmount = grandTotal
	res.NetAmount = grandTotal
	res.TotalPrice = int(math.Round(grandTotal))
	res.BalanceDue = math.Max(0, grandTotal-res.TotalReceived)

	if res.TotalReceived >= grandTotal && grandTotal > 0 {
		res.TransactionStatus = TransactionStatusPaid
	} else if res.TotalReceived > 0 {
		res.TransactionStatus = TransactionStatusDownPayment
	} else {
		res.TransactionStatus = TransactionStatusUnpaid
	}
	res.UpdatedAt = time.Now()

	return s.reservationRepo.Update(res, reservationId)
}

// ValidateOfferCode validates a promo/offer code against the requested dates and optionally computes the discount
// amount from req.RoomTotal or the room's calculated rate. Returns Valid=false in the response for business rule failures.
func (s *reservationService) ValidateOfferCode(req *dto.ValidateOfferRequest) (*dto.ValidateOfferResponse, error) {
	code := strings.TrimSpace(req.Code)
	if code == "" {
		return nil, errors.New("offer code is required")
	}
	_, _, checkinDate, checkoutDate, totalNight, err := parseBookingDates(req.CheckInDate, req.CheckOutDate)
	if err != nil {
		return nil, err
	}

	pct, fixed, err := s.validateOfferCode(code, checkinDate, totalNight)
	if err != nil {
		return &dto.ValidateOfferResponse{
			Valid:   false,
			Code:    code,
			Message: err.Error(),
		}, nil
	}

	offerData, _ := s.roomRepo.GetOfferByCode(code)
	var nightly []dto.NightlyRateBreakdown
	if strings.TrimSpace(req.RoomId) != "" {
		if roomData, rErr := s.roomRepo.GetById(strings.TrimSpace(req.RoomId)); rErr == nil && roomData != nil {
			_, _, _, _, _, nightly = s.calculateRoomPricing(roomData, req.RoomRateId, checkinDate, checkoutDate, totalNight)
		}
	}
	if len(nightly) == 0 {
		perNight := 0.0
		if totalNight > 0 {
			perNight = req.RoomTotal / float64(totalNight)
		}
		nightly = make([]dto.NightlyRateBreakdown, 0, totalNight)
		for d := 0; d < totalNight; d++ {
			nd := checkinDate.AddDate(0, 0, d)
			wd := nd.Weekday()
			nightly = append(nightly, dto.NightlyRateBreakdown{
				Date:      nd.Format("2006-01-02"),
				DayOfWeek: wd.String(),
				IsWeekend: wd == time.Saturday || wd == time.Sunday,
				Rate:      perNight,
				FinalRate: perNight,
			})
		}
	}

	nightlyDetails, discountAmount, eligibleNights := applyOfferPerNight(nightly, code, pct, fixed, offerData)
	discountType := "fixed"
	if fixed <= 0 && pct > 0 {
		discountType = "percentage"
	}

	title := code
	minNights := 1
	if offerData != nil {
		if offerData.Title != "" {
			title = offerData.Title
		}
		if offerData.MinNights > 0 {
			minNights = offerData.MinNights
		}
	}

	return &dto.ValidateOfferResponse{
		Valid:          true,
		Code:           code,
		Title:          title,
		DiscountType:   discountType,
		DiscountPct:    pct,
		DiscountFixed:  fixed,
		DiscountAmount: discountAmount,
		MinNights:      minNights,
		EligibleNights: eligibleNights,
		TotalNights:    totalNight,
		NightlyDetails: nightlyDetails,
		Message:        "Offer code is valid",
	}, nil
}
