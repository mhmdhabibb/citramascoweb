package rooms

import (
	"citramascoweb-backend/internal/dto"
	"citramascoweb-backend/internal/modules/notification"
	"citramascoweb-backend/pkg/utils"
	"errors"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/google/uuid"
)

const MaxRoomPhotos = 10

type roomService struct {
	roomRepo     RoomRepositoryInterface
	notifService *notification.NotificationService
}

func NewRoomService(roomRepo RoomRepositoryInterface, notifService *notification.NotificationService) *roomService {
	return &roomService{roomRepo: roomRepo, notifService: notifService}
}

func (s *roomService) GetAll() ([]Room, error) {
	return s.roomRepo.GetAll()
}

func (s *roomService) GetById(id string) (*Room, error) {
	return s.roomRepo.GetById(id)
}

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

func (s *roomService) Store(req *dto.CreateRoomRequest) (*Room, error) {
	now := time.Now()

	code, err := utils.GenerateRandomNumberCode(6)
	if err != nil {
		return nil, err
	}

	// Resolve pricing from RoomRate if room_rate_id is provided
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

	// Adult & Child capacities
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

	// Auto-generate room name from Category + Type if omitted (matching Add Room modal)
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

	// Collect photos (up to MaxRoomPhotos = 10)
	photoUrls := make([]string, 0, len(req.PhotoUrls)+1)
	if req.Image != "" {
		photoUrls = append(photoUrls, req.Image)
	}
	for _, u := range req.PhotoUrls {
		u = strings.TrimSpace(u)
		if u != "" && u != req.Image {
			photoUrls = append(photoUrls, u)
		}
	}
	if len(photoUrls) > MaxRoomPhotos {
		return nil, fmt.Errorf("maximum %d room photos allowed", MaxRoomPhotos)
	}

	primaryImg := ""
	if len(photoUrls) > 0 {
		primaryImg = photoUrls[0]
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
		photos := make([]RoomPhoto, 0, len(photoUrls))
		for idx, url := range photoUrls {
			photos = append(photos, RoomPhoto{
				Id:        uuid.New().String(),
				RoomId:    roomId,
				ImageUrl:  url,
				IsPrimary: idx == 0,
				SortOrder: idx,
				CreatedAt: now,
			})
		}
		if err := s.roomRepo.AddPhotos(roomId, photos); err != nil {
			return nil, err
		}
	}

	return s.roomRepo.GetById(roomId)
}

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

	// Append newly uploaded photos (respecting MaxRoomPhotos = 10)
	var newUrls []string
	if req.Image != "" {
		newUrls = append(newUrls, req.Image)
	}
	for _, u := range req.PhotoUrls {
		u = strings.TrimSpace(u)
		if u != "" && u != req.Image {
			newUrls = append(newUrls, u)
		}
	}
	if len(newUrls) > 0 {
		existing, _ := s.roomRepo.GetPhotos(id)
		if len(existing)+len(newUrls) > MaxRoomPhotos {
			return nil, fmt.Errorf("maximum %d room photos allowed (currently %d)", MaxRoomPhotos, len(existing))
		}
		now := time.Now()
		toAdd := make([]RoomPhoto, 0, len(newUrls))
		for i, u := range newUrls {
			toAdd = append(toAdd, RoomPhoto{
				Id:        uuid.New().String(),
				RoomId:    id,
				ImageUrl:  u,
				IsPrimary: len(existing) == 0 && i == 0,
				SortOrder: len(existing) + i,
				CreatedAt: now,
			})
		}
		if err := s.roomRepo.AddPhotos(id, toAdd); err != nil {
			return nil, err
		}
	}

	return s.roomRepo.GetById(id)
}

func (s *roomService) SyncFacilities(roomId string, facilityIds []string) ([]RoomFacility, error) {
	if _, err := s.roomRepo.GetById(roomId); err != nil {
		return nil, err
	}
	if err := s.roomRepo.SyncFacilities(roomId, facilityIds); err != nil {
		return nil, err
	}
	return s.roomRepo.GetFacilities(roomId)
}

func (s *roomService) GetFacilities(roomId string) ([]RoomFacility, error) {
	return s.roomRepo.GetFacilities(roomId)
}

func (s *roomService) GetPhotos(roomId string) ([]RoomPhoto, error) {
	return s.roomRepo.GetPhotos(roomId)
}

func (s *roomService) AddPhotos(roomId string, urls []string) ([]RoomPhoto, error) {
	if _, err := s.roomRepo.GetById(roomId); err != nil {
		return nil, err
	}
	existing, err := s.roomRepo.GetPhotos(roomId)
	if err != nil {
		return nil, err
	}
	if len(existing)+len(urls) > MaxRoomPhotos {
		return nil, fmt.Errorf("maximum %d room photos allowed (currently %d)", MaxRoomPhotos, len(existing))
	}
	now := time.Now()
	toAdd := make([]RoomPhoto, 0, len(urls))
	for i, u := range urls {
		u = strings.TrimSpace(u)
		if u == "" {
			continue
		}
		toAdd = append(toAdd, RoomPhoto{
			Id:        uuid.New().String(),
			RoomId:    roomId,
			ImageUrl:  u,
			IsPrimary: len(existing) == 0 && i == 0,
			SortOrder: len(existing) + i,
			CreatedAt: now,
		})
	}
	if err := s.roomRepo.AddPhotos(roomId, toAdd); err != nil {
		return nil, err
	}
	return s.roomRepo.GetPhotos(roomId)
}

func (s *roomService) DeletePhoto(roomId, photoId string) error {
	return s.roomRepo.DeletePhoto(roomId, photoId)
}

func (s *roomService) SetPrimaryPhoto(roomId, photoId string) error {
	return s.roomRepo.SetPrimaryPhoto(roomId, photoId)
}

func (s *roomService) Delete(id string) error {
	return s.roomRepo.Delete(id)
}

func (s *roomService) FilerByCategory(categoryId string) ([]Room, error) {
	return s.roomRepo.FilerByCategory(categoryId)
}

func (s *roomRepo) _unused() {}

func (s *roomService) FilterByType(typeId string) ([]Room, error) {
	return s.roomRepo.FilterByType(typeId)
}

func (s *roomService) Filter(status, availabilityStatus string, checkinDate, checkoutDate time.Time) ([]Room, error) {
	return s.roomRepo.Filter(status, availabilityStatus, checkinDate, checkoutDate)
}

func (s *roomService) UpdateStatus(id string, statusStr string) error {
	log.Printf("[DEBUG][ROOM-SERVICE] Memproses request perubahan status kamar ID: %s, Payload: '%s'", id, statusStr)

	targetStatus, err := normalizeRoomStatus(statusStr)
	if err != nil {
		log.Printf("[WARN][ROOM-SERVICE] Payload status tidak dikenal: '%s'", statusStr)
		return fmt.Errorf("status fisik kamar '%s' tidak valid", statusStr)
	}

	room, err := s.roomRepo.GetById(id)
	if err != nil {
		log.Printf("[ERROR][ROOM-SERVICE] Kamar dengan ID %s tidak ditemukan di sistem", id)
		return fmt.Errorf("unit kamar tidak ditemukan: %v", err)
	}

	oldStatus := room.Status
	log.Printf("[DEBUG][ROOM-SERVICE] Kamar '%s' ditemukan. Mengubah status lama '%s' -> '%s'", room.Code, oldStatus, targetStatus)
	if err := s.roomRepo.UpdateStatus(id, targetStatus); err != nil {
		return err
	}

	if s.notifService != nil {
		if targetStatus == RoomStatusDirty {
			_ = s.notifService.NotifyDirtyRoom(room.Name, room.Code, room.Id)
		} else if (targetStatus == RoomStatusActive) && (oldStatus == RoomStatusDirty) {
			_ = s.notifService.NotifyRoomCleaned(room.Name, room.Code, room.Id)
		}
	}

	return nil
}
