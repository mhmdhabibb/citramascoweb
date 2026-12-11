package unit

import (
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"
)

const (
	StatusVacantClean = "vacant_clean"
	StatusOccupied    = "occupied"
	StatusDirty       = "dirty"
	StatusMaintenance = "maintenance"
	StatusReserved    = "reserved"
)

// IsDirtyStatus reports whether a room unit is dirty based on its status string or master RoomStatus.
func IsDirtyStatus(status string, roomStatus *RoomStatus) bool {
	st := strings.ToLower(strings.TrimSpace(status))
	switch st {
	case "dirty", "vacant_dirty", "vacant dirty", "vd", "od", "occupied_dirty":
		return true
	}
	if roomStatus != nil {
		code := strings.ToUpper(strings.TrimSpace(roomStatus.Code))
		if code == "VD" || code == "OD" {
			return true
		}
		if strings.Contains(strings.ToLower(roomStatus.Name), "dirty") {
			return true
		}
	}
	return false
}

// IsOccupiedStatus reports whether a room unit is currently occupied.
func IsOccupiedStatus(status string, roomStatus *RoomStatus) bool {
	st := strings.ToLower(strings.TrimSpace(status))
	switch st {
	case "occupied", "oc", "occupied_clean":
		return true
	}
	if roomStatus != nil && strings.EqualFold(strings.TrimSpace(roomStatus.Code), "OC") {
		return true
	}
	return false
}

// IsMaintenanceStatus reports whether a room unit is under maintenance / out of order / out of service.
func IsMaintenanceStatus(status string, roomStatus *RoomStatus) bool {
	st := strings.ToLower(strings.TrimSpace(status))
	switch st {
	case "maintenance", "ooo", "oos":
		return true
	}
	if roomStatus != nil {
		code := strings.ToUpper(strings.TrimSpace(roomStatus.Code))
		if code == "OOO" || code == "OOS" {
			return true
		}
	}
	return false
}

// IsVacantCleanStatus reports whether a room unit is clean and ready for check-in.
func IsVacantCleanStatus(status string, roomStatus *RoomStatus) bool {
	st := strings.ToLower(strings.TrimSpace(status))
	switch st {
	case "vacant_clean", "vacant clean", "available", "vc":
		return true
	}
	if roomStatus != nil && strings.EqualFold(strings.TrimSpace(roomStatus.Code), "VC") {
		return true
	}
	return false
}

// ResolveOperationalStatus returns a human-readable operational status label for a room unit.
func ResolveOperationalStatus(status string, roomStatus *RoomStatus) string {
	if roomStatus != nil && strings.TrimSpace(roomStatus.Name) != "" {
		return roomStatus.Name
	}
	if IsDirtyStatus(status, roomStatus) {
		return "Dirty"
	}
	if IsOccupiedStatus(status, roomStatus) {
		return "Occupied"
	}
	if IsMaintenanceStatus(status, roomStatus) {
		return "Maintenance"
	}
	return "Vacant Clean"
}

// CanonicalStatusAndCode maps supported room unit status inputs to (dbStatus, roomStatusMasterCode, ok).
func CanonicalStatusAndCode(status string) (dbStatus string, masterCode string, ok bool) {
	st := strings.ToLower(strings.TrimSpace(status))
	switch st {
	case "available":
		return "available", "VC", true
	case "vacant_clean", "vacant clean", "vc":
		return StatusVacantClean, "VC", true
	case "occupied", "oc":
		return StatusOccupied, "OC", true
	case "dirty", "vacant_dirty", "vacant dirty", "vd":
		return StatusDirty, "VD", true
	case "od":
		return StatusDirty, "OD", true
	case "maintenance", "ooo":
		return StatusMaintenance, "OOO", true
	case "oos":
		return StatusMaintenance, "OOS", true
	case "dnd":
		return "dnd", "DND", true
	case "so":
		return "so", "SO", true
	case "reserved":
		return StatusReserved, "", true
	default:
		return "", "", false
	}
}

// SyncRoomUnitStatus updates room_units.status and synchronizes room_status_id inside tx when a matching master status exists.
func SyncRoomUnitStatus(tx *gorm.DB, unitId string, targetStatus string) error {
	if tx == nil || strings.TrimSpace(unitId) == "" {
		return nil
	}
	dbStatus, masterCode, ok := CanonicalStatusAndCode(targetStatus)
	if !ok {
		return fmt.Errorf("invalid room unit status '%s'", targetStatus)
	}

	updates := map[string]interface{}{
		"status":     dbStatus,
		"updated_at": time.Now(),
	}

	if masterCode != "" {
		var rs RoomStatus
		if err := tx.Where("UPPER(code) = ? AND deleted_at IS NULL", strings.ToUpper(masterCode)).First(&rs).Error; err == nil && rs.Id != "" {
			updates["room_status_id"] = rs.Id
		}
	}

	return tx.Table("room_units").Where("id = ?", unitId).Updates(updates).Error
}
