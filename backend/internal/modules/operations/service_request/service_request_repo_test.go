package service_request

import (
	"citramascoweb-backend/internal/testutil"
	"database/sql/driver"
	"errors"
	"testing"
)

func TestServiceRequestRepository(t *testing.T) {
	db, state, err := testutil.NewStubDB()
	if err != nil {
		t.Fatalf("NewStubDB failed: %v", err)
	}
	repo := NewServiceRequestRepository(db)

	if err := repo.Create(&ServiceRequest{Id: "sr-1", RoomId: "r-1", Title: "Towel"}); err != nil {
		t.Fatalf("Create failed: %v", err)
	}

	state.QueueResult([]string{"id", "room_id", "title", "status"}, [][]driver.Value{{"sr-1", "r-1", "Towel", "pending_reception"}})
	if items, err := repo.GetAll("pending_reception"); err != nil || len(items) != 1 {
		t.Fatalf("GetAll filtered failed: len=%d err=%v", len(items), err)
	}
	state.QueueResult([]string{"id", "room_id", "title", "status"}, [][]driver.Value{{"sr-1", "r-1", "Towel", "pending_reception"}})
	if items, err := repo.GetAll("all"); err != nil || len(items) != 1 {
		t.Fatalf("GetAll all failed: len=%d err=%v", len(items), err)
	}
	state.QueueResult([]string{"id", "room_id", "title", "status"}, [][]driver.Value{{"sr-1", "r-1", "Towel", "pending_reception"}})
	if item, err := repo.GetById("sr-1"); err != nil || item.Id != "sr-1" {
		t.Fatalf("GetById failed: %v", err)
	}
	if err := repo.AssignTask("sr-1", "hk-1", "Please clean", "high"); err != nil {
		t.Fatalf("AssignTask failed: %v", err)
	}
	if err := repo.CompleteTask("sr-1", 25000, 40, true, "late"); err != nil {
		t.Fatalf("CompleteTask failed: %v", err)
	}
	if err := repo.Cancel("sr-1"); err != nil {
		t.Fatalf("Cancel failed: %v", err)
	}

	state.SetError(errors.New("db fail"))
	if _, err := repo.GetById("missing"); err == nil {
		t.Errorf("expected error from GetById")
	}
}
