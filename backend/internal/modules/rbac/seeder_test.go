package rbac

import (
	"citramascoweb-backend/internal/testutil"
	"database/sql/driver"
	"testing"
)

func TestBuildDefaultPermissionsAndSeeder(t *testing.T) {
	perms := BuildDefaultPermissions()
	wantTotal := len(DefaultModules) * len(DefaultPermissionActions)
	if len(perms) != wantTotal {
		t.Fatalf("expected %d default permissions (%d modules x %d actions), got %d",
			wantTotal, len(DefaultModules), len(DefaultPermissionActions), len(perms))
	}

	seen := make(map[string]bool, len(perms))
	byModule := make(map[string]map[string]bool)
	for _, p := range perms {
		if seen[p.Name] {
			t.Fatalf("duplicate permission name: %s", p.Name)
		}
		seen[p.Name] = true
		if byModule[p.Module] == nil {
			byModule[p.Module] = make(map[string]bool)
		}
		byModule[p.Module][p.Name] = true
	}

	for _, mod := range DefaultModules {
		for _, act := range []string{"view", "create", "read", "update", "delete"} {
			want := mod.Key + "." + act
			if !byModule[mod.Key][want] {
				t.Errorf("missing permission %s for module %s", want, mod.Key)
			}
		}
	}

	// Verify SeedDefaultRoles runs cleanly against stub DB
	db, state, err := testutil.NewStubDB()
	if err != nil {
		t.Fatalf("NewStubDB: %v", err)
	}
	state.SetResult([]string{"count"}, [][]driver.Value{{int64(0)}})
	SeedDefaultRoles(db)
}
