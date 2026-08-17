package application

import (
	"context"
	"errors"
	"github.com/wyw14/cry037/internal/domain"
	"github.com/wyw14/cry037/internal/repository"
	"testing"
)

func TestConfirmIsAtomicAndIdempotent(t *testing.T) {
	repo := repository.NewEquipmentMemory()
	svc := NewIntake(repo)
	rows := []domain.ImportRow{{Row: 1, Serial: "CAM-7", Category: "camera", Studio: "One"}}
	n, issues, err := svc.Confirm(context.Background(), "batch-7", "abc", rows)
	if err != nil || len(issues) > 0 || n != 1 {
		t.Fatalf("%d %v %v", n, issues, err)
	}
	n, _, err = svc.Confirm(context.Background(), "batch-7", "abc", rows)
	if err != nil || n != 1 || repo.Count() != 1 {
		t.Fatalf("retry count=%d stored=%d err=%v", n, repo.Count(), err)
	}
	if _, _, err = svc.Confirm(context.Background(), "batch-7", "changed", rows); !errors.Is(err, ErrBatchKeyConflict) {
		t.Fatal(err)
	}
}
func TestConfirmDoesNotPartiallyWriteInvalidRows(t *testing.T) {
	repo := repository.NewEquipmentMemory()
	svc := NewIntake(repo)
	rows := []domain.ImportRow{{Row: 1, Serial: "OK-1", Category: "camera"}, {Row: 2, Serial: "", Category: "camera"}}
	n, issues, err := svc.Confirm(context.Background(), "bad", "x", rows)
	if err != nil || n != 0 || len(issues) != 1 || repo.Count() != 0 {
		t.Fatalf("n=%d issues=%v count=%d err=%v", n, issues, repo.Count(), err)
	}
}

func TestConfirmRejectsCanonicalExistingSerialRegression(t *testing.T) {
	repo := repository.NewEquipmentMemory()
	svc := NewIntake(repo)
	_, _, _ = svc.Confirm(context.Background(), "seed", "one", []domain.ImportRow{{Row: 1, Serial: "CAM-001", Category: "camera"}})
	n, issues, err := svc.Confirm(context.Background(), "next", "two", []domain.ImportRow{{Row: 2, Serial: " cam- 001 ", Category: "camera"}})
	if err != nil {
		t.Fatal(err)
	}
	if n != 0 || len(issues) != 1 || issues[0].Code != "duplicate" || repo.Count() != 1 {
		t.Fatalf("n=%d issues=%v stored=%d", n, issues, repo.Count())
	}
}
