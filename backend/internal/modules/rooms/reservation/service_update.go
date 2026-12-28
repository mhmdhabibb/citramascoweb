package reservation

import (
	"citramascoweb-backend/internal/dto"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/google/uuid"
)

// applyUpdateContactFields applies any non-empty guest contact, identity, and booking metadata fields
// from req onto reservation, parsing DateOfBirth when supplied.
func (s *reservationService) applyUpdateContactFields(reservation *Reservation, req *dto.UpdateReservationRequest) error {
	var pc dto.PrimaryContactInput
	if req.PrimaryContact != nil {
		pc = *req.PrimaryContact
	}
	if req.GuestId != nil {
		reservation.GuestId = req.GuestId
	}
	if req.MemberId != nil {
		reservation.MemberId = trimNonEmptyPtr(req.MemberId)
	}
	if strings.TrimSpace(req.Title) != "" {
		reservation.Title = strings.TrimSpace(req.Title)
	}
	if v := firstNonEmpty(req.FirstName, pc.FirstName); v != "" {
		reservation.FirstName = v
	}
	if v := firstNonEmpty(req.LastName, pc.LastName); v != "" {
		reservation.LastName = v
	}
	if req.FullName != "" {
		reservation.FullName = req.FullName
	} else if req.FirstName != "" || req.LastName != "" || pc.FirstName != "" || pc.LastName != "" {
		reservation.FullName = strings.TrimSpace(reservation.FirstName + " " + reservation.LastName)
	}
	if strings.TrimSpace(req.DateOfBirth) != "" {
		dob, err := dto.ParseCustomDate(strings.TrimSpace(req.DateOfBirth))
		if err != nil {
			return errors.New("invalid date_of_birth format")
		}
		reservation.DateOfBirth = dob
	}
	if strings.TrimSpace(req.Nationality) != "" {
		reservation.Nationality = strings.TrimSpace(req.Nationality)
	}
	if v := firstNonEmpty(req.Email, pc.Email); v != "" {
		reservation.Email = v
	}
	if v := firstNonEmpty(req.Phone, req.PhoneNumber, pc.Phone, pc.PhoneNumber); v != "" {
		reservation.Phone = v
	}
	if v := firstNonEmpty(req.Organization, req.Company, req.CompanyName, pc.Organization, pc.Company, pc.CompanyName); v != "" {
		reservation.Organization = v
	}
	if v := firstNonEmpty(req.City, pc.City); v != "" {
		reservation.City = v
	}
	if v := firstNonEmpty(req.Address, req.StreetAddress, pc.Address, pc.StreetAddress); v != "" {
		reservation.Address = v
	}
	if v := firstNonEmpty(req.Country, pc.Country); v != "" {
		reservation.Country = v
	}
	if v := firstNonEmpty(req.PostalCode, req.ZipCode, req.Postal, pc.PostalCode, pc.ZipCode, pc.Postal); v != "" {
		reservation.PostalCode = v
	}
	if req.IdentityTypeId != nil {
		reservation.IdentityTypeId = req.IdentityTypeId
	} else if pc.IdentityTypeId != nil {
		reservation.IdentityTypeId = pc.IdentityTypeId
	} else if idDocType := firstNonEmpty(req.IdentityTypeName, req.IdDocumentType, pc.IdentityTypeName, pc.IdDocumentType); idDocType != "" {
		if resolvedId, fallbackOther := s.resolveIdentityType(nil, idDocType); resolvedId != nil {
			reservation.IdentityTypeId = resolvedId
		} else if fallbackOther != "" {
			reservation.IdentityTypeOther = fallbackOther
		}
	}
	if v := firstNonEmpty(req.IdentityTypeOther, pc.IdentityTypeOther); v != "" {
		reservation.IdentityTypeOther = v
	}
	if v := firstNonEmpty(req.IdentityNumber, req.IdDocumentNumber, pc.IdentityNumber, pc.IdDocumentNumber); v != "" {
		reservation.IdentityNumber = v
	}
	if strings.TrimSpace(req.PurposeOfStay) != "" {
		reservation.PurposeOfStay = strings.TrimSpace(req.PurposeOfStay)
	}
	if strings.TrimSpace(req.BookedBy) != "" {
		reservation.BookedBy = strings.TrimSpace(req.BookedBy)
	}
	return nil
}

// applyUpdateRooms updates either single-room legacy fields or replaces all reservation_rooms lines from req,
// checking physical unit availability and computing updated room, extra person, discount, and weekend-rate totals.
func (s *reservationService) applyUpdateRooms(
	id string,
	reservation *Reservation,
	req *dto.UpdateReservationRequest,
	checkinDate, checkoutDate time.Time,
	totalNight int,
	datesChanged bool,
) (roomTotal, extraPersonTotal, roomDiscountTotal float64, anyWeekendActive bool, err error) {
	if len(req.Rooms) == 0 {
		roomChanged := false
		if req.RoomId != "" && req.RoomId != reservation.RoomId {
			reservation.RoomId = req.RoomId
			roomChanged = true
		}
		if req.RoomUnitId != nil {
			if *req.RoomUnitId != "" {
				unitOk, uErr := s.reservationRepo.IsRoomUnitAvailable(*req.RoomUnitId, checkinDate, checkoutDate, id)
				if uErr != nil {
					return 0, 0, 0, false, uErr
				}
				if !unitOk {
					return 0, 0, 0, false, errors.New("selected room unit is not available for the selected dates")
				}
			}
			reservation.RoomUnitId = req.RoomUnitId
		}
		if req.RoomRateId != nil {
			reservation.RoomRateId = req.RoomRateId
		}
		if req.RatePlan != "" {
			reservation.RatePlan = req.RatePlan
		}
		if req.NumberOfAdult != 0 {
			reservation.NumberOfAdult = req.NumberOfAdult
		}
		if req.NumberOfChildren != nil {
			reservation.NumberOfChildren = req.NumberOfChildren
		}
		if req.NumberOfInfant != nil {
			reservation.NumberOfInfant = *req.NumberOfInfant
		}

		roomData, rErr := s.roomRepo.GetById(reservation.RoomId)
		if rErr != nil {
			return 0, 0, 0, false, fmt.Errorf("room not found: %v", rErr)
		}

		if req.TotalRate != nil && *req.TotalRate >= 0 {
			roomTotal = *req.TotalRate
		} else if reservation.KeepCurrentRates && reservation.RoomTotal > 0 && !roomChanged {
			roomTotal = reservation.RoomTotal
			anyWeekendActive = reservation.WeekendRateActive
		} else if !reservation.KeepCurrentRates && (datesChanged || roomChanged || req.RoomRateId != nil || reservation.RoomTotal == 0) {
			nightlyRate, _, _, wkActive, computedTotal, _ := s.calculateRoomPricing(
				roomData, reservation.RoomRateId, checkinDate, checkoutDate, totalNight,
			)
			reservation.Price = int(math.Round(nightlyRate))
			roomTotal = computedTotal
			anyWeekendActive = wkActive
		} else {
			roomTotal = float64(reservation.Price * reservation.TotalNight)
			if reservation.RoomTotal > 0 {
				roomTotal = reservation.RoomTotal
			}
			anyWeekendActive = reservation.WeekendRateActive
		}
		return roomTotal, 0, 0, anyWeekendActive, nil
	}

	newRooms := make([]ReservationRoom, 0, len(req.Rooms))
	usedUnits := make(map[string]bool)
	totalAdults, totalChildren, totalInfants := 0, 0, 0

	var fallbackOfferCode *string
	if req.IsOffer == nil || *req.IsOffer {
		fallbackOfferCode = trimNonEmptyPtr(req.OfferCode)
	}
	var fallbackUnitId *string
	if len(req.Rooms) == 1 {
		fallbackUnitId = trimNonEmptyPtr(req.RoomUnitId, req.UnitId)
	}

	for _, rmIn := range req.Rooms {
		roomData, rErr := s.roomRepo.GetById(rmIn.RoomId)
		if rErr != nil {
			return 0, 0, 0, false, fmt.Errorf("room not found: %v", rErr)
		}
		rmIn.RoomUnitId = trimNonEmptyPtr(rmIn.RoomUnitId, rmIn.UnitId, fallbackUnitId)
		if rmIn.RoomUnitId != nil && *rmIn.RoomUnitId != "" {
			if usedUnits[*rmIn.RoomUnitId] {
				return 0, 0, 0, false, errors.New("cannot assign the same physical room unit twice")
			}
			unitOk, uErr := s.reservationRepo.IsRoomUnitAvailable(*rmIn.RoomUnitId, checkinDate, checkoutDate, id)
			if uErr != nil {
				return 0, 0, 0, false, uErr
			}
			if !unitOk {
				return 0, 0, 0, false, errors.New("selected room unit is not available for the selected dates")
			}
			usedUnits[*rmIn.RoomUnitId] = true
		}

		effectiveRoomRateId := trimNonEmptyPtr(rmIn.RoomRateId, req.RoomRateId, roomData.RoomRateId)
		effectiveOfferCode := trimNonEmptyPtr(rmIn.OfferCode, fallbackOfferCode)

		nightlyRate, _, _, wkActive, computedTotal, _ := s.calculateRoomPricing(
			roomData, effectiveRoomRateId, checkinDate, checkoutDate, totalNight,
		)
		finalRoomRate := computedTotal
		if rmIn.TotalRate != nil && *rmIn.TotalRate >= 0 {
			finalRoomRate = *rmIn.TotalRate
		}

		adults := rmIn.Adults
		if adults <= 0 {
			adults = 1
		}
		extraCount := 0
		if rmIn.ExtraPersonCount != nil {
			extraCount = *rmIn.ExtraPersonCount
		} else if roomData.Capacity > 0 && adults > roomData.Capacity {
			extraCount = adults - roomData.Capacity
		}
		extraCharge := 0.0
		if rmIn.ExtraPersonCharge != nil {
			extraCharge = *rmIn.ExtraPersonCharge
		} else if extraCount > 0 && roomData.ExtraPersonRate > 0 {
			extraCharge = float64(extraCount * roomData.ExtraPersonRate * totalNight)
		}

		ratePlan := rmIn.RatePlan
		if ratePlan == "" {
			ratePlan = "Standard Rate"
		}
		if wkActive {
			anyWeekendActive = true
		}

		roomRowId := uuid.New().String()
		roomGuests := make([]ReservationGuest, 0, len(rmIn.Guests))
		for _, gIn := range rmIn.Guests {
			roomGuests = append(roomGuests, buildReservationGuestRow(id, &roomRowId, gIn))
		}

		discAmount, discType := computeRoomDiscount(finalRoomRate, rmIn.Discount, rmIn.DiscountType)
		newRooms = append(newRooms, ReservationRoom{
			Id:                roomRowId,
			ReservationId:     id,
			RoomId:            rmIn.RoomId,
			RoomRateId:        effectiveRoomRateId,
			RoomUnitId:        rmIn.RoomUnitId,
			RatePlan:          ratePlan,
			OfferCode:         effectiveOfferCode,
			NightlyRate:       nightlyRate,
			WeekendRateActive: wkActive,
			TotalNight:        totalNight,
			TotalRate:         finalRoomRate,
			Discount:          discAmount,
			DiscountType:      discType,
			Adults:            adults,
			Children:          rmIn.Children,
			Infants:           rmIn.Infants,
			ExtraPersonCount:  extraCount,
			ExtraPersonCharge: extraCharge,
			KeepCurrentRate:   rmIn.KeepCurrentRate,
			Guests:            roomGuests,
			CreatedAt:         time.Now(),
			UpdatedAt:         time.Now(),
		})

		roomTotal += finalRoomRate
		extraPersonTotal += extraCharge
		roomDiscountTotal += discAmount
		totalAdults += adults
		totalChildren += rmIn.Children
		totalInfants += rmIn.Infants
	}

	if err := s.reservationRepo.ReplaceRooms(id, newRooms); err != nil {
		return 0, 0, 0, false, err
	}
	reservation.RoomId = newRooms[0].RoomId
	reservation.RoomUnitId = newRooms[0].RoomUnitId
	reservation.RoomRateId = newRooms[0].RoomRateId
	reservation.RatePlan = newRooms[0].RatePlan
	reservation.Price = int(math.Round(newRooms[0].NightlyRate))
	reservation.NumberOfAdult = totalAdults
	reservation.NumberOfChildren = &totalChildren
	reservation.NumberOfInfant = totalInfants
	return roomTotal, extraPersonTotal, roomDiscountTotal, anyWeekendActive, nil
}

// applyUpdateOfferAndTotals reconciles offer code changes and quotas, applies surcharge, discounts, tax,
// received payments, balance due, and transaction status onto reservation.
func (s *reservationService) applyUpdateOfferAndTotals(
	reservation *Reservation,
	req *dto.UpdateReservationRequest,
	checkinDate time.Time,
	totalNight int,
	roomTotal, extraPersonTotal, roomDiscountTotal float64,
) error {
	isOffer := reservation.IsOffer != nil && *reservation.IsOffer
	if req.IsOffer != nil {
		isOffer = *req.IsOffer
	}
	offerCode := ""
	if reservation.OfferCode != nil {
		offerCode = *reservation.OfferCode
	}
	if req.OfferCode != nil {
		offerCode = strings.TrimSpace(*req.OfferCode)
		if offerCode != "" && req.IsOffer == nil {
			isOffer = true
		}
	}

	if reservation.OfferCode != nil && *reservation.OfferCode != "" && (offerCode != *reservation.OfferCode || !isOffer) {
		_ = s.roomRepo.IncrementOfferQuota(*reservation.OfferCode)
		reservation.OfferCode = nil
		isFalse := false
		reservation.IsOffer = &isFalse
	}

	offerDiscount := 0.0
	if isOffer && offerCode != "" {
		var pct int
		var fixed float64
		if reservation.OfferCode == nil || *reservation.OfferCode != offerCode {
			var err error
			pct, fixed, err = s.validateOfferCode(offerCode, checkinDate, totalNight)
			if err != nil {
				return err
			}
			_ = s.roomRepo.DecrementOfferQuota(offerCode)
		} else if offerData, err := s.roomRepo.GetOfferByCode(offerCode); err == nil {
			if strings.EqualFold(offerData.DiscountType, "fixed") && offerData.DiscountValue > 0 {
				fixed = offerData.DiscountValue
			} else if offerData.Discount != nil && *offerData.Discount > 0 {
				pct = *offerData.Discount
			} else if offerData.DiscountValue > 0 {
				pct = int(offerData.DiscountValue)
			}
		}
		offerData, _ := s.roomRepo.GetOfferByCode(offerCode)
		checkoutDate := checkinDate.AddDate(0, 0, totalNight)
		if len(reservation.Rooms) > 0 {
			for _, rm := range reservation.Rooms {
				if roomData, rErr := s.roomRepo.GetById(rm.RoomId); rErr == nil && roomData != nil {
					_, _, _, _, _, nightlyList := s.calculateRoomPricing(roomData, rm.RoomRateId, checkinDate, checkoutDate, totalNight)
					_, roomOfferDisc, _ := applyOfferPerNight(nightlyList, offerCode, pct, fixed, offerData)
					offerDiscount += roomOfferDisc
				}
			}
		} else if roomData, rErr := s.roomRepo.GetById(reservation.RoomId); rErr == nil && roomData != nil {
			_, _, _, _, _, nightlyList := s.calculateRoomPricing(roomData, reservation.RoomRateId, checkinDate, checkoutDate, totalNight)
			_, roomOfferDisc, _ := applyOfferPerNight(nightlyList, offerCode, pct, fixed, offerData)
			offerDiscount = roomOfferDisc
		}
		isTrue := true
		reservation.IsOffer = &isTrue
		reservation.OfferCode = &offerCode
	}

	if req.ExtraPersonTotal != nil {
		extraPersonTotal = *req.ExtraPersonTotal
	} else if len(req.Rooms) == 0 {
		extraPersonTotal = reservation.ExtraPersonTotal
	}
	reservation.RoomTotal = roomTotal
	reservation.ExtraPersonTotal = extraPersonTotal

	if req.DiscountAmount != nil {
		reservation.DiscountAmount = *req.DiscountAmount + roomDiscountTotal + offerDiscount
	} else if len(req.Rooms) > 0 || offerDiscount > 0 {
		reservation.DiscountAmount = roomDiscountTotal + offerDiscount
	}

	if req.CreditCardSurcharge != nil {
		reservation.CreditCardSurcharge = *req.CreditCardSurcharge
	}
	if req.IncludeTax != nil {
		reservation.IncludeTax = *req.IncludeTax
	}
	if req.TaxRate != nil {
		reservation.TaxRate = *req.TaxRate
	}

	subtotal := math.Max(0, reservation.RoomTotal+reservation.ExtraPersonTotal+reservation.ExtrasTotal-reservation.DiscountAmount+reservation.CreditCardSurcharge)
	taxAmount := 0.0
	if reservation.IncludeTax && reservation.TaxRate > 0 {
		taxAmount = math.Round(subtotal * (reservation.TaxRate / 100.0))
	}
	grandTotal := subtotal + taxAmount

	if req.TotalReceived != nil {
		reservation.TotalReceived = *req.TotalReceived
		reservation.Deposit = int(math.Round(*req.TotalReceived))
	} else if req.Deposit != nil {
		reservation.Deposit = *req.Deposit
		reservation.TotalReceived = float64(*req.Deposit)
	}

	reservation.TaxAmount = taxAmount
	reservation.TotalAmount = grandTotal
	reservation.NetAmount = grandTotal
	reservation.TotalPrice = int(math.Round(grandTotal))
	reservation.BalanceDue = math.Max(0, grandTotal-reservation.TotalReceived)

	if req.TransactionStatus != "" {
		reservation.TransactionStatus = TransactionStatus(req.TransactionStatus)
	} else if reservation.TotalReceived >= grandTotal && grandTotal > 0 {
		reservation.TransactionStatus = TransactionStatusPaid
	} else if reservation.TotalReceived > 0 {
		reservation.TransactionStatus = TransactionStatusDownPayment
	}
	return nil
}

// Update updates an existing reservation identified by id with contact, date, room, extras, guests,
// offer, payment, status, and note fields from req, then persists and refreshes smartlock credentials.
func (s *reservationService) Update(id string, req *dto.UpdateReservationRequest) (*Reservation, error) {
	reservation, err := s.reservationRepo.GetById(id)
	if err != nil {
		return nil, err
	}
	if req.KeepCurrentRates != nil {
		reservation.KeepCurrentRates = *req.KeepCurrentRates
	}
	if err := s.applyUpdateContactFields(reservation, req); err != nil {
		return nil, err
	}

	datesChanged := false
	if req.CheckInDate != "" {
		checkinCustom, err := dto.ParseCustomDate(req.CheckInDate)
		if err != nil || checkinCustom == nil {
			return nil, errors.New("invalid check-in date format")
		}
		reservation.CheckinDate = checkinCustom
		datesChanged = true
	}
	if req.CheckOutDate != "" {
		checkoutCustom, err := dto.ParseCustomDate(req.CheckOutDate)
		if err != nil || checkoutCustom == nil {
			return nil, errors.New("invalid check-out date format")
		}
		reservation.CheckoutDate = checkoutCustom
		datesChanged = true
	}

	if reservation.CheckinDate == nil || reservation.CheckoutDate == nil {
		return nil, errors.New("check-in and check-out dates are required")
	}
	checkinDate := time.Time(*reservation.CheckinDate)
	checkoutDate := time.Time(*reservation.CheckoutDate)
	totalNight := int(checkoutDate.Sub(checkinDate).Hours() / 24)
	if totalNight <= 0 {
		return nil, errors.New("check-out date must be after check-in date")
	}
	reservation.TotalNight = totalNight

	roomTotal, extraPersonTotal, roomDiscountTotal, anyWeekendActive, err := s.applyUpdateRooms(
		id, reservation, req, checkinDate, checkoutDate, totalNight, datesChanged,
	)
	if err != nil {
		return nil, err
	}
	reservation.WeekendRateActive = anyWeekendActive

	if req.Extras != nil || req.Inclusions != nil {
		childrenCount := 0
		if reservation.NumberOfChildren != nil {
			childrenCount = *reservation.NumberOfChildren
		}
		mergedExtras, err := s.resolveExtraInputs(mergeExtraInputs(req.Extras, req.Inclusions), totalNight, reservation.NumberOfAdult+childrenCount)
		if err != nil {
			return nil, err
		}
		newExtras := make([]ReservationExtra, 0, len(mergedExtras))
		extrasSum := 0.0
		for _, exIn := range mergedExtras {
			ex := buildReservationExtra(id, exIn)
			extrasSum += ex.TotalPrice
			newExtras = append(newExtras, ex)
		}
		if err := s.reservationRepo.ReplaceExtras(id, newExtras); err != nil {
			return nil, err
		}
		reservation.ExtrasTotal = extrasSum
	} else {
		extras, _ := s.reservationRepo.GetExtrasByReservationId(id)
		extrasSum := 0.0
		for _, ex := range extras {
			extrasSum += ex.TotalPrice
		}
		reservation.ExtrasTotal = extrasSum
	}

	if req.Guests != nil {
		newGuests := make([]ReservationGuest, 0, len(req.Guests))
		for _, gIn := range req.Guests {
			newGuests = append(newGuests, buildReservationGuestRow(id, nil, gIn))
		}
		if err := s.reservationRepo.ReplaceGuests(id, newGuests); err != nil {
			return nil, err
		}
	}

	if err := s.applyUpdateOfferAndTotals(reservation, req, checkinDate, totalNight, roomTotal, extraPersonTotal, roomDiscountTotal); err != nil {
		return nil, err
	}

	if statusInput := firstNonEmpty(req.Status, req.BookingStatus); statusInput != "" {
		if !isValidReservationStatus(statusInput) {
			return nil, fmt.Errorf("invalid reservation status '%s'", statusInput)
		}
		reservation.Status = ReservationStatus(strings.ToLower(strings.TrimSpace(statusInput)))
	}
	if req.ChannelId != nil {
		reservation.ChannelId = req.ChannelId
	}
	if bs := firstNonEmpty(req.BookingSource, req.ReservationSource, req.Source); bs != "" {
		reservation.BookingSource = bs
	}
	if req.PaymentType != "" {
		reservation.PaymentType = strings.TrimSpace(req.PaymentType)
	}
	if req.PaymentMethod != "" {
		reservation.PaymentMethod = req.PaymentMethod
	} else if req.PaymentType != "" && reservation.PaymentMethod == "" {
		reservation.PaymentMethod = strings.TrimSpace(req.PaymentType)
	}
	var payCard dto.PaymentCardInput
	if req.PaymentCard != nil {
		payCard = *req.PaymentCard
	}
	if ct := firstNonEmpty(req.CardType, req.CardBrand, req.PaymentCardType, payCard.CardType); ct != "" {
		reservation.CardType = ct
	}
	if cn := firstNonEmpty(req.CardNumber, req.CardNumberMasked, req.CardLast4, req.PaymentCardNumber, payCard.CardNumber, payCard.CardNumberMasked, payCard.CardLast4, payCard.PaymentCardNumber); cn != "" {
		reservation.CardNumberMasked = maskCardNumber(cn)
		if reservation.CardType == "" {
			if brand := detectCardBrand(cn); brand != "" {
				reservation.CardType = brand
			}
		}
	}
	if req.IsEarlyCheckin != nil {
		reservation.IsEarlyCheckin = req.IsEarlyCheckin
	}
	if req.EstimatedArrivalTime != nil {
		reservation.EstimatedArrivalTime = req.EstimatedArrivalTime
	} else if arr := trimNonEmptyPtr(req.CheckInTime, req.ArrivalTime); arr != nil {
		reservation.EstimatedArrivalTime = arr
	}
	if req.EstimatedCheckoutTime != nil {
		reservation.EstimatedCheckoutTime = req.EstimatedCheckoutTime
	}
	if len(req.RoomPreferences) > 0 {
		reservation.RoomPreferences = strings.Join(req.RoomPreferences, ", ")
	}
	if sr := firstNonEmpty(req.SpecialRequests, req.GuestComments, req.Comments); sr != "" {
		reservation.SpecialRequests = sr
	}
	if req.Notes != "" {
		reservation.Notes = req.Notes
	}
	reservation.UpdatedAt = time.Now()

	if err := s.reservationRepo.Update(reservation, id); err != nil {
		return nil, err
	}
	if updated, err := s.reservationRepo.GetById(id); err == nil {
		s.generateAccessCredentialsForReservation(updated)
		return updated, nil
	}
	return s.reservationRepo.GetById(id)
}
