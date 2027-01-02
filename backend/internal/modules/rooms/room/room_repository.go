package rooms

import (
	"citramascoweb-backend/internal/modules/rooms/offer"
	"citramascoweb-backend/internal/modules/rooms/category"
	"citramascoweb-backend/internal/modules/rooms/rate"
	"citramascoweb-backend/internal/modules/rooms/types"
	"log"
	"strings"
	"time"

	"gorm.io/gorm"
)

type RoomRepositoryInterface interface {
	GetAll() ([]Room, error)
	GetById(id string) (*Room, error)
	Create(room *Room) error
	Update(room *Room, id string) error
	Delete(id string) error
	GetLastRoom() (*Room, error)
	FilerByCategory(categoryId string) ([]Room, error)
	FilterByType(typeId string) ([]Room, error)
	Filter(status, availabilityStatus string, checkinDate, checkoutDate time.Time) ([]Room, error)
	GetOfferByCode(code string) (*offer.Offer, error)
	CountRoomsWithOfferCode(code string, excludeRoomId string) (int64, error)
	DecrementOfferQuota(code string) error
	IncrementOfferQuota(code string) error
	UpdateStatus(id string, status RoomStatus) error

	// Master data helpers
	GetRoomRateById(id string) (*rate.RoomRate, error)
	GetCategoryById(id string) (*category.Category, error)
	GetTypeById(id string) (*types.Types, error)

	// Room Facilities
	GetFacilities(roomId string) ([]RoomFacility, error)
	SyncFacilities(roomId string, facilityIds []string) error

	// Room Photos (0/10)
	GetPhotos(roomId string) ([]RoomPhoto, error)
	AddPhotos(roomId string, photos []RoomPhoto) error
	DeletePhoto(roomId, photoId string) error
	SetPrimaryPhoto(roomId, photoId string) error
}

type roomRepo struct {
	db *gorm.DB
}

// NewRoomRepository returns a GORM-backed RoomRepositoryInterface using db.
func NewRoomRepository(db *gorm.DB) RoomRepositoryInterface {
	return &roomRepo{db: db}
}

// basePreloads attaches standard room associations (Category, Type, BedType,
// RoomRate, Facilities with nested Facility, and ordered Photos with BedType) to query q.
func (r *roomRepo) basePreloads(q *gorm.DB) *gorm.DB {
	return q.Preload("Category").
		Preload("Type").
		Preload("BedType").
		Preload("RoomRate").
		Preload("Facilities").
		Preload("Facilities.Facility").
		Preload("Photos", func(db *gorm.DB) *gorm.DB {
			return db.Order("sort_order asc, created_at asc")
		}).
		Preload("Photos.BedType")
}

// GetAll returns all rooms with their standard associations preloaded.
func (r *roomRepo) GetAll() ([]Room, error) {
	var rooms []Room
	err := r.basePreloads(r.db).Find(&rooms).Error
	if err != nil {
		return nil, err
	}
	return rooms, nil
}

// GetById fetches a single room by ID with standard associations preloaded.
func (r *roomRepo) GetById(id string) (*Room, error) {
	var room Room
	err := r.basePreloads(r.db).Where("id = ?", id).First(&room).Error
	if err != nil {
		return nil, err
	}
	return &room, nil
}

// Create inserts a new room row while omitting association fields.
func (r *roomRepo) Create(room *Room) error {
	return r.db.Omit("Category", "Type", "BedType", "RoomRate", "Facilities", "Photos").Create(room).Error
}

// Update updates all scalar columns of the room matching id, excluding
// immutable metadata and association fields.
func (r *roomRepo) Update(room *Room, id string) error {
	return r.db.Model(&Room{}).
		Where("id = ?", id).
		Select("*").
		Omit("Id", "CreatedAt", "DeletedAt", "Category", "Type", "BedType", "RoomRate", "Facilities", "Photos").
		Updates(room).Error
}

// Delete removes the room record matching id.
func (r *roomRepo) Delete(id string) error {
	return r.db.Where("id = ?", id).Delete(&Room{}).Error
}

// GetLastRoom returns the most recently created room with standard associations
// preloaded, or nil, nil if none exist.
func (r *roomRepo) GetLastRoom() (*Room, error) {
	var room Room
	err := r.basePreloads(r.db).Order("created_at desc").First(&room).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &room, nil
}

// FilerByCategory returns rooms matching categoryId with associations preloaded.
// Returns nil, nil if GORM reports ErrRecordNotFound.
func (r *roomRepo) FilerByCategory(categoryId string) ([]Room, error) {
	var rooms []Room
	err := r.basePreloads(r.db).Where("category_id = ?", categoryId).Find(&rooms).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return rooms, nil
}

// FilterByType returns rooms matching typeId with associations preloaded.
// Returns nil, nil if GORM reports ErrRecordNotFound.
func (r *roomRepo) FilterByType(typeId string) ([]Room, error) {
	var rooms []Room
	err := r.basePreloads(r.db).Where("type_id = ?", typeId).Find(&rooms).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return rooms, nil
}

// Filter retrieves all rooms, computes availability for the given date window
// (defaulting to now through now+24h) by checking active reservations, and
// filters in memory by status and availabilityStatus (supporting Indonesian aliases).
func (r *roomRepo) Filter(status, availabilityStatus string, checkinDate, checkoutDate time.Time) ([]Room, error) {
	var rooms []Room

	err := r.basePreloads(r.db).Find(&rooms).Error
	if err != nil {
		return nil, err
	}

	if checkinDate.IsZero() {
		checkinDate = time.Now()
	}
	if checkoutDate.IsZero() {
		checkoutDate = checkinDate.Add(24 * time.Hour)
	}

	var occupiedRoomIds []string
	err = r.db.Table("reservations").
		Select("room_id").
		Where("room_id IS NOT NULL AND room_id != ''").
		Where("checkin_date < ? AND checkout_date > ? AND status IN ?",
			checkoutDate,
			checkinDate,
			[]string{"pending", "confirmed", "approved", "checked-in"},
		).
		Distinct("room_id").
		Pluck("room_id", &occupiedRoomIds).Error

	if err != nil {
		return nil, err
	}

	occupiedMap := make(map[string]bool)
	for _, id := range occupiedRoomIds {
		occupiedMap[id] = true
	}

	for i := range rooms {
		if occupiedMap[rooms[i].Id] {
			rooms[i].AvailabilityStatus = RoomAvailabilityOccupied
		} else {
			rooms[i].AvailabilityStatus = RoomAvailabilityAvailable
		}

		if rooms[i].Status == "" {
			rooms[i].Status = RoomStatusActive
		}
	}

	isStatusMatch := func(roomVal, queryVal string) bool {
		q := strings.ToLower(queryVal)
		rv := strings.ToLower(roomVal)

		if q == "tersedia" {
			q = "available"
		} else if q == "tidak tersedia" || q == "tidak_tersedia" {
			q = "occupied"
		}

		return rv == q
	}

	var filteredRooms []Room
	for _, room := range rooms {
		matchesStatus := true
		matchesAvailability := true

		if status != "" {
			matchesStatus = isStatusMatch(string(room.Status), status)
		}
		if availabilityStatus != "" {
			matchesAvailability = isStatusMatch(string(room.AvailabilityStatus), availabilityStatus)
		}

		if matchesStatus && matchesAvailability {
			filteredRooms = append(filteredRooms, room)
		}
	}

	return filteredRooms, nil
}

// GetOfferByCode fetches an offer record by its unique code.
func (r *roomRepo) GetOfferByCode(code string) (*offer.Offer, error) {
	var o offer.Offer
	err := r.db.Where("code = ?", code).First(&o).Error
	if err != nil {
		return nil, err
	}
	return &o, nil
}

// CountRoomsWithOfferCode counts rooms using code, optionally excluding excludeRoomId.
func (r *roomRepo) CountRoomsWithOfferCode(code string, excludeRoomId string) (int64, error) {
	var count int64
	query := r.db.Model(&Room{}).Where("offer_code = ?", code)
	if excludeRoomId != "" {
		query = query.Where("id != ?", excludeRoomId)
	}
	err := query.Count(&count).Error
	if err != nil {
		return 0, err
	}
	return count, nil
}

// DecrementOfferQuota atomically decrements max_quota by 1 for the given offer
// code when max_quota is non-null and greater than zero.
func (r *roomRepo) DecrementOfferQuota(code string) error {
	return r.db.Model(&offer.Offer{}).Where("code = ? AND max_quota IS NOT NULL AND max_quota > 0", code).UpdateColumn("max_quota", gorm.Expr("max_quota - ?", 1)).Error
}

// IncrementOfferQuota atomically increments max_quota by 1 for the given offer
// code when max_quota is non-null.
func (r *roomRepo) IncrementOfferQuota(code string) error {
	return r.db.Model(&offer.Offer{}).Where("code = ? AND max_quota IS NOT NULL", code).UpdateColumn("max_quota", gorm.Expr("max_quota + ?", 1)).Error
}

// UpdateStatus updates the room's physical status and sets is_active to true
// unless status is RoomStatusInactive.
func (r *roomRepo) UpdateStatus(id string, status RoomStatus) error {
	log.Printf("[DEBUG][ROOM-REPO] Memulai update status fisik kamar ID: %s menjadi '%s'", id, status)

	result := r.db.Model(&Room{}).Where("id = ?", id).Updates(map[string]interface{}{
		"status":    status,
		"is_active": status != RoomStatusInactive,
	})
	if result.Error != nil {
		log.Printf("[ERROR][ROOM-REPO] Gagal update status kamar ID: %s. Error: %v", id, result.Error)
		return result.Error
	}

	log.Printf("[DEBUG][ROOM-REPO] Sukses update status kamar ID: %s. Rows affected: %d", id, result.RowsAffected)
	return nil
}

// ---------------------------------------------------------------------------
// Master data lookups, Facilities & Photos
// ---------------------------------------------------------------------------

// GetRoomRateById fetches a RoomRate master record by ID.
func (r *roomRepo) GetRoomRateById(id string) (*rate.RoomRate, error) {
	var rr rate.RoomRate
	if err := r.db.Where("id = ?", id).First(&rr).Error; err != nil {
		return nil, err
	}
	return &rr, nil
}

// GetCategoryById fetches a Category master record by ID.
func (r *roomRepo) GetCategoryById(id string) (*category.Category, error) {
	var cat category.Category
	if err := r.db.Where("id = ?", id).First(&cat).Error; err != nil {
		return nil, err
	}
	return &cat, nil
}

// GetTypeById fetches a Types master record by ID.
func (r *roomRepo) GetTypeById(id string) (*types.Types, error) {
	var tp types.Types
	if err := r.db.Where("id = ?", id).First(&tp).Error; err != nil {
		return nil, err
	}
	return &tp, nil
}

// GetFacilities returns all RoomFacility links for roomId with Facility preloaded.
func (r *roomRepo) GetFacilities(roomId string) ([]RoomFacility, error) {
	var list []RoomFacility
	err := r.db.Preload("Facility").Where("room_id = ?", roomId).Find(&list).Error
	return list, err
}

// SyncFacilities replaces all facility links for roomId inside a transaction,
// skipping empty or duplicate IDs.
func (r *roomRepo) SyncFacilities(roomId string, facilityIds []string) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("room_id = ?", roomId).Delete(&RoomFacility{}).Error; err != nil {
			return err
		}
		seen := make(map[string]bool)
		now := time.Now()
		for _, fid := range facilityIds {
			fid = strings.TrimSpace(fid)
			if fid == "" || seen[fid] {
				continue
			}
			seen[fid] = true
			if err := tx.Create(&RoomFacility{
				RoomId:     roomId,
				FacilityId: fid,
				CreatedAt:  now,
			}).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

// GetPhotos returns all photos for roomId ordered by sort_order and created_at
// with each photo's BedType preloaded.
func (r *roomRepo) GetPhotos(roomId string) ([]RoomPhoto, error) {
	var photos []RoomPhoto
	err := r.db.Preload("BedType").Where("room_id = ?", roomId).Order("sort_order asc, created_at asc").Find(&photos).Error
	return photos, err
}

// AddPhotos inserts photos for roomId inside a transaction and updates Room.image
// when any inserted photo is marked primary. Returns nil immediately if empty.
func (r *roomRepo) AddPhotos(roomId string, photos []RoomPhoto) error {
	if len(photos) == 0 {
		return nil
	}
	return r.db.Transaction(func(tx *gorm.DB) error {
		for i := range photos {
			if err := tx.Omit("BedType").Create(&photos[i]).Error; err != nil {
				return err
			}
		}
		// Sync primary image on Room if Room.Image is empty or one of these is primary
		for _, p := range photos {
			if p.IsPrimary {
				return tx.Model(&Room{}).Where("id = ?", roomId).Update("image", p.ImageUrl).Error
			}
		}
		return nil
	})
}

// DeletePhoto deletes photoId belonging to roomId in a transaction. If the
// deleted photo was primary, it promotes the next ordered photo or clears Room.image.
func (r *roomRepo) DeletePhoto(roomId, photoId string) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		var target RoomPhoto
		if err := tx.Where("id = ? AND room_id = ?", photoId, roomId).First(&target).Error; err != nil {
			return err
		}
		if err := tx.Where("id = ? AND room_id = ?", photoId, roomId).Delete(&RoomPhoto{}).Error; err != nil {
			return err
		}
		if target.IsPrimary {
			var next RoomPhoto
			if err := tx.Where("room_id = ?", roomId).Order("sort_order asc, created_at asc").First(&next).Error; err == nil {
				tx.Model(&RoomPhoto{}).Where("id = ?", next.Id).Update("is_primary", true)
				tx.Model(&Room{}).Where("id = ?", roomId).Update("image", next.ImageUrl)
			} else {
				tx.Model(&Room{}).Where("id = ?", roomId).Update("image", "")
			}
		}
		return nil
	})
}

// SetPrimaryPhoto clears existing primary flags for roomId, marks photoId as
// primary, and updates Room.image within a single transaction.
func (r *roomRepo) SetPrimaryPhoto(roomId, photoId string) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		var target RoomPhoto
		if err := tx.Where("id = ? AND room_id = ?", photoId, roomId).First(&target).Error; err != nil {
			return err
		}
		if err := tx.Model(&RoomPhoto{}).Where("room_id = ?", roomId).Update("is_primary", false).Error; err != nil {
			return err
		}
		if err := tx.Model(&RoomPhoto{}).Where("id = ? AND room_id = ?", photoId, roomId).Update("is_primary", true).Error; err != nil {
			return err
		}
		return tx.Model(&Room{}).Where("id = ?", roomId).Update("image", target.ImageUrl).Error
	})
}
