package housekeeping

import (
	"citramascoweb-backend/internal/modules/inventory"
	"citramascoweb-backend/internal/modules/rooms/unit"
	"errors"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// DefaultHomestayAreas defines the 11 shared homestay areas mirroring pmshotel AreaChecklistSection.
var DefaultHomestayAreas = []HousekeepingArea{
	{Id: "hk-area-lift", Code: "lift", Group: AreaGroupFacility, Label: "LIFT", Hint: "Door tracks, buttons, mirror, floor & odor check", SortOrder: 1, IsActive: true},
	{Id: "hk-area-lobby-center", Code: "lobby_center", Group: AreaGroupFacility, Label: "LOBBY CENTER", Hint: "Seating area, tables, floor, glass & lighting", SortOrder: 2, IsActive: true},
	{Id: "hk-area-reception-counter", Code: "reception_counter", Group: AreaGroupFacility, Label: "RECEPTION COUNTER", Hint: "Countertop, desk items, floor & bins", SortOrder: 3, IsActive: true},
	{Id: "hk-area-public-toilet", Code: "public_toilet", Group: AreaGroupFacility, Label: "PUBLIC TOILET", Hint: "Sanitaryware, soap, tissue, mirror & dry floor", SortOrder: 4, IsActive: true},
	{Id: "hk-area-laundry", Code: "laundry", Group: AreaGroupFacility, Label: "LAUNDRY", Hint: "Machines, linen sorting area, drains & floor", SortOrder: 5, IsActive: true},
	{Id: "hk-area-emergency-exit", Code: "emergency_exit", Group: AreaGroupFacility, Label: "EMERGENCY EXIT", Hint: "Clear pathway, exit sign, handrail & stairs", SortOrder: 6, IsActive: true},
	{Id: "hk-area-lorong-lt-1", Code: "lorong_lt_1", Group: AreaGroupCorridor, FloorTag: "L1", Label: "LORONG KAMAR LT 1", Hint: "Floor 1 corridor sweep, mop, lights & bins", SortOrder: 7, IsActive: true},
	{Id: "hk-area-lorong-lt-2", Code: "lorong_lt_2", Group: AreaGroupCorridor, FloorTag: "L2", Label: "LORONG KAMAR LT 2", Hint: "Floor 2 corridor sweep, mop, lights & bins", SortOrder: 8, IsActive: true},
	{Id: "hk-area-lorong-lt-3", Code: "lorong_lt_3", Group: AreaGroupCorridor, FloorTag: "L3", Label: "LORONG KAMAR LT 3", Hint: "Floor 3 corridor sweep, mop, lights & bins", SortOrder: 9, IsActive: true},
	{Id: "hk-area-lorong-lt-4", Code: "lorong_lt_4", Group: AreaGroupCorridor, FloorTag: "L4", Label: "LORONG KAMAR LT 4", Hint: "Floor 4 corridor sweep, mop, lights & bins", SortOrder: 10, IsActive: true},
	{Id: "hk-area-lorong-lt-5", Code: "lorong_lt_5", Group: AreaGroupCorridor, FloorTag: "L5", Label: "LORONG KAMAR LT 5", Hint: "Floor 5 corridor sweep, mop, lights & bins", SortOrder: 11, IsActive: true},
}

func parseFloorsCSV(raw string) []int {
	parts := strings.Split(raw, ",")
	out := make([]int, 0, len(parts))
	for _, p := range parts {
		n, err := strconv.Atoi(strings.TrimSpace(p))
		if err == nil && n > 0 {
			out = append(out, n)
		}
	}
	if len(out) == 0 {
		return []int{1, 2, 3, 4, 5}
	}
	return out
}

func joinFloorsCSV(floors []int) string {
	if len(floors) == 0 {
		return "1,2,3,4,5"
	}
	seen := make(map[int]bool)
	parts := make([]string, 0, len(floors))
	for _, f := range floors {
		if f > 0 && !seen[f] {
			seen[f] = true
			parts = append(parts, strconv.Itoa(f))
		}
	}
	if len(parts) == 0 {
		return "1,2,3,4,5"
	}
	return strings.Join(parts, ",")
}

// GetAllActiveRoomUnits returns all active room units with Room, Floor, and RoomStatus preloaded.
func (r *housekeepingRepository) GetAllActiveRoomUnits() ([]unit.RoomUnit, error) {
	var units []unit.RoomUnit
	err := r.db.Preload("Room").
		Preload("Floor").
		Preload("RoomStatus").
		Joins("LEFT JOIN floors ON floors.id = room_units.floor_id").
		Where("room_units.is_active = ?", true).
		Order("floors.floor_number ASC, room_units.room_number ASC").
		Find(&units).Error
	if err != nil {
		return nil, err
	}
	unit.SyncRoomUnitStatuses(units)
	for i := range units {
		units[i].OperationalStatus = unit.ResolveOperationalStatus(units[i].Status, units[i].RoomStatus)
	}
	return units, nil
}

// GetCheckInTodayRoomUnitIds returns room unit IDs with active reservations checking in on dateISO.
func (r *housekeepingRepository) GetCheckInTodayRoomUnitIds(dateISO string) (map[string]bool, error) {
	result := make(map[string]bool)
	if strings.TrimSpace(dateISO) == "" {
		return result, nil
	}
	var unitIds []string
	err := r.db.Table("reservations res").
		Distinct("COALESCE(NULLIF(rr.room_unit_id, ''), res.room_unit_id)").
		Joins("LEFT JOIN reservation_rooms rr ON rr.reservation_id = res.id AND rr.deleted_at IS NULL").
		Where("res.deleted_at IS NULL").
		Where("LOWER(res.status) NOT IN ?", []string{"cancel", "cancelled", "rejected", "checked-out", "checked_out"}).
		Where("DATE(res.checkin_date) = ?", strings.TrimSpace(dateISO)).
		Where("COALESCE(NULLIF(rr.room_unit_id, ''), res.room_unit_id) IS NOT NULL").
		Pluck("COALESCE(NULLIF(rr.room_unit_id, ''), res.room_unit_id)", &unitIds).Error
	if err != nil {
		return result, err
	}
	for _, id := range unitIds {
		if trimmed := strings.TrimSpace(id); trimmed != "" {
			result[trimmed] = true
		}
	}
	return result, nil
}

// UpdateRoomUnitStatus synchronizes a room unit's status and room_status_id inside a transaction.
func (r *housekeepingRepository) UpdateRoomUnitStatus(roomUnitId, targetStatus string) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		return unit.SyncRoomUnitStatus(tx, roomUnitId, targetStatus)
	})
}

// --- Settings ---

func (r *housekeepingRepository) GetSettings() (*HousekeepingSettings, error) {
	var s HousekeepingSettings
	err := r.db.Where("id = ?", DefaultSettingsID).First(&s).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return &HousekeepingSettings{
				Id:                 DefaultSettingsID,
				RequireInspection:  false,
				MaxCleaningMinutes: 45,
			}, nil
		}
		return nil, err
	}
	return &s, nil
}

func (r *housekeepingRepository) SaveSettings(settings *HousekeepingSettings) error {
	return r.db.Save(settings).Error
}

// --- Attendants ---

func (r *housekeepingRepository) GetAttendants(includeInactive bool) ([]HousekeepingAttendant, error) {
	var list []HousekeepingAttendant
	q := r.db.Model(&HousekeepingAttendant{})
	if !includeInactive {
		q = q.Where("active = ?", true)
	}
	if err := q.Order("shift ASC, name ASC").Find(&list).Error; err != nil {
		return nil, err
	}
	for i := range list {
		list[i].Floors = parseFloorsCSV(list[i].AssignedFloors)
	}
	return list, nil
}

func (r *housekeepingRepository) GetAttendantById(id string) (*HousekeepingAttendant, error) {
	var att HousekeepingAttendant
	if err := r.db.Where("id = ?", id).First(&att).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("housekeeping attendant not found")
		}
		return nil, err
	}
	att.Floors = parseFloorsCSV(att.AssignedFloors)
	return &att, nil
}

func (r *housekeepingRepository) SaveAttendant(att *HousekeepingAttendant) error {
	att.AssignedFloors = joinFloorsCSV(att.Floors)
	return r.db.Save(att).Error
}

func (r *housekeepingRepository) DeleteAttendant(id string) error {
	return r.db.Where("id = ?", id).Delete(&HousekeepingAttendant{}).Error
}

// --- OOO Tickets ---

func (r *housekeepingRepository) GetOOOTickets(status, roomUnitId string) ([]HousekeepingOOOTicket, error) {
	var tickets []HousekeepingOOOTicket
	q := r.db.Model(&HousekeepingOOOTicket{})
	if st := strings.TrimSpace(status); st != "" {
		q = q.Where("LOWER(status) = ?", strings.ToLower(st))
	}
	if rid := strings.TrimSpace(roomUnitId); rid != "" {
		q = q.Where("room_unit_id = ?", rid)
	}
	err := q.Order("CASE WHEN status = 'Open' THEN 0 ELSE 1 END ASC, created_at DESC").Find(&tickets).Error
	return tickets, err
}

func (r *housekeepingRepository) GetOOOTicketById(id string) (*HousekeepingOOOTicket, error) {
	var t HousekeepingOOOTicket
	if err := r.db.Where("id = ?", id).First(&t).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("OOO ticket not found")
		}
		return nil, err
	}
	return &t, nil
}

func (r *housekeepingRepository) GetOpenOOOTicketByRoomUnitId(roomUnitId string) (*HousekeepingOOOTicket, error) {
	var t HousekeepingOOOTicket
	err := r.db.Where("room_unit_id = ? AND status = ?", roomUnitId, OOOTicketStatusOpen).
		Order("created_at DESC").
		First(&t).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &t, nil
}

func (r *housekeepingRepository) CreateOOOTicket(ticket *HousekeepingOOOTicket) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Save(ticket).Error; err != nil {
			return err
		}
		return unit.SyncRoomUnitStatus(tx, ticket.RoomUnitId, unit.StatusMaintenance)
	})
}

func (r *housekeepingRepository) CloseOOOTicketAndMarkDirty(ticket *HousekeepingOOOTicket) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Save(ticket).Error; err != nil {
			return err
		}
		return unit.SyncRoomUnitStatus(tx, ticket.RoomUnitId, unit.StatusDirty)
	})
}

// --- Audit Logs ---

func (r *housekeepingRepository) CreateAuditLog(entry *HousekeepingAuditLog) error {
	if entry == nil {
		return nil
	}
	if entry.Id == "" {
		entry.Id = uuid.NewString()
	}
	if entry.CreatedAt.IsZero() {
		entry.CreatedAt = time.Now()
	}
	return r.db.Create(entry).Error
}

func (r *housekeepingRepository) GetAuditLogs(roomUnitId, action string, limit int) ([]HousekeepingAuditLog, error) {
	if limit <= 0 || limit > 500 {
		limit = 100
	}
	var logs []HousekeepingAuditLog
	q := r.db.Model(&HousekeepingAuditLog{})
	if rid := strings.TrimSpace(roomUnitId); rid != "" {
		q = q.Where("room_unit_id = ?", rid)
	}
	if act := strings.TrimSpace(action); act != "" {
		q = q.Where("LOWER(action) = ?", strings.ToLower(act))
	}
	err := q.Order("created_at DESC").Limit(limit).Find(&logs).Error
	return logs, err
}

// --- Room Cleaning & Supply Approvals ---

func (r *housekeepingRepository) GetRoomApprovals(status, search string) ([]HousekeepingRoomApproval, error) {
	var list []HousekeepingRoomApproval
	q := r.db.Preload("Items")
	if st := strings.TrimSpace(status); st != "" && !strings.EqualFold(st, "all") {
		q = q.Where("LOWER(approval_status) = ?", strings.ToLower(st))
	}
	if s := strings.TrimSpace(search); s != "" {
		like := "%" + strings.ToLower(s) + "%"
		q = q.Where(
			"LOWER(request_no) LIKE ? OR LOWER(room_number) LIKE ? OR LOWER(reported_by) LIKE ? OR LOWER(room_type_name) LIKE ?",
			like, like, like, like,
		)
	}
	err := q.Order("created_at DESC").Find(&list).Error
	return list, err
}

func (r *housekeepingRepository) GetRoomApprovalById(id string) (*HousekeepingRoomApproval, error) {
	var a HousekeepingRoomApproval
	if err := r.db.Preload("Items").Where("id = ?", id).First(&a).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("housekeeping approval request not found")
		}
		return nil, err
	}
	return &a, nil
}

func (r *housekeepingRepository) CreateRoomApproval(approval *HousekeepingRoomApproval) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Omit("Items").Create(approval).Error; err != nil {
			return err
		}
		for i := range approval.Items {
			item := approval.Items[i]
			item.ApprovalId = approval.Id
			if err := tx.Create(&item).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

func (r *housekeepingRepository) DecideRoomApproval(approval *HousekeepingRoomApproval, applyInventory bool) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if applyInventory && !approval.InventoryApplied && approval.ApprovalStatus == ApprovalStatusApproved {
			now := time.Now()
			for _, row := range approval.Items {
				if row.InventoryItemId == nil || *row.InventoryItemId == "" || row.QtyIn <= 0 {
					continue
				}
				var invItem inventory.InventoryItem
				if err := tx.Where("id = ?", *row.InventoryItemId).First(&invItem).Error; err != nil {
					continue
				}
				newStock := invItem.CurrentStock - row.QtyIn
				if newStock < 0 {
					newStock = 0
				}
				if err := tx.Model(&invItem).Updates(map[string]interface{}{
					"current_stock": newStock,
					"updated_at":    now,
				}).Error; err != nil {
					return err
				}
				createdBy := approval.ApprovedBy
				if createdBy == "" {
					createdBy = approval.ReportedBy
				}
				txRec := inventory.InventoryTransaction{
					Id:           uuid.NewString(),
					ItemId:       invItem.Id,
					Type:         inventory.TransactionTypeUsage,
					Quantity:     row.QtyIn,
					BalanceAfter: newStock,
					Reference:    approval.RequestNo,
					Note:         "HK Room " + approval.RoomNumber + " restock approved",
					CreatedBy:    createdBy,
					CreatedAt:    now,
				}
				if err := tx.Create(&txRec).Error; err != nil {
					return err
				}
			}
			approval.InventoryApplied = true
		}
		return tx.Omit("Items").Save(approval).Error
	})
}

// --- Homestay Area Checklist ---

func (r *housekeepingRepository) GetAreas(activeOnly bool) ([]HousekeepingArea, error) {
	var areas []HousekeepingArea
	q := r.db.Model(&HousekeepingArea{})
	if activeOnly {
		q = q.Where("is_active = ?", true)
	}
	err := q.Order("sort_order ASC, label ASC").Find(&areas).Error
	return areas, err
}

func (r *housekeepingRepository) GetAreaByIdOrCode(idOrCode string) (*HousekeepingArea, error) {
	var area HousekeepingArea
	err := r.db.Where("id = ? OR code = ?", idOrCode, idOrCode).First(&area).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("housekeeping area not found")
		}
		return nil, err
	}
	return &area, nil
}

func (r *housekeepingRepository) SeedDefaultAreas() error {
	now := time.Now()
	for _, def := range DefaultHomestayAreas {
		var count int64
		if err := r.db.Model(&HousekeepingArea{}).Where("code = ?", def.Code).Count(&count).Error; err != nil {
			return err
		}
		if count == 0 {
			row := def
			row.CreatedAt = now
			row.UpdatedAt = now
			if err := r.db.Create(&row).Error; err != nil {
				return err
			}
		}
	}
	return nil
}

func (r *housekeepingRepository) GetAreaChecksByDate(dateISO string) ([]HousekeepingAreaCheck, error) {
	var checks []HousekeepingAreaCheck
	err := r.db.Where("check_date = ?", strings.TrimSpace(dateISO)).Find(&checks).Error
	return checks, err
}

func (r *housekeepingRepository) GetAreaChecksByMonth(monthKey string) ([]HousekeepingAreaCheck, error) {
	var checks []HousekeepingAreaCheck
	prefix := strings.TrimSpace(monthKey) + "-%"
	err := r.db.Where("check_date LIKE ?", prefix).Order("check_date ASC").Find(&checks).Error
	return checks, err
}

func (r *housekeepingRepository) UpsertAreaCheck(check *HousekeepingAreaCheck) error {
	var existing HousekeepingAreaCheck
	err := r.db.Where("area_id = ? AND check_date = ?", check.AreaId, check.CheckDate).First(&existing).Error
	if err == nil {
		check.Id = existing.Id
		check.CreatedAt = existing.CreatedAt
		return r.db.Save(check).Error
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}
	if check.Id == "" {
		check.Id = uuid.NewString()
	}
	return r.db.Create(check).Error
}

func (r *housekeepingRepository) DeleteAreaCheck(areaId, dateISO string) error {
	return r.db.Where("(area_id = ? OR area_code = ?) AND check_date = ?", areaId, areaId, dateISO).
		Delete(&HousekeepingAreaCheck{}).Error
}

func (r *housekeepingRepository) GetAreaSubmissions(dateKey, monthKey string) ([]HousekeepingAreaSubmission, error) {
	var list []HousekeepingAreaSubmission
	q := r.db.Model(&HousekeepingAreaSubmission{})
	if dk := strings.TrimSpace(dateKey); dk != "" {
		q = q.Where("date_key = ?", dk)
	} else if mk := strings.TrimSpace(monthKey); mk != "" {
		q = q.Where("date_key LIKE ?", mk+"-%")
	}
	err := q.Order("submitted_at DESC").Limit(50).Find(&list).Error
	return list, err
}

func (r *housekeepingRepository) CreateAreaSubmission(sub *HousekeepingAreaSubmission) error {
	return r.db.Create(sub).Error
}

// --- Lost & Found ---

func (r *housekeepingRepository) GetLostAndFoundItems(status, search, roomNumber string) ([]LostAndFoundItem, error) {
	var list []LostAndFoundItem
	q := r.db.Model(&LostAndFoundItem{})
	if st := strings.TrimSpace(status); st != "" && !strings.EqualFold(st, "all") {
		q = q.Where("LOWER(status) = ?", strings.ToLower(st))
	}
	if rm := strings.TrimSpace(roomNumber); rm != "" {
		q = q.Where("room_number = ?", rm)
	}
	if s := strings.TrimSpace(search); s != "" {
		like := "%" + strings.ToLower(s) + "%"
		q = q.Where(
			"LOWER(report_no) LIKE ? OR LOWER(item_name) LIKE ? OR LOWER(description) LIKE ? OR LOWER(location_found) LIKE ? OR LOWER(room_number) LIKE ? OR LOWER(found_by) LIKE ? OR LOWER(owner_name) LIKE ? OR LOWER(owner_phone) LIKE ? OR LOWER(email_sent_to) LIKE ?",
			like, like, like, like, like, like, like, like, like,
		)
	}
	err := q.Order("created_at DESC").Find(&list).Error
	return list, err
}

func (r *housekeepingRepository) GetLostAndFoundById(id string) (*LostAndFoundItem, error) {
	var item LostAndFoundItem
	if err := r.db.Where("id = ?", id).First(&item).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("lost & found report not found")
		}
		return nil, err
	}
	return &item, nil
}

func (r *housekeepingRepository) CreateLostAndFound(item *LostAndFoundItem) error {
	return r.db.Create(item).Error
}

func (r *housekeepingRepository) UpdateLostAndFound(item *LostAndFoundItem) error {
	return r.db.Save(item).Error
}

func (r *housekeepingRepository) DeleteLostAndFound(id string) error {
	return r.db.Where("id = ?", id).Delete(&LostAndFoundItem{}).Error
}

func (r *housekeepingRepository) CountLostAndFoundByDate(dateISO string) (total, stored, returned, loggedToday int, err error) {
	var list []LostAndFoundItem
	if err = r.db.Select("id", "status", "found_date", "created_at").Find(&list).Error; err != nil {
		return 0, 0, 0, 0, err
	}
	total = len(list)
	for _, it := range list {
		if it.Status == LostFoundStatusReturned {
			returned++
		} else {
			stored++
		}
		if it.FoundDate == dateISO || it.CreatedAt.Format("2006-01-02") == dateISO {
			loggedToday++
		}
	}
	return total, stored, returned, loggedToday, nil
}

// SeedDefaultHousekeepingData ensures default settings and the 11 homestay areas exist.
func SeedDefaultHousekeepingData(db *gorm.DB) {
	if db == nil {
		return
	}
	now := time.Now()
	var count int64
	if err := db.Model(&HousekeepingSettings{}).Where("id = ?", DefaultSettingsID).Count(&count).Error; err == nil && count == 0 {
		_ = db.Create(&HousekeepingSettings{
			Id:                 DefaultSettingsID,
			RequireInspection:  false,
			MaxCleaningMinutes: 45,
			CreatedAt:          now,
			UpdatedAt:          now,
		}).Error
	}
	repo := NewHousekeepingRepository(db)
	_ = repo.SeedDefaultAreas()
}
