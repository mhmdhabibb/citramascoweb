package housekeeping

import (
	"citramascoweb-backend/internal/testutil"
	"database/sql/driver"
	"errors"
	"testing"

	"gorm.io/gorm"
)

func TestHousekeepingRepository(t *testing.T) {
	db, state, err := testutil.NewStubDB()
	if err != nil {
		t.Fatalf("NewStubDB failed: %v", err)
	}
	repo := NewHousekeepingRepository(db)

	state.SetResult([]string{"id", "room_number", "status", "is_active"}, [][]driver.Value{
		{"u-1", "101", "dirty", true},
		{"u-2", "102", "vacant_clean", true},
	})
	dirty, err := repo.GetDirtyRoomUnits()
	if err != nil || len(dirty) != 1 || dirty[0].Id != "u-1" {
		t.Fatalf("GetDirtyRoomUnits failed: len=%d err=%v", len(dirty), err)
	}
	if u, err := repo.GetRoomUnitById("u-1"); err != nil || u.Id != "u-1" {
		t.Fatalf("GetRoomUnitById failed: %v", err)
	}
	state.QueueError(gorm.ErrRecordNotFound)
	if _, err := repo.GetRoomUnitById("missing"); err == nil || err.Error() != "room unit not found" {
		t.Errorf("expected 'room unit not found', got %v", err)
	}

	state.Reset()
	state.QueueResult([]string{"id", "task_number", "room_unit_id", "status"}, [][]driver.Value{{"t-1", "HK-1", "u-1", TaskStatusAssigned}})
	if _, err := repo.GetTasks("assigned", "u-1", "hk-1", "Shift 1"); err != nil {
		t.Fatalf("GetTasks failed: %v", err)
	}
	state.QueueResult([]string{"id", "task_number", "room_unit_id", "status"}, [][]driver.Value{{"t-1", "HK-1", "u-1", TaskStatusAssigned}})
	if task, err := repo.GetTaskById("t-1"); err != nil || task.Id != "t-1" {
		t.Fatalf("GetTaskById failed: %v", err)
	}
	state.QueueError(gorm.ErrRecordNotFound)
	if _, err := repo.GetTaskById("missing"); err == nil || err.Error() != "housekeeping task not found" {
		t.Errorf("expected 'housekeeping task not found', got %v", err)
	}
	state.QueueResult([]string{"id", "task_number", "room_unit_id", "status"}, [][]driver.Value{{"t-1", "HK-1", "u-1", TaskStatusAssigned}})
	if _, err := repo.GetActiveTaskByRoomUnitId("u-1"); err != nil {
		t.Fatalf("GetActiveTaskByRoomUnitId failed: %v", err)
	}

	task := &HousekeepingTask{
		Id:         "t-2",
		RoomUnitId: "u-1",
		Status:     TaskStatusAssigned,
		Assignees:  []HousekeepingTaskAssignee{{Id: "a-1", UserId: "hk-1"}},
	}
	if err := repo.CreateTask(task); err != nil {
		t.Fatalf("CreateTask failed: %v", err)
	}
	if err := repo.UpdateTask(task); err != nil {
		t.Fatalf("UpdateTask failed: %v", err)
	}
	userId := "hk-1"
	if err := repo.CompleteTaskAndMarkUnitClean(task, "u-1", &userId, "done"); err != nil {
		t.Fatalf("CompleteTaskAndMarkUnitClean failed: %v", err)
	}

	state.SetResult([]string{"user_id"}, [][]driver.Value{{"hk-1"}})
	ids, err := repo.GetHousekeepingRoleUserIds()
	if err != nil || len(ids) != 1 {
		t.Fatalf("GetHousekeepingRoleUserIds failed: ids=%v err=%v", ids, err)
	}

	state.SetError(errors.New("db fail"))
	if _, err := repo.GetDirtyRoomUnits(); err == nil {
		t.Errorf("expected error from GetDirtyRoomUnits")
	}
}
