package reservation

import (
	"citramascoweb-backend/internal/dto"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"
)

// CheckIn performs a basic check-in for the reservation identified by id without additional registration form fields.
func (s *reservationService) CheckIn(id string, userId string) error {
	_, err := s.CheckInWithForm(id, userId, nil)
	return err
}

// applyCheckInFormFields copies non-empty guest registration fields, room unit assignment, payment updates,
// preferences, consents, and signature metadata from req onto reservation.
func (s *reservationService) applyCheckInFormFields(reservation *Reservation, id, userId string, req *dto.CheckInRequest) error {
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
			return errors.New("invalid date_of_birth format")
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
	return nil
}

// syncGuestProfileFromCheckIn persists updated guest identity and contact details from the reservation back to the guest profile.
func (s *reservationService) syncGuestProfileFromCheckIn(reservation *Reservation) {
	if reservation.GuestId == nil || *reservation.GuestId == "" {
		return
	}
	g, err := s.reservationRepo.GetGuestById(*reservation.GuestId)
	if err != nil || g == nil {
		return
	}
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

// CheckInWithForm validates reservation status and target room unit readiness, optionally applies check-in form fields
// and syncs the guest profile, transitions the reservation to checked-in, and generates smartlock access credentials.
func (s *reservationService) CheckInWithForm(id string, userId string, req *dto.CheckInRequest) (*Reservation, error) {
	reservation, err := s.reservationRepo.GetById(id)
	if err != nil {
		return nil, errors.New("reservation not found")
	}

	statusLower := strings.ToLower(string(reservation.Status))
	if statusLower != "approved" && statusLower != "confirmed" && statusLower != "pending" {
		return nil, fmt.Errorf("check-in failed, current reservation status is '%s'", reservation.Status)
	}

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
		if err := s.applyCheckInFormFields(reservation, id, userId, req); err != nil {
			return nil, err
		}
		reservation.UpdatedAt = time.Now()
		if err := s.reservationRepo.Update(reservation, id); err != nil {
			return nil, err
		}
		s.syncGuestProfileFromCheckIn(reservation)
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

// CheckOut checks out the reservation identified by id without extra request details.
func (s *reservationService) CheckOut(id string, userId string) error {
	return s.CheckOutWithDetails(id, userId, nil)
}

// CheckOutWithDetails validates that the reservation is checked-in, records the staff member who checked out the guest,
// marks the reservation checked-out and room unit dirty, revokes smartlock credentials, and notifies housekeeping.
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
		if reservation.RoomUnit != nil && reservation.RoomUnit.RoomNumber != "" {
			roomName = fmt.Sprintf("Room %s", reservation.RoomUnit.RoomNumber)
			roomCode = reservation.RoomUnit.RoomNumber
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

// GetCheckInForm retrieves the reservation identified by id and formats its guest registration form data.
func (s *reservationService) GetCheckInForm(id string) (*dto.CheckInRegistrationForm, error) {
	res, err := s.reservationRepo.GetById(id)
	if err != nil {
		return nil, errors.New("reservation not found")
	}
	return buildCheckInForm(res), nil
}

// buildCheckInForm constructs a CheckInRegistrationForm DTO from a Reservation, falling back to linked guest,
// room, channel, and payment records when direct fields are empty.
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
	address, city, phone, org := res.Address, res.City, res.Phone, res.Organization
	if res.Guest != nil {
		if address == "" {
			address = res.Guest.Address
		}
		if city == "" {
			city = res.Guest.City
		}
		if phone == "" {
			phone = res.Guest.Phone
		}
		if org == "" {
			org = res.Guest.Organization
		}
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

	var roomTypes, roomNumbers []string
	seenTypes, seenNums := make(map[string]bool), make(map[string]bool)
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
	bookedBy := firstNonEmpty(res.BookedBy, fullName)
	bookingSource := res.BookingSource
	if res.Channel != nil && res.Channel.Name != "" {
		bookingSource = res.Channel.Name
	}

	totalAmt := res.TotalAmount
	if totalAmt <= 0 {
		totalAmt = float64(res.TotalPrice)
	}
	totalReceived, deposit := res.TotalReceived, res.Deposit
	if deposit == 0 && totalReceived > 0 {
		deposit = int(math.Round(totalReceived))
	} else if totalReceived == 0 && deposit > 0 {
		totalReceived = float64(deposit)
	}
	balanceDue := math.Max(0, totalAmt-totalReceived)

	paymentMethod := firstNonEmpty(res.PaymentMethod, res.CardType)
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
			if trimmed := strings.TrimSpace(p); trimmed != "" {
				prefs = append(prefs, trimmed)
			}
		}
	}
	if len(prefs) == 0 && (containsFold(roomType, "Connecting") || containsFold(res.Room.Category.Name, "Connecting")) {
		prefs = append(prefs, "Connecting room")
	}

	specialRequests := firstNonEmpty(res.SpecialRequests, res.Notes)
	loc, err := time.LoadLocation("Asia/Jakarta")
	if err != nil {
		loc = time.FixedZone("WIB", 7*3600)
	}
	signedAt := time.Now().In(loc).Format("02-01-2006 15:04")
	if res.RegistrationSignedAt != nil {
		signedAt = res.RegistrationSignedAt.In(loc).Format("02-01-2006 15:04")
	} else if res.ActualCheckinAt != nil {
		signedAt = res.ActualCheckinAt.In(loc).Format("02-01-2006 15:04")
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
