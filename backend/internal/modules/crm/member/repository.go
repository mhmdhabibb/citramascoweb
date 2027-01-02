package member

import (
	"citramascoweb-backend/internal/modules/crm/guest"
	"citramascoweb-backend/internal/modules/rooms/reservation"
	"errors"
	"strings"
	"time"

	"gorm.io/gorm"
)

type MemberRepository interface {
	FindByEmail(email string) (*Member, error)
	FindById(id string) (*Member, error)
	FindAll() ([]Member, error)
	FindGuestByEmail(email string) (*guest.Guest, error)
	CreateGuest(g *guest.Guest) error
	Create(m *Member) error
	UpdateProfile(id, fullName, phone string) error
	UpdateLastLogin(id string, at time.Time) error
	FindStays(memberId string, guestId *string, email string) ([]reservation.Reservation, error)
}

type memberRepo struct {
	db *gorm.DB
}

func NewMemberRepository(db *gorm.DB) MemberRepository {
	return &memberRepo{db: db}
}

func (r *memberRepo) FindByEmail(email string) (*Member, error) {
	var m Member
	err := r.db.Where("LOWER(email) = ?", strings.ToLower(strings.TrimSpace(email))).First(&m).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &m, nil
}

func (r *memberRepo) FindById(id string) (*Member, error) {
	var m Member
	err := r.db.Preload("Guest").Where("id = ?", id).First(&m).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("member not found")
		}
		return nil, err
	}
	return &m, nil
}

func (r *memberRepo) FindAll() ([]Member, error) {
	var list []Member
	err := r.db.Order("created_at DESC").Find(&list).Error
	return list, err
}

func (r *memberRepo) FindGuestByEmail(email string) (*guest.Guest, error) {
	var g guest.Guest
	err := r.db.Where("LOWER(email) = ?", strings.ToLower(strings.TrimSpace(email))).First(&g).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &g, nil
}

func (r *memberRepo) CreateGuest(g *guest.Guest) error {
	return r.db.Create(g).Error
}

func (r *memberRepo) Create(m *Member) error {
	return r.db.Create(m).Error
}

func (r *memberRepo) UpdateProfile(id, fullName, phone string) error {
	updates := map[string]interface{}{
		"updated_at": time.Now(),
	}
	if fullName != "" {
		updates["full_name"] = fullName
	}
	if phone != "" {
		updates["phone"] = phone
	}
	res := r.db.Model(&Member{}).Where("id = ?", id).Updates(updates)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return errors.New("member not found")
	}
	return nil
}

func (r *memberRepo) UpdateLastLogin(id string, at time.Time) error {
	return r.db.Model(&Member{}).Where("id = ?", id).Update("last_login_at", at).Error
}

func (r *memberRepo) FindStays(memberId string, guestId *string, email string) ([]reservation.Reservation, error) {
	query := r.db.
		Preload("Room").
		Preload("Room.Category").
		Preload("RoomUnit").
		Preload("Rooms").
		Preload("Rooms.Room").
		Preload("Rooms.Room.Category").
		Preload("Rooms.RoomUnit")

	clauses := []string{"member_id = ?"}
	args := []interface{}{strings.TrimSpace(memberId)}
	if guestId != nil && strings.TrimSpace(*guestId) != "" {
		clauses = append(clauses, "guest_id = ?")
		args = append(args, strings.TrimSpace(*guestId))
	}
	if normalizedEmail := strings.ToLower(strings.TrimSpace(email)); normalizedEmail != "" {
		clauses = append(clauses, "LOWER(email) = ?")
		args = append(args, normalizedEmail)
	}
	query = query.Where(strings.Join(clauses, " OR "), args...)

	var list []reservation.Reservation
	err := query.Order("created_at DESC").Find(&list).Error
	return list, err
}
