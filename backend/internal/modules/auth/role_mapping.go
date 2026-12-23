package auth

import "strings"

// cleanStr lowercases s and strips spaces, hyphens, underscores, and dots for fuzzy matching.
func cleanStr(s string) string {
	s = strings.ToLower(s)
	s = strings.ReplaceAll(s, " ", "")
	s = strings.ReplaceAll(s, "-", "")
	s = strings.ReplaceAll(s, "_", "")
	s = strings.ReplaceAll(s, ".", "")
	return s
}

// mapDepartmentAndPositionToRole maps an ExternalUser's HRIS role, username, department,
// and position names to a Citramasco RBAC role slug, defaulting to "reception".
func mapDepartmentAndPositionToRole(user *ExternalUser) string {
	roleClean := cleanStr(user.Role)
	usernameClean := cleanStr(user.Username)

	deptClean := ""
	posClean := ""
	if user.Employee != nil {
		if user.Employee.Department != nil {
			deptClean = cleanStr(user.Employee.Department.Name)
		}
		if user.Employee.Position != nil {
			posClean = cleanStr(user.Employee.Position.Name)
		}
	}

	if strings.Contains(roleClean, "admin") || strings.Contains(roleClean, "owner") || strings.Contains(usernameClean, "admin") || strings.Contains(posClean, "admin") {
		return "admin"
	}
	if strings.Contains(posClean, "generalmanager") || strings.Contains(posClean, "hotelmanager") || strings.Contains(posClean, "director") || strings.Contains(posClean, "direktur") {
		return "manager"
	}
	if strings.Contains(posClean, "housekeep") || strings.Contains(deptClean, "housekeep") || strings.Contains(posClean, "roomattendant") || strings.Contains(posClean, "cleaner") || strings.Contains(posClean, "cleaning") || strings.Contains(deptClean, "cleaning") || strings.Contains(deptClean, "hk") {
		return "housekeeping"
	}
	if strings.Contains(posClean, "reception") || strings.Contains(posClean, "frontdesk") || strings.Contains(posClean, "frontoffice") || strings.Contains(posClean, "fo") || strings.Contains(posClean, "guestservice") || strings.Contains(deptClean, "front") || strings.Contains(deptClean, "reception") {
		return "reception"
	}
	if strings.Contains(posClean, "finance") || strings.Contains(posClean, "account") || strings.Contains(posClean, "kasir") || strings.Contains(posClean, "cashier") || strings.Contains(deptClean, "finance") || strings.Contains(deptClean, "accounting") || strings.Contains(deptClean, "keuangan") {
		return "finance"
	}
	if strings.Contains(posClean, "purchas") || strings.Contains(posClean, "gudang") || strings.Contains(posClean, "inventory") || strings.Contains(posClean, "storekeeper") || strings.Contains(posClean, "warehouse") || strings.Contains(posClean, "logistik") || strings.Contains(deptClean, "purchas") || strings.Contains(deptClean, "gudang") || strings.Contains(deptClean, "inventory") {
		return "inventory"
	}
	if strings.Contains(roleClean, "manager") || strings.Contains(posClean, "manager") || strings.Contains(posClean, "supervisor") || strings.Contains(posClean, "spv") {
		return "manager"
	}
	return "reception"
}
