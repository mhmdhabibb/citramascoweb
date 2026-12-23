package unit

import (
	"citramascoweb-backend/internal/dto"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// RoomStatus Service
// ---------------------------------------------------------------------------

// GetAllStatuses returns all room status master records.
func (s *roomUnitService) GetAllStatuses() ([]RoomStatus, error) {
	return s.repo.GetAllStatuses()
}

// GetStatusById returns a single room status master record matching id.
func (s *roomUnitService) GetStatusById(id string) (*RoomStatus, error) {
	return s.repo.GetStatusById(id)
}

// CreateStatus validates and uppercases req.Code, ensures req.Name is present,
// rejects duplicate codes, defaults IsActive to true, and persists the RoomStatus.
func (s *roomUnitService) CreateStatus(req *dto.CreateRoomStatusRequest) error {
	code := strings.ToUpper(strings.TrimSpace(req.Code))
	if code == "" {
		return errors.New("kode status wajib diisi (misal: VC, VD, OOO)")
	}
	name := strings.TrimSpace(req.Name)
	if name == "" {
		return errors.New("nama status wajib diisi (misal: Vacant Clean)")
	}

	existing, _ := s.repo.GetStatusByCode(code)
	if existing != nil && existing.Id != "" {
		return errors.New("kode status sudah terdaftar")
	}

	isActive := true
	if req.IsActive != nil {
		isActive = *req.IsActive
	}

	status := &RoomStatus{
		Id:          uuid.New().String(),
		Code:        code,
		Name:        name,
		Description: req.Description,
		IsActive:    isActive,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	return s.repo.CreateStatus(status)
}

// UpdateStatusModel loads the status by id, enforces code uniqueness when changed,
// applies non-empty updates and optional IsActive, and persists the record.
func (s *roomUnitService) UpdateStatusModel(id string, req *dto.UpdateRoomStatusRequest) error {
	existing, err := s.repo.GetStatusById(id)
	if err != nil {
		return errors.New("room status tidak ditemukan")
	}

	if req.Code != "" {
		code := strings.ToUpper(strings.TrimSpace(req.Code))
		if code != existing.Code {
			check, _ := s.repo.GetStatusByCode(code)
			if check != nil && check.Id != id {
				return errors.New("kode status sudah terdaftar")
			}
			existing.Code = code
		}
	}

	if req.Name != "" {
		existing.Name = strings.TrimSpace(req.Name)
	}
	if req.Description != "" {
		existing.Description = req.Description
	}
	if req.IsActive != nil {
		existing.IsActive = *req.IsActive
	}
	existing.UpdatedAt = time.Now()

	return s.repo.UpdateStatusModel(existing, id)
}

// DeleteStatus verifies the room status matching id exists before deleting it.
func (s *roomUnitService) DeleteStatus(id string) error {
	_, err := s.repo.GetStatusById(id)
	if err != nil {
		return errors.New("room status tidak ditemukan")
	}
	return s.repo.DeleteStatus(id)
}

// SeedDefaultRoomStatuses inserts the standard hotel room status codes
// (VC, VD, OC, OD, OOO, OOS, DND, SO) if they do not already exist.
func SeedDefaultRoomStatuses(db *gorm.DB) {
	defaults := []struct {
		Code        string
		Name        string
		Description string
	}{
		{Code: "VC", Name: "Vacant Clean", Description: "Kamar kosong, bersih, dan siap untuk check-in"},
		{Code: "VD", Name: "Vacant Dirty", Description: "Kamar kosong namun kotor, perlu dibersihkan oleh housekeeping"},
		{Code: "OC", Name: "Occupied Clean", Description: "Kamar terisi tamu dan telah dibersihkan"},
		{Code: "OD", Name: "Occupied Dirty", Description: "Kamar terisi tamu dan membutuhkan pembersihan harian"},
		{Code: "OOO", Name: "Out of Order", Description: "Kamar rusak berat atau sedang dalam renovasi / perbaikan"},
		{Code: "OOS", Name: "Out of Service", Description: "Kamar tidak dijual sementara untuk perbaikan ringan"},
		{Code: "DND", Name: "Do Not Disturb", Description: "Tamu memasang tanda Jangan Diganggu"},
		{Code: "SO", Name: "Sleep Out", Description: "Tamu terdaftar menginap tetapi tidak tidur di kamar"},
	}

	for _, item := range defaults {
		var count int64
		db.Model(&RoomStatus{}).Where("code = ?", item.Code).Count(&count)
		if count == 0 {
			db.Create(&RoomStatus{
				Id:          uuid.New().String(),
				Code:        item.Code,
				Name:        item.Name,
				Description: item.Description,
				IsActive:    true,
				CreatedAt:   time.Now(),
				UpdatedAt:   time.Now(),
			})
		}
	}
}

// BackfillRoomUnitStatuses aligns existing room_units.status values with the room_status table.
// Units that already reference a room status get their status synced from it; units
// with a legacy status (e.g. "available", "occupied", "dirty") get mapped to the
// matching room status code and are linked to the room status record.
func BackfillRoomUnitStatuses(db *gorm.DB) error {
	var statuses []RoomStatus
	if err := db.Find(&statuses).Error; err != nil {
		return err
	}
	byCode := make(map[string]*RoomStatus)
	for i := range statuses {
		byCode[strings.ToUpper(statuses[i].Code)] = &statuses[i]
	}

	type unitStatusRow struct {
		Id     string
		Status string
	}
	var rows []unitStatusRow
	if err := db.Table("room_units").Select("id", "status").Where("room_status_id IS NULL OR room_status_id = ''").Find(&rows).Error; err != nil {
		return err
	}
	for _, r := range rows {
		code, ok := NormalizeStatusInput(r.Status)
		if !ok || code == StatusReserved {
			continue
		}
		rs, found := byCode[code]
		if !found || rs == nil || rs.Id == "" {
			continue
		}
		if err := db.Model(&RoomUnit{}).Where("id = ?", r.Id).Updates(map[string]interface{}{
			"status":         code,
			"room_status_id": rs.Id,
		}).Error; err != nil {
			return err
		}
	}

	var units []RoomUnit
	if err := db.Preload("RoomStatus").Find(&units).Error; err != nil {
		return err
	}
	for _, u := range units {
		if u.RoomStatus != nil && u.RoomStatus.Id != "" && u.Status != u.RoomStatus.Code {
			if err := db.Model(&RoomUnit{}).Where("id = ?", u.Id).Update("status", u.RoomStatus.Code).Error; err != nil {
				return err
			}
		}
	}
	return nil
}
