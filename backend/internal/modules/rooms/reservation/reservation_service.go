package reservation

import (
	"citramascoweb-backend/internal/dto"
	"citramascoweb-backend/internal/modules/guest"
	"citramascoweb-backend/internal/modules/notification"
	"citramascoweb-backend/internal/modules/rooms"
	"citramascoweb-backend/internal/modules/rooms/unit"
	"citramascoweb-backend/pkg/email"
	"citramascoweb-backend/pkg/utils"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/google/uuid"
)

type reservationService struct {
	reservationRepo ReservationRepositoryInterface
	roomRepo        rooms.RoomRepositoryInterface
	notifier        *notification.NotificationService
	emailService    *email.EmailService
}

func NewReservationService(
	reservationRepo ReservationRepositoryInterface,
	roomRepo rooms.RoomRepositoryInterface,
	notifier *notification.NotificationService,
	emailService *email.EmailService,
) *reservationService {
	return &reservationService{
		reservationRepo: reservationRepo,
		roomRepo:        roomRepo,
		notifier:        notifier,
		emailService:    emailService,
	}
}

func (s *reservationService) GetAll() ([]Reservation, error) {
	return s.reservationRepo.GetAll()
}

func (s *reservationService) GetById(id string) (*Reservation, error) {
	return s.reservationRepo.GetById(id)
}

// ---------------------------------------------------------------------------
// Pricing, Weekend Rate, Card Masking & Quote Helpers
// ---------------------------------------------------------------------------

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if trimmed := strings.TrimSpace(v); trimmed != "" {
			return trimmed
		}
	}
	return ""
}

func trimNonEmptyPtr(ptrs ...*string) *string {
	for _, p := range ptrs {
		if p != nil {
			if trimmed := strings.TrimSpace(*p); trimmed != "" {
				return &trimmed
			}
		}
	}
	return nil
}

func accessWindow(checkinDate, checkoutDate time.Time) (time.Time, time.Time) {
	loc, err := time.LoadLocation("Asia/Jakarta")
	if err != nil {
		loc = time.FixedZone("WIB", 7*3600)
	}
	validFrom := time.Date(checkinDate.Year(), checkinDate.Month(), checkinDate.Day(), 14, 0, 0, 0, loc)
	validUntil := time.Date(checkoutDate.Year(), checkoutDate.Month(), checkoutDate.Day(), 12, 0, 0, 0, loc)
	return validFrom, validUntil
}

func (s *reservationService) generateAccessCredentialsForReservation(res *Reservation) {
	if res == nil || res.CheckinDate == nil || res.CheckoutDate == nil {
		return
	}
	validFrom, validUntil := accessWindow(time.Time(*res.CheckinDate), time.Time(*res.CheckoutDate))

	seenUnits := make(map[string]bool)
	for _, rm := range res.Rooms {
		if rm.RoomUnitId != nil && *rm.RoomUnitId != "" && !seenUnits[*rm.RoomUnitId] {
			seenUnits[*rm.RoomUnitId] = true
			_, _ = s.reservationRepo.EnsureAccessCredential(res.Id, *rm.RoomUnitId, res.GuestId, validFrom, validUntil)
		}
	}
	if res.RoomUnitId != nil && *res.RoomUnitId != "" && !seenUnits[*res.RoomUnitId] {
		_, _ = s.reservationRepo.EnsureAccessCredential(res.Id, *res.RoomUnitId, res.GuestId, validFrom, validUntil)
	}
}

func maskCardNumber(raw string) string {
	cleaned := strings.TrimSpace(raw)
	if cleaned == "" {
		return ""
	}
	var digits []rune
	for _, r := range cleaned {
		if r >= '0' && r <= '9' {
			digits = append(digits, r)
		}
	}
	if len(digits) < 4 {
		return cleaned
	}
	last4 := string(digits[len(digits)-4:])
	return "XXXX-XXXX-XXXX-" + last4
}

func isValidReservationStatus(status string) bool {
	switch ReservationStatus(strings.ToLower(strings.TrimSpace(status))) {
	case ReservationStatusPending,
		ReservationStatusConfirmed,
		ReservationStatusApproved,
		ReservationStatusRejected,
		ReservationStatusCancel,
		ReservationStatusCheckedIn,
		ReservationStatusCheckedOut:
		return true
	default:
		return false
	}
}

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

		roomTotal += finalRoomRate
		extraPersonTotal += extraCharge
		roomDiscountTotal += rmInput.Discount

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
			Discount:          rmInput.Discount,
			ExtraPersonCount:  extraCount,
			ExtraPersonCharge: extraCharge,
			AvailableUnits:    len(availUnits),
			NightlyBreakdown:  nightlyList,
		})
	}

	if req.ExtraPersonTotal != nil {
		extraPersonTotal = *req.ExtraPersonTotal
	}

	extrasTotal := 0.0
	for _, ex := range req.Extras {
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

// ---------------------------------------------------------------------------
// Store (Create Reservation)
// ---------------------------------------------------------------------------

func (s *reservationService) Store(req *dto.CreateReservationRequest, userId string) (*Reservation, error) {
	// 1. Parse and validate dates
	if req.CheckInDate == "" {
		return nil, errors.New("check-in date is required")
	}
	checkinCustom, err := dto.ParseCustomDate(req.CheckInDate)
	if err != nil || checkinCustom == nil {
		return nil, errors.New("invalid check-in date format")
	}
	checkinDate := time.Time(*checkinCustom)

	if req.CheckOutDate == "" {
		return nil, errors.New("check-out date is required")
	}
	checkoutCustom, err := dto.ParseCustomDate(req.CheckOutDate)
	if err != nil || checkoutCustom == nil {
		return nil, errors.New("invalid check-out date format")
	}
	checkoutDate := time.Time(*checkoutCustom)

	totalNight := int(checkoutDate.Sub(checkinDate).Hours() / 24)
	if totalNight <= 0 {
		return nil, errors.New("check-out date must be after check-in date")
	}

	// 2. Resolve Contact Information (with Guest Directory Autofill if guest_id is provided)
	var pc dto.PrimaryContactInput
	if req.PrimaryContact != nil {
		pc = *req.PrimaryContact
	}
	title := strings.TrimSpace(req.Title)
	firstName := firstNonEmpty(req.FirstName, pc.FirstName)
	lastName := firstNonEmpty(req.LastName, pc.LastName)
	fullName := strings.TrimSpace(req.FullName)
	nationality := strings.TrimSpace(req.Nationality)
	var dateOfBirth *dto.CustomDate
	if strings.TrimSpace(req.DateOfBirth) != "" {
		parsedDob, err := dto.ParseCustomDate(strings.TrimSpace(req.DateOfBirth))
		if err != nil {
			return nil, errors.New("invalid date_of_birth format")
		}
		dateOfBirth = parsedDob
	}
	emailAddr := firstNonEmpty(req.Email, pc.Email)
	phone := firstNonEmpty(req.Phone, req.PhoneNumber, pc.Phone, pc.PhoneNumber)
	address := firstNonEmpty(req.Address, req.StreetAddress, pc.Address, pc.StreetAddress)
	organization := firstNonEmpty(req.Organization, req.Company, req.CompanyName, pc.Organization, pc.Company, pc.CompanyName)
	city := firstNonEmpty(req.City, pc.City)
	country := firstNonEmpty(req.Country, pc.Country)
	postalCode := firstNonEmpty(req.PostalCode, req.ZipCode, req.Postal, pc.PostalCode, pc.ZipCode, pc.Postal)
	identityTypeId := req.IdentityTypeId
	if identityTypeId == nil {
		identityTypeId = pc.IdentityTypeId
	}
	identityTypeOther := strings.TrimSpace(req.IdentityTypeOther)
	identityNumber := firstNonEmpty(req.IdentityNumber, pc.IdentityNumber)
	purposeOfStay := strings.TrimSpace(req.PurposeOfStay)
	bookedBy := strings.TrimSpace(req.BookedBy)
	guestId := req.GuestId

	var existingGuest *guest.Guest
	if guestId != nil && *guestId != "" {
		g, err := s.reservationRepo.GetGuestById(*guestId)
		if err != nil {
			return nil, fmt.Errorf("guest profile not found: %v", err)
		}
		existingGuest = g
		if title == "" {
			title = existingGuest.Title
		}
		if firstName == "" {
			firstName = existingGuest.FirstName
		}
		if lastName == "" {
			lastName = existingGuest.LastName
		}
		if dateOfBirth == nil && existingGuest.DateOfBirth != nil {
			dateOfBirth = existingGuest.DateOfBirth
		}
		if nationality == "" {
			nationality = existingGuest.Nationality
		}
		if emailAddr == "" {
			emailAddr = existingGuest.Email
		}
		if phone == "" {
			phone = existingGuest.Phone
		}
		if organization == "" {
			organization = existingGuest.Organization
		}
		if city == "" {
			city = existingGuest.City
		}
		if address == "" {
			address = existingGuest.Address
		}
		if country == "" {
			country = existingGuest.Country
			if country == "" {
				country = existingGuest.Nationality
			}
		}
		if postalCode == "" {
			postalCode = existingGuest.PostalCode
		}
		if identityTypeId == nil {
			identityTypeId = existingGuest.IdentityTypeId
		}
		if identityTypeOther == "" {
			identityTypeOther = existingGuest.IdentityTypeOther
		}
		if identityNumber == "" {
			identityNumber = existingGuest.IdentityNumber
		}
	}

	if fullName == "" {
		fullName = strings.TrimSpace(firstName + " " + lastName)
	} else if firstName == "" {
		parts := strings.Fields(fullName)
		if len(parts) > 0 {
			firstName = parts[0]
			if len(parts) > 1 {
				lastName = strings.Join(parts[1:], " ")
			}
		}
	}

	if fullName == "" {
		return nil, errors.New("guest first name or full name is required")
	}
	if len(req.Rooms) > 0 && phone == "" && emailAddr == "" {
		return nil, errors.New("phone number or email is required")
	}
	if country == "" {
		country = "Indonesia"
	}
	if nationality == "" {
		nationality = country
	}

	// Sync newly entered contact/address fields back to existing Guest profile, or auto-create/link
	if existingGuest != nil {
		changed := false
		if organization != "" && existingGuest.Organization != organization {
			existingGuest.Organization = organization
			changed = true
		}
		if city != "" && existingGuest.City != city {
			existingGuest.City = city
			changed = true
		}
		if postalCode != "" && existingGuest.PostalCode != postalCode {
			existingGuest.PostalCode = postalCode
			changed = true
		}
		if address != "" && existingGuest.Address != address {
			existingGuest.Address = address
			changed = true
		}
		if country != "" && existingGuest.Country != country {
			existingGuest.Country = country
			existingGuest.Nationality = country
			changed = true
		}
		if identityTypeId != nil && (existingGuest.IdentityTypeId == nil || *existingGuest.IdentityTypeId != *identityTypeId) {
			existingGuest.IdentityTypeId = identityTypeId
			changed = true
		}
		if identityNumber != "" && existingGuest.IdentityNumber != identityNumber {
			existingGuest.IdentityNumber = identityNumber
			changed = true
		}
		if changed {
			existingGuest.UpdatedAt = time.Now()
			_ = s.reservationRepo.UpdateGuestProfile(existingGuest)
		}
	} else {
		shouldSaveGuest := (req.SaveGuestProfile != nil && *req.SaveGuestProfile) || (phone != "" && firstName != "")
		if shouldSaveGuest {
			if matched, err := s.reservationRepo.FindGuestByEmailOrPhone(emailAddr, phone); err == nil && matched != nil {
				gid := matched.Id
				guestId = &gid
				if organization != "" {
					matched.Organization = organization
				}
				if city != "" {
					matched.City = city
				}
				if postalCode != "" {
					matched.PostalCode = postalCode
				}
				if address != "" {
					matched.Address = address
				}
				if country != "" {
					matched.Country = country
					matched.Nationality = country
				}
				if identityTypeId != nil {
					matched.IdentityTypeId = identityTypeId
				}
				if identityNumber != "" {
					matched.IdentityNumber = identityNumber
				}
				matched.UpdatedAt = time.Now()
				_ = s.reservationRepo.UpdateGuestProfile(matched)
			} else {
				newGuest := &guest.Guest{
					Id:             uuid.New().String(),
					FirstName:      firstName,
					LastName:       lastName,
					IdentityTypeId: identityTypeId,
					IdentityNumber: identityNumber,
					Email:          emailAddr,
					Phone:          phone,
					Organization:   organization,
					City:           city,
					Country:        country,
					PostalCode:     postalCode,
					Nationality:    country,
					Address:        address,
					GuestType:      "regular",
					CreatedAt:      time.Now(),
					UpdatedAt:      time.Now(),
				}
				if err := s.reservationRepo.CreateGuestProfile(newGuest); err == nil {
					gid := newGuest.Id
					guestId = &gid
				}
			}
		}
	}

	// 3. Build room line items (multi-room or legacy single-room)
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
		roomInputs = []dto.ReservationRoomInput{
			{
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
			},
		}
	}

	availableRooms, err := s.reservationRepo.CheckAvailability(checkinDate, checkoutDate)
	if err != nil {
		return nil, fmt.Errorf("failed to check room availability: %v", err)
	}
	availMap := make(map[string]bool)
	for _, r := range availableRooms {
		availMap[r.Id] = true
	}

	reservationId := uuid.New().String()
	reservationRooms := make([]ReservationRoom, 0, len(roomInputs))
	usedUnitIds := make(map[string]bool)
	roomTotal := 0.0
	extraPersonTotal := 0.0
	roomDiscountTotal := 0.0
	totalAdults := 0
	totalChildren := 0
	totalInfants := 0
	anyWeekendActive := false
	var primaryRoomData *rooms.Room

	var fallbackOfferCode *string
	if req.IsOffer == nil || *req.IsOffer {
		fallbackOfferCode = trimNonEmptyPtr(req.OfferCode)
	}
	var fallbackUnitId *string
	if len(roomInputs) == 1 {
		fallbackUnitId = trimNonEmptyPtr(req.RoomUnitId, req.UnitId)
	}

	for idx, rmIn := range roomInputs {
		roomData, err := s.roomRepo.GetById(rmIn.RoomId)
		if err != nil {
			return nil, fmt.Errorf("room not found: %v", err)
		}
		if idx == 0 {
			primaryRoomData = roomData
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
		} else {
			// Auto-assign the next available physical unit so key access can be generated immediately on booking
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
			anyWeekendActive = true
		}

		roomRowId := uuid.New().String()
		roomGuests := make([]ReservationGuest, 0, len(rmIn.Guests))
		for _, gIn := range rmIn.Guests {
			cat := gIn.GuestCategory
			if cat == "" {
				cat = "adult"
			}
			roomGuests = append(roomGuests, ReservationGuest{
				Id:                uuid.New().String(),
				ReservationId:     reservationId,
				ReservationRoomId: &roomRowId,
				GuestId:           gIn.GuestId,
				FirstName:         gIn.FirstName,
				LastName:          gIn.LastName,
				Email:             gIn.Email,
				Phone:             gIn.Phone,
				IdentityTypeId:    gIn.IdentityTypeId,
				IdentityNumber:    gIn.IdentityNumber,
				GuestCategory:     cat,
				IsPrimary:         gIn.IsPrimary,
				CreatedAt:         time.Now(),
			})
		}

		reservationRooms = append(reservationRooms, ReservationRoom{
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
			Discount:          rmIn.Discount,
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
		roomDiscountTotal += rmIn.Discount
		totalAdults += adults
		totalChildren += rmIn.Children
		totalInfants += rmIn.Infants
	}

	if req.ExtraPersonTotal != nil {
		extraPersonTotal = *req.ExtraPersonTotal
	}

	// 4. Extras
	reservationExtras := make([]ReservationExtra, 0, len(req.Extras))
	extrasTotal := 0.0
	for _, exIn := range req.Extras {
		qty := exIn.Quantity
		if qty <= 0 {
			qty = 1
		}
		cat := exIn.Category
		if cat == "" {
			cat = "extra"
		}
		lineTotal := float64(qty) * exIn.UnitPrice
		extrasTotal += lineTotal
		reservationExtras = append(reservationExtras, ReservationExtra{
			Id:                uuid.New().String(),
			ReservationId:     reservationId,
			ReservationRoomId: exIn.ReservationRoomId,
			Name:              exIn.Name,
			Category:          cat,
			Quantity:          qty,
			UnitPrice:         exIn.UnitPrice,
			TotalPrice:        lineTotal,
			Notes:             exIn.Notes,
			CreatedAt:         time.Now(),
		})
	}

	// 5. Additional top-level guests
	reservationGuests := make([]ReservationGuest, 0, len(req.Guests))
	for _, gIn := range req.Guests {
		cat := gIn.GuestCategory
		if cat == "" {
			cat = "adult"
		}
		reservationGuests = append(reservationGuests, ReservationGuest{
			Id:             uuid.New().String(),
			ReservationId:  reservationId,
			GuestId:        gIn.GuestId,
			FirstName:      gIn.FirstName,
			LastName:       gIn.LastName,
			Email:          gIn.Email,
			Phone:          gIn.Phone,
			IdentityTypeId: gIn.IdentityTypeId,
			IdentityNumber: gIn.IdentityNumber,
			GuestCategory:  cat,
			IsPrimary:      gIn.IsPrimary,
			CreatedAt:      time.Now(),
		})
	}

	// 6. Promo / Offer code
	var offerApplied *string
	isOfferVal := false
	offerDiscount := 0.0
	if req.OfferCode != nil && strings.TrimSpace(*req.OfferCode) != "" && (req.IsOffer == nil || *req.IsOffer) {
		codeTrimmed := strings.TrimSpace(*req.OfferCode)
		pct, fixed, err := s.validateOfferCode(codeTrimmed, checkinDate, totalNight)
		if err != nil {
			return nil, err
		}
		if fixed > 0 {
			offerDiscount = fixed
		} else if pct > 0 {
			offerDiscount = roomTotal * float64(pct) / 100.0
		}
		offerApplied = &codeTrimmed
		isOfferVal = true
	}

	extraDiscount := 0.0
	if req.DiscountAmount != nil {
		extraDiscount = *req.DiscountAmount
	}
	discountTotal := roomDiscountTotal + extraDiscount + offerDiscount

	surcharge := 0.0
	if req.CreditCardSurcharge != nil {
		surcharge = *req.CreditCardSurcharge
	}

	// Tax calculation: default false for legacy single-room requests without rooms[]/tax fields, true for multi-room or explicit tax params
	includeTax := len(req.Rooms) > 0 || req.TaxRate != nil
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
	totalPriceInt := int(math.Round(grandTotal))

	// 7. Payments & Deposit
	totalReceived := float64(req.Deposit)
	if req.TotalReceived != nil {
		totalReceived = *req.TotalReceived
	}
	depositInt := int(math.Round(totalReceived))
	balanceDue := math.Max(0, grandTotal-totalReceived)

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
	cardType := firstNonEmpty(req.CardType, req.PaymentCardType, payCard.CardType)
	rawCardNum := firstNonEmpty(req.CardNumber, req.CardNumberMasked, req.CardLast4, req.PaymentCardNumber, payCard.CardNumber, payCard.CardNumberMasked, payCard.CardLast4, payCard.PaymentCardNumber)

	payMethod := "bank_transfer"
	if req.PaymentMethod != "" {
		payMethod = req.PaymentMethod
	} else if cardType != "" {
		payMethod = cardType
	} else if req.ChannelId != nil && *req.ChannelId != "" {
		payMethod = "ota_collect"
	}

	maskedCard := maskCardNumber(rawCardNum)
	bookingSource := strings.TrimSpace(req.BookingSource)
	if bookingSource == "" {
		if req.ChannelId != nil && *req.ChannelId != "" {
			bookingSource = "Channel"
		} else {
			bookingSource = "Direct / Walk-in"
		}
	}

	resStatus := ReservationStatusPending
	if req.Status != "" {
		if !isValidReservationStatus(req.Status) {
			return nil, fmt.Errorf("invalid reservation status '%s'", req.Status)
		}
		resStatus = ReservationStatus(strings.ToLower(strings.TrimSpace(req.Status)))
	}

	code, err := utils.GenerateRandomNumberCode(6)
	if err != nil {
		return nil, err
	}

	var createdBy *string
	if userId != "" {
		createdBy = &userId
	}

	keepRates := false
	if req.KeepCurrentRates != nil {
		keepRates = *req.KeepCurrentRates
	}

	leadTimeDays := int(checkinDate.Sub(time.Now().Truncate(24 * time.Hour)).Hours() / 24)
	if leadTimeDays < 0 {
		leadTimeDays = 0
	}

	var payments []ReservationPayment
	if totalReceived > 0 {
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

	specialRequests := strings.TrimSpace(req.SpecialRequests)
	if specialRequests == "" {
		specialRequests = strings.TrimSpace(req.Notes)
	}
	roomPreferences := strings.Join(req.RoomPreferences, ", ")

	primaryRoom := reservationRooms[0]
	newReservation := &Reservation{
		Id:                    reservationId,
		Code:                  code,
		BookingCode:           code,
		GuestId:               guestId,
		CreatedByUserId:       createdBy,
		Title:                 title,
		FirstName:             firstName,
		LastName:              lastName,
		FullName:              fullName,
		Email:                 emailAddr,
		Phone:                 phone,
		DateOfBirth:           dateOfBirth,
		Nationality:           nationality,
		Organization:          organization,
		City:                  city,
		Address:               address,
		Country:               country,
		PostalCode:            postalCode,
		IdentityTypeId:        identityTypeId,
		IdentityTypeOther:     identityTypeOther,
		IdentityNumber:        identityNumber,
		PurposeOfStay:         purposeOfStay,
		BookedBy:              bookedBy,
		RoomId:                primaryRoom.RoomId,
		RoomUnitId:            primaryRoom.RoomUnitId,
		RoomRateId:            primaryRoom.RoomRateId,
		RatePlan:              primaryRoom.RatePlan,
		ChannelId:             req.ChannelId,
		BookingSource:         bookingSource,
		Status:                resStatus,
		TransactionStatus:     txStatus,
		PaymentMethod:         payMethod,
		CardType:              cardType,
		CardNumberMasked:      maskedCard,
		NumberOfAdult:         totalAdults,
		NumberOfChildren:      &totalChildren,
		NumberOfInfant:        totalInfants,
		CheckinDate:           checkinCustom,
		CheckoutDate:          checkoutCustom,
		KeepCurrentRates:      keepRates,
		WeekendRateActive:     anyWeekendActive,
		Price:                 int(math.Round(primaryRoom.NightlyRate)),
		TotalNight:            totalNight,
		TotalPrice:            totalPriceInt,
		RoomTotal:             roomTotal,
		ExtraPersonTotal:      extraPersonTotal,
		ExtrasTotal:           extrasTotal,
		TotalAmount:           grandTotal,
		DiscountAmount:        discountTotal,
		CreditCardSurcharge:   surcharge,
		IncludeTax:            includeTax,
		TaxRate:               taxRate,
		TaxAmount:             taxAmount,
		NetAmount:             grandTotal,
		TotalReceived:         totalReceived,
		BalanceDue:            balanceDue,
		LeadTimeDays:          leadTimeDays,
		Deposit:               depositInt,
		IsOffer:               &isOfferVal,
		OfferCode:             offerApplied,
		Notes:                 req.Notes,
		IsEarlyCheckin:        req.IsEarlyCheckin,
		EstimatedArrivalTime:  req.EstimatedArrivalTime,
		EstimatedCheckoutTime: req.EstimatedCheckoutTime,
		RoomPreferences:       roomPreferences,
		SpecialRequests:       specialRequests,
		Rooms:                 reservationRooms,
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
		for _, rm := range reservationRooms {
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

	// Auto-generate room access key credentials for all assigned units
	s.generateAccessCredentialsForReservation(newReservation)

	if newReservation.Deposit > 0 && s.notifier != nil {
		_ = s.notifier.NotifyFinanceDeposit(newReservation.Deposit, newReservation.FullName, newReservation.Code, newReservation.Id)
	}

	if offerApplied != nil {
		_ = s.roomRepo.DecrementOfferQuota(*offerApplied)
	}

	if s.emailService != nil && newReservation.Email != "" && primaryRoomData != nil {
		guestEmail := newReservation.Email
		guestName := newReservation.FullName
		roomName := primaryRoomData.Name
		checkinStr := checkinDate.Format("02 Jan 2006")
		checkoutStr := checkoutDate.Format("02 Jan 2006")
		bookingCode := newReservation.Code
		totalPay := float64(newReservation.TotalPrice)
		statusStr := string(newReservation.Status)
		go func() {
			_ = s.emailService.SendBookingConfirmation(
				guestEmail,
				guestName,
				roomName,
				"",
				checkinStr,
				checkoutStr,
				bookingCode,
				totalPay,
				statusStr,
			)
		}()
	}

	return s.reservationRepo.GetById(reservationId)
}

// ---------------------------------------------------------------------------
// Update Reservation
// ---------------------------------------------------------------------------

func (s *reservationService) Update(id string, req *dto.UpdateReservationRequest) (*Reservation, error) {
	reservation, err := s.reservationRepo.GetById(id)
	if err != nil {
		return nil, err
	}

	if req.KeepCurrentRates != nil {
		reservation.KeepCurrentRates = *req.KeepCurrentRates
	}

	// Update contact & identification
	var pc dto.PrimaryContactInput
	if req.PrimaryContact != nil {
		pc = *req.PrimaryContact
	}
	if req.GuestId != nil {
		reservation.GuestId = req.GuestId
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
			return nil, errors.New("invalid date_of_birth format")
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
	}
	if strings.TrimSpace(req.IdentityTypeOther) != "" {
		reservation.IdentityTypeOther = strings.TrimSpace(req.IdentityTypeOther)
	}
	if v := firstNonEmpty(req.IdentityNumber, pc.IdentityNumber); v != "" {
		reservation.IdentityNumber = v
	}
	if strings.TrimSpace(req.PurposeOfStay) != "" {
		reservation.PurposeOfStay = strings.TrimSpace(req.PurposeOfStay)
	}
	if strings.TrimSpace(req.BookedBy) != "" {
		reservation.BookedBy = strings.TrimSpace(req.BookedBy)
	}

	// Dates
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

	// Handle multi-room replacement or single-room update
	roomTotal := 0.0
	extraPersonTotal := 0.0
	roomDiscountTotal := 0.0
	anyWeekendActive := false

	if len(req.Rooms) > 0 {
		newRooms := make([]ReservationRoom, 0, len(req.Rooms))
		usedUnits := make(map[string]bool)
		totalAdults := 0
		totalChildren := 0
		totalInfants := 0

		var fallbackOfferCode *string
		if req.IsOffer == nil || *req.IsOffer {
			fallbackOfferCode = trimNonEmptyPtr(req.OfferCode)
		}
		var fallbackUnitId *string
		if len(req.Rooms) == 1 {
			fallbackUnitId = trimNonEmptyPtr(req.RoomUnitId, req.UnitId)
		}

		for _, rmIn := range req.Rooms {
			roomData, err := s.roomRepo.GetById(rmIn.RoomId)
			if err != nil {
				return nil, fmt.Errorf("room not found: %v", err)
			}
			rmIn.RoomUnitId = trimNonEmptyPtr(rmIn.RoomUnitId, rmIn.UnitId, fallbackUnitId)
			if rmIn.RoomUnitId != nil && *rmIn.RoomUnitId != "" {
				if usedUnits[*rmIn.RoomUnitId] {
					return nil, errors.New("cannot assign the same physical room unit twice")
				}
				unitOk, err := s.reservationRepo.IsRoomUnitAvailable(*rmIn.RoomUnitId, checkinDate, checkoutDate, id)
				if err != nil {
					return nil, err
				}
				if !unitOk {
					return nil, errors.New("selected room unit is not available for the selected dates")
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
				cat := gIn.GuestCategory
				if cat == "" {
					cat = "adult"
				}
				roomGuests = append(roomGuests, ReservationGuest{
					Id:                uuid.New().String(),
					ReservationId:     id,
					ReservationRoomId: &roomRowId,
					GuestId:           gIn.GuestId,
					FirstName:         gIn.FirstName,
					LastName:          gIn.LastName,
					Email:             gIn.Email,
					Phone:             gIn.Phone,
					IdentityTypeId:    gIn.IdentityTypeId,
					IdentityNumber:    gIn.IdentityNumber,
					GuestCategory:     cat,
					IsPrimary:         gIn.IsPrimary,
					CreatedAt:         time.Now(),
				})
			}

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
				Discount:          rmIn.Discount,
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
			roomDiscountTotal += rmIn.Discount
			totalAdults += adults
			totalChildren += rmIn.Children
			totalInfants += rmIn.Infants
		}

		if err := s.reservationRepo.ReplaceRooms(id, newRooms); err != nil {
			return nil, err
		}
		reservation.RoomId = newRooms[0].RoomId
		reservation.RoomUnitId = newRooms[0].RoomUnitId
		reservation.RoomRateId = newRooms[0].RoomRateId
		reservation.RatePlan = newRooms[0].RatePlan
		reservation.Price = int(math.Round(newRooms[0].NightlyRate))
		reservation.NumberOfAdult = totalAdults
		reservation.NumberOfChildren = &totalChildren
		reservation.NumberOfInfant = totalInfants
	} else {
		// Legacy / single-room update path
		roomChanged := false
		if req.RoomId != "" && req.RoomId != reservation.RoomId {
			reservation.RoomId = req.RoomId
			roomChanged = true
		}
		if req.RoomUnitId != nil {
			if *req.RoomUnitId != "" {
				unitOk, err := s.reservationRepo.IsRoomUnitAvailable(*req.RoomUnitId, checkinDate, checkoutDate, id)
				if err != nil {
					return nil, err
				}
				if !unitOk {
					return nil, errors.New("selected room unit is not available for the selected dates")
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

		roomData, err := s.roomRepo.GetById(reservation.RoomId)
		if err != nil {
			return nil, fmt.Errorf("room not found: %v", err)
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
	}

	reservation.WeekendRateActive = anyWeekendActive

	// Replace extras / guests if provided
	if req.Extras != nil {
		newExtras := make([]ReservationExtra, 0, len(req.Extras))
		extrasSum := 0.0
		for _, exIn := range req.Extras {
			qty := exIn.Quantity
			if qty <= 0 {
				qty = 1
			}
			cat := exIn.Category
			if cat == "" {
				cat = "extra"
			}
			lineTotal := float64(qty) * exIn.UnitPrice
			extrasSum += lineTotal
			newExtras = append(newExtras, ReservationExtra{
				Id:                uuid.New().String(),
				ReservationId:     id,
				ReservationRoomId: exIn.ReservationRoomId,
				Name:              exIn.Name,
				Category:          cat,
				Quantity:          qty,
				UnitPrice:         exIn.UnitPrice,
				TotalPrice:        lineTotal,
				Notes:             exIn.Notes,
				CreatedAt:         time.Now(),
			})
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
			cat := gIn.GuestCategory
			if cat == "" {
				cat = "adult"
			}
			newGuests = append(newGuests, ReservationGuest{
				Id:             uuid.New().String(),
				ReservationId:  id,
				GuestId:        gIn.GuestId,
				FirstName:      gIn.FirstName,
				LastName:       gIn.LastName,
				Email:          gIn.Email,
				Phone:          gIn.Phone,
				IdentityTypeId: gIn.IdentityTypeId,
				IdentityNumber: gIn.IdentityNumber,
				GuestCategory:  cat,
				IsPrimary:      gIn.IsPrimary,
				CreatedAt:      time.Now(),
			})
		}
		if err := s.reservationRepo.ReplaceGuests(id, newGuests); err != nil {
			return nil, err
		}
	}

	// Offer code handling
	isOffer := false
	if reservation.IsOffer != nil {
		isOffer = *reservation.IsOffer
	}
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
		if reservation.OfferCode == nil || *reservation.OfferCode != offerCode {
			pct, fixed, err := s.validateOfferCode(offerCode, checkinDate, totalNight)
			if err != nil {
				return nil, err
			}
			_ = s.roomRepo.DecrementOfferQuota(offerCode)
			if fixed > 0 {
				offerDiscount = fixed
			} else if pct > 0 {
				offerDiscount = roomTotal * float64(pct) / 100.0
			}
		} else {
			offerData, err := s.roomRepo.GetOfferByCode(offerCode)
			if err == nil {
				if strings.EqualFold(offerData.DiscountType, "fixed") && offerData.DiscountValue > 0 {
					offerDiscount = offerData.DiscountValue
				} else if offerData.Discount != nil && *offerData.Discount > 0 {
					offerDiscount = roomTotal * float64(*offerData.Discount) / 100.0
				}
			}
		}
		isTrue := true
		reservation.IsOffer = &isTrue
		reservation.OfferCode = &offerCode
	}

	// Financials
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

	subtotal := reservation.RoomTotal + reservation.ExtraPersonTotal + reservation.ExtrasTotal - reservation.DiscountAmount + reservation.CreditCardSurcharge
	if subtotal < 0 {
		subtotal = 0
	}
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

	if req.Status != "" {
		if !isValidReservationStatus(req.Status) {
			return nil, fmt.Errorf("invalid reservation status '%s'", req.Status)
		}
		reservation.Status = ReservationStatus(strings.ToLower(strings.TrimSpace(req.Status)))
	}
	if req.ChannelId != nil {
		reservation.ChannelId = req.ChannelId
	}
	if req.BookingSource != "" {
		reservation.BookingSource = req.BookingSource
	}
	if req.PaymentMethod != "" {
		reservation.PaymentMethod = req.PaymentMethod
	}
	var payCard dto.PaymentCardInput
	if req.PaymentCard != nil {
		payCard = *req.PaymentCard
	}
	if ct := firstNonEmpty(req.CardType, req.PaymentCardType, payCard.CardType); ct != "" {
		reservation.CardType = ct
	}
	if cn := firstNonEmpty(req.CardNumber, req.CardNumberMasked, req.CardLast4, req.PaymentCardNumber, payCard.CardNumber, payCard.CardNumberMasked, payCard.CardLast4, payCard.PaymentCardNumber); cn != "" {
		reservation.CardNumberMasked = maskCardNumber(cn)
	}
	if req.IsEarlyCheckin != nil {
		reservation.IsEarlyCheckin = req.IsEarlyCheckin
	}
	if req.EstimatedArrivalTime != nil {
		reservation.EstimatedArrivalTime = req.EstimatedArrivalTime
	}
	if req.EstimatedCheckoutTime != nil {
		reservation.EstimatedCheckoutTime = req.EstimatedCheckoutTime
	}
	if len(req.RoomPreferences) > 0 {
		reservation.RoomPreferences = strings.Join(req.RoomPreferences, ", ")
	}
	if req.SpecialRequests != "" {
		reservation.SpecialRequests = req.SpecialRequests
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

func (s *reservationService) Delete(id string) error {
	return s.reservationRepo.Delete(id)
}

// ---------------------------------------------------------------------------
// Lifecycle Actions (Approve, Cancel, Reject, CheckIn, CheckOut)
// ---------------------------------------------------------------------------

func (s *reservationService) ApproveReservation(id string) error {
	reservation, err := s.reservationRepo.GetById(id)
	if err != nil {
		return errors.New("Reservation Not Found!")
	}

	statusLower := strings.ToLower(string(reservation.Status))
	if statusLower == "approved" || statusLower == "confirmed" {
		return errors.New("reservation is already approved")
	}
	if reservation.Status == ReservationStatusRejected {
		return errors.New("reservation is already rejected")
	}
	if reservation.Status == ReservationStatusCancel {
		return errors.New("reservation is already cancelled")
	}

	if err := s.reservationRepo.ApproveReservation(id); err != nil {
		return err
	}

	if approved, err := s.reservationRepo.GetById(id); err == nil {
		s.generateAccessCredentialsForReservation(approved)
	}

	if s.emailService != nil && reservation.Email != "" {
		roomName := "Kamar CM Living"
		if reservation.Room.Name != "" {
			roomName = reservation.Room.Name
		}
		roomNum := ""
		if reservation.RoomUnit != nil && reservation.RoomUnit.RoomNumber != "" {
			roomNum = reservation.RoomUnit.RoomNumber
		}
		checkinStr := ""
		if reservation.CheckinDate != nil {
			checkinStr = time.Time(*reservation.CheckinDate).Format("02 Jan 2006")
		}
		checkoutStr := ""
		if reservation.CheckoutDate != nil {
			checkoutStr = time.Time(*reservation.CheckoutDate).Format("02 Jan 2006")
		}
		guestEmail := reservation.Email
		guestName := reservation.FullName
		code := reservation.Code
		totalPay := float64(reservation.TotalPrice)

		go func() {
			_ = s.emailService.SendBookingConfirmation(
				guestEmail,
				guestName,
				roomName,
				roomNum,
				checkinStr,
				checkoutStr,
				code,
				totalPay,
				"approved",
			)
		}()
	}

	return nil
}

func (s *reservationService) CancelReservation(id string) error {
	reservation, err := s.reservationRepo.GetById(id)
	if err != nil {
		return errors.New("Reservation Not Found!")
	}

	if reservation.Status == ReservationStatusApproved {
		return errors.New("reservation is already approved")
	}
	if reservation.Status == ReservationStatusRejected {
		return errors.New("reservation is already rejected")
	}
	if reservation.Status == ReservationStatusCancel {
		return errors.New("reservation is already cancelled")
	}

	if err := s.reservationRepo.CancelReservation(id); err != nil {
		return err
	}
	_ = s.reservationRepo.RevokeReservationCredentials(id)

	if reservation.IsOffer != nil && *reservation.IsOffer && reservation.OfferCode != nil && *reservation.OfferCode != "" {
		_ = s.roomRepo.IncrementOfferQuota(*reservation.OfferCode)
	}

	if s.emailService != nil && reservation.Email != "" {
		guestEmail := reservation.Email
		guestName := reservation.FullName
		code := reservation.Code
		go func() {
			_ = s.emailService.SendReservationStatusNotification(
				guestEmail,
				guestName,
				code,
				"Pemberitahuan Pembatalan Reservasi",
				"Your room reservation at CM Living has been successfully cancelled as requested.",
			)
		}()
	}

	return nil
}

func (s *reservationService) RejectReservation(id string) error {
	reservation, err := s.reservationRepo.GetById(id)
	if err != nil {
		return errors.New("Reservation Not Found!")
	}

	if reservation.Status == ReservationStatusApproved {
		return errors.New("reservation is already approved")
	}
	if reservation.Status == ReservationStatusRejected {
		return errors.New("reservation is already rejected")
	}
	if reservation.Status == ReservationStatusCancel {
		return errors.New("reservation is already cancelled")
	}

	if err := s.reservationRepo.RejectReservation(id); err != nil {
		return err
	}
	_ = s.reservationRepo.RevokeReservationCredentials(id)

	if reservation.IsOffer != nil && *reservation.IsOffer && reservation.OfferCode != nil && *reservation.OfferCode != "" {
		_ = s.roomRepo.IncrementOfferQuota(*reservation.OfferCode)
	}

	return nil
}

func (s *reservationService) CheckAvailability(req *dto.CheckAvailabilityRequest) (interface{}, error) {
	if req.CheckInDate == "" {
		return nil, errors.New("check-in date is required")
	}
	checkinCustom, err := dto.ParseCustomDate(req.CheckInDate)
	if err != nil || checkinCustom == nil {
		return nil, errors.New("invalid check-in date format")
	}
	checkinDate := time.Time(*checkinCustom)

	if req.CheckOutDate == "" {
		return nil, errors.New("check-out date is required")
	}
	checkoutCustom, err := dto.ParseCustomDate(req.CheckOutDate)
	if err != nil || checkoutCustom == nil {
		return nil, errors.New("invalid check-out date format")
	}
	checkoutDate := time.Time(*checkoutCustom)

	if checkoutDate.Before(checkinDate) || checkoutDate.Equal(checkinDate) {
		return nil, errors.New("check-out date must be after check-in date")
	}

	availableRooms, err := s.reservationRepo.CheckAvailability(checkinDate, checkoutDate)
	if err != nil {
		return nil, err
	}

	if req.RoomId != "" {
		isAvailable := false
		for _, room := range availableRooms {
			if room.Id == req.RoomId {
				isAvailable = true
				break
			}
		}
		availUnits, _ := s.reservationRepo.GetAvailableRoomUnits(req.RoomId, checkinDate, checkoutDate, "")
		status := "tidak tersedia"
		if isAvailable {
			status = "tersedia"
		}
		return map[string]interface{}{
			"available":       isAvailable,
			"status":          status,
			"available_count": len(availUnits),
			"available_units": availUnits,
		}, nil
	}

	allRooms, err := s.roomRepo.GetAll()
	if err != nil {
		return nil, err
	}

	availableMap := make(map[string]bool)
	for _, r := range availableRooms {
		availableMap[r.Id] = true
	}

	for i := range allRooms {
		currentStatus := strings.ToLower(string(allRooms[i].Status))
		if currentStatus == "maintenance" {
			allRooms[i].Status = "maintenance"
			allRooms[i].AvailabilityStatus = "occupied"
			continue
		}

		if availableMap[allRooms[i].Id] {
			allRooms[i].Status = "active"
			allRooms[i].AvailabilityStatus = "available"
		} else {
			allRooms[i].Status = "active"
			allRooms[i].AvailabilityStatus = "occupied"
		}
	}

	return allRooms, nil
}

func (s *reservationService) GetAvailableUnits(req *dto.CheckAvailabilityRequest, excludeReservationId string) ([]unit.RoomUnit, error) {
	checkinCustom, err := dto.ParseCustomDate(req.CheckInDate)
	if err != nil || checkinCustom == nil {
		return nil, errors.New("invalid check-in date format")
	}
	checkoutCustom, err := dto.ParseCustomDate(req.CheckOutDate)
	if err != nil || checkoutCustom == nil {
		return nil, errors.New("invalid check-out date format")
	}
	checkinDate := time.Time(*checkinCustom)
	checkoutDate := time.Time(*checkoutCustom)
	if !checkoutDate.After(checkinDate) {
		return nil, errors.New("check-out date must be after check-in date")
	}
	return s.reservationRepo.GetAvailableRoomUnits(req.RoomId, checkinDate, checkoutDate, excludeReservationId)
}

func (s *reservationService) GetUnitsWithStatus(req *dto.CheckAvailabilityRequest, excludeReservationId string) ([]unit.RoomUnit, []unit.RoomUnit, error) {
	checkinCustom, err := dto.ParseCustomDate(req.CheckInDate)
	if err != nil || checkinCustom == nil {
		return nil, nil, errors.New("invalid check-in date format")
	}
	checkoutCustom, err := dto.ParseCustomDate(req.CheckOutDate)
	if err != nil || checkoutCustom == nil {
		return nil, nil, errors.New("invalid check-out date format")
	}
	checkinDate := time.Time(*checkinCustom)
	checkoutDate := time.Time(*checkoutCustom)
	if !checkoutDate.After(checkinDate) {
		return nil, nil, errors.New("check-out date must be after check-in date")
	}
	allUnits, err := s.reservationRepo.GetAllRoomUnitsWithStatus(req.RoomId, checkinDate, checkoutDate, excludeReservationId)
	if err != nil {
		return nil, nil, err
	}
	availUnits := make([]unit.RoomUnit, 0, len(allUnits))
	for _, u := range allUnits {
		if u.IsAvailable {
			availUnits = append(availUnits, u)
		}
	}
	return availUnits, allUnits, nil
}

func (s *reservationService) validateUnitReadyForCheckIn(unitId string) error {
	if strings.TrimSpace(unitId) == "" {
		return nil
	}
	u, err := s.reservationRepo.GetRoomUnitById(unitId)
	if err != nil {
		return fmt.Errorf("assigned room unit not found: %w", err)
	}
	if unit.IsDirtyStatus(u.Status, u.RoomStatus) {
		return fmt.Errorf("this room can't be used when the room is dirty (Room %s)", u.RoomNumber)
	}
	if !u.IsActive || unit.IsMaintenanceStatus(u.Status, u.RoomStatus) {
		return fmt.Errorf("room %s can't be used while under maintenance", u.RoomNumber)
	}
	if unit.IsOccupiedStatus(u.Status, u.RoomStatus) {
		return fmt.Errorf("room %s is currently occupied", u.RoomNumber)
	}
	return nil
}

func (s *reservationService) CheckIn(id string, userId string) error {
	_, err := s.CheckInWithForm(id, userId, nil)
	return err
}

func (s *reservationService) CheckInWithForm(id string, userId string, req *dto.CheckInRequest) (*Reservation, error) {
	reservation, err := s.reservationRepo.GetById(id)
	if err != nil {
		return nil, errors.New("reservation not found")
	}

	statusLower := strings.ToLower(string(reservation.Status))
	if statusLower != "approved" && statusLower != "confirmed" && statusLower != "pending" {
		return nil, fmt.Errorf("check-in failed, current reservation status is '%s'", reservation.Status)
	}

	// Collect and validate target room units before mutating any state
	seenTargetUnits := make(map[string]bool)
	targetUnitIds := make([]string, 0)
	addTargetUnit := func(uid *string) {
		if uid != nil && strings.TrimSpace(*uid) != "" && !seenTargetUnits[*uid] {
			seenTargetUnits[*uid] = true
			targetUnitIds = append(targetUnitIds, *uid)
		}
	}
	if req != nil && req.RoomUnitId != nil && strings.TrimSpace(*req.RoomUnitId) != "" {
		addTargetUnit(req.RoomUnitId)
		for i := 1; i < len(reservation.Rooms); i++ {
			addTargetUnit(reservation.Rooms[i].RoomUnitId)
		}
	} else {
		addTargetUnit(reservation.RoomUnitId)
		for i := range reservation.Rooms {
			addTargetUnit(reservation.Rooms[i].RoomUnitId)
		}
	}
	for _, uid := range targetUnitIds {
		if err := s.validateUnitReadyForCheckIn(uid); err != nil {
			return nil, err
		}
	}

	if req != nil {
		if req.Title != "" {
			reservation.Title = req.Title
		}
		if req.FirstName != "" {
			reservation.FirstName = req.FirstName
		}
		if req.LastName != "" {
			reservation.LastName = req.LastName
		}
		if req.FullName != "" {
			reservation.FullName = req.FullName
		} else if req.FirstName != "" || req.LastName != "" {
			reservation.FullName = strings.TrimSpace(reservation.FirstName + " " + reservation.LastName)
		}
		if req.IdentityTypeId != nil {
			reservation.IdentityTypeId = req.IdentityTypeId
		}
		if req.IdentityTypeOther != "" {
			reservation.IdentityTypeOther = req.IdentityTypeOther
		}
		if req.IdentityNumber != "" {
			reservation.IdentityNumber = req.IdentityNumber
		}
		if req.Nationality != "" {
			reservation.Nationality = req.Nationality
		}
		if req.DateOfBirth != "" {
			dob, err := dto.ParseCustomDate(req.DateOfBirth)
			if err != nil {
				return nil, errors.New("invalid date_of_birth format")
			}
			reservation.DateOfBirth = dob
		}
		if req.Address != "" {
			reservation.Address = req.Address
		}
		if req.City != "" {
			reservation.City = req.City
		}
		if req.Country != "" {
			reservation.Country = req.Country
		}
		if req.Phone != "" {
			reservation.Phone = req.Phone
		}
		if req.Email != "" {
			reservation.Email = req.Email
		}
		if req.Organization != "" {
			reservation.Organization = req.Organization
		}
		if req.PurposeOfStay != "" {
			reservation.PurposeOfStay = req.PurposeOfStay
		}
		if req.RoomUnitId != nil && *req.RoomUnitId != "" {
			reservation.RoomUnitId = req.RoomUnitId
			if len(reservation.Rooms) > 0 {
				reservation.Rooms[0].RoomUnitId = req.RoomUnitId
				_ = s.reservationRepo.ReplaceRooms(id, reservation.Rooms)
			}
		}
		if req.EstimatedCheckoutTime != nil {
			reservation.EstimatedCheckoutTime = req.EstimatedCheckoutTime
		}
		if req.NumberOfAdult != nil && *req.NumberOfAdult > 0 {
			reservation.NumberOfAdult = *req.NumberOfAdult
		}
		if req.NumberOfChildren != nil {
			reservation.NumberOfChildren = req.NumberOfChildren
		}
		if req.BookedBy != "" {
			reservation.BookedBy = req.BookedBy
		}
		if req.BookingSource != "" {
			reservation.BookingSource = req.BookingSource
		}
		if req.PaymentMethod != "" {
			reservation.PaymentMethod = req.PaymentMethod
		}
		if req.TransactionStatus != "" {
			reservation.TransactionStatus = TransactionStatus(req.TransactionStatus)
		}
		if req.Deposit != nil {
			reservation.Deposit = *req.Deposit
			if reservation.TotalReceived == 0 {
				reservation.TotalReceived = float64(*req.Deposit)
			}
		}
		if req.Amount != nil && *req.Amount > 0 {
			reservation.TotalReceived = *req.Amount
			grand := reservation.TotalAmount
			if grand <= 0 {
				grand = float64(reservation.TotalPrice)
			}
			reservation.BalanceDue = math.Max(0, grand-reservation.TotalReceived)
		}
		if req.CardLast4 != "" {
			reservation.CardNumberMasked = maskCardNumber(req.CardLast4)
		}
		if len(req.RoomPreferences) > 0 {
			reservation.RoomPreferences = strings.Join(req.RoomPreferences, ", ")
		}
		if req.SpecialRequests != "" {
			reservation.SpecialRequests = req.SpecialRequests
		}
		if req.TermsAccepted != nil {
			reservation.TermsAccepted = *req.TermsAccepted
		}
		if req.NoSmokingAgreed != nil {
			reservation.NoSmokingAgreed = *req.NoSmokingAgreed
		}
		if req.GuestSignature != "" {
			reservation.GuestSignature = req.GuestSignature
		}
		if req.SignedAt != "" {
			if parsed, err := time.Parse(time.RFC3339, req.SignedAt); err == nil {
				reservation.RegistrationSignedAt = &parsed
			}
		} else if reservation.TermsAccepted || reservation.GuestSignature != "" {
			now := time.Now()
			reservation.RegistrationSignedAt = &now
		}
		if req.FrontDeskName != "" {
			reservation.FrontDeskName = req.FrontDeskName
		} else if userId != "" && reservation.FrontDeskName == "" {
			reservation.FrontDeskName = userId
		}

		reservation.UpdatedAt = time.Now()
		if err := s.reservationRepo.Update(reservation, id); err != nil {
			return nil, err
		}

		// Sync updated identity fields back to linked Guest profile
		if reservation.GuestId != nil && *reservation.GuestId != "" {
			if g, err := s.reservationRepo.GetGuestById(*reservation.GuestId); err == nil && g != nil {
				if reservation.Title != "" {
					g.Title = reservation.Title
				}
				if reservation.FirstName != "" {
					g.FirstName = reservation.FirstName
				}
				if reservation.LastName != "" {
					g.LastName = reservation.LastName
				}
				if reservation.IdentityTypeId != nil {
					g.IdentityTypeId = reservation.IdentityTypeId
				}
				if reservation.IdentityTypeOther != "" {
					g.IdentityTypeOther = reservation.IdentityTypeOther
				}
				if reservation.IdentityNumber != "" {
					g.IdentityNumber = reservation.IdentityNumber
				}
				if reservation.DateOfBirth != nil {
					g.DateOfBirth = reservation.DateOfBirth
				}
				if reservation.Nationality != "" {
					g.Nationality = reservation.Nationality
				}
				if reservation.Address != "" {
					g.Address = reservation.Address
				}
				if reservation.City != "" {
					g.City = reservation.City
				}
				if reservation.Country != "" {
					g.Country = reservation.Country
				}
				if reservation.Phone != "" {
					g.Phone = reservation.Phone
				}
				if reservation.Email != "" {
					g.Email = reservation.Email
				}
				if reservation.Organization != "" {
					g.Organization = reservation.Organization
				}
				g.UpdatedAt = time.Now()
				_ = s.reservationRepo.UpdateGuestProfile(g)
			}
		}
	}

	if err := s.reservationRepo.CheckIn(id, reservation.RoomId, userId); err != nil {
		return nil, err
	}
	checkedIn, err := s.reservationRepo.GetById(id)
	if err == nil {
		s.generateAccessCredentialsForReservation(checkedIn)
	}
	return checkedIn, err
}

func (s *reservationService) CheckOut(id string, userId string) error {
	return s.CheckOutWithDetails(id, userId, nil)
}

func (s *reservationService) CheckOutWithDetails(id string, userId string, req *dto.CheckOutRequest) error {
	reservation, err := s.reservationRepo.GetById(id)
	if err != nil {
		return errors.New("reservation not found")
	}

	if reservation.Status != ReservationStatusCheckedIn {
		return errors.New("check-out failed, guest is not checked-in")
	}

	if req != nil && req.CheckedOutBy != "" {
		reservation.CheckedOutBy = req.CheckedOutBy
		reservation.UpdatedAt = time.Now()
		_ = s.reservationRepo.Update(reservation, id)
	} else if userId != "" && reservation.CheckedOutBy == "" {
		reservation.CheckedOutBy = userId
		reservation.UpdatedAt = time.Now()
		_ = s.reservationRepo.Update(reservation, id)
	}

	if err := s.reservationRepo.CheckOut(id, reservation.RoomId, userId); err != nil {
		return err
	}
	_ = s.reservationRepo.RevokeReservationCredentials(id)

	if s.notifier != nil {
		roomName := reservation.Room.Name
		roomCode := reservation.Room.Code
		targetId := reservation.RoomId
		if reservation.RoomUnit != nil {
			if reservation.RoomUnit.RoomNumber != "" {
				roomName = fmt.Sprintf("Room %s", reservation.RoomUnit.RoomNumber)
				roomCode = reservation.RoomUnit.RoomNumber
			}
		}
		if reservation.RoomUnitId != nil && *reservation.RoomUnitId != "" {
			targetId = *reservation.RoomUnitId
		}
		if roomName == "" {
			roomName = "Room"
		}
		_ = s.notifier.NotifyDirtyRoom(roomName, roomCode, targetId)
	}
	return nil
}

func (s *reservationService) GetCheckInForm(id string) (*dto.CheckInRegistrationForm, error) {
	res, err := s.reservationRepo.GetById(id)
	if err != nil {
		return nil, errors.New("reservation not found")
	}
	return buildCheckInForm(res), nil
}

func buildCheckInForm(res *Reservation) *dto.CheckInRegistrationForm {
	title := res.Title
	if title == "" && res.Guest != nil {
		title = res.Guest.Title
	}
	fullName := strings.TrimSpace(res.FullName)
	if fullName == "" {
		fullName = strings.TrimSpace(res.FirstName + " " + res.LastName)
	}
	if fullName == "" && res.Guest != nil {
		fullName = strings.TrimSpace(res.Guest.FirstName + " " + res.Guest.LastName)
	}
	email := strings.TrimSpace(res.Email)
	if email == "" && res.Guest != nil {
		email = strings.TrimSpace(res.Guest.Email)
	}
	country := res.Country
	if country == "" && res.Guest != nil {
		country = res.Guest.Country
	}
	if country == "" {
		country = "Indonesia"
	}
	nationality := res.Nationality
	if nationality == "" && res.Guest != nil {
		nationality = res.Guest.Nationality
	}
	if nationality == "" {
		nationality = country
	}
	idTypeName := ""
	if res.IdentityType != nil {
		idTypeName = res.IdentityType.Name
	} else if res.Guest != nil && res.Guest.IdentityType != nil {
		idTypeName = res.Guest.IdentityType.Name
	}
	idTypeOther := res.IdentityTypeOther
	if idTypeOther == "" && res.Guest != nil {
		idTypeOther = res.Guest.IdentityTypeOther
	}
	idNumber := res.IdentityNumber
	if idNumber == "" && res.Guest != nil {
		idNumber = res.Guest.IdentityNumber
	}
	dobStr := ""
	if res.DateOfBirth != nil && !time.Time(*res.DateOfBirth).IsZero() {
		dobStr = time.Time(*res.DateOfBirth).Format("02-01-2006")
	} else if res.Guest != nil && res.Guest.DateOfBirth != nil && !time.Time(*res.Guest.DateOfBirth).IsZero() {
		dobStr = time.Time(*res.Guest.DateOfBirth).Format("02-01-2006")
	}
	address := res.Address
	if address == "" && res.Guest != nil {
		address = res.Guest.Address
	}
	city := res.City
	if city == "" && res.Guest != nil {
		city = res.Guest.City
	}
	phone := res.Phone
	if phone == "" && res.Guest != nil {
		phone = res.Guest.Phone
	}
	org := res.Organization
	if org == "" && res.Guest != nil {
		org = res.Guest.Organization
	}

	checkinStr := ""
	if res.ActualCheckinAt != nil {
		checkinStr = res.ActualCheckinAt.Format("02-01-2006 15:04")
	} else if res.CheckinDate != nil {
		checkinStr = time.Time(*res.CheckinDate).Format("02-01-2006")
		if res.EstimatedArrivalTime != nil && strings.TrimSpace(*res.EstimatedArrivalTime) != "" {
			checkinStr += " " + strings.TrimSpace(*res.EstimatedArrivalTime)
		} else {
			checkinStr += " 14:00"
		}
	}

	checkoutStr := ""
	if res.CheckoutDate != nil {
		checkoutStr = time.Time(*res.CheckoutDate).Format("02-01-2006")
	}
	estCheckout := "12:00"
	if res.EstimatedCheckoutTime != nil && strings.TrimSpace(*res.EstimatedCheckoutTime) != "" {
		estCheckout = strings.TrimSpace(*res.EstimatedCheckoutTime)
	}

	// Collect deduplicated room types and unit numbers across Rooms[] with fallback to Room/RoomUnit
	var roomTypes []string
	seenTypes := make(map[string]bool)
	var roomNumbers []string
	seenNums := make(map[string]bool)
	for _, rm := range res.Rooms {
		if rm.Room != nil && rm.Room.Name != "" && !seenTypes[rm.Room.Name] {
			seenTypes[rm.Room.Name] = true
			roomTypes = append(roomTypes, rm.Room.Name)
		}
		if rm.RoomUnit != nil && rm.RoomUnit.RoomNumber != "" && !seenNums[rm.RoomUnit.RoomNumber] {
			seenNums[rm.RoomUnit.RoomNumber] = true
			roomNumbers = append(roomNumbers, rm.RoomUnit.RoomNumber)
		}
	}
	if len(roomTypes) == 0 && res.Room.Name != "" {
		roomTypes = append(roomTypes, res.Room.Name)
	}
	if len(roomNumbers) == 0 && res.RoomUnit != nil && res.RoomUnit.RoomNumber != "" {
		roomNumbers = append(roomNumbers, res.RoomUnit.RoomNumber)
	}
	roomType := strings.Join(roomTypes, ", ")
	roomNumber := strings.Join(roomNumbers, ", ")

	children := 0
	if res.NumberOfChildren != nil {
		children = *res.NumberOfChildren
	}

	bookedBy := strings.TrimSpace(res.BookedBy)
	if bookedBy == "" {
		bookedBy = fullName
	}

	bookingSource := res.BookingSource
	if res.Channel != nil && res.Channel.Name != "" {
		bookingSource = res.Channel.Name
	}

	totalAmt := res.TotalAmount
	if totalAmt <= 0 {
		totalAmt = float64(res.TotalPrice)
	}
	totalReceived := res.TotalReceived
	deposit := res.Deposit
	if deposit == 0 && totalReceived > 0 {
		deposit = int(math.Round(totalReceived))
	} else if totalReceived == 0 && deposit > 0 {
		totalReceived = float64(deposit)
	}
	balanceDue := math.Max(0, totalAmt-totalReceived)

	paymentMethod := strings.TrimSpace(res.PaymentMethod)
	if paymentMethod == "" && res.CardType != "" {
		paymentMethod = res.CardType
	}
	cardLast4 := ""
	if res.CardNumberMasked != "" {
		parts := strings.Split(res.CardNumberMasked, "-")
		cardLast4 = parts[len(parts)-1]
	}
	if len(res.PaymentTransactions) > 0 {
		latest := res.PaymentTransactions[0]
		if paymentMethod == "" {
			paymentMethod = latest.PaymentMethod
		}
		if cardLast4 == "" && latest.CardNumberMasked != "" {
			parts := strings.Split(latest.CardNumberMasked, "-")
			cardLast4 = parts[len(parts)-1]
		}
	}
	if len(res.Payments) > 0 {
		latest := res.Payments[0]
		if paymentMethod == "" {
			paymentMethod = latest.PaymentMethod
		}
		if cardLast4 == "" && latest.CardNumberMasked != "" {
			parts := strings.Split(latest.CardNumberMasked, "-")
			cardLast4 = parts[len(parts)-1]
		}
	}
	if paymentMethod != "" && res.CardType != "" && !containsFold(paymentMethod, res.CardType) && !containsFold(paymentMethod, "card") && !containsFold(paymentMethod, "kartu") {
		paymentMethod = paymentMethod + " (" + res.CardType + ")"
	}

	var prefs []string
	if res.RoomPreferences != "" {
		for _, p := range strings.Split(res.RoomPreferences, ",") {
			trimmed := strings.TrimSpace(p)
			if trimmed != "" {
				prefs = append(prefs, trimmed)
			}
		}
	}
	if len(prefs) == 0 && (containsFold(roomType, "Connecting") || containsFold(res.Room.Category.Name, "Connecting")) {
		prefs = append(prefs, "Connecting room")
	}

	specialRequests := strings.TrimSpace(res.SpecialRequests)
	if specialRequests == "" {
		specialRequests = strings.TrimSpace(res.Notes)
	}

	loc, err := time.LoadLocation("Asia/Jakarta")
	if err != nil {
		loc = time.FixedZone("WIB", 7*3600)
	}
	signedAt := ""
	if res.RegistrationSignedAt != nil {
		signedAt = res.RegistrationSignedAt.In(loc).Format("02-01-2006 15:04")
	} else if res.ActualCheckinAt != nil {
		signedAt = res.ActualCheckinAt.In(loc).Format("02-01-2006 15:04")
	} else {
		signedAt = time.Now().In(loc).Format("02-01-2006 15:04")
	}

	return &dto.CheckInRegistrationForm{
		ReservationId:         res.Id,
		ReservationCode:       res.Code,
		Status:                string(res.Status),
		Title:                 title,
		FullName:              fullName,
		IdentityTypeId:        res.IdentityTypeId,
		IdentityTypeName:      idTypeName,
		IdentityTypeOther:     idTypeOther,
		IdentityNumber:        idNumber,
		Nationality:           nationality,
		DateOfBirth:           dobStr,
		Address:               address,
		City:                  city,
		Country:               country,
		Phone:                 phone,
		Email:                 email,
		Organization:          org,
		PurposeOfStay:         res.PurposeOfStay,
		CheckInDateTime:       checkinStr,
		CheckOutDate:          checkoutStr,
		EstimatedCheckoutTime: estCheckout,
		RoomType:              roomType,
		RoomNumber:            roomNumber,
		Adults:                res.NumberOfAdult,
		Children:              children,
		Nights:                res.TotalNight,
		BookedBy:              bookedBy,
		BookingSource:         bookingSource,
		PaymentMethod:         paymentMethod,
		PaymentStatus:         string(res.TransactionStatus),
		Amount:                totalAmt,
		Deposit:               deposit,
		BalanceDue:            balanceDue,
		CardLast4:             cardLast4,
		RoomPreferences:       prefs,
		SpecialRequests:       specialRequests,
		TermsAccepted:         res.TermsAccepted,
		NoSmokingAgreed:       res.NoSmokingAgreed,
		GuestSignature:        res.GuestSignature,
		SignedAt:              signedAt,
		FrontDeskName:         res.FrontDeskName,
		CheckedOutBy:          res.CheckedOutBy,
	}
}

// ---------------------------------------------------------------------------
// Extras, Guests & Payments Operations (with auto-recalculation)
// ---------------------------------------------------------------------------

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

func (s *reservationService) GetExtras(reservationId string) ([]ReservationExtra, error) {
	return s.reservationRepo.GetExtrasByReservationId(reservationId)
}

func (s *reservationService) AddExtra(reservationId string, req *dto.ReservationExtraInput) (*ReservationExtra, error) {
	qty := req.Quantity
	if qty <= 0 {
		qty = 1
	}
	cat := req.Category
	if cat == "" {
		cat = "extra"
	}
	extra := &ReservationExtra{
		Id:                uuid.New().String(),
		ReservationId:     reservationId,
		ReservationRoomId: req.ReservationRoomId,
		Name:              req.Name,
		Category:          cat,
		Quantity:          qty,
		UnitPrice:         req.UnitPrice,
		TotalPrice:        float64(qty) * req.UnitPrice,
		Notes:             req.Notes,
		CreatedAt:         time.Now(),
	}
	if err := s.reservationRepo.CreateExtra(extra); err != nil {
		return nil, err
	}
	_ = s.recalculateSummary(reservationId)
	return extra, nil
}

func (s *reservationService) DeleteExtra(reservationId, extraId string) error {
	if err := s.reservationRepo.DeleteExtra(extraId); err != nil {
		return err
	}
	if reservationId != "" {
		_ = s.recalculateSummary(reservationId)
	}
	return nil
}

func (s *reservationService) GetGuests(reservationId string) ([]ReservationGuest, error) {
	return s.reservationRepo.GetGuestsByReservationId(reservationId)
}

func (s *reservationService) AddGuest(reservationId string, req *dto.ReservationGuestInput, roomRowId *string) (*ReservationGuest, error) {
	cat := req.GuestCategory
	if cat == "" {
		cat = "adult"
	}
	g := &ReservationGuest{
		Id:                uuid.New().String(),
		ReservationId:     reservationId,
		ReservationRoomId: roomRowId,
		GuestId:           req.GuestId,
		FirstName:         req.FirstName,
		LastName:          req.LastName,
		Email:             req.Email,
		Phone:             req.Phone,
		IdentityTypeId:    req.IdentityTypeId,
		IdentityNumber:    req.IdentityNumber,
		GuestCategory:     cat,
		IsPrimary:         req.IsPrimary,
		CreatedAt:         time.Now(),
	}
	if err := s.reservationRepo.CreateReservationGuest(g); err != nil {
		return nil, err
	}
	return g, nil
}

func (s *reservationService) DeleteGuest(guestRowId string) error {
	return s.reservationRepo.DeleteReservationGuest(guestRowId)
}

func (s *reservationService) GetPayments(reservationId string) ([]ReservationPayment, error) {
	return s.reservationRepo.GetPaymentsByReservationId(reservationId)
}

func (s *reservationService) AddPayment(reservationId string, req *dto.CreateReservationPaymentRequest, userId string) (*ReservationPayment, error) {
	if req.Amount <= 0 {
		return nil, errors.New("payment amount must be greater than 0")
	}
	var handledBy *string
	if userId != "" {
		handledBy = &userId
	}
	p := &ReservationPayment{
		Id:               uuid.New().String(),
		ReservationId:    reservationId,
		Amount:           req.Amount,
		PaymentMethod:    req.PaymentMethod,
		CardType:         req.CardType,
		CardNumberMasked: maskCardNumber(req.CardNumber),
		ReferenceNumber:  req.ReferenceNumber,
		Status:           "received",
		PaidAt:           time.Now(),
		Notes:            req.Notes,
		HandledById:      handledBy,
		CreatedAt:        time.Now(),
	}
	if err := s.reservationRepo.CreatePayment(p); err != nil {
		return nil, err
	}
	if err := s.recalculateSummary(reservationId); err != nil {
		return nil, err
	}
	if res, err := s.reservationRepo.GetById(reservationId); err == nil && s.notifier != nil {
		_ = s.notifier.NotifyFinanceDeposit(int(math.Round(req.Amount)), res.FullName, res.Code, res.Id)
	}
	return p, nil
}

func (s *reservationService) DeletePayment(paymentId string) error {
	p, err := s.reservationRepo.GetPaymentById(paymentId)
	if err != nil {
		return err
	}
	resId := p.ReservationId
	if err := s.reservationRepo.DeletePayment(paymentId); err != nil {
		return err
	}
	return s.recalculateSummary(resId)
}

// ---------------------------------------------------------------------------
// Logs & Items Operations
// ---------------------------------------------------------------------------

func (s *reservationService) GetLogs(reservationId string) ([]ReservationLog, error) {
	return s.reservationRepo.GetLogsByReservationId(reservationId)
}

func (s *reservationService) CreateLog(req *dto.CreateReservationLogRequest) (*ReservationLog, error) {
	log := &ReservationLog{
		Id:            uuid.New().String(),
		ReservationId: req.ReservationId,
		Action:        req.Action,
		Timestamp:     time.Now(),
		IsEarly:       req.IsEarly,
		Notes:         req.Notes,
		HandledById:   req.HandledById,
		CreatedAt:     time.Now(),
	}

	if err := s.reservationRepo.CreateLog(log); err != nil {
		return nil, err
	}
	return log, nil
}

func (s *reservationService) DeleteLog(id string) error {
	return s.reservationRepo.DeleteLog(id)
}

func (s *reservationService) GetItems(reservationId string) ([]ReservationItem, error) {
	return s.reservationRepo.GetItemsByReservationId(reservationId)
}

func (s *reservationService) CreateItem(req *dto.CreateReservationItemRequest) (*ReservationItem, error) {
	stayDate, err := time.Parse("2006-01-02", req.StayDate)
	if err != nil {
		stayDate, err = time.Parse("02-01-2006", req.StayDate)
		if err != nil {
			return nil, errors.New("invalid stay_date format, expected YYYY-MM-DD or DD-MM-YYYY")
		}
	}

	item := &ReservationItem{
		Id:            uuid.New().String(),
		ReservationId: req.ReservationId,
		RoomUnitId:    req.RoomUnitId,
		StayDate:      stayDate,
		RateApplied:   req.RateApplied,
		CreatedAt:     time.Now(),
	}

	if err := s.reservationRepo.CreateItem(item); err != nil {
		return nil, err
	}
	return item, nil
}

func (s *reservationService) DeleteItem(id string) error {
	return s.reservationRepo.DeleteItem(id)
}
