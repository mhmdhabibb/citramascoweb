package reservation

import (
	"citramascoweb-backend/internal/dto"
	"citramascoweb-backend/internal/modules/crm/guest"
	"citramascoweb-backend/internal/modules/rooms/room"
	"citramascoweb-backend/pkg/utils"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/google/uuid"
)

type resolvedContact struct {
	GuestId           *string
	Title             string
	FirstName         string
	LastName          string
	FullName          string
	DateOfBirth       *dto.CustomDate
	Nationality       string
	Email             string
	Phone             string
	Address           string
	Organization      string
	City              string
	Country           string
	PostalCode        string
	IdentityTypeId    *string
	IdentityTypeOther string
	IdentityNumber    string
	PurposeOfStay     string
	BookedBy          string
}

// parseBookingDates validates and parses check-in and check-out date strings into CustomDate and time.Time values,
// ensuring check-out is after check-in and returning the total number of nights.
func parseBookingDates(checkInStr, checkOutStr string) (*dto.CustomDate, *dto.CustomDate, time.Time, time.Time, int, error) {
	if checkInStr == "" {
		return nil, nil, time.Time{}, time.Time{}, 0, errors.New("check-in date is required")
	}
	checkinCustom, err := dto.ParseCustomDate(checkInStr)
	if err != nil || checkinCustom == nil {
		return nil, nil, time.Time{}, time.Time{}, 0, errors.New("invalid check-in date format")
	}
	checkinDate := time.Time(*checkinCustom)

	if checkOutStr == "" {
		return nil, nil, time.Time{}, time.Time{}, 0, errors.New("check-out date is required")
	}
	checkoutCustom, err := dto.ParseCustomDate(checkOutStr)
	if err != nil || checkoutCustom == nil {
		return nil, nil, time.Time{}, time.Time{}, 0, errors.New("invalid check-out date format")
	}
	checkoutDate := time.Time(*checkoutCustom)

	totalNight := int(checkoutDate.Sub(checkinDate).Hours() / 24)
	if totalNight <= 0 {
		return nil, nil, time.Time{}, time.Time{}, 0, errors.New("check-out date must be after check-in date")
	}
	return checkinCustom, checkoutCustom, checkinDate, checkoutDate, totalNight, nil
}

// resolveStoreContact extracts and validates primary guest contact details from a CreateReservationRequest,
// autofills missing fields from an existing guest profile when GuestId is provided, defaults Country/Nationality,
// and synchronizes the guest profile record.
func (s *reservationService) resolveStoreContact(req *dto.CreateReservationRequest) (*resolvedContact, error) {
	var pc dto.PrimaryContactInput
	if req.PrimaryContact != nil {
		pc = *req.PrimaryContact
	}
	var dateOfBirth *dto.CustomDate
	if strings.TrimSpace(req.DateOfBirth) != "" {
		parsedDob, err := dto.ParseCustomDate(strings.TrimSpace(req.DateOfBirth))
		if err != nil {
			return nil, errors.New("invalid date_of_birth format")
		}
		dateOfBirth = parsedDob
	}

	identityTypeId := req.IdentityTypeId
	if identityTypeId == nil {
		identityTypeId = pc.IdentityTypeId
	}
	idDocType := firstNonEmpty(req.IdentityTypeName, req.IdDocumentType, pc.IdentityTypeName, pc.IdDocumentType)
	idTypeOther := firstNonEmpty(req.IdentityTypeOther, pc.IdentityTypeOther)
	if identityTypeId == nil && idDocType != "" {
		resolvedId, fallbackOther := s.resolveIdentityType(nil, idDocType)
		if resolvedId != nil {
			identityTypeId = resolvedId
		} else if idTypeOther == "" {
			idTypeOther = fallbackOther
		}
	}

	c := &resolvedContact{
		GuestId:           req.GuestId,
		Title:             strings.TrimSpace(req.Title),
		FirstName:         firstNonEmpty(req.FirstName, pc.FirstName),
		LastName:          firstNonEmpty(req.LastName, pc.LastName),
		FullName:          strings.TrimSpace(req.FullName),
		Nationality:       strings.TrimSpace(req.Nationality),
		DateOfBirth:       dateOfBirth,
		Email:             firstNonEmpty(req.Email, pc.Email),
		Phone:             firstNonEmpty(req.Phone, req.PhoneNumber, pc.Phone, pc.PhoneNumber),
		Address:           firstNonEmpty(req.Address, req.StreetAddress, pc.Address, pc.StreetAddress),
		Organization:      firstNonEmpty(req.Organization, req.Company, req.CompanyName, pc.Organization, pc.Company, pc.CompanyName),
		City:              firstNonEmpty(req.City, pc.City),
		Country:           firstNonEmpty(req.Country, pc.Country),
		PostalCode:        firstNonEmpty(req.PostalCode, req.ZipCode, req.Postal, pc.PostalCode, pc.ZipCode, pc.Postal),
		IdentityTypeId:    identityTypeId,
		IdentityTypeOther: idTypeOther,
		IdentityNumber:    firstNonEmpty(req.IdentityNumber, req.IdDocumentNumber, pc.IdentityNumber, pc.IdDocumentNumber),
		PurposeOfStay:     strings.TrimSpace(req.PurposeOfStay),
		BookedBy:          strings.TrimSpace(req.BookedBy),
	}

	var existingGuest *guest.Guest
	if c.GuestId != nil && *c.GuestId != "" {
		g, err := s.reservationRepo.GetGuestById(*c.GuestId)
		if err != nil {
			return nil, fmt.Errorf("guest profile not found: %v", err)
		}
		existingGuest = g
		fillContactFromGuest(c, existingGuest)
	}

	if c.FullName == "" {
		c.FullName = strings.TrimSpace(c.FirstName + " " + c.LastName)
	} else if c.FirstName == "" {
		parts := strings.Fields(c.FullName)
		if len(parts) > 0 {
			c.FirstName = parts[0]
			if len(parts) > 1 {
				c.LastName = strings.Join(parts[1:], " ")
			}
		}
	}

	if c.FullName == "" {
		return nil, errors.New("guest first name or full name is required")
	}
	if len(req.Rooms) > 0 && c.Phone == "" && c.Email == "" {
		return nil, errors.New("phone number or email is required")
	}
	if c.Country == "" {
		c.Country = "Indonesia"
	}
	if c.Nationality == "" {
		c.Nationality = c.Country
	}

	s.syncStoreGuestProfile(c, existingGuest, req.SaveGuestProfile)
	return c, nil
}

// fillContactFromGuest populates empty fields on c using values from the existing guest record g.
func fillContactFromGuest(c *resolvedContact, g *guest.Guest) {
	if c.Title == "" {
		c.Title = g.Title
	}
	if c.FirstName == "" {
		c.FirstName = g.FirstName
	}
	if c.LastName == "" {
		c.LastName = g.LastName
	}
	if c.DateOfBirth == nil && g.DateOfBirth != nil {
		c.DateOfBirth = g.DateOfBirth
	}
	if c.Nationality == "" {
		c.Nationality = g.Nationality
	}
	if c.Email == "" {
		c.Email = g.Email
	}
	if c.Phone == "" {
		c.Phone = g.Phone
	}
	if c.Organization == "" {
		c.Organization = g.Organization
	}
	if c.City == "" {
		c.City = g.City
	}
	if c.Address == "" {
		c.Address = g.Address
	}
	if c.Country == "" {
		c.Country = g.Country
		if c.Country == "" {
			c.Country = g.Nationality
		}
	}
	if c.PostalCode == "" {
		c.PostalCode = g.PostalCode
	}
	if c.IdentityTypeId == nil {
		c.IdentityTypeId = g.IdentityTypeId
	}
	if c.IdentityTypeOther == "" {
		c.IdentityTypeOther = g.IdentityTypeOther
	}
	if c.IdentityNumber == "" {
		c.IdentityNumber = g.IdentityNumber
	}
}

// syncStoreGuestProfile updates existingGuest with newly provided contact details, or finds/creates a guest profile
// when saveFlag is true or both phone and first name are present.
func (s *reservationService) syncStoreGuestProfile(c *resolvedContact, existingGuest *guest.Guest, saveFlag *bool) {
	applyFields := func(g *guest.Guest) bool {
		changed := false
		if c.Organization != "" && g.Organization != c.Organization {
			g.Organization = c.Organization
			changed = true
		}
		if c.City != "" && g.City != c.City {
			g.City = c.City
			changed = true
		}
		if c.PostalCode != "" && g.PostalCode != c.PostalCode {
			g.PostalCode = c.PostalCode
			changed = true
		}
		if c.Address != "" && g.Address != c.Address {
			g.Address = c.Address
			changed = true
		}
		if c.Country != "" && g.Country != c.Country {
			g.Country = c.Country
			g.Nationality = c.Country
			changed = true
		}
		if c.IdentityTypeId != nil && (g.IdentityTypeId == nil || *g.IdentityTypeId != *c.IdentityTypeId) {
			g.IdentityTypeId = c.IdentityTypeId
			changed = true
		}
		if c.IdentityNumber != "" && g.IdentityNumber != c.IdentityNumber {
			g.IdentityNumber = c.IdentityNumber
			changed = true
		}
		return changed
	}

	if existingGuest != nil {
		if applyFields(existingGuest) {
			existingGuest.UpdatedAt = time.Now()
			_ = s.reservationRepo.UpdateGuestProfile(existingGuest)
		}
		return
	}

	shouldSaveGuest := (saveFlag != nil && *saveFlag) || (c.Phone != "" && c.FirstName != "")
	if !shouldSaveGuest {
		return
	}

	if matched, err := s.reservationRepo.FindGuestByEmailOrPhone(c.Email, c.Phone); err == nil && matched != nil {
		gid := matched.Id
		c.GuestId = &gid
		applyFields(matched)
		matched.UpdatedAt = time.Now()
		_ = s.reservationRepo.UpdateGuestProfile(matched)
		return
	}

	newGuest := &guest.Guest{
		Id:             uuid.New().String(),
		FirstName:      c.FirstName,
		LastName:       c.LastName,
		IdentityTypeId: c.IdentityTypeId,
		IdentityNumber: c.IdentityNumber,
		Email:          c.Email,
		Phone:          c.Phone,
		Organization:   c.Organization,
		City:           c.City,
		Country:        c.Country,
		PostalCode:     c.PostalCode,
		Nationality:    c.Country,
		Address:        c.Address,
		GuestType:      "regular",
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
	}
	if err := s.reservationRepo.CreateGuestProfile(newGuest); err == nil {
		gid := newGuest.Id
		c.GuestId = &gid
	}
}

type builtRoomLines struct {
	Rooms             []ReservationRoom
	PrimaryRoomData   *rooms.Room
	RoomTotal         float64
	ExtraPersonTotal  float64
	RoomDiscountTotal float64
	TotalAdults       int
	TotalChildren     int
	TotalInfants      int
	AnyWeekendActive  bool
}

// buildStoreRoomLines normalizes single-room or multi-room booking inputs, validates room and unit availability,
// auto-assigns physical units when unallocated is false, calculates nightly pricing, extra person charges, and discounts,
// and returns the aggregated builtRoomLines.
func (s *reservationService) buildStoreRoomLines(
	reservationId string,
	req *dto.CreateReservationRequest,
	checkinDate, checkoutDate time.Time,
	totalNight int,
) (*builtRoomLines, error) {
	roomInputs := req.Rooms
	if len(roomInputs) == 0 {
		if req.RoomId == "" {
			return nil, errors.New("room_id or rooms is required")
		}
		adults := req.NumberOfAdult
		if adults <= 0 {
			adults = 1
		}
		children := 0
		if req.NumberOfChildren != nil {
			children = *req.NumberOfChildren
		}
		infants := 0
		if req.NumberOfInfant != nil {
			infants = *req.NumberOfInfant
		}
		unitPtr := req.RoomUnitId
		if unitPtr == nil {
			unitPtr = req.UnitId
		}
		roomInputs = []dto.ReservationRoomInput{{
			RoomId:          req.RoomId,
			RoomRateId:      req.RoomRateId,
			RoomUnitId:      unitPtr,
			RatePlan:        req.RatePlan,
			OfferCode:       req.OfferCode,
			Adults:          adults,
			Children:        children,
			Infants:         infants,
			TotalRate:       req.TotalRate,
			KeepCurrentRate: req.KeepCurrentRates != nil && *req.KeepCurrentRates,
		}}
	}

	availableRooms, err := s.reservationRepo.CheckAvailability(checkinDate, checkoutDate)
	if err != nil {
		return nil, fmt.Errorf("failed to check room availability: %v", err)
	}
	availMap := make(map[string]bool, len(availableRooms))
	for _, r := range availableRooms {
		availMap[r.Id] = true
	}

	var fallbackOfferCode *string
	if req.IsOffer == nil || *req.IsOffer {
		fallbackOfferCode = trimNonEmptyPtr(req.OfferCode)
	}
	var fallbackUnitId *string
	if len(roomInputs) == 1 {
		fallbackUnitId = trimNonEmptyPtr(req.RoomUnitId, req.UnitId)
	}

	res := &builtRoomLines{Rooms: make([]ReservationRoom, 0, len(roomInputs))}
	usedUnitIds := make(map[string]bool)

	for idx, rmIn := range roomInputs {
		roomData, err := s.roomRepo.GetById(rmIn.RoomId)
		if err != nil {
			return nil, fmt.Errorf("room not found: %v", err)
		}
		if idx == 0 {
			res.PrimaryRoomData = roomData
		}
		if strings.ToLower(strings.TrimSpace(string(roomData.Status))) == "maintenance" {
			return nil, errors.New("cannot process reservation: this room is currently under maintenance")
		}
		if !availMap[rmIn.RoomId] {
			return nil, fmt.Errorf("room '%s' is not available for the selected dates", roomData.Name)
		}

		rmIn.RoomUnitId = trimNonEmptyPtr(rmIn.RoomUnitId, rmIn.UnitId, fallbackUnitId)
		if rmIn.RoomUnitId != nil && *rmIn.RoomUnitId != "" {
			if usedUnitIds[*rmIn.RoomUnitId] {
				return nil, errors.New("cannot assign the same physical room unit twice in one reservation")
			}
			unitOk, err := s.reservationRepo.IsRoomUnitAvailable(*rmIn.RoomUnitId, checkinDate, checkoutDate, "")
			if err != nil {
				return nil, fmt.Errorf("invalid room unit: %v", err)
			}
			if !unitOk {
				return nil, errors.New("selected room unit is not available for the selected dates")
			}
			usedUnitIds[*rmIn.RoomUnitId] = true
		} else if !rmIn.Unallocated && !req.Unallocated {
			availUnits, err := s.reservationRepo.GetAvailableRoomUnits(rmIn.RoomId, checkinDate, checkoutDate, "")
			if err != nil {
				fmt.Printf("[WARN][RESERVATION-SERVICE] Failed to auto-assign room unit for room %s: %v\n", rmIn.RoomId, err)
			} else {
				for _, u := range availUnits {
					if !usedUnitIds[u.Id] {
						uid := u.Id
						rmIn.RoomUnitId = &uid
						usedUnitIds[uid] = true
						break
					}
				}
			}
		}

		effectiveRoomRateId := trimNonEmptyPtr(rmIn.RoomRateId, req.RoomRateId, roomData.RoomRateId)
		effectiveOfferCode := trimNonEmptyPtr(rmIn.OfferCode, fallbackOfferCode)

		nightlyRate, _, _, wkActive, computedTotalRate, _ := s.calculateRoomPricing(
			roomData, effectiveRoomRateId, checkinDate, checkoutDate, totalNight,
		)
		finalRoomRate := computedTotalRate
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
			ratePlan = req.RatePlan
		}
		if ratePlan == "" {
			ratePlan = "Standard Rate"
		}
		if wkActive {
			res.AnyWeekendActive = true
		}

		roomRowId := uuid.New().String()
		roomGuests := make([]ReservationGuest, 0, len(rmIn.Guests))
		for _, gIn := range rmIn.Guests {
			roomGuests = append(roomGuests, buildReservationGuestRow(reservationId, &roomRowId, gIn))
		}

		discAmount, discType := computeRoomDiscount(finalRoomRate, rmIn.Discount, rmIn.DiscountType)
		res.Rooms = append(res.Rooms, ReservationRoom{
			Id:                roomRowId,
			ReservationId:     reservationId,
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

		res.RoomTotal += finalRoomRate
		res.ExtraPersonTotal += extraCharge
		res.RoomDiscountTotal += discAmount
		res.TotalAdults += adults
		res.TotalChildren += rmIn.Children
		res.TotalInfants += rmIn.Infants
	}

	if req.ExtraPersonTotal != nil {
		res.ExtraPersonTotal = *req.ExtraPersonTotal
	}
	return res, nil
}

// Store validates and creates a new reservation with room lines, guests, extras, offer discounts, tax, and payment records.
// It also generates smartlock access credentials, sends deposit notifications, decrements offer quota, and dispatches confirmation email asynchronously.
func (s *reservationService) Store(req *dto.CreateReservationRequest, userId string) (*Reservation, error) {
	checkinCustom, checkoutCustom, checkinDate, checkoutDate, totalNight, err := parseBookingDates(req.CheckInDate, req.CheckOutDate)
	if err != nil {
		return nil, err
	}

	contact, err := s.resolveStoreContact(req)
	if err != nil {
		return nil, err
	}

	reservationId := uuid.New().String()
	builtRooms, err := s.buildStoreRoomLines(reservationId, req, checkinDate, checkoutDate, totalNight)
	if err != nil {
		return nil, err
	}

	mergedExtras, err := s.resolveExtraInputs(mergeExtraInputs(req.Extras, req.Inclusions), totalNight, builtRooms.TotalAdults+builtRooms.TotalChildren)
	if err != nil {
		return nil, err
	}
	reservationExtras := make([]ReservationExtra, 0, len(mergedExtras))
	extrasTotal := 0.0
	for _, exIn := range mergedExtras {
		ex := buildReservationExtra(reservationId, exIn)
		extrasTotal += ex.TotalPrice
		reservationExtras = append(reservationExtras, ex)
	}

	hasPrimaryGuest := false
	reservationGuests := make([]ReservationGuest, 0, len(req.Guests)+1)
	for _, gIn := range req.Guests {
		if gIn.IsPrimary {
			hasPrimaryGuest = true
		}
		reservationGuests = append(reservationGuests, buildReservationGuestRow(reservationId, nil, gIn))
	}
	for _, rm := range builtRooms.Rooms {
		for _, g := range rm.Guests {
			if g.IsPrimary {
				hasPrimaryGuest = true
			}
		}
	}
	if !hasPrimaryGuest && strings.TrimSpace(contact.FirstName) != "" {
		primaryRow := buildReservationGuestRow(reservationId, nil, dto.ReservationGuestInput{
			GuestId:        contact.GuestId,
			FirstName:      contact.FirstName,
			LastName:       contact.LastName,
			Email:          contact.Email,
			Phone:          contact.Phone,
			IdentityTypeId: contact.IdentityTypeId,
			IdentityNumber: contact.IdentityNumber,
			GuestCategory:  "adult",
			IsPrimary:      true,
		})
		reservationGuests = append([]ReservationGuest{primaryRow}, reservationGuests...)
	}

	var offerApplied *string
	isOfferVal := false
	offerDiscount := 0.0
	if req.OfferCode != nil && strings.TrimSpace(*req.OfferCode) != "" && (req.IsOffer == nil || *req.IsOffer) {
		codeTrimmed := strings.TrimSpace(*req.OfferCode)
		pct, fixed, err := s.validateOfferCode(codeTrimmed, checkinDate, totalNight)
		if err != nil {
			return nil, err
		}
		offerData, _ := s.roomRepo.GetOfferByCode(codeTrimmed)
		for _, rm := range builtRooms.Rooms {
			if roomData, rErr := s.roomRepo.GetById(rm.RoomId); rErr == nil && roomData != nil {
				_, _, _, _, _, nightlyList := s.calculateRoomPricing(roomData, rm.RoomRateId, checkinDate, checkoutDate, totalNight)
				_, roomOfferDisc, _ := applyOfferPerNight(nightlyList, codeTrimmed, pct, fixed, offerData)
				offerDiscount += roomOfferDisc
			}
		}
		offerApplied = &codeTrimmed
		isOfferVal = true
	}

	extraDiscount := 0.0
	if req.DiscountAmount != nil {
		extraDiscount = *req.DiscountAmount
	}
	discountTotal := builtRooms.RoomDiscountTotal + extraDiscount + offerDiscount

	surcharge := 0.0
	if req.CreditCardSurcharge != nil {
		surcharge = *req.CreditCardSurcharge
	}

	includeTax := len(req.Rooms) > 0 || req.TaxRate != nil
	if req.IncludeTax != nil {
		includeTax = *req.IncludeTax
	}
	taxRate := 11.0
	if req.TaxRate != nil {
		taxRate = *req.TaxRate
	}

	subtotal := math.Max(0, builtRooms.RoomTotal+builtRooms.ExtraPersonTotal+extrasTotal-discountTotal+surcharge)
	taxAmount := 0.0
	if includeTax && taxRate > 0 {
		taxAmount = math.Round(subtotal * (taxRate / 100.0))
	}
	grandTotal := subtotal + taxAmount

	totalReceived := float64(req.Deposit)
	if req.TotalReceived != nil {
		totalReceived = *req.TotalReceived
	}
	txStatus := TransactionStatusUnpaid
	if req.TransactionStatus != "" {
		txStatus = TransactionStatus(req.TransactionStatus)
	} else if totalReceived >= grandTotal && grandTotal > 0 {
		txStatus = TransactionStatusPaid
	} else if totalReceived > 0 {
		txStatus = TransactionStatusDownPayment
	}

	var payCard dto.PaymentCardInput
	if req.PaymentCard != nil {
		payCard = *req.PaymentCard
	}
	rawCardNum := firstNonEmpty(req.CardNumber, req.CardNumberMasked, req.CardLast4, req.PaymentCardNumber, payCard.CardNumber, payCard.CardNumberMasked, payCard.CardLast4, payCard.PaymentCardNumber)
	cardType := firstNonEmpty(req.CardType, req.CardBrand, req.PaymentCardType, payCard.CardType)
	if cardType == "" && rawCardNum != "" {
		cardType = detectCardBrand(rawCardNum)
	}
	payTypeField := firstNonEmpty(req.PaymentType, req.PaymentMethod, cardType)
	payMethod := firstNonEmpty(req.PaymentMethod, req.PaymentType, cardType)
	if payMethod == "" {
		if req.ChannelId != nil && *req.ChannelId != "" {
			payMethod = "ota_collect"
		} else {
			payMethod = "bank_transfer"
		}
	}
	maskedCard := maskCardNumber(rawCardNum)

	bookingSource := firstNonEmpty(req.BookingSource, req.ReservationSource, req.Source)
	if bookingSource == "" {
		if req.ChannelId != nil && *req.ChannelId != "" {
			bookingSource = "Channel"
		} else {
			bookingSource = "Direct / Walk-in"
		}
	}

	resStatus := ReservationStatusPending
	if statusInput := firstNonEmpty(req.Status, req.BookingStatus); statusInput != "" {
		if !isValidReservationStatus(statusInput) {
			return nil, fmt.Errorf("invalid reservation status '%s'", statusInput)
		}
		resStatus = ReservationStatus(strings.ToLower(strings.TrimSpace(statusInput)))
	}

	code, err := utils.GenerateRandomNumberCode(6)
	if err != nil {
		return nil, err
	}
	var createdBy *string
	if userId != "" {
		createdBy = &userId
	}

	keepRates := req.KeepCurrentRates != nil && *req.KeepCurrentRates
	leadTimeDays := int(checkinDate.Sub(time.Now().Truncate(24*time.Hour)).Hours() / 24)
	if leadTimeDays < 0 {
		leadTimeDays = 0
	}

	var payments []ReservationPayment
	if len(req.Payments) > 0 {
		paymentsSum := 0.0
		for _, pIn := range req.Payments {
			if pIn.Amount <= 0 {
				continue
			}
			paidAt := time.Now()
			if strings.TrimSpace(pIn.PaidAt) != "" {
				if parsed, pErr := time.Parse(time.RFC3339, strings.TrimSpace(pIn.PaidAt)); pErr == nil {
					paidAt = parsed
				} else if d, dErr := dto.ParseCustomDate(strings.TrimSpace(pIn.PaidAt)); dErr == nil && d != nil {
					paidAt = time.Time(*d)
				}
			}
			pCardNum := firstNonEmpty(pIn.CardNumber, rawCardNum)
			pCardType := firstNonEmpty(pIn.CardType, detectCardBrand(pCardNum), cardType)
			pMethod := firstNonEmpty(pIn.PaymentMethod, pIn.PaymentType, payMethod)
			pStatus := firstNonEmpty(pIn.Status, "received")
			payments = append(payments, ReservationPayment{
				Id:               uuid.New().String(),
				ReservationId:    reservationId,
				Amount:           pIn.Amount,
				PaymentMethod:    pMethod,
				CardType:         pCardType,
				CardNumberMasked: maskCardNumber(pCardNum),
				ReferenceNumber:  pIn.ReferenceNumber,
				Status:           pStatus,
				PaidAt:           paidAt,
				Notes:            pIn.Notes,
				HandledById:      createdBy,
				CreatedAt:        time.Now(),
			})
			if !strings.EqualFold(pStatus, "refunded") {
				paymentsSum += pIn.Amount
			}
		}
		if len(payments) > 0 && req.TotalReceived == nil && req.Deposit == 0 {
			totalReceived = paymentsSum
		}
	} else if totalReceived > 0 {
		payments = append(payments, ReservationPayment{
			Id:               uuid.New().String(),
			ReservationId:    reservationId,
			Amount:           totalReceived,
			PaymentMethod:    payMethod,
			CardType:         cardType,
			CardNumberMasked: maskedCard,
			Status:           "received",
			PaidAt:           time.Now(),
			HandledById:      createdBy,
			CreatedAt:        time.Now(),
		})
	}

	if req.TransactionStatus == "" {
		if totalReceived >= grandTotal && grandTotal > 0 {
			txStatus = TransactionStatusPaid
		} else if totalReceived > 0 {
			txStatus = TransactionStatusDownPayment
		}
	}

	arrivalTime := req.EstimatedArrivalTime
	if arrivalTime == nil || strings.TrimSpace(*arrivalTime) == "" {
		arrivalTime = trimNonEmptyPtr(req.CheckInTime, req.ArrivalTime)
	}
	isEarlyCheckin := req.IsEarlyCheckin
	if isEarlyCheckin == nil && arrivalTime != nil {
		if hr, _, ok := parseArrivalHourMinute(*arrivalTime); ok && hr < 14 {
			early := true
			isEarlyCheckin = &early
		}
	}

	specialRequests := firstNonEmpty(req.SpecialRequests, req.GuestComments, req.Comments, req.Notes)

	memberId := trimNonEmptyPtr(req.MemberId)
	if memberId == nil {
		if foundMemberId, err := s.reservationRepo.FindMemberIdByGuestOrEmail(contact.GuestId, contact.Email); err == nil && foundMemberId != nil {
			memberId = foundMemberId
		}
	}

	primaryRoom := builtRooms.Rooms[0]
	newReservation := &Reservation{
		Id:                    reservationId,
		Code:                  code,
		BookingCode:           code,
		GuestId:               contact.GuestId,
		MemberId:              memberId,
		CreatedByUserId:       createdBy,
		Title:                 contact.Title,
		FirstName:             contact.FirstName,
		LastName:              contact.LastName,
		FullName:              contact.FullName,
		Email:                 contact.Email,
		Phone:                 contact.Phone,
		DateOfBirth:           contact.DateOfBirth,
		Nationality:           contact.Nationality,
		Organization:          contact.Organization,
		City:                  contact.City,
		Address:               contact.Address,
		Country:               contact.Country,
		PostalCode:            contact.PostalCode,
		IdentityTypeId:        contact.IdentityTypeId,
		IdentityTypeOther:     contact.IdentityTypeOther,
		IdentityNumber:        contact.IdentityNumber,
		PurposeOfStay:         contact.PurposeOfStay,
		BookedBy:              contact.BookedBy,
		RoomId:                primaryRoom.RoomId,
		RoomUnitId:            primaryRoom.RoomUnitId,
		RoomRateId:            primaryRoom.RoomRateId,
		RatePlan:              primaryRoom.RatePlan,
		ChannelId:             req.ChannelId,
		BookingSource:         bookingSource,
		Status:                resStatus,
		TransactionStatus:     txStatus,
		PaymentType:           payTypeField,
		PaymentMethod:         payMethod,
		CardType:              cardType,
		CardNumberMasked:      maskedCard,
		NumberOfAdult:         builtRooms.TotalAdults,
		NumberOfChildren:      &builtRooms.TotalChildren,
		NumberOfInfant:        builtRooms.TotalInfants,
		CheckinDate:           checkinCustom,
		CheckoutDate:          checkoutCustom,
		KeepCurrentRates:      keepRates,
		WeekendRateActive:     builtRooms.AnyWeekendActive,
		Price:                 int(math.Round(primaryRoom.NightlyRate)),
		TotalNight:            totalNight,
		TotalPrice:            int(math.Round(grandTotal)),
		RoomTotal:             builtRooms.RoomTotal,
		ExtraPersonTotal:      builtRooms.ExtraPersonTotal,
		ExtrasTotal:           extrasTotal,
		TotalAmount:           grandTotal,
		DiscountAmount:        discountTotal,
		CreditCardSurcharge:   surcharge,
		IncludeTax:            includeTax,
		TaxRate:               taxRate,
		TaxAmount:             taxAmount,
		NetAmount:             grandTotal,
		TotalReceived:         totalReceived,
		BalanceDue:            math.Max(0, grandTotal-totalReceived),
		LeadTimeDays:          leadTimeDays,
		Deposit:               int(math.Round(totalReceived)),
		IsOffer:               &isOfferVal,
		OfferCode:             offerApplied,
		Notes:                 req.Notes,
		IsEarlyCheckin:        isEarlyCheckin,
		EstimatedArrivalTime:  arrivalTime,
		EstimatedCheckoutTime: req.EstimatedCheckoutTime,
		RoomPreferences:       strings.Join(req.RoomPreferences, ", "),
		SpecialRequests:       specialRequests,
		Rooms:                 builtRooms.Rooms,
		Guests:                reservationGuests,
		Extras:                reservationExtras,
		Payments:              payments,
	}

	if resStatus == ReservationStatusCheckedIn {
		seenCheckUnits := make(map[string]bool)
		if newReservation.RoomUnitId != nil && *newReservation.RoomUnitId != "" {
			seenCheckUnits[*newReservation.RoomUnitId] = true
			if err := s.validateUnitReadyForCheckIn(*newReservation.RoomUnitId); err != nil {
				return nil, err
			}
		}
		for _, rm := range builtRooms.Rooms {
			if rm.RoomUnitId != nil && *rm.RoomUnitId != "" && !seenCheckUnits[*rm.RoomUnitId] {
				seenCheckUnits[*rm.RoomUnitId] = true
				if err := s.validateUnitReadyForCheckIn(*rm.RoomUnitId); err != nil {
					return nil, err
				}
			}
		}
	}

	if err := s.reservationRepo.Create(newReservation); err != nil {
		return nil, err
	}

	if newReservation.Deposit > 0 && s.notifier != nil {
		_ = s.notifier.NotifyFinanceDeposit(newReservation.Deposit, newReservation.FullName, newReservation.Code, newReservation.Id)
	}
	if offerApplied != nil {
		_ = s.roomRepo.DecrementOfferQuota(*offerApplied)
	}
	if s.emailService != nil && newReservation.Email != "" && builtRooms.PrimaryRoomData != nil {
		guestEmail := newReservation.Email
		guestName := newReservation.FullName
		roomName := builtRooms.PrimaryRoomData.Name
		checkinStr := checkinDate.Format("02 Jan 2006")
		checkoutStr := checkoutDate.Format("02 Jan 2006")
		bookingCode := newReservation.Code
		totalPay := float64(newReservation.TotalPrice)
		statusStr := string(newReservation.Status)
		go func() {
			_ = s.emailService.SendBookingConfirmation(guestEmail, guestName, roomName, "", checkinStr, checkoutStr, bookingCode, totalPay, statusStr)
		}()
	}

	return s.reservationRepo.GetById(reservationId)
}
