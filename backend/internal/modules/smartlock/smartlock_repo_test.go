package smartlock

import (
	"citramascoweb-backend/internal/testutil"
	"database/sql/driver"
	"errors"
	"testing"
)

func TestSmartLockRepository(t *testing.T) {
	db, state, err := testutil.NewStubDB()
	if err != nil {
		t.Fatalf("NewStubDB failed: %v", err)
	}
	repo := NewSmartLockRepository(db)

	state.QueueResult([]string{"id", "room_unit_id", "credential_type", "status"}, [][]driver.Value{{"c-1", "u-1", "pin", "active"}})
	if _, err := repo.FindCredentialsByUnit("u-1"); err != nil {
		t.Fatalf("FindCredentialsByUnit failed: %v", err)
	}
	state.QueueResult([]string{"id", "room_unit_id", "credential_type", "status"}, [][]driver.Value{{"c-1", "u-1", "pin", "active"}})
	if _, err := repo.FindCredentialsByReservation("r-1"); err != nil {
		t.Fatalf("FindCredentialsByReservation failed: %v", err)
	}
	if err := repo.CreateCredential(&RoomAccessCredential{Id: "c-2", RoomUnitId: "u-1"}); err != nil {
		t.Fatalf("CreateCredential failed: %v", err)
	}
	if err := repo.UpdateCredential(&RoomAccessCredential{Id: "c-2", Status: "revoked"}); err != nil {
		t.Fatalf("UpdateCredential failed: %v", err)
	}
	state.QueueResult([]string{"id", "room_unit_id", "credential_type", "status"}, [][]driver.Value{{"c-1", "u-1", "pin", "active"}})
	if _, err := repo.FindCredentialById("c-1"); err != nil {
		t.Fatalf("FindCredentialById failed: %v", err)
	}

	state.Reset()
	state.QueueResult([]string{"count"}, [][]driver.Value{{int64(1)}})
	state.QueueResult([]string{"id", "room_unit_id", "credential_type", "success"}, [][]driver.Value{{"l-1", "u-1", "pin", true}})
	if logs, total, err := repo.FindLogs("u-1", 0, 0); err != nil || total != 1 || len(logs) != 1 {
		t.Fatalf("FindLogs failed: total=%d len=%d err=%v", total, len(logs), err)
	}
	if err := repo.CreateLog(&RoomAccessLog{Id: "l-2", RoomUnitId: "u-1"}); err != nil {
		t.Fatalf("CreateLog failed: %v", err)
	}

	state.SetError(errors.New("db fail"))
	if _, err := repo.FindCredentialById("x"); err == nil {
		t.Errorf("expected error from FindCredentialById")
	}
}
