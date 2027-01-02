package review

import (
	"citramascoweb-backend/internal/modules/rooms/reservation"
	"errors"
	"math"
	"strings"
	"time"

	"github.com/google/uuid"
)

var (
	ErrReviewNotEligible = errors.New("only checked-out reservations can be reviewed")
	ErrReviewDuplicate   = errors.New("this stay has already been reviewed")
	ErrRoomNotInStay     = errors.New("selected room does not belong to this reservation")
	ErrInvalidStatus     = errors.New("invalid review status (allowed: published, hidden, rejected)")
)

type ReviewService interface {
	Create(req *CreateReviewRequest) (*RoomReview, error)
	GetById(id string) (*RoomReview, error)
	GetByReservation(reservationId string) ([]RoomReview, error)
	List(filter ReviewFilter) (*ReviewListResponse, error)
	GetSummary(categoryId, roomId string) (*RatingSummary, error)
	UpdateStatus(id, status string) (*RoomReview, error)
	Delete(id string) error
}

type reviewService struct {
	repo ReviewRepository
}

func NewReviewService(repo ReviewRepository) ReviewService {
	return &reviewService{repo: repo}
}

func resolveStayRoom(res *reservation.Reservation, requestedRoomId string) (roomId, categoryId string, roomUnitId *string, err error) {
	reqRoom := strings.TrimSpace(requestedRoomId)

	if reqRoom != "" {
		for _, rr := range res.Rooms {
			if rr.RoomId == reqRoom {
				catId := ""
				if rr.Room != nil {
					catId = rr.Room.CategoryId
				}
				return rr.RoomId, catId, rr.RoomUnitId, nil
			}
		}
		if res.RoomId == reqRoom {
			return res.RoomId, res.Room.CategoryId, res.RoomUnitId, nil
		}
		return "", "", nil, ErrRoomNotInStay
	}

	if len(res.Rooms) > 0 {
		first := res.Rooms[0]
		catId := ""
		if first.Room != nil {
			catId = first.Room.CategoryId
		}
		if catId == "" && first.RoomId == res.RoomId {
			catId = res.Room.CategoryId
		}
		unitId := first.RoomUnitId
		if unitId == nil {
			unitId = res.RoomUnitId
		}
		return first.RoomId, catId, unitId, nil
	}

	if res.RoomId == "" {
		return "", "", nil, errors.New("reservation has no linked room")
	}
	return res.RoomId, res.Room.CategoryId, res.RoomUnitId, nil
}

func resolveGuestName(reqName string, res *reservation.Reservation) string {
	if trimmed := strings.TrimSpace(reqName); trimmed != "" {
		return trimmed
	}
	if trimmed := strings.TrimSpace(res.FullName); trimmed != "" {
		return trimmed
	}
	joined := strings.TrimSpace(res.FirstName + " " + res.LastName)
	if joined != "" {
		return joined
	}
	return "Guest"
}

func (s *reviewService) Create(req *CreateReviewRequest) (*RoomReview, error) {
	resKey := strings.TrimSpace(req.ReservationId)
	if resKey == "" {
		return nil, errors.New("reservation_id is required")
	}
	if req.Rating < 1 || req.Rating > 5 {
		return nil, errors.New("rating must be between 1 and 5")
	}
	comment := strings.TrimSpace(req.Comment)
	if comment == "" {
		return nil, errors.New("comment is required")
	}
	headline := strings.TrimSpace(req.Headline)
	if len(headline) > 200 {
		return nil, errors.New("headline must not exceed 200 characters")
	}

	res, err := s.repo.FindReservation(resKey)
	if err != nil {
		return nil, err
	}
	if res.Status != reservation.ReservationStatusCheckedOut {
		return nil, ErrReviewNotEligible
	}

	roomId, categoryId, roomUnitId, err := resolveStayRoom(res, req.RoomId)
	if err != nil {
		return nil, err
	}
	if categoryId == "" {
		return nil, errors.New("room category could not be resolved for this reservation")
	}

	exists, err := s.repo.ExistsByReservationAndRoom(res.Id, roomId)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, ErrReviewDuplicate
	}

	bookingCode := strings.TrimSpace(res.BookingCode)
	if bookingCode == "" {
		bookingCode = strings.TrimSpace(res.Code)
	}

	now := time.Now()
	entity := &RoomReview{
		Id:            uuid.NewString(),
		ReservationId: res.Id,
		RoomId:        roomId,
		CategoryId:    categoryId,
		RoomUnitId:    roomUnitId,
		GuestId:       res.GuestId,
		GuestName:     resolveGuestName(req.GuestName, res),
		BookingCode:   bookingCode,
		Rating:        req.Rating,
		Headline:      headline,
		Comment:       comment,
		Status:        ReviewStatusPublished,
		IsVerified:    true,
		PublishedAt:   &now,
		CreatedAt:     now,
		UpdatedAt:     now,
	}

	if err := s.repo.Create(entity); err != nil {
		return nil, err
	}
	if loaded, err := s.repo.FindById(entity.Id); err == nil && loaded != nil {
		return loaded, nil
	}
	return entity, nil
}

func (s *reviewService) GetById(id string) (*RoomReview, error) {
	return s.repo.FindById(strings.TrimSpace(id))
}

func (s *reviewService) GetByReservation(reservationId string) ([]RoomReview, error) {
	key := strings.TrimSpace(reservationId)
	if key == "" {
		return nil, errors.New("reservation id is required")
	}
	// Resolve booking code to canonical reservation id if found.
	if res, err := s.repo.FindReservation(key); err == nil && res != nil {
		key = res.Id
	}
	return s.repo.FindByReservation(key)
}

func (s *reviewService) List(filter ReviewFilter) (*ReviewListResponse, error) {
	if filter.Page < 1 {
		filter.Page = 1
	}
	if filter.Limit <= 0 {
		filter.Limit = 20
	}
	if filter.Limit > 100 {
		filter.Limit = 100
	}

	items, total, err := s.repo.FindAll(filter)
	if err != nil {
		return nil, err
	}
	totalPages := int(math.Ceil(float64(total) / float64(filter.Limit)))
	return &ReviewListResponse{
		Items:      items,
		Total:      total,
		Page:       filter.Page,
		Limit:      filter.Limit,
		TotalPages: totalPages,
	}, nil
}

func (s *reviewService) GetSummary(categoryId, roomId string) (*RatingSummary, error) {
	return s.repo.GetSummary(strings.TrimSpace(categoryId), strings.TrimSpace(roomId))
}

func (s *reviewService) UpdateStatus(id, status string) (*RoomReview, error) {
	normalized := ReviewStatus(strings.ToLower(strings.TrimSpace(status)))
	if !IsValidReviewStatus(normalized) {
		return nil, ErrInvalidStatus
	}
	if err := s.repo.UpdateStatus(strings.TrimSpace(id), normalized); err != nil {
		return nil, err
	}
	return s.repo.FindById(strings.TrimSpace(id))
}

func (s *reviewService) Delete(id string) error {
	return s.repo.Delete(strings.TrimSpace(id))
}
