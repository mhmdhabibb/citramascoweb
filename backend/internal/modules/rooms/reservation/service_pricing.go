package reservation

import (
	"citramascoweb-backend/internal/dto"
	"citramascoweb-backend/internal/modules/rooms"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"
)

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
		})
	}

	// Display nightly rate: weekend rate when weekend is active and differs, else base rate
	nightlyRate = baseRate
	if weekendActive && wkRate > 0 {
		nightlyRate = wkRate
	}

	return nightlyRate, wkRate, rateName, weekendActive, sum, breakdown
}

// validateOfferCode checks that offerCode exists, is active for both today and checkinDate, has remaining quota,
// and satisfies minimum night requirements. It returns either a percentage discount or fixed discount amount.
func (s *reservationService) validateOfferCode(offerCode string, checkinDate time.Time, totalNight int) (discountPct int, discountFixed float64, err error) {
	offerData, err := s.roomRepo.GetOfferByCode(offerCode)
	if err != nil {
		return 0, 0, errors.New("invalid offer code")
	}

	now := time.Now().UTC()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	if offerData.ValidStart != nil && today.Before(time.Time(*offerData.ValidStart)) {
		return 0, 0, errors.New("offer code is not active yet")
	}
	if offerData.ValidEnd != nil && today.After(time.Time(*offerData.ValidEnd)) {
		return 0, 0, errors.New("offer code has expired")
	}
	if offerData.ValidStart != nil && checkinDate.Before(time.Time(*offerData.ValidStart)) {
		return 0, 0, errors.New("offer code is not active ")
	}
	if offerData.ValidEnd != nil && checkinDate.After(time.Time(*offerData.ValidEnd)) {
		return 0, 0, errors.New("offer code has expired ")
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
		pct, fixed, err := s.validateOfferCode(strings.TrimSpace(*req.OfferCode), checkinDate, totalNight)
		if err != nil {
			return nil, err
		}
		if fixed > 0 {
			offerDiscount = fixed
		} else if pct > 0 {
			offerDiscount = roomTotal * float64(pct) / 100.0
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

	roomTotal := req.RoomTotal
	if roomTotal <= 0 && strings.TrimSpace(req.RoomId) != "" {
		if roomData, rErr := s.roomRepo.GetById(strings.TrimSpace(req.RoomId)); rErr == nil && roomData != nil {
			_, _, _, _, computedTotal, _ := s.calculateRoomPricing(roomData, req.RoomRateId, checkinDate, checkoutDate, totalNight)
			roomTotal = computedTotal
		}
	}

	discountAmount := fixed
	discountType := "fixed"
	if fixed <= 0 && pct > 0 {
		discountType = "percentage"
		discountAmount = math.Round(roomTotal * float64(pct) / 100.0)
	}

	title := code
	minNights := 1
	if offerData, oErr := s.roomRepo.GetOfferByCode(code); oErr == nil && offerData != nil {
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
		Message:        "Offer code is valid",
	}, nil
}
