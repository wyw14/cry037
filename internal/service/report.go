package service

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"github.com/wyw14/cry037/internal/domain"
)

func ReportDigest(batch string, items []domain.Equipment) string {
	h := sha256.New()
	fmt.Fprint(h, batch)
	for _, e := range items {
		fmt.Fprintf(h, "|%s:%s:%d", e.Serial, e.Status, e.Version)
	}
	return hex.EncodeToString(h.Sum(nil))
}
