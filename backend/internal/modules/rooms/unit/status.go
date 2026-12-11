package unit

import (
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"
)

// Canonical room unit status values, aligned with the room_status table codes.
const (
	StatusVacantClean = "VC"  // Vacant Clean
	StatusOccupied    = "OC"  // Occupied Clean
	StatusDirty       = "VD"  // Vacant Dirty
	StatusMaintenance = "OOO" // Out of Order
	StatusReserved    = "reserved"
)

// roomStatusCodes lists all codes present in the room_status table.
var roomStatusCodes = []string{"VC", "VD", "OC", "OD", "OOO", "OOS", "DND", "SO"}

// statusAliasMap maps accepted status input aliases to canonical room status codes.
var statusAliasMap = map[string]string{
	"vc": "VC", "vacant_clean": "VC", "vacant clean": "VC", "available": "VC",
	"vd": "VD", "dirty": "VD", "vacant_dirty": "VD", "vacant dirty": "VD",
	"oc": "OC", "occupied": "OC", "occupied_clean": "OC", "occupied clean": "OC",
	"od": "OD", "occupied_dirty": "OD",
	"ooo": "OOO", "maintenance": "OOO", "out of order": "OOO",
	"oos": "OOS", "out of service": "OOS",
	"dnd": "DND", "do not disturb": "DND",
	"so": "SO", "sleep out": "SO",
	"reserved": StatusReserved,
}

// defaultRoomStatusNames maps normalized default room status names to codes.
var defaultRoomStatusNames = map[string]string{
	"vacantclean":   StatusVacantClean,
	"vacantdirty":   StatusDirty,
	"occupiedclean": StatusOccupied,
	"occupieddirty": "OD",
	"outoforder":    StatusMaintenance,
	"outofservice":  "OOS",
	"donotdisturb":  "DND",
	"sleepout":      "SO",
}

// IsRoomStatusInput reports whether the status input is a room status table value
// (a room status code like VC, or a room status name like "Vacant Clean").
func IsRoomStatusInput(status string) bool {
	st := strings.ToLower(strings.TrimSpace(status))
	if st == "" {
		return false
	}
	for _, c := range roomStatusCodes {
		if strings.EqualFold(c, status) {
			return true
		}
	}
	key := strings.ReplaceAll(st, " ", "")
	_, ok := defaultRoomStatusNames[key]
	return ok
}

// NormalizeStatusInput resolves a status input (alias, code, or name) to the
// canonical room status code.
func NormalizeStatusInput(status string) (string, bool) {
	st := strings.ToLower(strings.TrimSpace(status))
	if st == "" {
		return "", false
	}
	if code, ok := statusAliasMap[st]; ok {
		return code, true
	}
	// exact code (case-insensitive)
	for _, c := range roomStatusCodes {
		if strings.EqualFold(c, status) {
			return c, true
		}
	}
	// name lookup (case-insensitive, ignoring spaces)
	key := strings.ReplaceAll(st, " ", "")
	if code, ok := defaultRoomStatusNames[key]; ok {
		return code, true
	}
	return "", false
}

// IsDirtyStatus reports whether a room unit is dirty based on its status string or master RoomStatus.
func IsDirtyStatus(status string, roomStatus *RoomStatus) bool {
	if code, ok := NormalizeStatusInput(status); ok && (code == StatusDirty || code == "OD") {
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
	if code, ok := NormalizeStatusInput(status); ok && (code == StatusOccupied || code == "OD") {
		return true
	}
	if roomStatus != nil && strings.EqualFold(strings.TrimSpace(roomStatus.Code), "OC") {
		return true
	}
	return false
}

// IsMaintenanceStatus reports whether a room unit is under maintenance / out of order / out of service.
func IsMaintenanceStatus(status string, roomStatus *RoomStatus) bool {
	if code, ok := NormalizeStatusInput(status); ok && (code == StatusMaintenance || code == "OOS") {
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
	if code, ok := NormalizeStatusInput(status); ok && code == StatusVacantClean {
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
	if IsDirtyStatus(status, nil) {
		return "Dirty"
	}
	if IsOccupiedStatus(status, nil) {
		return "Occupied"
	}
	if IsMaintenanceStatus(status, nil) {
		return "Maintenance"
	}
	return "Vacant Clean"
}

// CanonicalStatusAndCode maps supported status inputs to (dbStatus, roomStatusCode, ok).
func CanonicalStatusAndCode(status string) (dbStatus string, masterCode string, ok bool) {
	code, ok := NormalizeStatusInput(status)
	if !ok {
		return "", "", false
	}
	dbStatus = code
	if code != StatusReserved {
		masterCode = code
	}
	return dbStatus, masterCode, ok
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
