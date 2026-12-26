package rooms

import (
	"citramascoweb-backend/internal/dto"
	"citramascoweb-backend/internal/modules/notification"
	"citramascoweb-backend/pkg/utils"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
)

const MaxRoomPhotos = 10

type roomService struct {
	roomRepo     RoomRepositoryInterface
	notifService *notification.NotificationService
}

// NewRoomService creates a roomService backed by roomRepo and an optional
// notifService for room status change notifications.
func NewRoomService(roomRepo RoomRepositoryInterface, notifService *notification.NotificationService) *roomService {
	return &roomService{roomRepo: roomRepo, notifService: notifService}
}

// GetAll returns all rooms from the repository.
func (s *roomService) GetAll() ([]Room, error) {
	return s.roomRepo.GetAll()
}

// GetById returns a single room matching id from the repository.
func (s *roomService) GetById(id string) (*Room, error) {
	return s.roomRepo.GetById(id)
}

// normalizeRoomStatus maps user-supplied status strings (including aliases such
// as "available", "clean", and "disabled") to a canonical RoomStatus value.
// Returns an error for unrecognized values.
func normalizeRoomStatus(raw string) (RoomStatus, error) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "", "active", "available", "clean":
		return RoomStatusActive, nil
	case "inactive", "disabled":
		return RoomStatusInactive, nil
	case "maintenance":
		return RoomStatusMaintenance, nil
	case "dirty":
		return RoomStatusDirty, nil
	default:
		return "", fmt.Errorf("invalid room status '%s'", raw)
	}
}

// collectPhotoUrls merges an optional primary URL and extra URLs into a slice,
// trimming whitespace and removing empty strings and duplicates of primary.
func collectPhotoUrls(primary string, extra []string) []string {
	urls := make([]string, 0, len(extra)+1)
	if primary != "" {
		urls = append(urls, primary)
	}
	for _, u := range extra {
		u = strings.TrimSpace(u)
		if u != "" && u != primary {
			urls = append(urls, u)
		}
	}
	return urls
}

// buildRoomPhotos constructs RoomPhoto entities for roomId starting at sort
// order existingCount, marking the first photo primary when existingCount is 0.
func buildRoomPhotos(roomId string, urls []string, existingCount int, now time.Time) []RoomPhoto {
	return buildRoomPhotosWithBedTypes(roomId, urls, nil, "", existingCount, now)
}

// buildRoomPhotosWithBedTypes constructs RoomPhoto entities with per-photo
// bed_type_id values, falling back to fallbackBedTypeId when an entry is empty.
func buildRoomPhotosWithBedTypes(roomId string, urls []string, bedTypeIds []string, fallbackBedTypeId string, existingCount int, now time.Time) []RoomPhoto {
	fallback := strings.TrimSpace(fallbackBedTypeId)
	photos := make([]RoomPhoto, 0, len(urls))
	for i, u := range urls {
		bt := ""
		if i < len(bedTypeIds) {
			bt = strings.TrimSpace(bedTypeIds[i])
		}
		if bt == "" {
			bt = fallback
		}
		photos = append(photos, RoomPhoto{
			Id:        uuid.New().String(),
			RoomId:    roomId,
			BedTypeId: bt,
			ImageUrl:  u,
			IsPrimary: existingCount == 0 && i == 0,
			SortOrder: existingCount + i,
			CreatedAt: now,
		})
	}
	return photos
}

func resolvePhotoBedTypeList(imageBedTypeIds, photoBedTypeIds []string) []string {
	if len(imageBedTypeIds) > 0 {
		return imageBedTypeIds
	}
	return photoBedTypeIds
}

// Store validates req, resolves pricing from RoomRate when provided, generates
// a unique code and default name, enforces MaxRoomPhotos, persists the room
// along with optional facilities and photos, and returns the reloaded Room.
func (s *roomService) Store(req *dto.CreateRoomRequest) (*Room, error) {
	now := time.Now()
	code, err := utils.GenerateRandomNumberCode(6)
	if err != nil {
		return nil, err
	}

	price := req.Price
	weekendPrice := req.WeekendPrice
	baseRate := float64(req.Price)
	if req.RoomRateId != nil && strings.TrimSpace(*req.RoomRateId) != "" {
		rr, err := s.roomRepo.GetRoomRateById(strings.TrimSpace(*req.RoomRateId))
		if err != nil {
			return nil, fmt.Errorf("room rate not found: %v", err)
		}
		if price <= 0 {
			price = rr.BaseRate
		}
		baseRate = float64(rr.BaseRate)
		if weekendPrice <= 0 {
			weekendPrice = rr.WeekendRate
		}
	}
	if price <= 0 {
		return nil, errors.New("room_rate_id or positive price is required")
	}

	adultCap := req.AdultCapacity
	if adultCap <= 0 {
		adultCap = req.Capacity
	}
	if adultCap <= 0 {
		return nil, errors.New("adult_capacity must be greater than 0")
	}
	childCapVal := 0
	if req.ChildCapacity != nil && *req.ChildCapacity >= 0 {
		childCapVal = *req.ChildCapacity
	}

	windowType := strings.TrimSpace(req.WindowType)
	if windowType == "" {
		windowType = "Window Room"
	}

	status, err := normalizeRoomStatus(req.Status)
	if err != nil {
		return nil, err
	}

	name := strings.TrimSpace(req.Name)
	if name == "" {
		var parts []string
		if cat, err := s.roomRepo.GetCategoryById(req.CategoryId); err == nil && cat != nil && cat.Name != "" {
			parts = append(parts, cat.Name)
		}
		if tp, err := s.roomRepo.GetTypeById(req.TypeId); err == nil && tp != nil && tp.Name != "" {
			parts = append(parts, tp.Name)
		}
		if len(parts) > 0 {
			name = strings.Join(parts, " - ")
		} else {
			name = "Room " + code
		}
	}

	photoUrls := collectPhotoUrls(req.Image, req.PhotoUrls)
	if len(photoUrls) > MaxRoomPhotos {
		return nil, fmt.Errorf("maximum %d room photos allowed", MaxRoomPhotos)
	}
	primaryImg := ""
	if len(photoUrls) > 0 {
		primaryImg = photoUrls[0]
	}

	var bedTypeId *string
	fallbackBedTypeId := ""
	if req.BedTypeId != nil && strings.TrimSpace(*req.BedTypeId) != "" {
		v := strings.TrimSpace(*req.BedTypeId)
		bedTypeId = &v
		fallbackBedTypeId = v
	}

	roomId := uuid.New().String()
	newRoom := &Room{
		Id:              roomId,
		Code:            code,
		Name:            name,
		Slug:            utils.Slugify(name + "-" + code),
		CategoryId:      req.CategoryId,
		TypeId:          req.TypeId,
		WindowType:      windowType,
		Price:           price,
		WeekendPrice:    weekendPrice,
		ExtraPersonRate: req.ExtraPersonRate,
		BaseRate:        baseRate,
		RoomRateId:      req.RoomRateId,
		Capacity:        adultCap,
		AdultCapacity:   adultCap,
		ChildCapacity:   &childCapVal,
		Size:            req.Size,
		BedTypeId:       bedTypeId,
		Description:     req.Description,
		Image:           primaryImg,
		IsActive:        status != RoomStatusInactive,
		Status:          status,
		CreatedAt:       now,
		UpdatedAt:       now,
	}

	if err := s.roomRepo.Create(newRoom); err != nil {
		return nil, err
	}
	if len(req.FacilityIds) > 0 {
		if err := s.roomRepo.SyncFacilities(roomId, req.FacilityIds); err != nil {
			return nil, err
		}
	}
	if len(photoUrls) > 0 {
		photoBedTypes := resolvePhotoBedTypeList(req.ImageBedTypeIds, req.PhotoBedTypeIds)
		photos := buildRoomPhotosWithBedTypes(roomId, photoUrls, photoBedTypes, fallbackBedTypeId, 0, now)
		if err := s.roomRepo.AddPhotos(roomId, photos); err != nil {
			return nil, err
		}
	}

	return s.roomRepo.GetById(roomId)
}

// Update loads the room by id, applies non-empty fields from req, validates
// RoomRate, status, and MaxRoomPhotos limits, persists changes, syncs
// facilities/photos when provided, and returns the reloaded Room.
func (s *roomService) Update(id string, req *dto.UpdateRoomRequest) (*Room, error) {
	room, err := s.roomRepo.GetById(id)
	if err != nil {
		return nil, err
	}

	if req.CategoryId != "" {
		room.CategoryId = req.CategoryId
	}
	if req.TypeId != "" {
		room.TypeId = req.TypeId
	}
	if req.WindowType != "" {
		room.WindowType = strings.TrimSpace(req.WindowType)
	}
	if req.Name != "" {
		room.Name = strings.TrimSpace(req.Name)
		room.Slug = utils.Slugify(room.Name + "-" + room.Code)
	}

	if req.RoomRateId != nil && strings.TrimSpace(*req.RoomRateId) != "" {
		rr, err := s.roomRepo.GetRoomRateById(strings.TrimSpace(*req.RoomRateId))
		if err != nil {
			return nil, fmt.Errorf("room rate not found: %v", err)
		}
		room.RoomRateId = req.RoomRateId
		if req.Price <= 0 {
			room.Price = rr.BaseRate
		}
		room.BaseRate = float64(rr.BaseRate)
		if req.WeekendPrice <= 0 {
			room.WeekendPrice = rr.WeekendRate
		}
	}
	if req.Price > 0 {
		room.Price = req.Price
		if room.BaseRate == 0 {
			room.BaseRate = float64(req.Price)
		}
	}
	if req.WeekendPrice > 0 {
		room.WeekendPrice = req.WeekendPrice
	}
	if req.ExtraPersonRate > 0 {
		room.ExtraPersonRate = req.ExtraPersonRate
	}

	adultCap := req.AdultCapacity
	if adultCap <= 0 {
		adultCap = req.Capacity
	}
	if adultCap > 0 {
		room.Capacity = adultCap
		room.AdultCapacity = adultCap
	}
	if req.ChildCapacity != nil {
		room.ChildCapacity = req.ChildCapacity
	}
	if req.Size > 0 {
		room.Size = req.Size
	}
	fallbackBedTypeId := ""
	if req.BedTypeId != nil && strings.TrimSpace(*req.BedTypeId) != "" {
		v := strings.TrimSpace(*req.BedTypeId)
		room.BedTypeId = &v
		fallbackBedTypeId = v
	} else if room.BedTypeId != nil {
		fallbackBedTypeId = strings.TrimSpace(*room.BedTypeId)
	}
	if req.Description != "" {
		room.Description = req.Description
	}
	if req.Status != "" {
		st, err := normalizeRoomStatus(req.Status)
		if err != nil {
			return nil, err
		}
		room.Status = st
		room.IsActive = st != RoomStatusInactive
	}
	if req.Image != "" {
		room.Image = req.Image
	}
	room.UpdatedAt = time.Now()

	if err := s.roomRepo.Update(room, id); err != nil {
		return nil, err
	}
	if req.FacilityIds != nil {
		if err := s.roomRepo.SyncFacilities(id, req.FacilityIds); err != nil {
			return nil, err
		}
	}

	newUrls := collectPhotoUrls(req.Image, req.PhotoUrls)
	if len(newUrls) > 0 {
		existing, _ := s.roomRepo.GetPhotos(id)
		if len(existing)+len(newUrls) > MaxRoomPhotos {
			return nil, fmt.Errorf("maximum %d room photos allowed (currently %d)", MaxRoomPhotos, len(existing))
		}
		photoBedTypes := resolvePhotoBedTypeList(req.ImageBedTypeIds, req.PhotoBedTypeIds)
		toAdd := buildRoomPhotosWithBedTypes(id, newUrls, photoBedTypes, fallbackBedTypeId, len(existing), time.Now())
		if err := s.roomRepo.AddPhotos(id, toAdd); err != nil {
			return nil, err
		}
	}

	return s.roomRepo.GetById(id)
}

// Delete removes the room matching id via the repository.
func (s *roomService) Delete(id string) error {
	return s.roomRepo.Delete(id)
}
