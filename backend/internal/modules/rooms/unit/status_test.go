package unit

import (
	"testing"
)

func TestIsRoomStatusInput(t *testing.T) {
	valid := []string{"VC", "VD", "OC", "OD", "OOO", "OOS", "DND", "SO", "Vacant Clean", "Vacant Dirty", "Occupied Clean", "Occupied Dirty", "Out of Order", "Out of Service", "Do Not Disturb", "Sleep Out"}
	for _, v := range valid {
		if !IsRoomStatusInput(v) {
			t.Errorf("expected %q to be a room status input", v)
		}
	}
	invalid := []string{"", "available", "occupied", "dirty", "maintenance", "reserved", "bogus"}
	for _, v := range invalid {
		if IsRoomStatusInput(v) {
			t.Errorf("expected %q to be rejected as a room status input", v)
		}
	}
}

func TestNormalizeStatusInput(t *testing.T) {
	cases := map[string]string{
		"VC":           "VC",
		"vc":           "VC",
		"Vacant Clean": "VC",
		"vacant clean": "VC",
		"available":    "VC",
		"VD":           "VD",
		"vd":           "VD",
		"dirty":        "VD",
		"vacant_dirty": "VD",
		"oc":           "OC",
		"occupied":     "OC",
		"od":           "OD",
		"ooo":          "OOO",
		"oos":          "OOS",
		"dnd":          "DND",
		"so":           "SO",
		"reserved":     StatusReserved,
	}
	for input, want := range cases {
		got, ok := NormalizeStatusInput(input)
		if !ok || got != want {
			t.Errorf("NormalizeStatusInput(%q) = (%q, %v), want (%q, true)", input, got, ok, want)
		}
	}
	if _, ok := NormalizeStatusInput("bogus"); ok {
		t.Errorf("expected bogus to be rejected")
	}
}

func TestIsDirtyStatus(t *testing.T) {
	dirty := []string{"VD", "OD", "vd", "od", "dirty", "vacant_dirty", "occupied_dirty"}
	for _, v := range dirty {
		if !IsDirtyStatus(v, nil) {
			t.Errorf("expected %q to be dirty", v)
		}
	}
	clean := []string{"VC", "OC", "OOO", "OOS", "DND", "SO", ""}
	for _, v := range clean {
		if IsDirtyStatus(v, nil) {
			t.Errorf("expected %q to be clean", v)
		}
	}
}

func TestIsOccupiedStatus(t *testing.T) {
	for _, v := range []string{"OC", "OD", "oc", "occupied"} {
		if !IsOccupiedStatus(v, nil) {
			t.Errorf("expected %q to be occupied", v)
		}
	}
	for _, v := range []string{"VC", "VD", "OOO", "OOS", ""} {
		if IsOccupiedStatus(v, nil) {
			t.Errorf("expected %q to not be occupied", v)
		}
	}
}

func TestIsMaintenanceStatus(t *testing.T) {
	for _, v := range []string{"OOO", "OOS", "ooo", "oos"} {
		if !IsMaintenanceStatus(v, nil) {
			t.Errorf("expected %q to be maintenance", v)
		}
	}
	for _, v := range []string{"VC", "VD", "OC", "OD", ""} {
		if IsMaintenanceStatus(v, nil) {
			t.Errorf("expected %q to not be maintenance", v)
		}
	}
}

func TestIsVacantCleanStatus(t *testing.T) {
	if !IsVacantCleanStatus("VC", nil) {
		t.Errorf("expected VC to be vacant clean")
	}
	if IsVacantCleanStatus("VD", nil) || IsVacantCleanStatus("OC", nil) {
		t.Errorf("expected VD/OC to not be vacant clean")
	}
}

func TestCanonicalStatusAndCode(t *testing.T) {
	cases := map[string]string{
		"VC":             "VC",
		"VD":             "VD",
		"OC":             "OC",
		"OD":             "OD",
		"OOO":            "OOO",
		"OOS":            "OOS",
		"DND":            "DND",
		"SO":             "SO",
		"Vacant Clean":   "VC",
		"Occupied Dirty": "OD",
		"reserved":       StatusReserved,
	}
	for input, want := range cases {
		dbStatus, masterCode, ok := CanonicalStatusAndCode(input)
		if !ok {
			t.Fatalf("CanonicalStatusAndCode(%q) not ok", input)
		}
		if dbStatus != want {
			t.Errorf("CanonicalStatusAndCode(%q) dbStatus = %q, want %q", input, dbStatus, want)
		}
		if want == StatusReserved {
			if masterCode != "" {
				t.Errorf("CanonicalStatusAndCode(%q) masterCode = %q, want empty", input, masterCode)
			}
		} else if masterCode != want {
			t.Errorf("CanonicalStatusAndCode(%q) masterCode = %q, want %q", input, masterCode, want)
		}
	}
	if _, _, ok := CanonicalStatusAndCode("bogus"); ok {
		t.Errorf("expected bogus to be rejected")
	}
}

func TestStatusWithRoomStatus(t *testing.T) {
	rs := &RoomStatus{Code: "VD", Name: "Vacant Dirty"}
	if !IsDirtyStatus("VC", rs) {
		t.Errorf("expected room status VD to be dirty")
	}
	rs2 := &RoomStatus{Code: "VC", Name: "Vacant Clean"}
	if IsDirtyStatus("VC", rs2) {
		t.Errorf("expected VC not dirty")
	}
	if !IsVacantCleanStatus("VD", rs2) {
		t.Errorf("expected room status VC to be vacant clean")
	}
}
