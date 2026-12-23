package testutil

import (
	"database/sql/driver"
	"errors"
	"testing"
)

func TestNewStubDB(t *testing.T) {
	db, state, err := NewStubDB()
	if err != nil {
		t.Fatalf("NewStubDB failed: %v", err)
	}
	if db == nil || state == nil {
		t.Fatal("expected non-nil db and state")
	}

	state.QueueResult([]string{"id", "name"}, [][]driver.Value{{"1", "alpha"}})
	var row struct {
		ID   string
		Name string
	}
	if err := db.Raw("SELECT id, name FROM demo WHERE id = ?", "1").Scan(&row).Error; err != nil {
		t.Fatalf("expected scan to succeed, got: %v", err)
	}
	if row.ID != "1" || row.Name != "alpha" {
		t.Fatalf("unexpected row: %+v", row)
	}

	wantErr := errors.New("boom")
	state.QueueError(wantErr)
	if err := db.Exec("DELETE FROM demo WHERE id = ?", "1").Error; !errors.Is(err, wantErr) {
		t.Fatalf("expected queued error %v, got %v", wantErr, err)
	}
}
