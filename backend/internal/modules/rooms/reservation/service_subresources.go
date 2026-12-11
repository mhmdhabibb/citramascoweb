package reservation

import (
	"citramascoweb-backend/internal/dto"
	"errors"
	"math"
	"time"

	"github.com/google/uuid"
)

func (s *reservationService) GetExtras(reservationId string) ([]ReservationExtra, error) {
	return s.reservationRepo.GetExtrasByReservationId(reservationId)
}

func (s *reservationService) AddExtra(reservationId string, req *dto.ReservationExtraInput) (*ReservationExtra, error) {
	extra := buildReservationExtra(reservationId, *req)
	if err := s.reservationRepo.CreateExtra(&extra); err != nil {
		return nil, err
	}
	_ = s.recalculateSummary(reservationId)
	return &extra, nil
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
	g := buildReservationGuestRow(reservationId, roomRowId, *req)
	if err := s.reservationRepo.CreateReservationGuest(&g); err != nil {
		return nil, err
	}
	return &g, nil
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

func (s *reservationService) GetLogs(reservationId string) ([]ReservationLog, error) {
	return s.reservationRepo.GetLogsByReservationId(reservationId)
}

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
