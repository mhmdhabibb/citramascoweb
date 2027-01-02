package rbac

import (
	"fmt"
	"log"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type defaultModuleDef struct {
	Key   string
	Label string
}

// DefaultPermissionActions lists the 5 standard permission actions seeded for every module.
var DefaultPermissionActions = []struct {
	Action string
	Verb   string
}{
	{Action: "view", Verb: "View"},
	{Action: "create", Verb: "Create"},
	{Action: "read", Verb: "Read"},
	{Action: "update", Verb: "Update"},
	{Action: "delete", Verb: "Delete"},
}

// DefaultModules lists every backend module that receives default view/create/read/update/delete permissions.
var DefaultModules = []defaultModuleDef{
	{Key: "dashboard", Label: "dashboard"},
	{Key: "rooms", Label: "rooms"},
	{Key: "room_categories", Label: "room categories"},
	{Key: "room_types", Label: "room types"},
	{Key: "floors", Label: "floors"},
	{Key: "room_rates", Label: "room rates"},
	{Key: "room_units", Label: "room units"},
	{Key: "reservations", Label: "reservations"},
	{Key: "guests", Label: "guests"},
	{Key: "members", Label: "members"},
	{Key: "reviews", Label: "reviews"},
	{Key: "facilities", Label: "facilities"},
	{Key: "channels", Label: "channels"},
	{Key: "offers", Label: "offers"},
	{Key: "payments", Label: "payments"},
	{Key: "payment_methods", Label: "payment methods"},
	{Key: "finance", Label: "finance"},
	{Key: "inventory", Label: "inventory"},
	{Key: "housekeeping", Label: "housekeeping"},
	{Key: "lost_and_found", Label: "lost & found"},
	{Key: "service_requests", Label: "service requests"},
	{Key: "sla", Label: "SLA"},
	{Key: "smartlock", Label: "smartlock"},
	{Key: "pricing", Label: "pricing"},
	{Key: "notifications", Label: "notifications"},
	{Key: "monitoring", Label: "monitoring"},
	{Key: "audit", Label: "audit logs"},
	{Key: "uploads", Label: "uploads"},
	{Key: "auth", Label: "auth"},
	{Key: "rbac", Label: "RBAC"},
	{Key: "approval", Label: "approval workflows"},
	{Key: "product_categories", Label: "product categories"},
	{Key: "product_units", Label: "product units"},
	{Key: "products", Label: "products"},
	{Key: "warehouses", Label: "warehouses"},
	{Key: "warehouse_transfers", Label: "warehouse transfers"},
	{Key: "purchase_requests", Label: "purchase requests"},
	{Key: "purchase_orders", Label: "purchase orders"},
	{Key: "purchase_invoices", Label: "purchase invoices"},
}

// BuildDefaultPermissions returns view/create/read/update/delete Permission records for every module.
func BuildDefaultPermissions() []Permission {
	perms := make([]Permission, 0, len(DefaultModules)*len(DefaultPermissionActions))
	for _, mod := range DefaultModules {
		for _, act := range DefaultPermissionActions {
			name := fmt.Sprintf("%s.%s", mod.Key, act.Action)
			desc := fmt.Sprintf("%s %s", act.Verb, mod.Label)
			perms = append(perms, Permission{
				Name:        name,
				Module:      mod.Key,
				Description: strPtr(desc),
			})
		}
	}
	return perms
}

func expandModuleActions(modules []string, actions ...string) []string {
	var out []string
	for _, m := range modules {
		for _, a := range actions {
			out = append(out, fmt.Sprintf("%s.%s", m, a))
		}
	}
	return out
}

func SeedDefaultRoles(db *gorm.DB) {
	if db == nil {
		return
	}

	// 1. Seed Roles
	roles := []Role{
		{
			Name:        "Administrator",
			Slug:        "admin",
			Description: strPtr("Full system access and configurations"),
		},
		{
			Name:        "Hotel Manager",
			Slug:        "manager",
			Description: strPtr("Management, reports, and approvals"),
		},
		{
			Name:        "Receptionist",
			Slug:        "reception",
			Description: strPtr("Front desk, check-in, check-out, and guest bookings"),
		},
		{
			Name:        "Finance",
			Slug:        "finance",
			Description: strPtr("Billing, transactions, deposits, and financial reports"),
		},
		{
			Name:        "Housekeeping",
			Slug:        "housekeeping",
			Description: strPtr("Room cleaning, maintenance status, and service requests"),
		},
		{
			Name:        "Inventory",
			Slug:        "inventory",
			Description: strPtr("Item stock, transactions, and inventory takes"),
		},
	}

	roleMap := make(map[string]*Role)
	now := time.Now()
	for _, r := range roles {
		var existing Role
		if err := db.Where("slug = ?", r.Slug).First(&existing).Error; err != nil {
			if err == gorm.ErrRecordNotFound {
				r.Id = uuid.New().String()
				r.CreatedAt = now
				r.UpdatedAt = now
				if err := db.Create(&r).Error; err != nil {
					log.Printf("Failed to seed role %s: %v", r.Slug, err)
				} else {
					copyRole := r
					roleMap[r.Slug] = &copyRole
				}
			}
		} else {
			copyExisting := existing
			roleMap[r.Slug] = &copyExisting
		}
	}

	// 2. Seed Default Permissions (view, create, read, update, delete) for ALL modules
	defaultPermissions := BuildDefaultPermissions()

	var allPermIds []string
	permIdByName := make(map[string]string, len(defaultPermissions))

	for _, p := range defaultPermissions {
		var existing Permission
		if err := db.Where("name = ?", p.Name).First(&existing).Error; err != nil {
			if err == gorm.ErrRecordNotFound {
				p.Id = uuid.New().String()
				p.CreatedAt = now
				p.UpdatedAt = now
				if err := db.Create(&p).Error; err == nil {
					allPermIds = append(allPermIds, p.Id)
					permIdByName[p.Name] = p.Id
				}
			}
		} else {
			allPermIds = append(allPermIds, existing.Id)
			permIdByName[p.Name] = existing.Id
		}
	}

	// 3. Link Permissions to Roles (default mapping)
	// Admin gets ALL permissions (ensure newly seeded permissions are attached idempotently).
	if adminRole, ok := roleMap["admin"]; ok {
		ensureRolePermissions(db, adminRole.Id, allPermIds)
	}

	// Manager gets all modules except RBAC & monitoring delete/manage mutations
	if managerRole, ok := roleMap["manager"]; ok {
		var managerPerms []string
		for _, p := range defaultPermissions {
			if p.Module == "rbac" && (p.Name == "rbac.create" || p.Name == "rbac.update" || p.Name == "rbac.delete") {
				continue
			}
			if id, ok := permIdByName[p.Name]; ok {
				managerPerms = append(managerPerms, id)
			}
		}
		syncRolePermissionsIfEmpty(db, managerRole.Id, managerPerms)
	}

	// Receptionist
	if recRole, ok := roleMap["reception"]; ok {
		recNames := append(
			expandModuleActions([]string{"dashboard", "rooms", "room_categories", "room_types", "floors", "room_rates", "room_units", "facilities", "channels", "offers", "payment_methods", "pricing"}, "view", "read"),
			expandModuleActions([]string{"reservations", "guests", "members", "lost_and_found", "service_requests"}, "view", "create", "read", "update")...,
		)
		recNames = append(recNames, expandModuleActions([]string{"payments", "housekeeping", "smartlock"}, "view", "create", "read")...)
		recNames = append(recNames, expandModuleActions([]string{"reviews", "notifications"}, "view", "read")...)
		syncRolePermissionsIfEmpty(db, recRole.Id, pickPermissionIds(permIdByName, recNames))
	}

	// Finance
	if finRole, ok := roleMap["finance"]; ok {
		finNames := append(
			expandModuleActions([]string{"finance", "payments", "payment_methods", "purchase_orders", "purchase_invoices"}, "view", "create", "read", "update"),
			expandModuleActions([]string{"dashboard", "reservations", "offers", "pricing", "audit", "purchase_requests"}, "view", "read")...,
		)
		syncRolePermissionsIfEmpty(db, finRole.Id, pickPermissionIds(permIdByName, finNames))
	}

	// Housekeeping
	if hkRole, ok := roleMap["housekeeping"]; ok {
		hkNames := append(
			expandModuleActions([]string{"housekeeping"}, "view", "create", "read", "update"),
			expandModuleActions([]string{"lost_and_found", "service_requests"}, "view", "create", "read")...,
		)
		hkNames = append(hkNames, expandModuleActions([]string{"dashboard", "rooms", "room_units", "floors", "inventory", "notifications"}, "view", "read")...)
		syncRolePermissionsIfEmpty(db, hkRole.Id, pickPermissionIds(permIdByName, hkNames))
	}

	// Inventory
	if invRole, ok := roleMap["inventory"]; ok {
		invNames := append(
			expandModuleActions([]string{"inventory", "product_categories", "product_units", "products", "warehouses", "warehouse_transfers", "purchase_requests"}, "view", "create", "read", "update"),
			expandModuleActions([]string{"dashboard", "housekeeping", "notifications", "purchase_orders", "purchase_invoices"}, "view", "read")...,
		)
		syncRolePermissionsIfEmpty(db, invRole.Id, pickPermissionIds(permIdByName, invNames))
	}
}

func pickPermissionIds(byName map[string]string, names []string) []string {
	seen := make(map[string]bool, len(names))
	ids := make([]string, 0, len(names))
	for _, name := range names {
		if seen[name] {
			continue
		}
		if id, ok := byName[name]; ok {
			seen[name] = true
			ids = append(ids, id)
		}
	}
	return ids
}

func ensureRolePermissions(db *gorm.DB, roleId string, permissionIds []string) {
	if len(permissionIds) == 0 {
		return
	}
	items := make([]RolePermission, 0, len(permissionIds))
	for _, pid := range permissionIds {
		items = append(items, RolePermission{
			RoleId:       roleId,
			PermissionId: pid,
		})
	}
	db.Clauses(clause.OnConflict{DoNothing: true}).Create(&items)
}

func syncRolePermissionsIfEmpty(db *gorm.DB, roleId string, permissionIds []string) {
	var count int64
	db.Model(&RolePermission{}).Where("role_id = ?", roleId).Count(&count)
	if count == 0 && len(permissionIds) > 0 {
		ensureRolePermissions(db, roleId, permissionIds)
	}
}

func strPtr(s string) *string {
	return &s
}
