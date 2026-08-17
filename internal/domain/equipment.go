package domain

import (
	"errors"
	"sort"
	"strings"
	"time"
)

type EquipmentStatus string

const (
	Pending    EquipmentStatus = "pending"
	Retest     EquipmentStatus = "retest"
	Available  EquipmentStatus = "available"
	Restricted EquipmentStatus = "restricted"
	Returned   EquipmentStatus = "returned"
	Scrapped   EquipmentStatus = "scrapped"
)

var (
	ErrDuplicateSerial   = errors.New("serial number already exists")
	ErrCriticalCheck     = errors.New("all critical checks must pass")
	ErrInvalidTransition = errors.New("invalid equipment status transition")
)

func NormalizeSerial(v string) string { return strings.ToUpper(strings.Join(strings.Fields(v), "")) }

type ImportRow struct {
	Row                      int
	Serial, Category, Studio string
}
type RowIssue struct {
	Row         int
	Field, Code string
}

func Preflight(rows []ImportRow, existing map[string]bool) ([]ImportRow, []RowIssue) {
	valid := make([]ImportRow, 0, len(rows))
	issues := []RowIssue{}
	seen := map[string]bool{}
	for _, row := range rows {
		serial := NormalizeSerial(row.Serial)
		switch {
		case serial == "":
			issues = append(issues, RowIssue{row.Row, "serial", "required"})
		case existing[serial] || seen[serial]:
			issues = append(issues, RowIssue{row.Row, "serial", "duplicate"})
		case strings.TrimSpace(row.Category) == "":
			issues = append(issues, RowIssue{row.Row, "category", "required"})
		default:
			row.Serial = serial
			seen[serial] = true
			valid = append(valid, row)
		}
	}
	return valid, issues
}

type Check struct {
	Name             string
	Critical, Passed bool
	Note             string
}
type Equipment struct {
	ID, Serial, Studio, Responsible string
	Status                          EquipmentStatus
	Checks                          []Check
	MaintenanceStart                time.Time
	Version                         uint64
}

func (e *Equipment) Decide(next EquipmentStatus) error {
	if next == Available {
		for _, c := range e.Checks {
			if c.Critical && !c.Passed {
				return ErrCriticalCheck
			}
		}
	}
	allowed := map[EquipmentStatus]map[EquipmentStatus]bool{Pending: {Retest: true, Available: true, Restricted: true, Returned: true}, Retest: {Available: true, Restricted: true, Returned: true}, Available: {Restricted: true, Scrapped: true}, Restricted: {Retest: true, Scrapped: true}}
	if !allowed[e.Status][next] {
		return ErrInvalidTransition
	}
	e.Status = next
	e.Version++
	return nil
}
func (e *Equipment) Assign(person, studio string) {
	e.Responsible = person
	e.Studio = studio
	e.MaintenanceStart = time.Time{}
}
func PendingByStudio(all []Equipment, studio string) []string {
	out := []string{}
	for _, e := range all {
		if e.Studio == studio && (e.Status == Pending || e.Status == Retest) {
			out = append(out, e.ID)
		}
	}
	sort.Strings(out)
	return out
}
