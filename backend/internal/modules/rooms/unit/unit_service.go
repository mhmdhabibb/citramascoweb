package unit

import (
	"citramascoweb-backend/internal/dto"
	"citramascoweb-backend/internal/modules/rooms/types"
	"errors"
	"strings"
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
	CreateBulk(req *dto.BulkCreateRoomUnitRequest) ([]RoomUnit, []string, error)
	Update(id string, req *dto.UpdateRoomUnitRequest) error
	UpdateStatus(id string, status string) error
	ForceUpdateAllToVacantClean() (int64, *RoomStatus, error)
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

func normalizeStatusKey(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	s = strings.ReplaceAll(s, " ", "")
	s = strings.ReplaceAll(s, "_", "")
	s = strings.ReplaceAll(s, "-", "")
	return s
}

// resolveVacantCleanStatus fetches the "Vacant Clean" record from the room_status
// database table (matching by name "Vacant Clean" first, then code "VC", preferring
// active entries) instead of hardcoding a status value.
func (s *roomUnitService) resolveVacantCleanStatus() (*RoomStatus, error) {
	statuses, err := s.repo.GetAllStatuses()
	if err != nil {
		return nil, err
	}
	var fallback *RoomStatus
	for i := range statuses {
		if normalizeStatusKey(statuses[i].Name) == "vacantclean" {
			if statuses[i].IsActive {
				cp := statuses[i]
				return &cp, nil
			}
			if fallback == nil {
				cp := statuses[i]
				fallback = &cp
			}
		}
	}
	if fallback != nil {
		return fallback, nil
	}
	for i := range statuses {
		if strings.EqualFold(strings.TrimSpace(statuses[i].Code), StatusVacantClean) {
			if statuses[i].IsActive {
				cp := statuses[i]
				return &cp, nil
			}
			if fallback == nil {
				cp := statuses[i]
				fallback = &cp
			}
		}
	}
	if fallback != nil {
		return fallback, nil
	}
	return nil, errors.New("room status 'Vacant Clean' tidak ditemukan di database")
}

// resolveStatusFromDB resolves a status code, name, or alias against the
// room_status records stored in the database.
func (s *roomUnitService) resolveStatusFromDB(input string) (*RoomStatus, error) {
	trimmed := strings.TrimSpace(input)
	if trimmed == "" || strings.EqualFold(trimmed, "available") {
		return s.resolveVacantCleanStatus()
	}

	statuses, err := s.repo.GetAllStatuses()
	if err != nil {
		return nil, err
	}
	inputKey := normalizeStatusKey(trimmed)
	for i := range statuses {
		if strings.EqualFold(strings.TrimSpace(statuses[i].Code), trimmed) ||
			normalizeStatusKey(statuses[i].Name) == inputKey {
			cp := statuses[i]
			return &cp, nil
		}
	}
	if code, ok := NormalizeStatusInput(trimmed); ok && code != StatusReserved {
		for i := range statuses {
			if strings.EqualFold(strings.TrimSpace(statuses[i].Code), code) {
				cp := statuses[i]
				return &cp, nil
			}
		}
	}
	return nil, errors.New("status tidak ditemukan di database room_status")
}

func (s *roomUnitService) resolveCreateStatus(roomStatusId *string, status string) (*RoomStatus, error) {
	if roomStatusId != nil && strings.TrimSpace(*roomStatusId) != "" {
		roomStat, err := s.repo.GetStatusById(strings.TrimSpace(*roomStatusId))
		if err != nil || roomStat == nil {
			return nil, errors.New("room status tidak ditemukan di database")
		}
		return roomStat, nil
	}
	if strings.TrimSpace(status) != "" {
		return s.resolveStatusFromDB(status)
	}
	return s.resolveVacantCleanStatus()
}

func (s *roomUnitService) resolveRequiredBedType(bedTypeId string) (*types.BedType, error) {
	id := strings.TrimSpace(bedTypeId)
	if id == "" {
		return nil, errors.New("bed type wajib dipilih")
	}
	bt, err := s.repo.GetBedTypeById(id)
	if err != nil || bt == nil {
		return nil, errors.New("bed type tidak ditemukan di database")
	}
	return bt, nil
}

// Create validates required fields, checks room number uniqueness, validates
// bed_type_id against the database, resolves the unit's room_status from the
// database (defaulting to the DB's Vacant Clean record), and persists the unit.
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
	bedType, err := s.resolveRequiredBedType(req.BedTypeId)
	if err != nil {
		return err
	}

	// Cek nomor kamar sudah ada
	existing, _ := s.repo.GetByRoomNumber(req.RoomNumber)
	if existing != nil && existing.Id != "" {
		return errors.New("room number is already in use")
	}

	resolvedStatus, err := s.resolveCreateStatus(req.RoomStatusId, req.Status)
	if err != nil {
		return err
	}

	bedTypeId := bedType.Id
	roomStatusId := resolvedStatus.Id
	newUnit := &RoomUnit{
		Id:           uuid.New().String(),
		RoomNumber:   req.RoomNumber,
		RoomId:       req.RoomId,
		FloorId:      req.FloorId,
		BedTypeId:    &bedTypeId,
		RoomStatusId: &roomStatusId,
		Status:       resolvedStatus.Code,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	return s.repo.Create(newUnit)
}

// CreateBulk validates the target room category, floor, and bed type,
// deduplicates room numbers, skips numbers that already exist in the database,
// resolves the room_status record from the database (defaulting to Vacant Clean),
// and inserts all new units in a single transaction.
func (s *roomUnitService) CreateBulk(req *dto.BulkCreateRoomUnitRequest) ([]RoomUnit, []string, error) {
	if strings.TrimSpace(req.RoomId) == "" {
		return nil, nil, errors.New("tipe kamar wajib dipilih")
	}
	if strings.TrimSpace(req.FloorId) == "" {
		return nil, nil, errors.New("lantai wajib dipilih")
	}
	bedType, err := s.resolveRequiredBedType(req.BedTypeId)
	if err != nil {
		return nil, nil, err
	}

	seen := make(map[string]bool)
	var uniqueNumbers []string
	for _, raw := range req.RoomNumbers {
		num := strings.TrimSpace(raw)
		if num == "" {
			continue
		}
		key := strings.ToLower(num)
		if seen[key] {
			continue
		}
		seen[key] = true
		uniqueNumbers = append(uniqueNumbers, num)
	}
	if len(uniqueNumbers) == 0 {
		return nil, nil, errors.New("minimal satu nomor kamar wajib diisi")
	}
	if len(uniqueNumbers) > 100 {
		return nil, nil, errors.New("maksimal 100 unit kamar per bulk insert")
	}

	resolvedStatus, err := s.resolveCreateStatus(req.RoomStatusId, req.Status)
	if err != nil {
		return nil, nil, err
	}

	existingNums, err := s.repo.GetExistingRoomNumbers(uniqueNumbers)
	if err != nil {
		return nil, nil, err
	}
	existingSet := make(map[string]bool, len(existingNums))
	for _, num := range existingNums {
		existingSet[strings.ToLower(strings.TrimSpace(num))] = true
	}

	now := time.Now()
	var toCreate []*RoomUnit
	var skipped []string
	for _, num := range uniqueNumbers {
		if existingSet[strings.ToLower(num)] {
			skipped = append(skipped, num)
			continue
		}
		btId := bedType.Id
		rsId := resolvedStatus.Id
		toCreate = append(toCreate, &RoomUnit{
			Id:           uuid.New().String(),
			RoomNumber:   num,
			RoomId:       strings.TrimSpace(req.RoomId),
			FloorId:      strings.TrimSpace(req.FloorId),
			BedTypeId:    &btId,
			RoomStatusId: &rsId,
			Status:       resolvedStatus.Code,
			IsActive:     true,
			CreatedAt:    now,
			UpdatedAt:    now,
		})
	}
	if len(toCreate) == 0 {
		return nil, skipped, errors.New("all entered room numbers already exist")
	}

	if err := s.repo.CreateBulk(toCreate); err != nil {
		return nil, nil, err
	}

	created := make([]RoomUnit, len(toCreate))
	for i, u := range toCreate {
		created[i] = *u
		created[i].BedType = bedType
		created[i].RoomStatus = resolvedStatus
	}
	return created, skipped, nil
}

// Update loads the unit by id, checks room number uniqueness when changed,
// updates provided room/floor/bed type/status fields, and persists the unit.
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
	if req.BedTypeId != nil && strings.TrimSpace(*req.BedTypeId) != "" {
		bt, err := s.resolveRequiredBedType(*req.BedTypeId)
		if err != nil {
			return err
		}
		btId := bt.Id
		existing.BedTypeId = &btId
		existing.BedType = bt
	}
	if req.RoomStatusId != nil && strings.TrimSpace(*req.RoomStatusId) != "" {
		roomStat, err := s.repo.GetStatusById(strings.TrimSpace(*req.RoomStatusId))
		if err != nil || roomStat == nil {
			return errors.New("room status tidak ditemukan di database")
		}
		rsId := roomStat.Id
		existing.RoomStatusId = &rsId
		existing.Status = roomStat.Code
	} else if req.Status != "" {
		if rs, err := s.resolveStatusFromDB(req.Status); err == nil && rs != nil {
			rsId := rs.Id
			existing.RoomStatusId = &rsId
			existing.Status = rs.Code
		} else {
			if !IsRoomStatusInput(req.Status) {
				return errors.New("status tidak valid (harus: VC, VD, OC, OD, OOO, OOS, DND, SO atau nama status)")
			}
			dbStatus, _, ok := CanonicalStatusAndCode(req.Status)
			if !ok {
				return errors.New("status tidak valid (harus: VC, VD, OC, OD, OOO, OOS, DND, SO atau nama status)")
			}
			existing.Status = dbStatus
		}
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

// ForceUpdateAllToVacantClean resolves the Vacant Clean record from the
// room_status table and forces all non-deleted room units to use it.
func (s *roomUnitService) ForceUpdateAllToVacantClean() (int64, *RoomStatus, error) {
	vc, err := s.resolveVacantCleanStatus()
	if err != nil {
		return 0, nil, err
	}
	affected, err := s.repo.ForceUpdateAllStatus(vc.Id, vc.Code)
	if err != nil {
		return 0, nil, err
	}
	return affected, vc, nil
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
