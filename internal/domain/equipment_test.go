package domain

import (
	"errors"
	"reflect"
	"testing"
	"time"
)

func TestPreflightRejectsCanonicalDuplicates(t *testing.T) {
	rows := []ImportRow{{Row: 1, Serial: " cam- 001 ", Category: "camera"}, {Row: 2, Serial: "CAM-001", Category: "camera"}, {Row: 3, Serial: "LGT-9", Category: "light"}}
	valid, issues := Preflight(rows, map[string]bool{"LGT-9": true})
	if len(valid) != 1 || valid[0].Serial != "CAM-001" || len(issues) != 2 {
		t.Fatalf("valid=%v issues=%v", valid, issues)
	}
}
func TestAvailableRequiresEveryCriticalCheck(t *testing.T) {
	e := Equipment{Status: Pending, Checks: []Check{{"power", true, true, ""}, {"grounding", true, false, ""}, {"label", false, true, ""}}}
	if !errors.Is(e.Decide(Available), ErrCriticalCheck) {
		t.Fatal("expected critical failure")
	}
}
func TestAssignPreservesMaintenanceStart(t *testing.T) {
	start := time.Date(2026, 8, 1, 0, 0, 0, 0, time.UTC)
	e := Equipment{MaintenanceStart: start}
	e.Assign("Li", "Studio-B")
	if !e.MaintenanceStart.Equal(start) {
		t.Fatal("maintenance start changed")
	}
}
func TestPendingByStudio(t *testing.T) {
	got := PendingByStudio([]Equipment{{ID: "b", Studio: "A", Status: Retest}, {ID: "a", Studio: "A", Status: Pending}, {ID: "c", Studio: "B", Status: Pending}}, "A")
	if !reflect.DeepEqual(got, []string{"a", "b"}) {
		t.Fatal(got)
	}
}

func TestPendingQueueExcludesRestrictedEquipmentRegression(t *testing.T) {
	got := PendingByStudio([]Equipment{{ID: "pending", Studio: "A", Status: Pending}, {ID: "limited", Studio: "A", Status: Restricted}, {ID: "retest", Studio: "A", Status: Retest}}, "A")
	if !reflect.DeepEqual(got, []string{"pending", "retest"}) {
		t.Fatalf("pending queue polluted: %v", got)
	}
}
