package housekeeping

import (
	"citramascoweb-backend/internal/modules/rooms/unit"
	"errors"
	"strings"
	"testing"
)

type mockHousekeepingRepo struct {
	units     map[string]*unit.RoomUnit
	tasks     map[string]*HousekeepingTask
	hkRoleIds []string
	ops       *mockOpsStore
}

func newMockHousekeepingRepo() *mockHousekeepingRepo {
	return &mockHousekeepingRepo{
		units: make(map[string]*unit.RoomUnit),
		tasks: make(map[string]*HousekeepingTask),
	}
}

func (m *mockHousekeepingRepo) GetDirtyRoomUnits() ([]unit.RoomUnit, error) {
	var out []unit.RoomUnit
	for _, u := range m.units {
		if unit.IsDirtyStatus(u.Status, u.RoomStatus) {
			cp := *u
			cp.OperationalStatus = unit.ResolveOperationalStatus(cp.Status, cp.RoomStatus)
			out = append(out, cp)
		}
	}
	return out, nil
}

func (m *mockHousekeepingRepo) GetRoomUnitById(id string) (*unit.RoomUnit, error) {
	u, ok := m.units[id]
	if !ok {
		return nil, errors.New("room unit not found")
	}
	cp := *u
	cp.OperationalStatus = unit.ResolveOperationalStatus(cp.Status, cp.RoomStatus)
	return &cp, nil
}

func (m *mockHousekeepingRepo) GetTasks(status, roomUnitId, assignedTo, shiftName string) ([]HousekeepingTask, error) {
	var out []HousekeepingTask
	for _, t := range m.tasks {
		if status != "" && t.Status != status {
			continue
		}
		if roomUnitId != "" && t.RoomUnitId != roomUnitId {
			continue
		}
		out = append(out, *t)
	}
	return out, nil
}

func (m *mockHousekeepingRepo) GetTaskById(id string) (*HousekeepingTask, error) {
	t, ok := m.tasks[id]
	if !ok {
		return nil, errors.New("housekeeping task not found")
	}
	cp := *t
	if u, exists := m.units[cp.RoomUnitId]; exists {
		ucp := *u
		cp.RoomUnit = &ucp
	}
	return &cp, nil
}

func (m *mockHousekeepingRepo) GetActiveTaskByRoomUnitId(roomUnitId string) (*HousekeepingTask, error) {
	for _, t := range m.tasks {
		if t.RoomUnitId == roomUnitId && (t.Status == TaskStatusPending || t.Status == TaskStatusAssigned || t.Status == TaskStatusInProgress) {
			return m.GetTaskById(t.Id)
		}
	}
	return nil, errors.New("not found")
}

func (m *mockHousekeepingRepo) CreateTask(task *HousekeepingTask) error {
	cp := *task
	m.tasks[task.Id] = &cp
	return nil
}

func (m *mockHousekeepingRepo) UpdateTask(task *HousekeepingTask) error {
	cp := *task
	m.tasks[task.Id] = &cp
	return nil
}

func (m *mockHousekeepingRepo) CompleteTaskAndMarkUnitClean(task *HousekeepingTask, roomUnitId string, completedByUserId *string, notes string) error {
	if task != nil {
		if stored, ok := m.tasks[task.Id]; ok {
			stored.Status = TaskStatusCompleted
			stored.CompletedByUserId = completedByUserId
			if strings.TrimSpace(notes) != "" {
				stored.Notes = strings.TrimSpace(notes)
			}
			for i := range stored.Assignees {
				stored.Assignees[i].Status = TaskStatusCompleted
			}
		}
	}
	if u, ok := m.units[roomUnitId]; ok {
		u.Status = unit.StatusVacantClean
		u.RoomStatus = &unit.RoomStatus{Id: "rs-vc", Code: "VC", Name: "Vacant Clean"}
	}
	return nil
}

func (m *mockHousekeepingRepo) GetHousekeepingRoleUserIds() ([]string, error) {
	return m.hkRoleIds, nil
}

func TestDirtyRoomShiftAssignmentAndCleaningFlow(t *testing.T) {
	repo := newMockHousekeepingRepo()
	repo.units["unit-101"] = &unit.RoomUnit{
		Id:         "unit-101",
		RoomId:     "room-std",
		RoomNumber: "101",
		Status:     unit.StatusDirty,
		IsActive:   true,
	}

	svc := NewHousekeepingService(repo, nil)

	// 1. Dirty rooms list includes Room 101
	dirtyList, err := svc.GetDirtyRooms()
	if err != nil {
		t.Fatalf("GetDirtyRooms failed: %v", err)
	}
	if len(dirtyList) != 1 || dirtyList[0].RoomUnit.RoomNumber != "101" || dirtyList[0].OperationalStatus != "Dirty" {
		t.Fatalf("expected dirty Room 101, got %+v", dirtyList)
	}

	// 2. Assigning Bobon (HK Shift 2: 15:00-23:00) at 4 Jan 11:00 must be rejected as off-shift
	_, err = svc.AssignDirtyRoom("reception-1", "", &AssignHousekeepingRequest{
		RoomUnitId: "unit-101",
		AssignedAt: "2026-01-04 11:00",
		Assignees: []AssigneeInput{
			{
				UserId:     "hk-bobon",
				StaffName:  "Bobon",
				ShiftName:  "HK Shift 2",
				ShiftStart: "15:00",
				ShiftEnd:   "23:00",
			},
		},
	})
	if err == nil || !strings.Contains(strings.ToLower(err.Error()), "not on shift") {
		t.Fatalf("expected off-shift rejection for Bobon at 11:00, got: %v", err)
	}

	// 3. Selecting & assigning Andi (HK Shift 1) and Budi (HK Shift 1) at 4 Jan 11:00 succeeds
	task, err := svc.AssignDirtyRoom("reception-1", "", &AssignHousekeepingRequest{
		RoomUnitId: "unit-101",
		AssignedAt: "2026-01-04 11:00",
		ShiftName:  "HK Shift 1",
		ShiftStart: "07:00",
		ShiftEnd:   "15:00",
		Assignees: []AssigneeInput{
			{UserId: "hk-andi", StaffName: "Andi", ShiftName: "HK Shift 1", ShiftStart: "07:00", ShiftEnd: "15:00"},
			{UserId: "hk-budi", StaffName: "Budi", ShiftName: "HK Shift 1", ShiftStart: "07:00", ShiftEnd: "15:00"},
		},
	})
	if err != nil {
		t.Fatalf("expected Shift 1 assignment to succeed, got: %v", err)
	}
	if task.Status != TaskStatusAssigned || len(task.Assignees) != 2 {
		t.Fatalf("expected assigned task with 2 assignees, got status=%q assignees=%d", task.Status, len(task.Assignees))
	}

	// 4. Unassigned HK staff (Bobon) cannot complete cleaning for Room 101
	_, err = svc.CompleteTask(task.Id, "hk-bobon", "housekeeping", &CompleteHousekeepingRequest{Notes: "Attempt by unassigned"})
	if err == nil || !strings.Contains(strings.ToLower(err.Error()), "assigned") {
		t.Fatalf("expected unassigned housekeeper completion to be blocked, got: %v", err)
	}

	// 5. Andi completes cleaning Room 101 -> Task completed and Room 101 status transitions to Vacant Clean
	completedTask, err := svc.CompleteTask(task.Id, "hk-andi", "housekeeping", &CompleteHousekeepingRequest{Notes: "Cleaned Room 101"})
	if err != nil {
		t.Fatalf("expected Andi CompleteTask to succeed, got: %v", err)
	}
	if completedTask.Status != TaskStatusCompleted {
		t.Fatalf("expected task status 'completed', got %q", completedTask.Status)
	}
	if repo.units["unit-101"].Status != unit.StatusVacantClean {
		t.Fatalf("expected Room 101 status 'vacant_clean', got %q", repo.units["unit-101"].Status)
	}
	if op := unit.ResolveOperationalStatus(repo.units["unit-101"].Status, repo.units["unit-101"].RoomStatus); op != "Vacant Clean" {
		t.Fatalf("expected operational status 'Vacant Clean', got %q", op)
	}
}
