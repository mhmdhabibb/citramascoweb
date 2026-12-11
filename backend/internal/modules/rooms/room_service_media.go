package rooms

import (
	"fmt"
	"log"
	"time"
)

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
	cleanUrls := collectPhotoUrls("", urls)
	if len(existing)+len(cleanUrls) > MaxRoomPhotos {
		return nil, fmt.Errorf("maximum %d room photos allowed (currently %d)", MaxRoomPhotos, len(existing))
	}
	toAdd := buildRoomPhotos(roomId, cleanUrls, len(existing), time.Now())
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

func (s *roomService) FilerByCategory(categoryId string) ([]Room, error) {
	return s.roomRepo.FilerByCategory(categoryId)
}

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
		} else if targetStatus == RoomStatusActive && oldStatus == RoomStatusDirty {
			_ = s.notifService.NotifyRoomCleaned(room.Name, room.Code, room.Id)
		}
	}

	return nil
}
