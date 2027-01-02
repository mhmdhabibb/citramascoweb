package facility

import (
	"bytes"
	"citramascoweb-backend/internal/modules/system/upload"
	"citramascoweb-backend/internal/testutil"
	"database/sql/driver"
	"errors"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

// mockFacilityRepo implements FacilityRepository for service unit tests.
type mockFacilityRepo struct {
	findAllFacilitiesFn         func() ([]Facility, error)
	findFacilityByIdFn          func(id string) (*Facility, error)
	createFacilityFn            func(e *Facility) error
	updateFacilityFn            func(e *Facility) error
	deleteFacilityFn            func(id string) error
	getFacilitiesByRoomTypeIdFn func(rtId string) ([]Facility, error)
	syncRoomTypeFacilitiesFn    func(rtId string, fids []string) error
	getImagesByRoomTypeIdFn     func(rtId string) ([]RoomTypeImage, error)
	createRoomTypeImageFn       func(img *RoomTypeImage) error
	deleteRoomTypeImageFn       func(id string) error
	setPrimaryImageFn           func(rtId, imgId string) error
}

func (m *mockFacilityRepo) FindAllFacilities() ([]Facility, error) { return m.findAllFacilitiesFn() }
func (m *mockFacilityRepo) FindFacilityById(id string) (*Facility, error) {
	return m.findFacilityByIdFn(id)
}
func (m *mockFacilityRepo) CreateFacility(e *Facility) error { return m.createFacilityFn(e) }
func (m *mockFacilityRepo) UpdateFacility(e *Facility) error { return m.updateFacilityFn(e) }
func (m *mockFacilityRepo) DeleteFacility(id string) error   { return m.deleteFacilityFn(id) }
func (m *mockFacilityRepo) GetFacilitiesByRoomTypeId(rtId string) ([]Facility, error) {
	return m.getFacilitiesByRoomTypeIdFn(rtId)
}
func (m *mockFacilityRepo) SyncRoomTypeFacilities(rtId string, fids []string) error {
	return m.syncRoomTypeFacilitiesFn(rtId, fids)
}
func (m *mockFacilityRepo) GetImagesByRoomTypeId(rtId string) ([]RoomTypeImage, error) {
	return m.getImagesByRoomTypeIdFn(rtId)
}
func (m *mockFacilityRepo) CreateRoomTypeImage(img *RoomTypeImage) error {
	return m.createRoomTypeImageFn(img)
}
func (m *mockFacilityRepo) DeleteRoomTypeImage(id string) error {
	return m.deleteRoomTypeImageFn(id)
}
func (m *mockFacilityRepo) SetPrimaryImage(rtId, imgId string) error {
	return m.setPrimaryImageFn(rtId, imgId)
}

func TestFacilityService(t *testing.T) {
	repo := &mockFacilityRepo{
		findAllFacilitiesFn: func() ([]Facility, error) { return []Facility{{Id: "f1", Name: "WiFi"}}, nil },
		findFacilityByIdFn: func(id string) (*Facility, error) {
			if id == "missing" {
				return nil, errors.New("not found")
			}
			return &Facility{Id: id, Name: "WiFi"}, nil
		},
		createFacilityFn:            func(e *Facility) error { return nil },
		updateFacilityFn:            func(e *Facility) error { return nil },
		deleteFacilityFn:            func(id string) error { return nil },
		getFacilitiesByRoomTypeIdFn: func(rtId string) ([]Facility, error) { return []Facility{{Id: "f1"}}, nil },
		syncRoomTypeFacilitiesFn:    func(rtId string, fids []string) error { return nil },
		getImagesByRoomTypeIdFn:     func(rtId string) ([]RoomTypeImage, error) { return []RoomTypeImage{{Id: "img1"}}, nil },
		createRoomTypeImageFn:       func(img *RoomTypeImage) error { return nil },
		deleteRoomTypeImageFn:       func(id string) error { return nil },
		setPrimaryImageFn:           func(rtId, imgId string) error { return nil },
	}
	svc := NewFacilityService(repo)

	if list, err := svc.GetAllFacilities(); err != nil || len(list) != 1 {
		t.Fatalf("GetAllFacilities: %v %v", list, err)
	}
	if _, err := svc.GetFacilityById("f1"); err != nil {
		t.Fatalf("GetFacilityById: %v", err)
	}
	if _, err := svc.CreateFacility(&CreateFacilityRequest{}); err == nil {
		t.Fatal("expected name required error")
	}
	if f, err := svc.CreateFacility(&CreateFacilityRequest{Name: "Pool", Icon: "pool"}); err != nil || f.Name != "Pool" {
		t.Fatalf("CreateFacility: %v %v", f, err)
	}
	if _, err := svc.UpdateFacility("missing", &UpdateFacilityRequest{Name: "AC"}); err == nil {
		t.Fatal("expected not found")
	}
	if f, err := svc.UpdateFacility("f1", &UpdateFacilityRequest{Name: "AC", Icon: "ac"}); err != nil || f.Name != "AC" {
		t.Fatalf("UpdateFacility: %v %v", f, err)
	}
	if err := svc.DeleteFacility("f1"); err != nil {
		t.Fatalf("DeleteFacility: %v", err)
	}
	if list, err := svc.GetFacilitiesByRoomType("rt1"); err != nil || len(list) != 1 {
		t.Fatalf("GetFacilitiesByRoomType: %v %v", list, err)
	}
	if err := svc.SyncRoomTypeFacilities("rt1", &AssignFacilitiesRequest{FacilityIds: []string{"f1"}}); err != nil {
		t.Fatalf("SyncRoomTypeFacilities: %v", err)
	}
	if imgs, err := svc.GetImagesByRoomType("rt1"); err != nil || len(imgs) != 1 {
		t.Fatalf("GetImagesByRoomType: %v %v", imgs, err)
	}
	if _, err := svc.CreateRoomTypeImage("rt1", &CreateRoomTypeImageRequest{}); err == nil {
		t.Fatal("expected image_url required error")
	}
	if img, err := svc.CreateRoomTypeImage("rt1", &CreateRoomTypeImageRequest{ImageUrl: "https://img/1.jpg", IsPrimary: true}); err != nil || img.RoomTypeId != "rt1" {
		t.Fatalf("CreateRoomTypeImage: %v %v", img, err)
	}
	if err := svc.DeleteRoomTypeImage("img1"); err != nil {
		t.Fatalf("DeleteRoomTypeImage: %v", err)
	}
	if err := svc.SetPrimaryImage("rt1", "img1"); err != nil {
		t.Fatalf("SetPrimaryImage: %v", err)
	}
}

func TestFacilityHandler(t *testing.T) {
	gin.SetMode(gin.TestMode)
	repo := &mockFacilityRepo{
		findAllFacilitiesFn:         func() ([]Facility, error) { return []Facility{{Id: "f1"}}, nil },
		findFacilityByIdFn:          func(id string) (*Facility, error) { if id == "f1" { return &Facility{Id: "f1"}, nil }; return nil, errors.New("nf") },
		createFacilityFn:            func(e *Facility) error { return nil },
		updateFacilityFn:            func(e *Facility) error { return nil },
		deleteFacilityFn:            func(id string) error { return nil },
		getFacilitiesByRoomTypeIdFn: func(rtId string) ([]Facility, error) { return []Facility{}, nil },
		syncRoomTypeFacilitiesFn:    func(rtId string, fids []string) error { return nil },
		getImagesByRoomTypeIdFn:     func(rtId string) ([]RoomTypeImage, error) { return []RoomTypeImage{}, nil },
		createRoomTypeImageFn:       func(img *RoomTypeImage) error { return nil },
		deleteRoomTypeImageFn:       func(id string) error { return nil },
		setPrimaryImageFn:           func(rtId, imgId string) error { return nil },
	}
	h := NewFacilityHandler(NewFacilityService(repo))
	r := gin.New()
	r.GET("/facilities", h.GetAllFacilities)
	r.GET("/facilities/:id", h.GetFacilityById)
	r.POST("/facilities", h.CreateFacility)
	r.PUT("/facilities/:id", h.UpdateFacility)
	r.DELETE("/facilities/:id", h.DeleteFacility)
	r.GET("/room-types/:roomTypeId/facilities", h.GetRoomFacilities)
	r.POST("/room-types/:roomTypeId/facilities", h.SyncRoomFacilities)
	r.GET("/room-types/:roomTypeId/images", h.GetRoomImages)
	r.POST("/room-types/:roomTypeId/images", h.AddRoomImage)
	r.DELETE("/images/:imageId", h.DeleteRoomImage)
	r.PUT("/room-types/:roomTypeId/images/:imageId/primary", h.SetPrimaryRoomImage)

	cases := []struct {
		method, path, body string
		want               int
	}{
		{http.MethodGet, "/facilities", "", http.StatusOK},
		{http.MethodGet, "/facilities/f1", "", http.StatusOK},
		{http.MethodGet, "/facilities/missing", "", http.StatusNotFound},
		{http.MethodPost, "/facilities", `{"name":"WiFi"}`, http.StatusCreated},
		{http.MethodPost, "/facilities", `{}`, http.StatusBadRequest},
		{http.MethodPut, "/facilities/f1", `{"name":"WiFi 6"}`, http.StatusOK},
		{http.MethodPut, "/facilities/missing", `{"name":"WiFi 6"}`, http.StatusBadRequest},
		{http.MethodDelete, "/facilities/f1", "", http.StatusOK},
		{http.MethodGet, "/room-types/rt1/facilities", "", http.StatusOK},
		{http.MethodPost, "/room-types/rt1/facilities", `{"facility_ids":["f1"]}`, http.StatusOK},
		{http.MethodPost, "/room-types/rt1/facilities", `{}`, http.StatusBadRequest},
		{http.MethodGet, "/room-types/rt1/images", "", http.StatusOK},
		{http.MethodPost, "/room-types/rt1/images", `{"image_url":"https://img/a.jpg"}`, http.StatusCreated},
		{http.MethodPost, "/room-types/rt1/images", `{}`, http.StatusBadRequest},
		{http.MethodDelete, "/images/img1", "", http.StatusOK},
		{http.MethodPut, "/room-types/rt1/images/img1/primary", "", http.StatusOK},
	}
	for _, tc := range cases {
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
}

func TestFacilityRepository(t *testing.T) {
	db, state, err := testutil.NewStubDB()
	if err != nil {
		t.Fatal(err)
	}
	repo := NewFacilityRepository(db)

	state.QueueResult([]string{"id", "name"}, [][]driver.Value{{"f1", "WiFi"}})
	if list, err := repo.FindAllFacilities(); err != nil || len(list) != 1 {
		t.Fatalf("FindAllFacilities: %v %v", list, err)
	}
	state.QueueResult([]string{"id", "name"}, [][]driver.Value{{"f1", "WiFi"}})
	if f, err := repo.FindFacilityById("f1"); err != nil || f.Id != "f1" {
		t.Fatalf("FindFacilityById: %v %v", f, err)
	}
	if err := repo.CreateFacility(&Facility{Id: "f1", Name: "WiFi"}); err != nil {
		t.Fatalf("CreateFacility: %v", err)
	}
	if err := repo.UpdateFacility(&Facility{Id: "f1", Name: "WiFi 6"}); err != nil {
		t.Fatalf("UpdateFacility: %v", err)
	}
	if err := repo.DeleteFacility("f1"); err != nil {
		t.Fatalf("DeleteFacility: %v", err)
	}
	state.QueueResult([]string{"id", "name"}, [][]driver.Value{{"f1", "WiFi"}})
	if list, err := repo.GetFacilitiesByRoomTypeId("rt1"); err != nil || len(list) != 1 {
		t.Fatalf("GetFacilitiesByRoomTypeId: %v %v", list, err)
	}
	if err := repo.SyncRoomTypeFacilities("rt1", []string{"f1", "f2"}); err != nil {
		t.Fatalf("SyncRoomTypeFacilities: %v", err)
	}
	state.QueueResult([]string{"id", "room_type_id", "image_url"}, [][]driver.Value{{"img1", "rt1", "http://a"}})
	if imgs, err := repo.GetImagesByRoomTypeId("rt1"); err != nil || len(imgs) != 1 {
		t.Fatalf("GetImagesByRoomTypeId: %v %v", imgs, err)
	}
	if err := repo.CreateRoomTypeImage(&RoomTypeImage{Id: "img1", RoomTypeId: "rt1", ImageUrl: "http://a"}); err != nil {
		t.Fatalf("CreateRoomTypeImage: %v", err)
	}
	if err := repo.DeleteRoomTypeImage("img1"); err != nil {
		t.Fatalf("DeleteRoomTypeImage: %v", err)
	}
	// SetPrimaryImage success
	state.SetRowsAffected(1)
	if err := repo.SetPrimaryImage("rt1", "img1"); err != nil {
		t.Fatalf("SetPrimaryImage: %v", err)
	}
	// SetPrimaryImage not found when 0 rows affected
	state.SetRowsAffected(0)
	if err := repo.SetPrimaryImage("rt1", "missing"); err == nil || err.Error() != "image not found" {
		t.Fatalf("expected image not found, got %v", err)
	}

	// DB error path
	state.SetError(errors.New("db error"))
	if _, err := repo.FindAllFacilities(); err == nil {
		t.Fatal("expected db error")
	}
	if err := repo.SyncRoomTypeFacilities("rt1", []string{"f1"}); err == nil {
		t.Fatal("expected db error")
	}
	if err := repo.SetPrimaryImage("rt1", "img1"); err == nil {
		t.Fatal("expected db error")
	}
}

func TestFacilityMultipartIconUpload(t *testing.T) {
	var saved *Facility
	repo := &mockFacilityRepo{
		createFacilityFn: func(e *Facility) error {
			saved = e
			return nil
		},
		findFacilityByIdFn: func(id string) (*Facility, error) {
			if saved == nil || saved.Id != id {
				return nil, errors.New("not found")
			}
			return saved, nil
		},
		updateFacilityFn: func(e *Facility) error {
			saved = e
			return nil
		},
	}
	svc := NewFacilityService(repo)
	h := NewFacilityHandler(svc)
	stubDB, _, err := testutil.NewStubDB()
	if err != nil {
		t.Fatalf("NewStubDB failed: %v", err)
	}
	upload.SetDB(stubDB)
	defer upload.SetDB(nil)
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.POST("/facilities", h.CreateFacility)
	r.PUT("/facilities/:id", h.UpdateFacility)

	// Create with uploaded icon file
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	_ = mw.WriteField("name", "Swimming Pool")
	fw, _ := mw.CreateFormFile("icon", "pool.svg")
	_, _ = fw.Write([]byte("<svg></svg>"))
	_ = mw.Close()

	req := httptest.NewRequest(http.MethodPost, "/facilities", &buf)
	req.Host = "api-cm.lnginternasional.com"
	req.Header.Set("X-Forwarded-Proto", "https")
	req.Header.Set("Content-Type", mw.FormDataContentType())
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusCreated {
		t.Fatalf("CreateFacility multipart expected 201, got %d: %s", w.Code, w.Body.String())
	}
	if saved == nil || saved.Name != "Swimming Pool" || !strings.HasPrefix(saved.Icon, "facility_") || strings.Contains(saved.Icon, "/uploads/") {
		t.Fatalf("unexpected saved facility: %+v", saved)
	}
	wantIconURL := "https://api-cm.lnginternasional.com/uploads/facilities/" + saved.Icon
	if !strings.Contains(w.Body.String(), wantIconURL) {
		t.Errorf("expected formatted icon URL %q in response, got %s", wantIconURL, w.Body.String())
	}

	// Update icon only preserves existing name
	var buf2 bytes.Buffer
	mw2 := multipart.NewWriter(&buf2)
	fw2, _ := mw2.CreateFormFile("icon", "pool2.svg")
	_, _ = fw2.Write([]byte("<svg id='2'></svg>"))
	_ = mw2.Close()

	req2 := httptest.NewRequest(http.MethodPut, "/facilities/"+saved.Id, &buf2)
	req2.Header.Set("Content-Type", mw2.FormDataContentType())
	w2 := httptest.NewRecorder()
	r.ServeHTTP(w2, req2)
	if w2.Code != http.StatusOK {
		t.Fatalf("UpdateFacility multipart expected 200, got %d: %s", w2.Code, w2.Body.String())
	}
	if saved.Name != "Swimming Pool" || !strings.Contains(saved.Icon, "pool2.svg") {
		t.Fatalf("expected name preserved and icon updated, got %+v", saved)
	}
}
