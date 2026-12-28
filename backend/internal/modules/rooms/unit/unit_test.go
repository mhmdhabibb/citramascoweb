package unit

import (
	"bytes"
	"citramascoweb-backend/internal/dto"
	"citramascoweb-backend/internal/modules/rooms/types"
	"citramascoweb-backend/internal/testutil"
	"database/sql/driver"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type mockRoomUnitRepo struct {
	units      map[string]*RoomUnit
	statuses   map[string]*RoomStatus
	bedTypes   map[string]*types.BedType
	getAllErr  error
	getErr     error
	filterErr  error
	nextErr    error
	createErr  error
	updateErr  error
	deleteErr  error
	stAllErr   error
	stGetErr   error
	stCrErr    error
	stUpErr    error
	stDelErr   error
	lastStatId *string
}

func newMockRoomUnitRepo() *mockRoomUnitRepo {
	return &mockRoomUnitRepo{
		units:    make(map[string]*RoomUnit),
		statuses: make(map[string]*RoomStatus),
		bedTypes: make(map[string]*types.BedType),
	}
}

func (m *mockRoomUnitRepo) GetAll() ([]RoomUnit, error) {
	if m.getAllErr != nil {
		return nil, m.getAllErr
	}
	out := make([]RoomUnit, 0, len(m.units))
	for _, u := range m.units {
		out = append(out, *u)
	}
	return out, nil
}

func (m *mockRoomUnitRepo) GetById(id string) (*RoomUnit, error) {
	if m.getErr != nil {
		return nil, m.getErr
	}
	u, ok := m.units[id]
	if !ok {
		return nil, gorm.ErrRecordNotFound
	}
	cp := *u
	return &cp, nil
}

func (m *mockRoomUnitRepo) GetByRoomNumber(num string) (*RoomUnit, error) {
	for _, u := range m.units {
		if u.RoomNumber == num {
			cp := *u
			return &cp, nil
		}
	}
	return nil, gorm.ErrRecordNotFound
}

func (m *mockRoomUnitRepo) GetExistingRoomNumbers(roomNumbers []string) ([]string, error) {
	want := make(map[string]bool, len(roomNumbers))
	for _, num := range roomNumbers {
		want[strings.ToLower(strings.TrimSpace(num))] = true
	}
	var out []string
	for _, u := range m.units {
		if want[strings.ToLower(strings.TrimSpace(u.RoomNumber))] {
			out = append(out, u.RoomNumber)
		}
	}
	return out, nil
}

func (m *mockRoomUnitRepo) GetByRoomId(roomId string) ([]RoomUnit, error) {
	var out []RoomUnit
	for _, u := range m.units {
		if u.RoomId == roomId {
			out = append(out, *u)
		}
	}
	return out, nil
}

func (m *mockRoomUnitRepo) GetByFloorId(floorId string) ([]RoomUnit, error) {
	var out []RoomUnit
	for _, u := range m.units {
		if u.FloorId == floorId {
			out = append(out, *u)
		}
	}
	return out, nil
}

func (m *mockRoomUnitRepo) GetByFilterWithDates(roomId, floorId string, _, _ *time.Time) ([]RoomUnit, error) {
	if m.filterErr != nil {
		return nil, m.filterErr
	}
	return m.GetAll()
}

func (m *mockRoomUnitRepo) GetNextAvailableUnit(roomId string) (*RoomUnit, error) {
	if m.nextErr != nil {
		return nil, m.nextErr
	}
	for _, u := range m.units {
		if u.RoomId == roomId {
			cp := *u
			return &cp, nil
		}
	}
	return nil, gorm.ErrRecordNotFound
}

func (m *mockRoomUnitRepo) Create(u *RoomUnit) error {
	if m.createErr != nil {
		return m.createErr
	}
	m.units[u.Id] = u
	return nil
}

func (m *mockRoomUnitRepo) CreateBulk(units []*RoomUnit) error {
	if m.createErr != nil {
		return m.createErr
	}
	for _, u := range units {
		m.units[u.Id] = u
	}
	return nil
}

func (m *mockRoomUnitRepo) Update(u *RoomUnit, id string) error {
	if m.updateErr != nil {
		return m.updateErr
	}
	m.units[id] = u
	return nil
}

func (m *mockRoomUnitRepo) UpdateStatus(id, status string) error {
	if m.updateErr != nil {
		return m.updateErr
	}
	if u, ok := m.units[id]; ok {
		u.Status = status
	}
	return nil
}

func (m *mockRoomUnitRepo) UpdateRoomStatusId(id string, statusId *string) error {
	m.lastStatId = statusId
	if u, ok := m.units[id]; ok {
		u.RoomStatusId = statusId
	}
	return nil
}

func (m *mockRoomUnitRepo) ForceUpdateAllStatus(statusId string, statusCode string) (int64, error) {
	if m.updateErr != nil {
		return 0, m.updateErr
	}
	var count int64
	for _, u := range m.units {
		idCopy := statusId
		u.RoomStatusId = &idCopy
		u.Status = statusCode
		count++
	}
	return count, nil
}

func (m *mockRoomUnitRepo) Delete(id string) error {
	if m.deleteErr != nil {
		return m.deleteErr
	}
	delete(m.units, id)
	return nil
}

func (m *mockRoomUnitRepo) GetBedTypeById(id string) (*types.BedType, error) {
	bt, ok := m.bedTypes[id]
	if !ok {
		return nil, gorm.ErrRecordNotFound
	}
	cp := *bt
	return &cp, nil
}

func (m *mockRoomUnitRepo) GetAllStatuses() ([]RoomStatus, error) {
	if m.stAllErr != nil {
		return nil, m.stAllErr
	}
	out := make([]RoomStatus, 0, len(m.statuses))
	for _, s := range m.statuses {
		out = append(out, *s)
	}
	return out, nil
}

func (m *mockRoomUnitRepo) GetStatusById(id string) (*RoomStatus, error) {
	if m.stGetErr != nil {
		return nil, m.stGetErr
	}
	s, ok := m.statuses[id]
	if !ok {
		return nil, gorm.ErrRecordNotFound
	}
	cp := *s
	return &cp, nil
}

func (m *mockRoomUnitRepo) GetStatusByCode(code string) (*RoomStatus, error) {
	for _, s := range m.statuses {
		if s.Code == code {
			cp := *s
			return &cp, nil
		}
	}
	return nil, gorm.ErrRecordNotFound
}

func (m *mockRoomUnitRepo) CreateStatus(s *RoomStatus) error {
	if m.stCrErr != nil {
		return m.stCrErr
	}
	m.statuses[s.Id] = s
	return nil
}

func (m *mockRoomUnitRepo) UpdateStatusModel(s *RoomStatus, id string) error {
	if m.stUpErr != nil {
		return m.stUpErr
	}
	m.statuses[id] = s
	return nil
}

func (m *mockRoomUnitRepo) DeleteStatus(id string) error {
	if m.stDelErr != nil {
		return m.stDelErr
	}
	delete(m.statuses, id)
	return nil
}

func setupUnitRouter(h *roomUnitHandler) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.GET("/units", h.GetAll)
	r.GET("/units/next/:roomId", h.GetNextAvailable)
	r.GET("/units/:id", h.GetById)
	r.POST("/units", h.Create)
	r.POST("/units/bulk", h.CreateBulk)
	r.PUT("/units/:id", h.Update)
	r.PATCH("/units/:id/status", h.UpdateStatus)
	r.PATCH("/units/status/vacant-clean", h.ForceUpdateAllToVacantClean)
	r.DELETE("/units/:id", h.Delete)

	r.GET("/statuses", h.GetAllStatuses)
	r.GET("/statuses/:id", h.GetStatusById)
	r.POST("/statuses", h.CreateStatus)
	r.PUT("/statuses/:id", h.UpdateStatusModel)
	r.DELETE("/statuses/:id", h.DeleteStatus)
	return r
}

func TestRoomUnitService(t *testing.T) {
	repo := newMockRoomUnitRepo()
	rsId := "rs-vd"
	vcId := "rs-vc"
	btId := "bt-double"
	repo.statuses[rsId] = &RoomStatus{Id: rsId, Code: "VD", Name: "Vacant Dirty", IsActive: true}
	repo.statuses[vcId] = &RoomStatus{Id: vcId, Code: "VC", Name: "Vacant Clean", IsActive: true}
	repo.bedTypes[btId] = &types.BedType{Id: btId, Name: "Double Bed", Slug: "double-bed", IsActive: true}
	svc := NewRoomUnitService(repo)

	// Validation errors
	if err := svc.Create(&dto.CreateRoomUnitRequest{}); err == nil {
		t.Error("expected missing room number error")
	}
	if err := svc.Create(&dto.CreateRoomUnitRequest{RoomNumber: "101"}); err == nil {
		t.Error("expected missing room id error")
	}
	if err := svc.Create(&dto.CreateRoomUnitRequest{RoomNumber: "101", RoomId: "r1"}); err == nil {
		t.Error("expected missing floor id error")
	}
	if err := svc.Create(&dto.CreateRoomUnitRequest{RoomNumber: "101", RoomId: "r1", FloorId: "f1"}); err == nil {
		t.Error("expected missing bed type id error")
	}
	if err := svc.Create(&dto.CreateRoomUnitRequest{RoomNumber: "101", RoomId: "r1", FloorId: "f1", BedTypeId: "missing-bt"}); err == nil {
		t.Error("expected missing bed type in DB error")
	}
	if err := svc.Create(&dto.CreateRoomUnitRequest{RoomNumber: "101", RoomId: "r1", FloorId: "f1", BedTypeId: btId, Status: "invalid"}); err == nil {
		t.Error("expected invalid status error")
	}

	// Create happy path with RoomStatusId
	if err := svc.Create(&dto.CreateRoomUnitRequest{RoomNumber: "101", RoomId: "r1", FloorId: "f1", BedTypeId: btId, RoomStatusId: &rsId}); err != nil {
		t.Fatalf("Create failed: %v", err)
	}
	// Duplicate room number
	if err := svc.Create(&dto.CreateRoomUnitRequest{RoomNumber: "101", RoomId: "r1", FloorId: "f1", BedTypeId: btId}); err == nil {
		t.Error("expected duplicate room number error")
	}
	if err := svc.Create(&dto.CreateRoomUnitRequest{RoomNumber: "102", RoomId: "r1", FloorId: "f1", BedTypeId: btId, Status: "VC"}); err != nil {
		t.Fatalf("Create 102 failed: %v", err)
	}

	all, err := svc.GetAll()
	if err != nil || len(all) != 2 {
		t.Fatalf("GetAll = (%v, %v), want 2", all, err)
	}
	u1 := all[0].Id
	if _, err := svc.GetById(u1); err != nil {
		t.Fatalf("GetById failed: %v", err)
	}
	if byRoom, err := svc.GetByRoomId("r1"); err != nil || len(byRoom) != 2 {
		t.Fatalf("GetByRoomId = (%v, %v), want 2", byRoom, err)
	}
	if byFloor, err := svc.GetByFloorId("f1"); err != nil || len(byFloor) != 2 {
		t.Fatalf("GetByFloorId = (%v, %v), want 2", byFloor, err)
	}
	if filtered, err := svc.GetByFilterWithDates("r1", "f1", nil, nil); err != nil || len(filtered) != 2 {
		t.Fatalf("GetByFilterWithDates = (%v, %v), want 2", filtered, err)
	}
	if next, err := svc.GetNextAvailableUnit("r1"); err != nil || next == nil {
		t.Fatalf("GetNextAvailableUnit failed: (%v, %v)", next, err)
	}

	// Update
	if err := svc.Update("missing", &dto.UpdateRoomUnitRequest{RoomNumber: "999"}); err == nil {
		t.Error("expected update missing error")
	}
	if err := svc.Update(u1, &dto.UpdateRoomUnitRequest{RoomNumber: "102"}); err == nil {
		if all[0].RoomNumber == "101" {
			t.Error("expected duplicate room number on update")
		}
	}
	if err := svc.Update(u1, &dto.UpdateRoomUnitRequest{Status: "bad"}); err == nil {
		t.Error("expected invalid status on update")
	}
	if err := svc.Update(u1, &dto.UpdateRoomUnitRequest{RoomNumber: "105", RoomId: "r2", FloorId: "f2", Status: "OC"}); err != nil {
		t.Fatalf("Update failed: %v", err)
	}
	if err := svc.Update(u1, &dto.UpdateRoomUnitRequest{RoomStatusId: &rsId}); err != nil {
		t.Fatalf("Update via RoomStatusId failed: %v", err)
	}

	// UpdateStatus
	if err := svc.UpdateStatus(u1, "invalid"); err == nil {
		t.Error("expected invalid status error")
	}
	if err := svc.UpdateStatus("missing", "VD"); err == nil {
		t.Error("expected missing unit error")
	}
	if err := svc.UpdateStatus(u1, "VD"); err != nil {
		t.Fatalf("UpdateStatus failed: %v", err)
	}
	if repo.lastStatId == nil || *repo.lastStatId != rsId {
		t.Errorf("expected RoomStatusId synced to %s, got %v", rsId, repo.lastStatId)
	}

	// Delete
	if err := svc.Delete("missing"); err == nil {
		t.Error("expected delete missing error")
	}
	if err := svc.Delete(u1); err != nil {
		t.Fatalf("Delete failed: %v", err)
	}
}

func TestRoomUnitCreateDefaultVacantCleanFromDB(t *testing.T) {
	// 1. Uses DB record (custom code "VCL" for "Vacant Clean") instead of hardcoded "VC"
	repo := newMockRoomUnitRepo()
	repo.statuses["db-vc-id"] = &RoomStatus{Id: "db-vc-id", Code: "VCL", Name: "Vacant Clean", IsActive: true}
	repo.bedTypes["bt-double"] = &types.BedType{Id: "bt-double", Name: "Double Bed", Slug: "double-bed", IsActive: true}
	svc := NewRoomUnitService(repo)

	if err := svc.Create(&dto.CreateRoomUnitRequest{RoomNumber: "301", RoomId: "r1", FloorId: "f1", BedTypeId: "bt-double"}); err != nil {
		t.Fatalf("Create default Vacant Clean failed: %v", err)
	}
	u301, err := repo.GetByRoomNumber("301")
	if err != nil {
		t.Fatalf("GetByRoomNumber(301) failed: %v", err)
	}
	if u301.RoomStatusId == nil || *u301.RoomStatusId != "db-vc-id" {
		t.Errorf("expected RoomStatusId 'db-vc-id' from DB, got %v", u301.RoomStatusId)
	}
	if u301.Status != "VCL" {
		t.Errorf("expected Status 'VCL' from DB, got %q", u301.Status)
	}
	if u301.BedTypeId == nil || *u301.BedTypeId != "bt-double" {
		t.Errorf("expected BedTypeId 'bt-double', got %v", u301.BedTypeId)
	}

	// 2. Legacy "available" fallback also resolves DB Vacant Clean record
	if err := svc.Create(&dto.CreateRoomUnitRequest{RoomNumber: "302", RoomId: "r1", FloorId: "f1", BedTypeId: "bt-double", Status: "available"}); err != nil {
		t.Fatalf("Create with legacy 'available' failed: %v", err)
	}
	u302, err := repo.GetByRoomNumber("302")
	if err != nil {
		t.Fatalf("GetByRoomNumber(302) failed: %v", err)
	}
	if u302.RoomStatusId == nil || *u302.RoomStatusId != "db-vc-id" || u302.Status != "VCL" {
		t.Errorf("expected RoomStatusId='db-vc-id' and Status='VCL', got (%v, %q)", u302.RoomStatusId, u302.Status)
	}

	// 3. Fails if Vacant Clean does not exist in database (no hardcoded fallback)
	emptyRepo := newMockRoomUnitRepo()
	emptyRepo.bedTypes["bt-double"] = &types.BedType{Id: "bt-double", Name: "Double Bed", Slug: "double-bed", IsActive: true}
	emptySvc := NewRoomUnitService(emptyRepo)
	if err := emptySvc.Create(&dto.CreateRoomUnitRequest{RoomNumber: "303", RoomId: "r1", FloorId: "f1", BedTypeId: "bt-double"}); err == nil {
		t.Error("expected error when Vacant Clean is missing from room_status DB table")
	}
}

func TestRoomUnitCreateBulk(t *testing.T) {
	repo := newMockRoomUnitRepo()
	repo.statuses["db-vc-id"] = &RoomStatus{Id: "db-vc-id", Code: "VCL", Name: "Vacant Clean", IsActive: true}
	repo.bedTypes["bt-twin"] = &types.BedType{Id: "bt-twin", Name: "Twin Bed", Slug: "twin-bed", IsActive: true}
	repo.units["existing-101"] = &RoomUnit{Id: "existing-101", RoomNumber: "101", RoomId: "r1", FloorId: "f1", Status: "VCL"}
	svc := NewRoomUnitService(repo)

	if _, _, err := svc.CreateBulk(&dto.BulkCreateRoomUnitRequest{
		RoomNumbers: []string{"102"},
		RoomId:      "r1",
		FloorId:     "f1",
	}); err == nil {
		t.Error("expected error when bed_type_id is missing on CreateBulk")
	}

	created, skipped, err := svc.CreateBulk(&dto.BulkCreateRoomUnitRequest{
		RoomNumbers: []string{"101", "102", " 102 ", "103", ""},
		RoomId:      "r1",
		FloorId:     "f1",
		BedTypeId:   "bt-twin",
	})
	if err != nil {
		t.Fatalf("CreateBulk failed: %v", err)
	}
	if len(created) != 2 {
		t.Fatalf("expected 2 created units, got %d", len(created))
	}
	if len(skipped) != 1 || skipped[0] != "101" {
		t.Errorf("expected skipped [101], got %v", skipped)
	}
	for _, u := range created {
		if u.RoomStatusId == nil || *u.RoomStatusId != "db-vc-id" || u.Status != "VCL" {
			t.Errorf("expected DB Vacant Clean status on %s, got (%v, %q)", u.RoomNumber, u.RoomStatusId, u.Status)
		}
		if u.BedTypeId == nil || *u.BedTypeId != "bt-twin" || u.BedType == nil || u.BedType.Name != "Twin Bed" {
			t.Errorf("expected BedType 'Twin Bed' on %s, got (%v, %+v)", u.RoomNumber, u.BedTypeId, u.BedType)
		}
	}

	// All entered numbers already exist -> error
	if _, _, err := svc.CreateBulk(&dto.BulkCreateRoomUnitRequest{
		RoomNumbers: []string{"101", "102"},
		RoomId:      "r1",
		FloorId:     "f1",
		BedTypeId:   "bt-twin",
	}); err == nil {
		t.Error("expected error when all entered room numbers already exist")
	}
}

func TestForceUpdateAllToVacantClean(t *testing.T) {
	repo := newMockRoomUnitRepo()
	repo.statuses["db-vc-id"] = &RoomStatus{Id: "db-vc-id", Code: "VCL", Name: "Vacant Clean", IsActive: true}
	repo.units["u1"] = &RoomUnit{Id: "u1", RoomNumber: "101", Status: "VD"}
	repo.units["u2"] = &RoomUnit{Id: "u2", RoomNumber: "102", Status: "OC"}
	repo.units["u3"] = &RoomUnit{Id: "u3", RoomNumber: "103", Status: "OOO"}
	svc := NewRoomUnitService(repo)

	count, rs, err := svc.ForceUpdateAllToVacantClean()
	if err != nil {
		t.Fatalf("ForceUpdateAllToVacantClean failed: %v", err)
	}
	if count != 3 {
		t.Errorf("expected 3 updated units, got %d", count)
	}
	if rs == nil || rs.Id != "db-vc-id" || rs.Code != "VCL" {
		t.Errorf("unexpected resolved room status: %+v", rs)
	}
	for id, u := range repo.units {
		if u.RoomStatusId == nil || *u.RoomStatusId != "db-vc-id" || u.Status != "VCL" {
			t.Errorf("unit %s not updated to DB Vacant Clean: (%v, %q)", id, u.RoomStatusId, u.Status)
		}
	}

	// Fails when Vacant Clean status is absent in DB
	emptySvc := NewRoomUnitService(newMockRoomUnitRepo())
	if _, _, err := emptySvc.ForceUpdateAllToVacantClean(); err == nil {
		t.Error("expected error when Vacant Clean is missing from room_status DB table")
	}
}

func TestRoomStatusServiceAndHelpers(t *testing.T) {
	repo := newMockRoomUnitRepo()
	svc := NewRoomUnitService(repo)

	if err := svc.CreateStatus(&dto.CreateRoomStatusRequest{Code: " ", Name: "X"}); err == nil {
		t.Error("expected empty code error")
	}
	if err := svc.CreateStatus(&dto.CreateRoomStatusRequest{Code: "vc", Name: " "}); err == nil {
		t.Error("expected empty name error")
	}
	inactive := false
	if err := svc.CreateStatus(&dto.CreateRoomStatusRequest{Code: "vc", Name: "Vacant Clean", IsActive: &inactive}); err != nil {
		t.Fatalf("CreateStatus failed: %v", err)
	}
	if err := svc.CreateStatus(&dto.CreateRoomStatusRequest{Code: "VC", Name: "Dup"}); err == nil {
		t.Error("expected duplicate code error")
	}
	list, err := svc.GetAllStatuses()
	if err != nil || len(list) != 1 {
		t.Fatalf("GetAllStatuses = (%v, %v), want 1", list, err)
	}
	sid := list[0].Id
	if _, err := svc.GetStatusById(sid); err != nil {
		t.Fatalf("GetStatusById failed: %v", err)
	}
	active := true
	if err := svc.UpdateStatusModel(sid, &dto.UpdateRoomStatusRequest{Code: "vd", Name: "Vacant Dirty", Description: "Needs cleaning", IsActive: &active}); err != nil {
		t.Fatalf("UpdateStatusModel failed: %v", err)
	}
	if err := svc.UpdateStatusModel("missing", &dto.UpdateRoomStatusRequest{Name: "X"}); err == nil {
		t.Error("expected update missing error")
	}
	if err := svc.DeleteStatus("missing"); err == nil {
		t.Error("expected delete missing error")
	}
	if err := svc.DeleteStatus(sid); err != nil {
		t.Fatalf("DeleteStatus failed: %v", err)
	}

	// SeedDefaultRoomStatuses & BackfillRoomUnitStatuses using stub DB
	db, state, err := testutil.NewStubDB()
	if err != nil {
		t.Fatalf("NewStubDB failed: %v", err)
	}
	state.SetResult([]string{"count"}, [][]driver.Value{{int64(0)}})
	SeedDefaultRoomStatuses(db)
	if len(state.Queries()) == 0 {
		t.Error("expected SeedDefaultRoomStatuses queries")
	}

	state.Reset()
	state.QueueResult([]string{"id", "code", "name"}, [][]driver.Value{{"rs-vc", "VC", "Vacant Clean"}})
	state.QueueResult([]string{"id", "status"}, [][]driver.Value{{"u1", "available"}})
	state.QueueResult([]string{"id", "status", "room_status_id"}, [][]driver.Value{{"u1", "VC", "rs-vc"}})
	state.QueueResult([]string{"id", "code", "name"}, [][]driver.Value{{"rs-vc", "VC", "Vacant Clean"}})
	if err := BackfillRoomUnitStatuses(db); err != nil {
		t.Fatalf("BackfillRoomUnitStatuses failed: %v", err)
	}

	state.Reset()
	state.SetError(errors.New("db fail"))
	if err := BackfillRoomUnitStatuses(db); err == nil {
		t.Error("expected BackfillRoomUnitStatuses error")
	}
}

func TestRoomUnitHandler(t *testing.T) {
	repo := newMockRoomUnitRepo()
	repo.units["u1"] = &RoomUnit{Id: "u1", RoomNumber: "101", RoomId: "r1", FloorId: "f1", Status: "VC", IsActive: true}
	repo.statuses["rs1"] = &RoomStatus{Id: "rs1", Code: "VC", Name: "Vacant Clean", IsActive: true}
	repo.bedTypes["bt1"] = &types.BedType{Id: "bt1", Name: "Double Bed", Slug: "double-bed", IsActive: true}
	svc := NewRoomUnitService(repo)
	h := NewRoomUnitHandler(svc)
	r := setupUnitRouter(h)

	// GetAll (with and without dates) & error
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/units?room_id=r1&floor_id=f1&check_in_date=20-12-2026&check_out_date=22-12-2026", nil))
	if w.Code != http.StatusOK {
		t.Errorf("GetAll got %d, want 200", w.Code)
	}
	repo.filterErr = errors.New("boom")
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/units", nil))
	if w.Code != http.StatusInternalServerError {
		t.Errorf("GetAll err got %d, want 500", w.Code)
	}
	repo.filterErr = nil

	// GetById OK & 404
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/units/u1", nil))
	if w.Code != http.StatusOK {
		t.Errorf("GetById got %d, want 200", w.Code)
	}
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/units/missing", nil))
	if w.Code != http.StatusNotFound {
		t.Errorf("GetById missing got %d, want 404", w.Code)
	}

	// GetNextAvailable OK & 404
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/units/next/r1", nil))
	if w.Code != http.StatusOK {
		t.Errorf("GetNextAvailable got %d, want 200", w.Code)
	}
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/units/next/missing", nil))
	if w.Code != http.StatusNotFound {
		t.Errorf("GetNextAvailable missing got %d, want 404", w.Code)
	}

	// Create OK, missing bed_type_id, bad JSON, dup error
	cbNoBed, _ := json.Marshal(dto.CreateRoomUnitRequest{RoomNumber: "205", RoomId: "r1", FloorId: "f1"})
	req := httptest.NewRequest(http.MethodPost, "/units", bytes.NewReader(cbNoBed))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("Create without bed_type_id got %d, want 400", w.Code)
	}
	cb, _ := json.Marshal(dto.CreateRoomUnitRequest{RoomNumber: "202", RoomId: "r1", FloorId: "f1", BedTypeId: "bt1"})
	req = httptest.NewRequest(http.MethodPost, "/units", bytes.NewReader(cb))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusCreated {
		t.Errorf("Create got %d, want 201", w.Code)
	}
	req = httptest.NewRequest(http.MethodPost, "/units", bytes.NewBufferString("{bad"))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("Create bad json got %d, want 400", w.Code)
	}
	req = httptest.NewRequest(http.MethodPost, "/units", bytes.NewReader(cb))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("Create dup got %d, want 400", w.Code)
	}

	// CreateBulk OK & all-duplicate error
	bb, _ := json.Marshal(dto.BulkCreateRoomUnitRequest{RoomNumbers: []string{"202", "203", "204"}, RoomId: "r1", FloorId: "f1", BedTypeId: "bt1"})
	req = httptest.NewRequest(http.MethodPost, "/units/bulk", bytes.NewReader(bb))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusCreated {
		t.Errorf("CreateBulk got %d, want 201: %s", w.Code, w.Body.String())
	}
	req = httptest.NewRequest(http.MethodPost, "/units/bulk", bytes.NewReader(bb))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("CreateBulk all-dup got %d, want 400", w.Code)
	}

	// Update OK, bad JSON, missing
	ub, _ := json.Marshal(dto.UpdateRoomUnitRequest{RoomNumber: "103"})
	req = httptest.NewRequest(http.MethodPut, "/units/u1", bytes.NewReader(ub))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Errorf("Update got %d, want 200", w.Code)
	}
	req = httptest.NewRequest(http.MethodPut, "/units/u1", bytes.NewBufferString("{bad"))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("Update bad json got %d, want 400", w.Code)
	}
	req = httptest.NewRequest(http.MethodPut, "/units/missing", bytes.NewReader(ub))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("Update missing got %d, want 400", w.Code)
	}

	// UpdateStatus OK, bad JSON, invalid
	req = httptest.NewRequest(http.MethodPatch, "/units/u1/status", bytes.NewBufferString(`{"status":"VD"}`))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Errorf("UpdateStatus got %d, want 200", w.Code)
	}
	req = httptest.NewRequest(http.MethodPatch, "/units/u1/status", bytes.NewBufferString(`{bad`))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("UpdateStatus bad json got %d, want 400", w.Code)
	}
	req = httptest.NewRequest(http.MethodPatch, "/units/u1/status", bytes.NewBufferString(`{"status":"BOGUS"}`))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("UpdateStatus invalid got %d, want 400", w.Code)
	}

	// ForceUpdateAllToVacantClean OK
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodPatch, "/units/status/vacant-clean", nil))
	if w.Code != http.StatusOK {
		t.Errorf("ForceUpdateAllToVacantClean got %d, want 200: %s", w.Code, w.Body.String())
	}

	// Delete OK & error
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodDelete, "/units/missing", nil))
	if w.Code != http.StatusBadRequest {
		t.Errorf("Delete missing got %d, want 400", w.Code)
	}
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodDelete, "/units/u1", nil))
	if w.Code != http.StatusOK {
		t.Errorf("Delete got %d, want 200", w.Code)
	}

	// RoomStatus handlers
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/statuses", nil))
	if w.Code != http.StatusOK {
		t.Errorf("GetAllStatuses got %d, want 200", w.Code)
	}
	repo.stAllErr = errors.New("boom")
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/statuses", nil))
	if w.Code != http.StatusInternalServerError {
		t.Errorf("GetAllStatuses err got %d, want 500", w.Code)
	}
	repo.stAllErr = nil

	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/statuses/rs1", nil))
	if w.Code != http.StatusOK {
		t.Errorf("GetStatusById got %d, want 200", w.Code)
	}
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/statuses/missing", nil))
	if w.Code != http.StatusNotFound {
		t.Errorf("GetStatusById missing got %d, want 404", w.Code)
	}

	sb, _ := json.Marshal(dto.CreateRoomStatusRequest{Code: "OOO", Name: "Out of Order"})
	req = httptest.NewRequest(http.MethodPost, "/statuses", bytes.NewReader(sb))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusCreated {
		t.Errorf("CreateStatus got %d, want 201", w.Code)
	}
	req = httptest.NewRequest(http.MethodPost, "/statuses", bytes.NewBufferString("{bad"))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("CreateStatus bad json got %d, want 400", w.Code)
	}
	req = httptest.NewRequest(http.MethodPost, "/statuses", bytes.NewReader(sb))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("CreateStatus dup got %d, want 400", w.Code)
	}

	su, _ := json.Marshal(dto.UpdateRoomStatusRequest{Name: "VC Updated"})
	req = httptest.NewRequest(http.MethodPut, "/statuses/rs1", bytes.NewReader(su))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Errorf("UpdateStatusModel got %d, want 200", w.Code)
	}
	req = httptest.NewRequest(http.MethodPut, "/statuses/rs1", bytes.NewBufferString("{bad"))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("UpdateStatusModel bad json got %d, want 400", w.Code)
	}
	req = httptest.NewRequest(http.MethodPut, "/statuses/missing", bytes.NewReader(su))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("UpdateStatusModel missing got %d, want 400", w.Code)
	}

	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodDelete, "/statuses/missing", nil))
	if w.Code != http.StatusBadRequest {
		t.Errorf("DeleteStatus missing got %d, want 400", w.Code)
	}
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodDelete, "/statuses/rs1", nil))
	if w.Code != http.StatusOK {
		t.Errorf("DeleteStatus got %d, want 200", w.Code)
	}
}

func TestRoomUnitRepository(t *testing.T) {
	db, state, err := testutil.NewStubDB()
	if err != nil {
		t.Fatalf("NewStubDB failed: %v", err)
	}
	repo := NewRoomUnitRepository(db)
	uCols := []string{"id", "room_number", "room_id", "floor_id", "room_status_id", "status", "is_active", "created_at", "updated_at"}
	sCols := []string{"id", "code", "name", "description", "is_active", "created_at", "updated_at"}
	now := time.Now()

	// GetAll
	state.QueueResult(uCols, [][]driver.Value{{"u1", "101", "r1", "f1", "rs1", "VC", true, now, now}})
	if list, err := repo.GetAll(); err != nil || len(list) != 1 {
		t.Fatalf("GetAll = (%v, %v), want 1", list, err)
	}
	// GetById
	state.Reset()
	state.QueueResult(uCols, [][]driver.Value{{"u1", "101", "r1", "f1", "rs1", "VC", true, now, now}})
	if u, err := repo.GetById("u1"); err != nil || u.Id != "u1" {
		t.Fatalf("GetById = (%v, %v), want u1", u, err)
	}
	// GetByRoomNumber
	state.Reset()
	state.QueueResult(uCols, [][]driver.Value{{"u1", "101", "r1", "f1", "rs1", "VC", true, now, now}})
	if u, err := repo.GetByRoomNumber("101"); err != nil || u.RoomNumber != "101" {
		t.Fatalf("GetByRoomNumber = (%v, %v), want 101", u, err)
	}
	// GetByRoomId
	state.Reset()
	state.QueueResult(uCols, [][]driver.Value{{"u1", "101", "r1", "f1", "rs1", "VC", true, now, now}})
	if list, err := repo.GetByRoomId("r1"); err != nil || len(list) != 1 {
		t.Fatalf("GetByRoomId = (%v, %v), want 1", list, err)
	}
	// GetByFloorId
	state.Reset()
	state.QueueResult(uCols, [][]driver.Value{{"u1", "101", "r1", "f1", "rs1", "VC", true, now, now}})
	if list, err := repo.GetByFloorId("f1"); err != nil || len(list) != 1 {
		t.Fatalf("GetByFloorId = (%v, %v), want 1", list, err)
	}
	// GetByFilterWithDates
	state.Reset()
	ci := now.Add(24 * time.Hour)
	co := now.Add(48 * time.Hour)
	state.QueueResult(uCols, [][]driver.Value{
		{"u1", "101", "r1", "f1", nil, "VC", true, now, now},
		{"u2", "102", "r1", "f1", nil, "OOO", true, now, now},
		{"u3", "103", "r1", "f1", nil, "VC", true, now, now},
	})
	state.QueueResult([]string{"id"}, nil) // Room preload
	state.QueueResult([]string{"id"}, nil) // Floor preload
	state.QueueResult([]string{"room_unit_id", "status"}, [][]driver.Value{{"u1", "checked-in"}})
	state.QueueResult([]string{"room_unit_id", "status"}, [][]driver.Value{{"u3", "confirmed"}})
	filtered, err := repo.GetByFilterWithDates("r1", "f1", &ci, &co)
	if err != nil || len(filtered) != 3 {
		t.Fatalf("GetByFilterWithDates = (%v, %v), want 3", filtered, err)
	}
	if filtered[0].AvailabilityStatus != "occupied" || filtered[1].AvailabilityStatus != "maintenance" || filtered[2].AvailabilityStatus != "reserved" {
		t.Errorf("unexpected availability statuses: %s, %s, %s", filtered[0].AvailabilityStatus, filtered[1].AvailabilityStatus, filtered[2].AvailabilityStatus)
	}
	// GetNextAvailableUnit
	state.Reset()
	state.QueueResult(uCols, [][]driver.Value{{"u1", "101", "r1", "f1", nil, "VC", true, now, now}})
	if u, err := repo.GetNextAvailableUnit("r1"); err != nil || u.Id != "u1" {
		t.Fatalf("GetNextAvailableUnit = (%v, %v), want u1", u, err)
	}

	// Exec CRUD
	state.Reset()
	rsId := "rs1"
	if err := repo.Create(&RoomUnit{Id: "u2", RoomNumber: "102", RoomId: "r1", FloorId: "f1"}); err != nil {
		t.Fatalf("Create failed: %v", err)
	}
	if err := repo.CreateBulk([]*RoomUnit{{Id: "u3", RoomNumber: "103", RoomId: "r1", FloorId: "f1"}, {Id: "u4", RoomNumber: "104", RoomId: "r1", FloorId: "f1"}}); err != nil {
		t.Fatalf("CreateBulk failed: %v", err)
	}
	state.QueueResult([]string{"room_number"}, [][]driver.Value{{"102"}})
	if existing, err := repo.GetExistingRoomNumbers([]string{"102", "105"}); err != nil || len(existing) != 1 || existing[0] != "102" {
		t.Fatalf("GetExistingRoomNumbers = (%v, %v), want [102]", existing, err)
	}
	if err := repo.Update(&RoomUnit{RoomNumber: "103"}, "u2"); err != nil {
		t.Fatalf("Update failed: %v", err)
	}
	if err := repo.UpdateStatus("u2", "VD"); err != nil {
		t.Fatalf("UpdateStatus failed: %v", err)
	}
	if err := repo.UpdateRoomStatusId("u2", &rsId); err != nil {
		t.Fatalf("UpdateRoomStatusId failed: %v", err)
	}
	if _, err := repo.ForceUpdateAllStatus(rsId, "VC"); err != nil {
		t.Fatalf("ForceUpdateAllStatus failed: %v", err)
	}
	if err := repo.Delete("u2"); err != nil {
		t.Fatalf("Delete failed: %v", err)
	}

	// RoomStatus CRUD
	state.Reset()
	state.QueueResult(sCols, [][]driver.Value{{"rs1", "VC", "Vacant Clean", "Clean", true, now, now}})
	if list, err := repo.GetAllStatuses(); err != nil || len(list) != 1 {
		t.Fatalf("GetAllStatuses = (%v, %v), want 1", list, err)
	}
	state.Reset()
	state.QueueResult(sCols, [][]driver.Value{{"rs1", "VC", "Vacant Clean", "Clean", true, now, now}})
	if st, err := repo.GetStatusById("rs1"); err != nil || st.Id != "rs1" {
		t.Fatalf("GetStatusById = (%v, %v), want rs1", st, err)
	}
	state.Reset()
	state.QueueResult(sCols, [][]driver.Value{{"rs1", "VC", "Vacant Clean", "Clean", true, now, now}})
	if st, err := repo.GetStatusByCode("VC"); err != nil || st.Code != "VC" {
		t.Fatalf("GetStatusByCode = (%v, %v), want VC", st, err)
	}
	state.Reset()
	if err := repo.CreateStatus(&RoomStatus{Id: "rs2", Code: "VD", Name: "Vacant Dirty"}); err != nil {
		t.Fatalf("CreateStatus failed: %v", err)
	}
	if err := repo.UpdateStatusModel(&RoomStatus{Name: "VD 2"}, "rs2"); err != nil {
		t.Fatalf("UpdateStatusModel failed: %v", err)
	}
	if err := repo.DeleteStatus("rs2"); err != nil {
		t.Fatalf("DeleteStatus failed: %v", err)
	}

	// Error paths
	state.SetError(errors.New("db fail"))
	if _, err := repo.GetAll(); err == nil {
		t.Error("expected GetAll error")
	}
	if _, err := repo.GetById("x"); err == nil {
		t.Error("expected GetById error")
	}
	if _, err := repo.GetByRoomNumber("x"); err == nil {
		t.Error("expected GetByRoomNumber error")
	}
	if _, err := repo.GetByRoomId("x"); err == nil {
		t.Error("expected GetByRoomId error")
	}
	if _, err := repo.GetByFloorId("x"); err == nil {
		t.Error("expected GetByFloorId error")
	}
	if _, err := repo.GetByFilterWithDates("", "", nil, nil); err == nil {
		t.Error("expected GetByFilterWithDates error")
	}
	if _, err := repo.GetNextAvailableUnit("x"); err == nil {
		t.Error("expected GetNextAvailableUnit error")
	}
	if _, err := repo.GetAllStatuses(); err == nil {
		t.Error("expected GetAllStatuses error")
	}
	if _, err := repo.GetStatusById("x"); err == nil {
		t.Error("expected GetStatusById error")
	}
	if _, err := repo.GetStatusByCode("x"); err == nil {
		t.Error("expected GetStatusByCode error")
	}
}
