package application

import (
	"context"
	"errors"
	"github.com/wyw14/cry037/internal/domain"
	"sync"
)

var ErrBatchKeyConflict = errors.New("acceptance batch key conflict")

type EquipmentWriter interface {
	InsertBatch(context.Context, []domain.ImportRow) error
	ExistingSerials(context.Context) (map[string]bool, error)
}
type Intake struct {
	writer    EquipmentWriter
	mu        sync.Mutex
	committed map[string]string
}

func NewIntake(w EquipmentWriter) *Intake { return &Intake{writer: w, committed: map[string]string{}} }
func (i *Intake) Confirm(ctx context.Context, key, digest string, rows []domain.ImportRow) (int, []domain.RowIssue, error) {
	i.mu.Lock()
	defer i.mu.Unlock()
	if old, ok := i.committed[key]; ok {
		if old != digest {
			return 0, nil, ErrBatchKeyConflict
		}
		if err := i.writer.InsertBatch(ctx, rows); err != nil {
			return 0, nil, err
		}
		return len(rows), nil, nil
	}
	existing, err := i.writer.ExistingSerials(ctx)
	if err != nil {
		return 0, nil, err
	}
	valid, issues := domain.Preflight(rows, existing)
	if len(issues) > 0 {
		return 0, issues, nil
	}
	if err = i.writer.InsertBatch(ctx, valid); err != nil {
		return 0, nil, err
	}
	i.committed[key] = digest
	return len(valid), nil, nil
}
