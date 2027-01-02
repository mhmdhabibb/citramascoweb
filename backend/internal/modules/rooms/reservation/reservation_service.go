package reservation

import (
	"citramascoweb-backend/internal/dto"
	"citramascoweb-backend/internal/modules/system/notification"
	"citramascoweb-backend/internal/modules/rooms/room"
	"citramascoweb-backend/pkg/email"
	"errors"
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

// NewReservationService constructs a reservationService with the required repositories and optional notification/email services.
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

// GetAll returns all reservations from the repository.
func (s *reservationService) GetAll() ([]Reservation, error) {
	return s.reservationRepo.GetAll()
}

// GetByMemberId returns all reservations belonging to memberId (matching direct
// member_id, linked guest_id, or member email).
func (s *reservationService) GetByMemberId(memberId string) ([]Reservation, error) {
	return s.reservationRepo.GetByMemberId(strings.TrimSpace(memberId))
}

// GetById returns a single reservation matching id, or an error if not found.
func (s *reservationService) GetById(id string) (*Reservation, error) {
	return s.reservationRepo.GetById(id)
}

// GetCurrentByRoomUnitId returns the active checked-in reservation assigned to roomUnitId.
func (s *reservationService) GetCurrentByRoomUnitId(roomUnitId string) (*Reservation, error) {
	return s.reservationRepo.GetCurrentByRoomUnitId(roomUnitId)
}

// GetCurrentByRoomNumber returns the active checked-in reservation for the room unit matching roomNumber.
func (s *reservationService) GetCurrentByRoomNumber(roomNumber string) (*Reservation, error) {
	return s.reservationRepo.GetCurrentByRoomNumber(roomNumber)
}

// Delete removes the reservation identified by id.
func (s *reservationService) Delete(id string) error {
	return s.reservationRepo.Delete(id)
}

// GetFormOptions retrieves dropdown/catalog options for the reservation form.
// When both checkInDateStr and checkOutDateStr are provided, it replaces the rooms list with available rooms if non-empty.
func (s *reservationService) GetFormOptions(checkInDateStr, checkOutDateStr string) (*ReservationFormOptions, error) {
	opts, err := s.reservationRepo.GetFormOptions()
	if err != nil {
		return nil, err
	}
	if checkInDateStr != "" && checkOutDateStr != "" {
		if avail, err := s.CheckAvailability(&dto.CheckAvailabilityRequest{
			CheckInDate:  checkInDateStr,
			CheckOutDate: checkOutDateStr,
		}); err == nil {
			if roomList, ok := avail.([]rooms.Room); ok && len(roomList) > 0 {
				opts.Rooms = roomList
			}
		}
	}
	return opts, nil
}

// firstNonEmpty returns the first trimmed non-empty string from vals, or an empty string if none qualify.
func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if trimmed := strings.TrimSpace(v); trimmed != "" {
			return trimmed
		}
	}
	return ""
}

// trimNonEmptyPtr returns a pointer to the first trimmed non-empty string value in ptrs, or nil if none qualify.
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

// accessWindow computes the smartlock credential validity interval in Asia/Jakarta time
// starting at 14:00 on checkinDate and ending at 12:00 on checkoutDate.
func accessWindow(checkinDate, checkoutDate time.Time) (time.Time, time.Time) {
	loc, err := time.LoadLocation("Asia/Jakarta")
	if err != nil {
		loc = time.FixedZone("WIB", 7*3600)
	}
	validFrom := time.Date(checkinDate.Year(), checkinDate.Month(), checkinDate.Day(), 14, 0, 0, 0, loc)
	validUntil := time.Date(checkoutDate.Year(), checkoutDate.Month(), checkoutDate.Day(), 12, 0, 0, 0, loc)
	return validFrom, validUntil
}

// generateAccessCredentialsForReservation ensures active smartlock access credentials exist
// for each unique room unit assigned to res, skipping cancelled, rejected, or checked-out reservations.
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

// maskCardNumber strips non-digits from raw and masks all but the last 4 digits as "XXXX-XXXX-XXXX-NNNN".
// Inputs with fewer than 4 digits are returned trimmed unchanged.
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

// detectCardBrand infers the payment card brand (Visa, Amex, JCB, or Mastercard) from the leading digits of raw.
// Returns an empty string if the number does not match a known prefix.
func detectCardBrand(raw string) string {
	var digits string
	for _, ch := range raw {
		if ch >= '0' && ch <= '9' {
			digits += string(ch)
		}
	}
	if digits == "" {
		return ""
	}
	if strings.HasPrefix(digits, "4") {
		return "Visa"
	}
	if strings.HasPrefix(digits, "34") || strings.HasPrefix(digits, "37") {
		return "Amex"
	}
	if strings.HasPrefix(digits, "35") {
		return "JCB"
	}
	if len(digits) >= 2 && digits[:2] >= "51" && digits[:2] <= "55" {
		return "Mastercard"
	}
	if len(digits) >= 4 && digits[:4] >= "2221" && digits[:4] <= "2720" {
		return "Mastercard"
	}
	return ""
}

// parseArrivalHourMinute parses the hour and minute from an arrival time string (or start of a range like "14:00-15:00")
// across common 12-hour and 24-hour formats. Returns ok=false if parsing fails.
func parseArrivalHourMinute(raw string) (int, int, bool) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return 0, 0, false
	}
	if idx := strings.Index(s, "-"); idx > 0 {
		s = strings.TrimSpace(s[:idx])
	}
	for _, layout := range []string{"03:04 PM", "3:04 PM", "03:04PM", "3:04PM", "15:04", "15:04:05"} {
		if t, err := time.Parse(layout, strings.ToUpper(s)); err == nil {
			return t.Hour(), t.Minute(), true
		}
	}
	return 0, 0, false
}

// resolveIdentityType returns an existing identity type ID if provided or looked up by name.
// If name does not match a catalog entry, it returns nil and the trimmed name as fallback free-text.
func (s *reservationService) resolveIdentityType(id *string, name string) (*string, string) {
	if id != nil && strings.TrimSpace(*id) != "" {
		return id, ""
	}
	trimmed := strings.TrimSpace(name)
	if trimmed == "" {
		return nil, ""
	}
	if found, err := s.reservationRepo.GetIdentityTypeByName(trimmed); err == nil && found != nil && found.Id != "" {
		fid := found.Id
		return &fid, ""
	}
	return nil, trimmed
}

// mergeExtraInputs concatenates extras and inclusions slices into a single slice, returning nil if both are empty.
func mergeExtraInputs(extras, inclusions []dto.ReservationExtraInput) []dto.ReservationExtraInput {
	if len(extras) == 0 && len(inclusions) == 0 {
		return nil
	}
	merged := make([]dto.ReservationExtraInput, 0, len(extras)+len(inclusions))
	merged = append(merged, extras...)
	merged = append(merged, inclusions...)
	return merged
}

// computeRoomDiscount calculates the absolute discount amount and normalized discount type ("percentage" or "idr")
// for a room line given its roomTotal, discount value, and raw discountType.
func computeRoomDiscount(roomTotal, discount float64, discountType string) (float64, string) {
	norm := strings.ToLower(strings.TrimSpace(discountType))
	if norm == "%" || norm == "percent" || norm == "percentage" {
		if discount <= 0 || roomTotal <= 0 {
			return 0, "percentage"
		}
		return math.Round(roomTotal * discount / 100.0), "percentage"
	}
	return discount, "idr"
}

// resolveExtraInputs hydrates extra/inclusion inputs from the catalog when InclusionId is set,
// computes default quantities for per_night/per_person units, validates that Name is non-empty, and ensures Quantity >= 1.
func (s *reservationService) resolveExtraInputs(inputs []dto.ReservationExtraInput, totalNight, totalGuests int) ([]dto.ReservationExtraInput, error) {
	if len(inputs) == 0 {
		return inputs, nil
	}
	resolved := make([]dto.ReservationExtraInput, 0, len(inputs))
	for _, ex := range inputs {
		if ex.InclusionId != nil && strings.TrimSpace(*ex.InclusionId) != "" {
			if inc, err := s.reservationRepo.GetInclusionById(strings.TrimSpace(*ex.InclusionId)); err == nil && inc != nil {
				if strings.TrimSpace(ex.Name) == "" {
					ex.Name = inc.Name
				}
				if strings.TrimSpace(ex.Category) == "" {
					ex.Category = firstNonEmpty(inc.Category, "inclusion")
				}
				if ex.UnitPrice <= 0 {
					ex.UnitPrice = inc.Price
				}
				if ex.Quantity <= 0 {
					switch strings.ToLower(strings.TrimSpace(inc.Unit)) {
					case "per_night":
						if totalNight > 0 {
							ex.Quantity = totalNight
						}
					case "per_person":
						if totalGuests > 0 {
							ex.Quantity = totalGuests
						}
					}
				}
			}
		}
		if strings.TrimSpace(ex.Name) == "" {
			return nil, errors.New("extra or inclusion name is required")
		}
		if ex.Quantity <= 0 {
			ex.Quantity = 1
		}
		resolved = append(resolved, ex)
	}
	return resolved, nil
}

// isValidReservationStatus reports whether status matches a supported ReservationStatus value (case-insensitive).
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

// buildReservationExtra constructs a new ReservationExtra entity with defaults for Quantity (1) and Category ("extra"),
// computing TotalPrice as Quantity * UnitPrice.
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

// buildReservationGuestRow constructs a new ReservationGuest entity linked to reservationId and optional roomRowId,
// defaulting GuestCategory to "adult".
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
