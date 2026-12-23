package unit

import (
	"citramascoweb-backend/internal/dto"
	"errors"
	"time"

	"github.com/google/uuid"
)

type RoomUnitServiceInterface interface {
	GetAll() ([]RoomUnit, error)
	GetById(id string) (*RoomUnit, error)
	GetByRoomId(roomId string) ([]RoomUnit, error)
	GetByFloorId(floorId string) ([]RoomUnit, error)
	GetByFilterWithDates(roomId, floorId string, checkInDate, checkOutDate *time.Time) ([]RoomUnit, error)
	GetNextAvailableUnit(roomId string) (*RoomUnit, error)
	Create(req *dto.CreateRoomUnitRequest) error
	Update(id string, req *dto.UpdateRoomUnitRequest) error
	UpdateStatus(id string, status string) error
	Delete(id string) error

	// RoomStatus operations
	GetAllStatuses() ([]RoomStatus, error)
	GetStatusById(id string) (*RoomStatus, error)
	CreateStatus(req *dto.CreateRoomStatusRequest) error
	UpdateStatusModel(id string, req *dto.UpdateRoomStatusRequest) error
	DeleteStatus(id string) error
}

type roomUnitService struct {
	repo RoomUnitRepositoryInterface
}

// NewRoomUnitService creates a RoomUnitServiceInterface backed by repo.
func NewRoomUnitService(repo RoomUnitRepositoryInterface) RoomUnitServiceInterface {
	return &roomUnitService{repo: repo}
}

// GetAll returns all room units from the repository.
func (s *roomUnitService) GetAll() ([]RoomUnit, error) {
	return s.repo.GetAll()
}

// GetById returns a single room unit matching id.
func (s *roomUnitService) GetById(id string) (*RoomUnit, error) {
	return s.repo.GetById(id)
}

// GetByRoomId returns all room units associated with roomId.
func (s *roomUnitService) GetByRoomId(roomId string) ([]RoomUnit, error) {
	return s.repo.GetByRoomId(roomId)
}

// GetByFloorId returns all room units located on floorId.
func (s *roomUnitService) GetByFloorId(floorId string) ([]RoomUnit, error) {
	return s.repo.GetByFloorId(floorId)
}

// GetByFilterWithDates returns room units filtered by roomId, floorId, and
// optional check-in/check-out availability dates.
func (s *roomUnitService) GetByFilterWithDates(roomId, floorId string, checkInDate, checkOutDate *time.Time) ([]RoomUnit, error) {
	return s.repo.GetByFilterWithDates(roomId, floorId, checkInDate, checkOutDate)
}

// GetNextAvailableUnit returns the next vacant clean unit for roomId.
func (s *roomUnitService) GetNextAvailableUnit(roomId string) (*RoomUnit, error) {
	return s.repo.GetNextAvailableUnit(roomId)
}

// Create validates required fields, checks room number uniqueness, normalizes
// status (defaulting to VC or resolving from RoomStatusId), and persists the unit.
func (s *roomUnitService) Create(req *dto.CreateRoomUnitRequest) error {
	if req.RoomNumber == "" {
		return errors.New("nomor kamar wajib diisi")
	}
	if req.RoomId == "" {
		return errors.New("tipe kamar wajib dipilih")
	}
	if req.FloorId == "" {
		return errors.New("lantai wajib dipilih")
	}

	// Cek nomor kamar sudah ada
	existing, _ := s.repo.GetByRoomNumber(req.RoomNumber)
	if existing != nil && existing.Id != "" {
		return errors.New("room number is already in use")
	}

	status := StatusVacantClean // default: Vacant Clean (VC)
	if req.Status != "" {
		if !IsRoomStatusInput(req.Status) {
			return errors.New("status tidak valid (harus: VC, VD, OC, OD, OOO, OOS, DND, SO atau nama status)")
		}
		dbStatus, _, ok := CanonicalStatusAndCode(req.Status)
		if !ok {
			return errors.New("status tidak valid (harus: VC, VD, OC, OD, OOO, OOS, DND, SO atau nama status)")
		}
		status = dbStatus
	}
	if req.RoomStatusId != nil && *req.RoomStatusId != "" {
		if roomStat, err := s.repo.GetStatusById(*req.RoomStatusId); err == nil && roomStat != nil {
			status = roomStat.Code
		}
	}

	newUnit := &RoomUnit{
		Id:           uuid.New().String(),
		RoomNumber:   req.RoomNumber,
		RoomId:       req.RoomId,
		FloorId:      req.FloorId,
		RoomStatusId: req.RoomStatusId,
		Status:       status,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	return s.repo.Create(newUnit)
}

// Update loads the unit by id, checks room number uniqueness when changed,
// updates provided room/floor/status fields, and persists the updated unit.
func (s *roomUnitService) Update(id string, req *dto.UpdateRoomUnitRequest) error {
	existing, err := s.repo.GetById(id)
	if err != nil {
		return errors.New("room unit not found")
	}

	if req.RoomNumber != "" && req.RoomNumber != existing.RoomNumber {
		// Cek keunikan nomor kamar baru
		check, _ := s.repo.GetByRoomNumber(req.RoomNumber)
		if check != nil && check.Id != id {
			return errors.New("room number is already in use")
		}
		existing.RoomNumber = req.RoomNumber
	}

	if req.RoomId != "" {
		existing.RoomId = req.RoomId
	}
	if req.FloorId != "" {
		existing.FloorId = req.FloorId
	}
	if req.Status != "" {
		if !IsRoomStatusInput(req.Status) {
			return errors.New("status tidak valid (harus: VC, VD, OC, OD, OOO, OOS, DND, SO atau nama status)")
		}
		dbStatus, _, ok := CanonicalStatusAndCode(req.Status)
		if !ok {
			return errors.New("status tidak valid (harus: VC, VD, OC, OD, OOO, OOS, DND, SO atau nama status)")
		}
		existing.Status = dbStatus
	} else if req.RoomStatusId != nil && *req.RoomStatusId != "" {
		if roomStat, err := s.repo.GetStatusById(*req.RoomStatusId); err == nil && roomStat != nil {
			existing.Status = roomStat.Code
		}
	}
	if req.RoomStatusId != nil {
		existing.RoomStatusId = req.RoomStatusId
	}
	existing.UpdatedAt = time.Now()

	return s.repo.Update(existing, id)
}

// UpdateStatus validates status, verifies the unit exists, syncs room_status_id
// if a matching master status code exists, and updates the unit's status.
func (s *roomUnitService) UpdateStatus(id string, status string) error {
	if !IsRoomStatusInput(status) {
		return errors.New("status tidak valid (harus: kode status VC, VD, OC, OD, OOO, OOS, DND, SO atau nama status)")
	}
	dbStatus, targetCode, ok := CanonicalStatusAndCode(status)
	if !ok {
		return errors.New("status tidak valid (harus: kode status VC, VD, OC, OD, OOO, OOS, DND, SO atau nama status)")
	}

	_, err := s.repo.GetById(id)
	if err != nil {
		return errors.New("room unit not found")
	}

	if targetCode != "" {
		if roomStat, err := s.repo.GetStatusByCode(targetCode); err == nil && roomStat != nil {
			_ = s.repo.UpdateRoomStatusId(id, &roomStat.Id)
		}
	}

	return s.repo.UpdateStatus(id, dbStatus)
}

// Delete verifies the room unit matching id exists before deleting it.
func (s *roomUnitService) Delete(id string) error {
	_, err := s.repo.GetById(id)
	if err != nil {
		return errors.New("room unit not found")
	}
	return s.repo.Delete(id)
}

// ---------------------------------------------------------------------------
