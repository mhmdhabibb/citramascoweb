package reservation

import (
	"citramascoweb-backend/internal/dto"
	"citramascoweb-backend/internal/modules/notification"
	"citramascoweb-backend/internal/modules/rooms"
	"citramascoweb-backend/pkg/email"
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

func (s *reservationService) GetCurrentByRoomUnitId(roomUnitId string) (*Reservation, error) {
	return s.reservationRepo.GetCurrentByRoomUnitId(roomUnitId)
}

func (s *reservationService) GetCurrentByRoomNumber(roomNumber string) (*Reservation, error) {
	return s.reservationRepo.GetCurrentByRoomNumber(roomNumber)
}

func (s *reservationService) Delete(id string) error {
	return s.reservationRepo.Delete(id)
}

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
	if res.Status == ReservationStatusCancel || res.Status == ReservationStatusRejected || res.Status == ReservationStatusCheckedOut {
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
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return ""
	}
	digits := ""
	for _, ch := range trimmed {
		if ch >= '0' && ch <= '9' {
			digits += string(ch)
		}
	}
	if len(digits) < 4 {
		return trimmed
	}
	last4 := digits[len(digits)-4:]
	return "XXXX-XXXX-XXXX-" + last4
}

func isValidReservationStatus(status string) bool {
	switch ReservationStatus(strings.ToLower(strings.TrimSpace(status))) {
	case ReservationStatusPending,
		ReservationStatusApproved,
		ReservationStatusConfirmed,
		ReservationStatusRejected,
		ReservationStatusCancel,
		ReservationStatusCheckedIn,
		ReservationStatusCheckedOut:
		return true
	default:
		return false
	}
}

func buildReservationExtra(reservationId string, exIn dto.ReservationExtraInput) ReservationExtra {
	qty := exIn.Quantity
	if qty <= 0 {
		qty = 1
	}
	cat := exIn.Category
	if cat == "" {
		cat = "extra"
	}
	return ReservationExtra{
		Id:                uuid.New().String(),
		ReservationId:     reservationId,
		ReservationRoomId: exIn.ReservationRoomId,
		Name:              exIn.Name,
		Category:          cat,
		Quantity:          qty,
		UnitPrice:         exIn.UnitPrice,
		TotalPrice:        float64(qty) * exIn.UnitPrice,
		Notes:             exIn.Notes,
		CreatedAt:         time.Now(),
	}
}

func buildReservationGuestRow(reservationId string, roomRowId *string, gIn dto.ReservationGuestInput) ReservationGuest {
	cat := gIn.GuestCategory
	if cat == "" {
		cat = "adult"
	}
	return ReservationGuest{
		Id:                uuid.New().String(),
		ReservationId:     reservationId,
		ReservationRoomId: roomRowId,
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
	}
}
