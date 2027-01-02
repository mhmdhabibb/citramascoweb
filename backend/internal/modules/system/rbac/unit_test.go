package rbac

import (
	"bytes"
	"citramascoweb-backend/internal/dto"
	"citramascoweb-backend/internal/testutil"
	"database/sql/driver"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

// mockRbacRepo implements RbacRepository for service unit tests.
type mockRbacRepo struct {
	findAllRolesFn          func() ([]Role, error)
	findRoleByIdFn          func(id string) (*Role, error)
	findRoleBySlugFn        func(slug string) (*Role, error)
	createRoleFn            func(role *Role) error
	updateRoleFn            func(id string, role *Role) error
	deleteRoleFn            func(id string) error
	syncRolePermissionsFn   func(roleId string, permissionIds []string) error
	findAllPermissionsFn    func(module string) ([]Permission, error)
	findPermissionByIdFn    func(id string) (*Permission, error)
	createPermissionFn      func(permission *Permission) error
	updatePermissionFn      func(id string, permission *Permission) error
	deletePermissionFn      func(id string) error
	getDistinctModulesFn    func() ([]string, error)
	findUserRolesByUserIdFn func(userId string) ([]UserRole, error)
	findUsersByRoleIdFn     func(roleId string) ([]UserRole, error)
	assignUserRoleFn        func(userRole *UserRole) error
	revokeUserRoleFn        func(userId, roleId string) error
	getUserPermissionsFn    func(userId string) ([]Permission, error)
}

func (m *mockRbacRepo) FindAllRoles() ([]Role, error)               { return m.findAllRolesFn() }
func (m *mockRbacRepo) FindRoleById(id string) (*Role, error)       { return m.findRoleByIdFn(id) }
func (m *mockRbacRepo) FindRoleBySlug(slug string) (*Role, error)   { return m.findRoleBySlugFn(slug) }
func (m *mockRbacRepo) CreateRole(role *Role) error                 { return m.createRoleFn(role) }
func (m *mockRbacRepo) UpdateRole(id string, role *Role) error      { return m.updateRoleFn(id, role) }
func (m *mockRbacRepo) DeleteRole(id string) error                  { return m.deleteRoleFn(id) }
func (m *mockRbacRepo) SyncRolePermissions(id string, p []string) error {
	return m.syncRolePermissionsFn(id, p)
}
func (m *mockRbacRepo) FindAllPermissions(mod string) ([]Permission, error) {
	return m.findAllPermissionsFn(mod)
}
func (m *mockRbacRepo) FindPermissionById(id string) (*Permission, error) {
	return m.findPermissionByIdFn(id)
}
func (m *mockRbacRepo) CreatePermission(p *Permission) error          { return m.createPermissionFn(p) }
func (m *mockRbacRepo) UpdatePermission(id string, p *Permission) error { return m.updatePermissionFn(id, p) }
func (m *mockRbacRepo) DeletePermission(id string) error              { return m.deletePermissionFn(id) }
func (m *mockRbacRepo) GetDistinctModules() ([]string, error)         { return m.getDistinctModulesFn() }
func (m *mockRbacRepo) FindUserRolesByUserId(uid string) ([]UserRole, error) {
	return m.findUserRolesByUserIdFn(uid)
}
func (m *mockRbacRepo) FindUsersByRoleId(rid string) ([]UserRole, error) {
	return m.findUsersByRoleIdFn(rid)
}
func (m *mockRbacRepo) AssignUserRole(ur *UserRole) error      { return m.assignUserRoleFn(ur) }
func (m *mockRbacRepo) RevokeUserRole(uid, rid string) error   { return m.revokeUserRoleFn(uid, rid) }
func (m *mockRbacRepo) GetUserPermissions(uid string) ([]Permission, error) {
	return m.getUserPermissionsFn(uid)
}

func TestRbacService_Roles(t *testing.T) {
	t.Run("GetAllRoles", func(t *testing.T) {
		svc := NewRbacService(&mockRbacRepo{
			findAllRolesFn: func() ([]Role, error) { return []Role{{Id: "1", Slug: "admin"}}, nil },
		})
		roles, err := svc.GetAllRoles()
		if err != nil || len(roles) != 1 {
			t.Fatalf("unexpected result: %v %v", roles, err)
		}
	})

	t.Run("GetRoleById found and not found", func(t *testing.T) {
		svc := NewRbacService(&mockRbacRepo{
			findRoleByIdFn: func(id string) (*Role, error) {
				if id == "1" {
					return &Role{Id: "1"}, nil
				}
				return nil, nil
			},
		})
		if _, err := svc.GetRoleById("1"); err != nil {
			t.Fatalf("unexpected err: %v", err)
		}
		if _, err := svc.GetRoleById("missing"); err == nil {
			t.Fatal("expected not found error")
		}
	})

	t.Run("CreateRole success and duplicate slug", func(t *testing.T) {
		synced := false
		svc := NewRbacService(&mockRbacRepo{
			findRoleBySlugFn: func(slug string) (*Role, error) {
				if slug == "dup" {
					return &Role{Id: "x", Slug: "dup"}, nil
				}
				return nil, nil
			},
			createRoleFn:          func(r *Role) error { return nil },
			syncRolePermissionsFn: func(roleId string, pids []string) error { synced = true; return nil },
			findRoleByIdFn:        func(id string) (*Role, error) { return &Role{Id: id, Slug: "new"}, nil },
		})
		if _, err := svc.CreateRole(&dto.CreateRoleRequest{Name: "Dup", Slug: "dup"}); err == nil {
			t.Fatal("expected duplicate slug error")
		}
		r, err := svc.CreateRole(&dto.CreateRoleRequest{Name: " New ", Slug: " NEW ", PermissionIds: []string{"p1"}})
		if err != nil || r == nil || !synced {
			t.Fatalf("unexpected create result: %v %v synced=%v", r, err, synced)
		}
	})

	t.Run("UpdateRole success, not found, duplicate slug", func(t *testing.T) {
		svc := NewRbacService(&mockRbacRepo{
			findRoleByIdFn: func(id string) (*Role, error) {
				if id == "1" {
					return &Role{Id: "1", Slug: "old"}, nil
				}
				return nil, nil
			},
			findRoleBySlugFn: func(slug string) (*Role, error) {
				if slug == "taken" {
					return &Role{Id: "2", Slug: "taken"}, nil
				}
				return nil, nil
			},
			updateRoleFn:          func(id string, r *Role) error { return nil },
			syncRolePermissionsFn: func(id string, pids []string) error { return nil },
		})
		if _, err := svc.UpdateRole("missing", &dto.UpdateRoleRequest{}); err == nil {
			t.Fatal("expected not found")
		}
		if _, err := svc.UpdateRole("1", &dto.UpdateRoleRequest{Slug: "taken"}); err == nil {
			t.Fatal("expected duplicate slug error")
		}
		if _, err := svc.UpdateRole("1", &dto.UpdateRoleRequest{Name: "Updated", Slug: "new", PermissionIds: []string{"p1"}}); err != nil {
			t.Fatalf("unexpected err: %v", err)
		}
	})

	t.Run("DeleteRole and SyncRolePermissions", func(t *testing.T) {
		svc := NewRbacService(&mockRbacRepo{
			findRoleByIdFn: func(id string) (*Role, error) {
				if id == "1" {
					return &Role{Id: "1"}, nil
				}
				return nil, nil
			},
			deleteRoleFn:          func(id string) error { return nil },
			syncRolePermissionsFn: func(id string, pids []string) error { return nil },
		})
		if err := svc.DeleteRole("missing"); err == nil {
			t.Fatal("expected error for missing role")
		}
		if err := svc.DeleteRole("1"); err != nil {
			t.Fatalf("unexpected err: %v", err)
		}
		if err := svc.SyncRolePermissions("missing", &dto.SyncRolePermissionsRequest{}); err == nil {
			t.Fatal("expected error for missing role")
		}
		if err := svc.SyncRolePermissions("1", &dto.SyncRolePermissionsRequest{PermissionIds: []string{"p1"}}); err != nil {
			t.Fatalf("unexpected err: %v", err)
		}
	})
}

func TestRbacService_PermissionsAndUserRoles(t *testing.T) {
	svc := NewRbacService(&mockRbacRepo{
		findAllPermissionsFn: func(mod string) ([]Permission, error) { return []Permission{{Id: "p1", Module: mod}}, nil },
		findPermissionByIdFn: func(id string) (*Permission, error) {
			if id == "p1" {
				return &Permission{Id: "p1"}, nil
			}
			return nil, nil
		},
		createPermissionFn:      func(p *Permission) error { return nil },
		updatePermissionFn:      func(id string, p *Permission) error { return nil },
		deletePermissionFn:      func(id string) error { return nil },
		getDistinctModulesFn:    func() ([]string, error) { return []string{"guest"}, nil },
		findUserRolesByUserIdFn: func(uid string) ([]UserRole, error) { return []UserRole{{UserId: uid}}, nil },
		findUsersByRoleIdFn:     func(rid string) ([]UserRole, error) { return []UserRole{{RoleId: rid}}, nil },
		findRoleByIdFn: func(id string) (*Role, error) {
			if id == "r1" {
				return &Role{Id: "r1"}, nil
			}
			return nil, nil
		},
		assignUserRoleFn:     func(ur *UserRole) error { return nil },
		revokeUserRoleFn:     func(uid, rid string) error { return nil },
		getUserPermissionsFn: func(uid string) ([]Permission, error) { return []Permission{{Id: "p1"}}, nil },
	})

	if perms, err := svc.GetAllPermissions("guest"); err != nil || len(perms) != 1 {
		t.Fatalf("GetAllPermissions failed: %v %v", perms, err)
	}
	if _, err := svc.GetPermissionById("missing"); err == nil {
		t.Fatal("expected not found")
	}
	if _, err := svc.GetPermissionById("p1"); err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if p, err := svc.CreatePermission(&dto.CreatePermissionRequest{Name: " guest.read ", Module: " GUEST "}); err != nil || p.Module != "guest" {
		t.Fatalf("CreatePermission failed: %v %v", p, err)
	}
	if _, err := svc.UpdatePermission("missing", &dto.UpdatePermissionRequest{}); err == nil {
		t.Fatal("expected not found")
	}
	if _, err := svc.UpdatePermission("p1", &dto.UpdatePermissionRequest{Name: "n", Module: "m"}); err != nil {
		t.Fatalf("UpdatePermission failed: %v", err)
	}
	if err := svc.DeletePermission("missing"); err == nil {
		t.Fatal("expected not found")
	}
	if err := svc.DeletePermission("p1"); err != nil {
		t.Fatalf("DeletePermission failed: %v", err)
	}
	if mods, err := svc.GetModules(); err != nil || len(mods) != 1 {
		t.Fatalf("GetModules failed: %v %v", mods, err)
	}
	if urs, err := svc.GetUserRoles("u1"); err != nil || len(urs) != 1 {
		t.Fatalf("GetUserRoles failed: %v %v", urs, err)
	}
	if urs, err := svc.GetUsersByRole("r1"); err != nil || len(urs) != 1 {
		t.Fatalf("GetUsersByRole failed: %v %v", urs, err)
	}
	if err := svc.AssignUserRole(&dto.AssignUserRoleRequest{UserId: "u1", RoleId: "missing"}, "admin"); err == nil {
		t.Fatal("expected role not found")
	}
	customAssigner := "override"
	if err := svc.AssignUserRole(&dto.AssignUserRoleRequest{UserId: "u1", RoleId: "r1", AssignedBy: &customAssigner}, "admin"); err != nil {
		t.Fatalf("AssignUserRole failed: %v", err)
	}
	if err := svc.RevokeUserRole(&dto.RevokeUserRoleRequest{UserId: "u1", RoleId: "r1"}); err != nil {
		t.Fatalf("RevokeUserRole failed: %v", err)
	}
	if perms, err := svc.GetUserPermissions("u1"); err != nil || len(perms) != 1 {
		t.Fatalf("GetUserPermissions failed: %v %v", perms, err)
	}
}

func TestRbacHandler_AllEndpoints(t *testing.T) {
	gin.SetMode(gin.TestMode)
	repo := &mockRbacRepo{
		findAllRolesFn:          func() ([]Role, error) { return []Role{{Id: "r1"}}, nil },
		findRoleByIdFn:          func(id string) (*Role, error) { if id == "r1" { return &Role{Id: "r1"}, nil }; return nil, nil },
		findRoleBySlugFn:        func(slug string) (*Role, error) { return nil, nil },
		createRoleFn:            func(r *Role) error { return nil },
		updateRoleFn:            func(id string, r *Role) error { return nil },
		deleteRoleFn:            func(id string) error { return nil },
		syncRolePermissionsFn:   func(id string, pids []string) error { return nil },
		findAllPermissionsFn:    func(mod string) ([]Permission, error) { return []Permission{{Id: "p1"}}, nil },
		findPermissionByIdFn:    func(id string) (*Permission, error) { if id == "p1" { return &Permission{Id: "p1"}, nil }; return nil, nil },
		createPermissionFn:      func(p *Permission) error { return nil },
		updatePermissionFn:      func(id string, p *Permission) error { return nil },
		deletePermissionFn:      func(id string) error { return nil },
		getDistinctModulesFn:    func() ([]string, error) { return []string{"rbac"}, nil },
		findUserRolesByUserIdFn: func(uid string) ([]UserRole, error) { return []UserRole{}, nil },
		findUsersByRoleIdFn:     func(rid string) ([]UserRole, error) { return []UserRole{}, nil },
		assignUserRoleFn:        func(ur *UserRole) error { return nil },
		revokeUserRoleFn:        func(uid, rid string) error { return nil },
		getUserPermissionsFn:    func(uid string) ([]Permission, error) { return []Permission{}, nil },
	}
	h := NewRbacHandler(NewRbacService(repo))
	r := gin.New()
	r.GET("/roles", h.GetAllRoles)
	r.GET("/roles/:id", h.GetRoleById)
	r.POST("/roles", h.CreateRole)
	r.PUT("/roles/:id", h.UpdateRole)
	r.DELETE("/roles/:id", h.DeleteRole)
	r.POST("/roles/:id/permissions", h.SyncRolePermissions)
	r.GET("/permissions", h.GetAllPermissions)
	r.GET("/permissions/:id", h.GetPermissionById)
	r.POST("/permissions", h.CreatePermission)
	r.PUT("/permissions/:id", h.UpdatePermission)
	r.DELETE("/permissions/:id", h.DeletePermission)
	r.GET("/modules", h.GetModules)
	r.GET("/users/:userId/roles", h.GetUserRoles)
	r.GET("/role-users/:roleId", h.GetUsersByRole)
	r.POST("/user-roles", func(c *gin.Context) { c.Set("user_id", "admin"); h.AssignUserRole(c) })
	r.DELETE("/users/:userId/roles/:roleId", h.RevokeUserRole)
	r.GET("/users/:userId/permissions", h.GetUserPermissions)

	reqs := []struct {
		method, path, body string
		want               int
	}{
		{http.MethodGet, "/roles", "", http.StatusOK},
		{http.MethodGet, "/roles/r1", "", http.StatusOK},
		{http.MethodGet, "/roles/nope", "", http.StatusNotFound},
		{http.MethodPost, "/roles", `{"name":"Admin","slug":"admin"}`, http.StatusCreated},
		{http.MethodPost, "/roles", `{`, http.StatusBadRequest},
		{http.MethodPut, "/roles/r1", `{"name":"Admin2"}`, http.StatusOK},
		{http.MethodPut, "/roles/nope", `{"name":"Admin2"}`, http.StatusBadRequest},
		{http.MethodDelete, "/roles/r1", "", http.StatusOK},
		{http.MethodDelete, "/roles/nope", "", http.StatusBadRequest},
		{http.MethodPost, "/roles/r1/permissions", `{"permission_ids":["p1"]}`, http.StatusOK},
		{http.MethodPost, "/roles/r1/permissions", `{`, http.StatusBadRequest},
		{http.MethodGet, "/permissions?module=rbac", "", http.StatusOK},
		{http.MethodGet, "/permissions/p1", "", http.StatusOK},
		{http.MethodGet, "/permissions/nope", "", http.StatusNotFound},
		{http.MethodPost, "/permissions", `{"name":"p.read","module":"rbac"}`, http.StatusCreated},
		{http.MethodPost, "/permissions", `{`, http.StatusBadRequest},
		{http.MethodPut, "/permissions/p1", `{"name":"p.write","module":"rbac"}`, http.StatusOK},
		{http.MethodPut, "/permissions/nope", `{"name":"p.write","module":"rbac"}`, http.StatusBadRequest},
		{http.MethodDelete, "/permissions/p1", "", http.StatusOK},
		{http.MethodDelete, "/permissions/nope", "", http.StatusBadRequest},
		{http.MethodGet, "/modules", "", http.StatusOK},
		{http.MethodGet, "/users/u1/roles", "", http.StatusOK},
		{http.MethodGet, "/role-users/r1", "", http.StatusOK},
		{http.MethodPost, "/user-roles", `{"user_id":"u1","role_id":"r1"}`, http.StatusOK},
		{http.MethodPost, "/user-roles", `{`, http.StatusBadRequest},
		{http.MethodDelete, "/users/u1/roles/r1", "", http.StatusOK},
		{http.MethodGet, "/users/u1/permissions", "", http.StatusOK},
	}

	for _, tc := range reqs {
		w := httptest.NewRecorder()
		req := httptest.NewRequest(tc.method, tc.path, bytes.NewBufferString(tc.body))
		if tc.body != "" {
			req.Header.Set("Content-Type", "application/json")
		}
		r.ServeHTTP(w, req)
		if w.Code != tc.want {
			t.Errorf("%s %s: got %d, want %d (%s)", tc.method, tc.path, w.Code, tc.want, w.Body.String())
		}
	}

	// Verify 500 path on error
	errRepo := &mockRbacRepo{
		findAllRolesFn:          func() ([]Role, error) { return nil, errors.New("db fail") },
		findAllPermissionsFn:    func(string) ([]Permission, error) { return nil, errors.New("db fail") },
		getDistinctModulesFn:    func() ([]string, error) { return nil, errors.New("db fail") },
		findUserRolesByUserIdFn: func(string) ([]UserRole, error) { return nil, errors.New("db fail") },
		findUsersByRoleIdFn:     func(string) ([]UserRole, error) { return nil, errors.New("db fail") },
		getUserPermissionsFn:    func(string) ([]Permission, error) { return nil, errors.New("db fail") },
	}
	eh := NewRbacHandler(NewRbacService(errRepo))
	er := gin.New()
	er.GET("/roles", eh.GetAllRoles)
	er.GET("/permissions", eh.GetAllPermissions)
	er.GET("/modules", eh.GetModules)
	er.GET("/users/:userId/roles", eh.GetUserRoles)
	er.GET("/roles/:roleId/users", eh.GetUsersByRole)
	er.GET("/users/:userId/permissions", eh.GetUserPermissions)
	for _, p := range []string{"/roles", "/permissions", "/modules", "/users/u1/roles", "/roles/r1/users", "/users/u1/permissions"} {
		w := httptest.NewRecorder()
		er.ServeHTTP(w, httptest.NewRequest(http.MethodGet, p, nil))
		if w.Code != http.StatusInternalServerError {
			t.Errorf("GET %s expected 500, got %d", p, w.Code)
		}
	}
	_ = json.Marshal
}

func TestRbacRepository(t *testing.T) {
	db, state, err := testutil.NewStubDB()
	if err != nil {
		t.Fatal(err)
	}
	repo := NewRbacRepository(db)
	desc := "desc"

	// Roles
	state.QueueResult([]string{"id", "name", "slug"}, [][]driver.Value{{"r1", "Admin", "admin"}})
	if roles, err := repo.FindAllRoles(); err != nil || len(roles) != 1 {
		t.Fatalf("FindAllRoles: %v %v", roles, err)
	}
	state.QueueResult([]string{"id", "name", "slug"}, nil)
	if role, err := repo.FindRoleById("missing"); err != nil || role != nil {
		t.Fatalf("FindRoleById missing: %v %v", role, err)
	}
	state.QueueResult([]string{"id", "name", "slug"}, [][]driver.Value{{"r1", "Admin", "admin"}})
	if role, err := repo.FindRoleBySlug("admin"); err != nil || role == nil {
		t.Fatalf("FindRoleBySlug: %v %v", role, err)
	}
	if err := repo.CreateRole(&Role{Id: "r1", Name: "Admin", Slug: "admin"}); err != nil {
		t.Fatalf("CreateRole: %v", err)
	}
	if err := repo.UpdateRole("r1", &Role{Name: "A2", Slug: "a2", Description: &desc}); err != nil {
		t.Fatalf("UpdateRole: %v", err)
	}
	if err := repo.DeleteRole("r1"); err != nil {
		t.Fatalf("DeleteRole: %v", err)
	}
	if err := repo.SyncRolePermissions("r1", []string{"p1", "p2"}); err != nil {
		t.Fatalf("SyncRolePermissions: %v", err)
	}
	if err := repo.SyncRolePermissions("r1", nil); err != nil {
		t.Fatalf("SyncRolePermissions empty: %v", err)
	}

	// Permissions
	state.QueueResult([]string{"id", "name", "module"}, [][]driver.Value{{"p1", "r", "rbac"}})
	if perms, err := repo.FindAllPermissions("rbac"); err != nil || len(perms) != 1 {
		t.Fatalf("FindAllPermissions: %v %v", perms, err)
	}
	state.QueueResult([]string{"id", "name", "module"}, nil)
	if p, err := repo.FindPermissionById("missing"); err != nil || p != nil {
		t.Fatalf("FindPermissionById missing: %v %v", p, err)
	}
	if err := repo.CreatePermission(&Permission{Id: "p1", Name: "r", Module: "rbac"}); err != nil {
		t.Fatalf("CreatePermission: %v", err)
	}
	if err := repo.UpdatePermission("p1", &Permission{Name: "w", Module: "rbac", Description: &desc}); err != nil {
		t.Fatalf("UpdatePermission: %v", err)
	}
	if err := repo.DeletePermission("p1"); err != nil {
		t.Fatalf("DeletePermission: %v", err)
	}
	state.QueueResult([]string{"module"}, [][]driver.Value{{"guest"}, {"rbac"}})
	if mods, err := repo.GetDistinctModules(); err != nil || len(mods) != 2 {
		t.Fatalf("GetDistinctModules: %v %v", mods, err)
	}

	// User Roles
	state.QueueResult([]string{"user_id", "role_id", "assigned_at"}, [][]driver.Value{{"u1", "r1", time.Now()}})
	if urs, err := repo.FindUserRolesByUserId("u1"); err != nil || len(urs) != 1 {
		t.Fatalf("FindUserRolesByUserId: %v %v", urs, err)
	}
	state.QueueResult([]string{"user_id", "role_id", "assigned_at"}, [][]driver.Value{{"u1", "r1", time.Now()}})
	if urs, err := repo.FindUsersByRoleId("r1"); err != nil || len(urs) != 1 {
		t.Fatalf("FindUsersByRoleId: %v %v", urs, err)
	}
	// AssignUserRole update existing
	state.QueueResult([]string{"user_id", "role_id", "assigned_at"}, [][]driver.Value{{"u1", "r1", time.Now()}})
	if err := repo.AssignUserRole(&UserRole{UserId: "u1", RoleId: "r1", AssignedAt: time.Now()}); err != nil {
		t.Fatalf("AssignUserRole update: %v", err)
	}
	// AssignUserRole insert new
	state.QueueResult([]string{"user_id", "role_id"}, nil)
	if err := repo.AssignUserRole(&UserRole{UserId: "u2", RoleId: "r1", AssignedAt: time.Now()}); err != nil {
		t.Fatalf("AssignUserRole create: %v", err)
	}
	if err := repo.RevokeUserRole("u1", "r1"); err != nil {
		t.Fatalf("RevokeUserRole: %v", err)
	}
	state.QueueResult([]string{"id", "name", "module"}, [][]driver.Value{{"p1", "r", "rbac"}})
	if perms, err := repo.GetUserPermissions("u1"); err != nil || len(perms) != 1 {
		t.Fatalf("GetUserPermissions: %v %v", perms, err)
	}

	// Error path check
	state.SetError(errors.New("db error"))
	if _, err := repo.FindAllRoles(); err == nil {
		t.Fatal("expected error from FindAllRoles")
	}
	if _, err := repo.FindRoleById("r1"); err == nil {
		t.Fatal("expected error from FindRoleById")
	}
	if _, err := repo.FindRoleBySlug("a"); err == nil {
		t.Fatal("expected error from FindRoleBySlug")
	}
	if _, err := repo.FindPermissionById("p1"); err == nil {
		t.Fatal("expected error from FindPermissionById")
	}
	if err := repo.AssignUserRole(&UserRole{UserId: "u1", RoleId: "r1"}); err == nil {
		t.Fatal("expected error from AssignUserRole")
	}
}
