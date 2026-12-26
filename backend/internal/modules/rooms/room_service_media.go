package rooms

import (
	"errors"
	"fmt"
	"log"
	"strings"
	"time"
)

// SyncFacilities verifies that roomId exists, replaces its facility links, and
// returns the updated list of RoomFacility records.
func (s *roomService) SyncFacilities(roomId string, facilityIds []string) ([]RoomFacility, error) {
	if _, err := s.roomRepo.GetById(roomId); err != nil {
		return nil, err
	}
	if err := s.roomRepo.SyncFacilities(roomId, facilityIds); err != nil {
		return nil, err
	}
	return s.roomRepo.GetFacilities(roomId)
}

// GetFacilities returns all facility links associated with roomId.
func (s *roomService) GetFacilities(roomId string) ([]RoomFacility, error) {
	return s.roomRepo.GetFacilities(roomId)
}

// GetPhotos returns all photos associated with roomId.
func (s *roomService) GetPhotos(roomId string) ([]RoomPhoto, error) {
	return s.roomRepo.GetPhotos(roomId)
}

// AddPhotos verifies that roomId exists, enforces MaxRoomPhotos against the
// existing photo count, saves the new photos, and returns the updated list.
func (s *roomService) AddPhotos(roomId string, urls []string) ([]RoomPhoto, error) {
	return s.addPhotos(roomId, urls, "")
}

// AddPhotosWithBedType verifies that bedTypeId is provided and roomId exists,
// enforces MaxRoomPhotos against the existing photo count, saves the new photos
// tagged with bedTypeId, and returns the updated list.
func (s *roomService) AddPhotosWithBedType(roomId string, urls []string, bedTypeId string) ([]RoomPhoto, error) {
	trimmed := strings.TrimSpace(bedTypeId)
	if trimmed == "" {
		return nil, errors.New("bed_type_id is required before uploading room images")
	}
	return s.addPhotos(roomId, urls, trimmed)
}

func (s *roomService) addPhotos(roomId string, urls []string, bedTypeId string) ([]RoomPhoto, error) {
	if _, err := s.roomRepo.GetById(roomId); err != nil {
		return nil, err
	}
	existing, err := s.roomRepo.GetPhotos(roomId)
	if err != nil {
		return nil, err
	}
	cleanUrls := collectPhotoUrls("", urls)
	if len(existing)+len(cleanUrls) > MaxRoomPhotos {
		return nil, fmt.Errorf("maximum %d room photos allowed (currently %d)", MaxRoomPhotos, len(existing))
	}
	toAdd := buildRoomPhotos(roomId, cleanUrls, len(existing), time.Now())
	if bedTypeId != "" {
		for i := range toAdd {
			toAdd[i].BedTypeId = bedTypeId
		}
	}
	if err := s.roomRepo.AddPhotos(roomId, toAdd); err != nil {
		return nil, err
	}
	return s.roomRepo.GetPhotos(roomId)
}

// DeletePhoto removes photoId from roomId via the repository.
func (s *roomService) DeletePhoto(roomId, photoId string) error {
	return s.roomRepo.DeletePhoto(roomId, photoId)
}

// SetPrimaryPhoto designates photoId as the primary photo for roomId.
func (s *roomService) SetPrimaryPhoto(roomId, photoId string) error {
	return s.roomRepo.SetPrimaryPhoto(roomId, photoId)
}

// FilerByCategory returns rooms belonging to categoryId.
func (s *roomService) FilerByCategory(categoryId string) ([]Room, error) {
	return s.roomRepo.FilerByCategory(categoryId)
}

// FilterByType returns rooms belonging to typeId.
func (s *roomService) FilterByType(typeId string) ([]Room, error) {
	return s.roomRepo.FilterByType(typeId)
}

// Filter returns rooms filtered by status, availabilityStatus, and date range.
func (s *roomService) Filter(status, availabilityStatus string, checkinDate, checkoutDate time.Time) ([]Room, error) {
	return s.roomRepo.Filter(status, availabilityStatus, checkinDate, checkoutDate)
}

// UpdateStatus validates statusStr, updates the room's physical status in the
// repository, and emits dirty/cleaned notifications via notifService when configured.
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
		} else if targetStatus == RoomStatusActive && oldStatus == RoomStatusDirty {
			_ = s.notifService.NotifyRoomCleaned(room.Name, room.Code, room.Id)
		}
	}

	return nil
}
