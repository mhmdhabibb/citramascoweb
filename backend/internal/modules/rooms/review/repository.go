package review

import (
	"citramascoweb-backend/internal/modules/rooms/reservation"
	"errors"
	"math"
	"strings"

	"gorm.io/gorm"
)

type ReviewRepository interface {
	FindReservation(idOrCode string) (*reservation.Reservation, error)
	ExistsByReservationAndRoom(reservationId, roomId string) (bool, error)
	Create(review *RoomReview) error
	FindById(id string) (*RoomReview, error)
	FindByReservation(reservationId string) ([]RoomReview, error)
	FindAll(filter ReviewFilter) ([]RoomReview, int64, error)
	GetSummary(categoryId, roomId string) (*RatingSummary, error)
	UpdateStatus(id string, status ReviewStatus) error
	Delete(id string) error
}

type reviewRepo struct {
	db *gorm.DB
}

func NewReviewRepository(db *gorm.DB) ReviewRepository {
	return &reviewRepo{db: db}
}

func (r *reviewRepo) FindReservation(idOrCode string) (*reservation.Reservation, error) {
	var res reservation.Reservation
	err := r.db.
		Preload("Room").
		Preload("Room.Category").
		Preload("Rooms").
		Preload("Rooms.Room").
		Preload("Rooms.Room.Category").
		Where("id = ? OR booking_code = ? OR code = ?", idOrCode, idOrCode, idOrCode).
		First(&res).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("reservation not found")
		}
		return nil, err
	}
	return &res, nil
}

func (r *reviewRepo) ExistsByReservationAndRoom(reservationId, roomId string) (bool, error) {
	var count int64
	err := r.db.Model(&RoomReview{}).
		Where("reservation_id = ? AND room_id = ?", reservationId, roomId).
		Count(&count).Error
	return count > 0, err
}

func (r *reviewRepo) Create(review *RoomReview) error {
	return r.db.Create(review).Error
}

func (r *reviewRepo) FindById(id string) (*RoomReview, error) {
	var rev RoomReview
	err := r.db.
		Preload("Room").
		Preload("Category").
		Preload("RoomUnit").
		Where("id = ?", id).
		First(&rev).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("review not found")
		}
		return nil, err
	}
	return &rev, nil
}

func (r *reviewRepo) FindByReservation(reservationId string) ([]RoomReview, error) {
	var list []RoomReview
	err := r.db.
		Preload("Room").
		Preload("Category").
		Preload("RoomUnit").
		Where("reservation_id = ?", reservationId).
		Order("created_at DESC").
		Find(&list).Error
	return list, err
}

func (r *reviewRepo) FindAll(filter ReviewFilter) ([]RoomReview, int64, error) {
	query := r.db.Model(&RoomReview{})

	if filter.RoomId != "" {
		query = query.Where("room_id = ?", filter.RoomId)
	}
	if filter.CategoryId != "" {
		query = query.Where("category_id = ?", filter.CategoryId)
	}
	if filter.ReservationId != "" {
		query = query.Where("reservation_id = ?", filter.ReservationId)
	}
	if filter.Status != "" {
		query = query.Where("status = ?", filter.Status)
	}
	if filter.Rating >= 1 && filter.Rating <= 5 {
		query = query.Where("rating = ?", filter.Rating)
	}
	if search := strings.TrimSpace(filter.Search); search != "" {
		like := "%" + search + "%"
		query = query.Where("headline ILIKE ? OR comment ILIKE ? OR guest_name ILIKE ? OR booking_code ILIKE ?", like, like, like, like)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	page := filter.Page
	if page < 1 {
		page = 1
	}
	limit := filter.Limit
	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}
	offset := (page - 1) * limit

	var list []RoomReview
	err := query.
		Preload("Room").
		Preload("Category").
		Preload("RoomUnit").
		Order("created_at DESC").
		Offset(offset).
		Limit(limit).
		Find(&list).Error
	return list, total, err
}

type ratingCountRow struct {
	Rating int
	Count  int64
}

func (r *reviewRepo) GetSummary(categoryId, roomId string) (*RatingSummary, error) {
	query := r.db.Model(&RoomReview{}).Where("status = ?", ReviewStatusPublished)
	if categoryId != "" {
		query = query.Where("category_id = ?", categoryId)
	}
	if roomId != "" {
		query = query.Where("room_id = ?", roomId)
	}

	var rows []ratingCountRow
	if err := query.Select("rating, COUNT(*) AS count").Group("rating").Scan(&rows).Error; err != nil {
		return nil, err
	}

	breakdown := map[int]int64{1: 0, 2: 0, 3: 0, 4: 0, 5: 0}
	var total int64
	var weighted int64
	for _, row := range rows {
		if row.Rating >= 1 && row.Rating <= 5 {
			breakdown[row.Rating] = row.Count
			total += row.Count
			weighted += int64(row.Rating) * row.Count
		}
	}

	avg := 0.0
	if total > 0 {
		avg = math.Round((float64(weighted)/float64(total))*10) / 10
	}

	return &RatingSummary{
		CategoryId:    categoryId,
		RoomId:        roomId,
		AverageRating: avg,
		TotalReviews:  total,
		Breakdown:     breakdown,
	}, nil
}

func (r *reviewRepo) UpdateStatus(id string, status ReviewStatus) error {
	result := r.db.Model(&RoomReview{}).Where("id = ?", id).Update("status", status)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return errors.New("review not found")
	}
	return nil
}

func (r *reviewRepo) Delete(id string) error {
	result := r.db.Where("id = ?", id).Delete(&RoomReview{})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return errors.New("review not found")
	}
	return nil
}
