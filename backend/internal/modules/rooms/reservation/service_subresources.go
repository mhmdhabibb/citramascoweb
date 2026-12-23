package reservation

import (
	"citramascoweb-backend/internal/dto"
	"errors"
	"math"
	"strings"
	"time"

	"github.com/google/uuid"
)

// GetExtras returns all extras and inclusions attached to the reservation identified by reservationId.
func (s *reservationService) GetExtras(reservationId string) ([]ReservationExtra, error) {
	return s.reservationRepo.GetExtrasByReservationId(reservationId)
}

// AddExtra resolves and persists a new extra/inclusion line for reservationId,
// then recalculates the reservation summary totals.
func (s *reservationService) AddExtra(reservationId string, req *dto.ReservationExtraInput) (*ReservationExtra, error) {
	totalNight, totalGuests := 1, 1
	if res, err := s.reservationRepo.GetById(reservationId); err == nil && res != nil {
		if res.TotalNight > 0 {
			totalNight = res.TotalNight
		}
		children := 0
		if res.NumberOfChildren != nil {
			children = *res.NumberOfChildren
		}
		if res.NumberOfAdult+children > 0 {
			totalGuests = res.NumberOfAdult + children
		}
	}
	resolved, err := s.resolveExtraInputs([]dto.ReservationExtraInput{*req}, totalNight, totalGuests)
	if err != nil {
		return nil, err
	}
	extra := buildReservationExtra(reservationId, resolved[0])
	if err := s.reservationRepo.CreateExtra(&extra); err != nil {
		return nil, err
	}
	_ = s.recalculateSummary(reservationId)
	return &extra, nil
}

// DeleteExtra removes the extra identified by extraId and recalculates the reservation summary when reservationId is non-empty.
func (s *reservationService) DeleteExtra(reservationId, extraId string) error {
	if err := s.reservationRepo.DeleteExtra(extraId); err != nil {
		return err
	}
	if reservationId != "" {
		_ = s.recalculateSummary(reservationId)
	}
	return nil
}

// GetGuests returns all guest rows attached to the reservation identified by reservationId.
func (s *reservationService) GetGuests(reservationId string) ([]ReservationGuest, error) {
	return s.reservationRepo.GetGuestsByReservationId(reservationId)
}

// AddGuest creates and persists a guest row linked to reservationId and optional roomRowId.
func (s *reservationService) AddGuest(reservationId string, req *dto.ReservationGuestInput, roomRowId *string) (*ReservationGuest, error) {
	g := buildReservationGuestRow(reservationId, roomRowId, *req)
	if err := s.reservationRepo.CreateReservationGuest(&g); err != nil {
		return nil, err
	}
	return &g, nil
}

// DeleteGuest removes the reservation guest row identified by guestRowId.
func (s *reservationService) DeleteGuest(guestRowId string) error {
	return s.reservationRepo.DeleteReservationGuest(guestRowId)
}

// GetPayments returns all payment records for the reservation identified by reservationId.
func (s *reservationService) GetPayments(reservationId string) ([]ReservationPayment, error) {
	return s.reservationRepo.GetPaymentsByReservationId(reservationId)
}

// AddPayment validates that req.Amount > 0, records a new payment for reservationId, recalculates the reservation summary,
// and notifies finance when a notifier is configured.
func (s *reservationService) AddPayment(reservationId string, req *dto.CreateReservationPaymentRequest, userId string) (*ReservationPayment, error) {
	if req.Amount <= 0 {
		return nil, errors.New("payment amount must be greater than 0")
	}
	var handledBy *string
	if userId != "" {
		handledBy = &userId
	}
	payMethod := firstNonEmpty(req.PaymentMethod, req.PaymentType, req.CardType, "bank_transfer")
	cardType := firstNonEmpty(req.CardType, detectCardBrand(req.CardNumber))
	payStatus := firstNonEmpty(req.Status, "received")
	paidAt := time.Now()
	if strings.TrimSpace(req.PaidAt) != "" {
		if parsed, pErr := time.Parse(time.RFC3339, strings.TrimSpace(req.PaidAt)); pErr == nil {
			paidAt = parsed
		} else if parsed, pErr := time.Parse("2006-01-02", strings.TrimSpace(req.PaidAt)); pErr == nil {
			paidAt = parsed
		}
	}
	p := &ReservationPayment{
		Id:               uuid.New().String(),
		ReservationId:    reservationId,
		Amount:           req.Amount,
		PaymentMethod:    payMethod,
		CardType:         cardType,
		CardNumberMasked: maskCardNumber(req.CardNumber),
		ReferenceNumber:  req.ReferenceNumber,
		Status:           payStatus,
		PaidAt:           paidAt,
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

// DeletePayment looks up and deletes the payment identified by paymentId, then recalculates its reservation summary.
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

// GetLogs returns all activity log entries for the reservation identified by reservationId.
func (s *reservationService) GetLogs(reservationId string) ([]ReservationLog, error) {
	return s.reservationRepo.GetLogsByReservationId(reservationId)
}

// CreateLog creates and persists a new ReservationLog entry from req.
func (s *reservationService) CreateLog(req *dto.CreateReservationLogRequest) (*ReservationLog, error) {
	logEntry := &ReservationLog{
		Id:            uuid.New().String(),
		ReservationId: req.ReservationId,
		Action:        req.Action,
		Timestamp:     time.Now(),
		IsEarly:       req.IsEarly,
		Notes:         req.Notes,
		HandledById:   req.HandledById,
		CreatedAt:     time.Now(),
	}
	if err := s.reservationRepo.CreateLog(logEntry); err != nil {
		return nil, err
	}
	return logEntry, nil
}

// DeleteLog deletes the reservation log entry identified by id.
func (s *reservationService) DeleteLog(id string) error {
	return s.reservationRepo.DeleteLog(id)
}

// GetItems returns all per-night reservation items for the reservation identified by reservationId.
func (s *reservationService) GetItems(reservationId string) ([]ReservationItem, error) {
	return s.reservationRepo.GetItemsByReservationId(reservationId)
}

// CreateItem parses req.StayDate (YYYY-MM-DD or DD-MM-YYYY) and persists a new ReservationItem.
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

// DeleteItem deletes the reservation item identified by id.
func (s *reservationService) DeleteItem(id string) error {
	return s.reservationRepo.DeleteItem(id)
}

// ListInclusions returns inclusion catalog items, optionally restricted to active entries only.
func (s *reservationService) ListInclusions(activeOnly bool) ([]Inclusion, error) {
	return s.reservationRepo.ListInclusions(activeOnly)
}

// CreateInclusion validates that req.Name is non-empty, applies defaults for category, unit, and active status,
// and persists a new Inclusion catalog item.
func (s *reservationService) CreateInclusion(req *dto.CreateInclusionRequest) (*Inclusion, error) {
	name := strings.TrimSpace(req.Name)
	if name == "" {
		return nil, errors.New("inclusion name is required")
	}
	cat := strings.TrimSpace(req.Category)
	if cat == "" {
		cat = "general"
	}
	unitName := strings.TrimSpace(req.Unit)
	if unitName == "" {
		unitName = "per_stay"
	}
	isActive := true
	if req.IsActive != nil {
		isActive = *req.IsActive
	}
	inc := &Inclusion{
		Id:          uuid.New().String(),
		Name:        name,
		Category:    cat,
		Description: strings.TrimSpace(req.Description),
		Price:       req.Price,
		Unit:        unitName,
		IsActive:    isActive,
		SortOrder:   req.SortOrder,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}
	if err := s.reservationRepo.CreateInclusion(inc); err != nil {
		return nil, err
	}
	return inc, nil
}

// UpdateInclusion loads the inclusion identified by id, applies any provided fields from req, and saves the changes.
func (s *reservationService) UpdateInclusion(id string, req *dto.UpdateInclusionRequest) (*Inclusion, error) {
	inc, err := s.reservationRepo.GetInclusionById(id)
	if err != nil {
		return nil, errors.New("inclusion not found")
	}
	if req.Name != "" {
		inc.Name = strings.TrimSpace(req.Name)
	}
	if req.Category != "" {
		inc.Category = strings.TrimSpace(req.Category)
	}
	if req.Description != "" {
		inc.Description = strings.TrimSpace(req.Description)
	}
	if req.Price != nil {
		inc.Price = *req.Price
	}
	if req.Unit != "" {
		inc.Unit = strings.TrimSpace(req.Unit)
	}
	if req.IsActive != nil {
		inc.IsActive = *req.IsActive
	}
	if req.SortOrder != nil {
		inc.SortOrder = *req.SortOrder
	}
	inc.UpdatedAt = time.Now()
	if err := s.reservationRepo.UpdateInclusion(inc, id); err != nil {
		return nil, err
	}
	return inc, nil
}

// DeleteInclusion deletes the inclusion catalog item identified by id.
func (s *reservationService) DeleteInclusion(id string) error {
	return s.reservationRepo.DeleteInclusion(id)
}
