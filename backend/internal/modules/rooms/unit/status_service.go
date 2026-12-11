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

func (s *roomUnitService) GetAllStatuses() ([]RoomStatus, error) {
	return s.repo.GetAllStatuses()
}

func (s *roomUnitService) GetStatusById(id string) (*RoomStatus, error) {
	return s.repo.GetStatusById(id)
}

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

func (s *roomUnitService) DeleteStatus(id string) error {
	_, err := s.repo.GetStatusById(id)
	if err != nil {
		return errors.New("room status tidak ditemukan")
	}
	return s.repo.DeleteStatus(id)
}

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
