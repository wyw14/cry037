package repository

import (
	"context"
	"github.com/wyw14/cry037/internal/domain"
	"sync"
)

type EquipmentMemory struct {
	mu       sync.RWMutex
	bySerial map[string]domain.ImportRow
}

func NewEquipmentMemory() *EquipmentMemory {
	return &EquipmentMemory{bySerial: map[string]domain.ImportRow{}}
}
func (m *EquipmentMemory) ExistingSerials(context.Context) (map[string]bool, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := map[string]bool{}
	for k := range m.bySerial {
		out[k] = true
	}
	return out, nil
}
func (m *EquipmentMemory) InsertBatch(_ context.Context, rows []domain.ImportRow) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, r := range rows {
		m.bySerial[domain.NormalizeSerial(r.Serial)] = r
	}
	return nil
}
func (m *EquipmentMemory) Count() int { m.mu.RLock(); defer m.mu.RUnlock(); return len(m.bySerial) }
