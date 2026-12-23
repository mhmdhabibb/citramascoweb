package reservation

import (
	"citramascoweb-backend/internal/dto"
	"citramascoweb-backend/internal/modules/rooms/unit"
	"errors"
	"fmt"
	"strings"
	"time"
)

// ApproveReservation approves a pending reservation, generates smartlock access credentials,
// and asynchronously sends a booking confirmation email when an email service and guest email are present.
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

// CancelReservation cancels a non-approved, non-rejected, non-cancelled reservation, revokes its smartlock credentials,
// restores any consumed offer quota, and asynchronously sends a cancellation notification email.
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

// RejectReservation rejects a non-approved, non-rejected, non-cancelled reservation, revokes its smartlock credentials,
// and restores any consumed offer quota.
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

// CheckAvailability checks room availability for the requested date range.
// When req.RoomId is provided, it returns a map with availability status and available units for that room;
// otherwise it returns all rooms annotated with AvailabilityStatus.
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

// GetAvailableUnits validates the requested date range and returns physical room units available for booking,
// excluding any unit held by excludeReservationId.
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

// GetUnitsWithStatus validates the requested date range and returns both the filtered slice of available units
// and the full list of room units annotated with availability/operational status.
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

// validateUnitReadyForCheckIn verifies that the physical room unit exists, is active, and is not dirty,
// under maintenance, or currently occupied.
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
