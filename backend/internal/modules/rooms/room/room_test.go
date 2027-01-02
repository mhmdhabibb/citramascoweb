package rooms

import (
	"bytes"
	"citramascoweb-backend/internal/dto"
	"citramascoweb-backend/internal/modules/rooms/offer"
	"citramascoweb-backend/internal/modules/rooms/category"
	"citramascoweb-backend/internal/modules/rooms/rate"
	"citramascoweb-backend/internal/modules/rooms/types"
	"citramascoweb-backend/internal/modules/system/upload"
	"citramascoweb-backend/internal/testutil"
	"errors"
	"fmt"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

type mockRoomRepo struct {
	rooms      map[string]*Room
	rates      map[string]*rate.RoomRate
	categories map[string]*category.Category
	types      map[string]*types.Types
	facilities map[string][]RoomFacility
	photos     map[string][]RoomPhoto
}

func newMockRoomRepo() *mockRoomRepo {
	return &mockRoomRepo{
		rooms:      make(map[string]*Room),
		rates:      make(map[string]*rate.RoomRate),
		categories: make(map[string]*category.Category),
		types:      make(map[string]*types.Types),
		facilities: make(map[string][]RoomFacility),
		photos:     make(map[string][]RoomPhoto),
	}
}

func (m *mockRoomRepo) GetAll() ([]Room, error) {
	out := make([]Room, 0, len(m.rooms))
	for _, r := range m.rooms {
		cp := *r
		if cat, ok := m.categories[r.CategoryId]; ok && cat != nil {
			cp.Category = *cat
		}
		out = append(out, cp)
	}
	return out, nil
}
func (m *mockRoomRepo) GetById(id string) (*Room, error) {
	r, ok := m.rooms[id]
	if !ok {
		return nil, errors.New("not found")
	}
	cp := *r
	cp.Facilities = m.facilities[id]
	cp.Photos = m.photos[id]
	return &cp, nil
}
func (m *mockRoomRepo) Create(room *Room) error {
	m.rooms[room.Id] = room
	return nil
}
func (m *mockRoomRepo) Update(room *Room, id string) error {
	m.rooms[id] = room
	return nil
}
func (m *mockRoomRepo) Delete(id string) error                  { delete(m.rooms, id); return nil }
func (m *mockRoomRepo) GetLastRoom() (*Room, error)             { return nil, nil }
func (m *mockRoomRepo) FilerByCategory(c string) ([]Room, error) { return nil, nil }
func (m *mockRoomRepo) FilterByType(t string) ([]Room, error)    { return nil, nil }
func (m *mockRoomRepo) Filter(s, a string, ci, co time.Time) ([]Room, error) {
	return nil, nil
}
func (m *mockRoomRepo) GetOfferByCode(c string) (*offer.Offer, error)       { return nil, nil }
func (m *mockRoomRepo) CountRoomsWithOfferCode(c, e string) (int64, error)   { return 0, nil }
func (m *mockRoomRepo) DecrementOfferQuota(c string) error                   { return nil }
func (m *mockRoomRepo) IncrementOfferQuota(c string) error                   { return nil }
func (m *mockRoomRepo) UpdateStatus(id string, status RoomStatus) error      { return nil }
func (m *mockRoomRepo) GetRoomRateById(id string) (*rate.RoomRate, error) {
	rr, ok := m.rates[id]
	if !ok {
		return nil, errors.New("not found")
	}
	return rr, nil
}
func (m *mockRoomRepo) GetCategoryById(id string) (*category.Category, error) {
	c, ok := m.categories[id]
	if !ok {
		return nil, errors.New("not found")
	}
	return c, nil
}
func (m *mockRoomRepo) GetTypeById(id string) (*types.Types, error) {
	t, ok := m.types[id]
	if !ok {
		return nil, errors.New("not found")
	}
	return t, nil
}
func (m *mockRoomRepo) GetFacilities(roomId string) ([]RoomFacility, error) {
	return m.facilities[roomId], nil
}
func (m *mockRoomRepo) SyncFacilities(roomId string, facilityIds []string) error {
	var list []RoomFacility
	for _, fid := range facilityIds {
		list = append(list, RoomFacility{RoomId: roomId, FacilityId: fid})
	}
	m.facilities[roomId] = list
	return nil
}
func (m *mockRoomRepo) GetPhotos(roomId string) ([]RoomPhoto, error) {
	return m.photos[roomId], nil
}
func (m *mockRoomRepo) AddPhotos(roomId string, photos []RoomPhoto) error {
	m.photos[roomId] = append(m.photos[roomId], photos...)
	return nil
}
func (m *mockRoomRepo) DeletePhoto(roomId, photoId string) error     { return nil }
func (m *mockRoomRepo) SetPrimaryPhoto(roomId, photoId string) error { return nil }

func TestCreateRoomFollowsAddRoomModal(t *testing.T) {
	repo := newMockRoomRepo()
	repo.categories["cat-1"] = &category.Category{Id: "cat-1", Name: "Connecting Room"}
	repo.types["type-1"] = &types.Types{Id: "type-1", Name: "City View"}
	rateId := "rate-1"
	repo.rates[rateId] = &rate.RoomRate{
		Id:          rateId,
		Name:        "Rate 1",
		BaseRate:    700000,
		WeekendRate: 760000,
		IsActive:    true,
	}

	svc := NewRoomService(repo, nil)

	// Payload exactly matching the Add Room modal (no Name, no Size, 0/10 photos)
	created, err := svc.Store(&dto.CreateRoomRequest{
		CategoryId:    "cat-1",
		TypeId:        "type-1",
		WindowType:    "Window Room",
		RoomRateId:    &rateId,
		AdultCapacity: 2,
		Status:        "Active",
		FacilityIds:   []string{"fac-ac", "fac-tv", "fac-wifi"},
		Description:   "Room facilities and notes...",
	})
	if err != nil {
		t.Fatalf("Store failed: %v", err)
	}

	if created.Name != "Connecting Room - City View" {
		t.Errorf("expected auto-generated Name 'Connecting Room - City View', got %q", created.Name)
	}
	if created.WindowType != "Window Room" {
		t.Errorf("expected WindowType 'Window Room', got %q", created.WindowType)
	}
	if created.Price != 700000 || created.WeekendPrice != 760000 {
		t.Errorf("expected Price 700000 / WeekendPrice 760000 from RoomRate, got %d / %d", created.Price, created.WeekendPrice)
	}
	if created.AdultCapacity != 2 || created.Capacity != 2 {
		t.Errorf("expected AdultCapacity 2, got %d", created.AdultCapacity)
	}
	if created.Status != RoomStatusActive {
		t.Errorf("expected Status 'active', got %q", created.Status)
	}
	if len(created.Facilities) != 3 {
		t.Errorf("expected 3 synced facilities, got %d", len(created.Facilities))
	}
}

func TestMaxTenPhotosLimit(t *testing.T) {
	repo := newMockRoomRepo()
	rateId := "rate-1"
	repo.rates[rateId] = &rate.RoomRate{Id: rateId, Name: "Rate 1", BaseRate: 500000, WeekendRate: 600000}
	svc := NewRoomService(repo, nil)

	tooMany := make([]string, 11)
	for i := range tooMany {
		tooMany[i] = fmt.Sprintf("https://example.com/photo-%d.jpg", i)
	}
	_, err := svc.Store(&dto.CreateRoomRequest{
		CategoryId:    "cat-1",
		TypeId:        "type-1",
		RoomRateId:    &rateId,
		AdultCapacity: 2,
		PhotoUrls:     tooMany,
	})
	if err == nil {
		t.Fatalf("expected error when uploading 11 photos (>10)")
	}
}

func TestStoreRoomMultipartImageLocalFallback(t *testing.T) {
	origWd, _ := os.Getwd()
	tmpDir := t.TempDir()
	_ = os.Chdir(tmpDir)
	defer func() { _ = os.Chdir(origWd) }()

	stubDB, _, err := testutil.NewStubDB()
	if err != nil {
		t.Fatalf("NewStubDB failed: %v", err)
	}
	upload.SetDB(stubDB)
	defer upload.SetDB(nil)

	repo := newMockRoomRepo()
	repo.categories["cat-1"] = &category.Category{Id: "cat-1", Name: "Deluxe"}
	repo.types["type-1"] = &types.Types{Id: "type-1", Name: "King"}
	svc := NewRoomService(repo, nil)
	handler := &roomHandler{roomService: svc, supabaseURL: "", anonKey: ""}

	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.POST("/room", handler.Store)

	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	_ = mw.WriteField("category_id", "cat-1")
	_ = mw.WriteField("type_id", "type-1")
	_ = mw.WriteField("price", "350000")
	_ = mw.WriteField("capacity", "2")
	fw, _ := mw.CreateFormFile("image", "room-default.png")
	_, _ = fw.Write([]byte("fake-png-content"))
	_ = mw.Close()

	req := httptest.NewRequest(http.MethodPost, "/room", &body)
	req.Host = "localhost:8080"
	req.Header.Set("Content-Type", mw.FormDataContentType())
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 OK, got %d: %s", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), `"image":"http://localhost:8080/uploads/rooms/room_`) {
		t.Errorf("expected formatted room image URL in response, got %s", w.Body.String())
	}
	if len(repo.rooms) != 1 {
		t.Fatalf("expected 1 stored room, got %d", len(repo.rooms))
	}
	for _, stored := range repo.rooms {
		if !strings.HasPrefix(stored.Image, "room_") || strings.Contains(stored.Image, "/uploads/") {
			t.Errorf("expected bare room filename stored in DB repo, got %q", stored.Image)
		}
	}
}
