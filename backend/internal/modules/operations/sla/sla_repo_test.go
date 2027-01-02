package sla

import (
	"citramascoweb-backend/internal/testutil"
	"database/sql/driver"
	"errors"
	"testing"

	"gorm.io/gorm"
)

func TestSLARepository(t *testing.T) {
	db, state, err := testutil.NewStubDB()
	if err != nil {
		t.Fatalf("NewStubDB failed: %v", err)
	}
	repo := NewSLARepository(db)

	state.SetResult([]string{"id", "name", "category", "priority"}, [][]driver.Value{{"p-1", "Clean", "hk", "high"}})
	if _, err := repo.FindPolicies(); err != nil {
		t.Fatalf("FindPolicies failed: %v", err)
	}
	if _, err := repo.FindPolicyById("p-1"); err != nil {
		t.Fatalf("FindPolicyById failed: %v", err)
	}
	if err := repo.CreatePolicy(&SLAPolicy{Id: "p-2", Name: "P2"}); err != nil {
		t.Fatalf("CreatePolicy failed: %v", err)
	}
	if err := repo.UpdatePolicy(&SLAPolicy{Id: "p-2", Name: "P2u"}); err != nil {
		t.Fatalf("UpdatePolicy failed: %v", err)
	}
	if err := repo.DeletePolicy("p-2"); err != nil {
		t.Fatalf("DeletePolicy failed: %v", err)
	}

	state.Reset()
	state.QueueResult([]string{"count"}, [][]driver.Value{{int64(1)}})
	state.QueueResult([]string{"id", "title", "status"}, [][]driver.Value{{"t-1", "Clean", "pending"}})
	if tasks, total, err := repo.FindTasks("pending", "cleaning", "hk-1", 0, 0); err != nil || total != 1 || len(tasks) != 1 {
		t.Fatalf("FindTasks failed: total=%d len=%d err=%v", total, len(tasks), err)
	}
	state.SetResult([]string{"id", "title", "status"}, [][]driver.Value{{"t-1", "Clean", "pending"}})
	if _, err := repo.FindTaskById("t-1"); err != nil {
		t.Fatalf("FindTaskById failed: %v", err)
	}
	state.QueueError(gorm.ErrRecordNotFound)
	if _, err := repo.FindTaskById("missing"); err == nil || err.Error() != "task not found" {
		t.Errorf("expected 'task not found', got %v", err)
	}
	if err := repo.CreateTask(&OperationalTask{Id: "t-2"}); err != nil {
		t.Fatalf("CreateTask failed: %v", err)
	}
	if err := repo.UpdateTask(&OperationalTask{Id: "t-2"}); err != nil {
		t.Fatalf("UpdateTask failed: %v", err)
	}
	if err := repo.DeleteTask("t-2"); err != nil {
		t.Fatalf("DeleteTask failed: %v", err)
	}

	state.SetResult([]string{"id", "staff_id", "department"}, [][]driver.Value{{"s-1", "hk-1", "hk"}})
	if _, err := repo.FindPerformanceSnapshots("2026-01-01", "2026-01-31"); err != nil {
		t.Fatalf("FindPerformanceSnapshots failed: %v", err)
	}
	if err := repo.SavePerformanceSnapshot(&StaffSLAPerformanceDaily{Id: "s-2"}); err != nil {
		t.Fatalf("SavePerformanceSnapshot failed: %v", err)
	}
	if err := repo.MarkRoomUnitVacantClean("u-1"); err != nil {
		t.Fatalf("MarkRoomUnitVacantClean failed: %v", err)
	}

	state.SetError(errors.New("db fail"))
	if _, err := repo.FindPolicyById("x"); err == nil {
		t.Errorf("expected error from FindPolicyById")
	}
}
