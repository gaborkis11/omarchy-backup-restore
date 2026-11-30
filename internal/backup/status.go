package backup

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/gaborkis11/omarchy-backup-restore/internal/i18n"
	"github.com/gaborkis11/omarchy-backup-restore/internal/manifest"
	"github.com/gaborkis11/omarchy-backup-restore/internal/sys"
)

// DefaultRemindDays: after this many days without a successful backup the
// status check warns (config remind_after_days).
const DefaultRemindDays = 3

// LastError is the most recent failed backup run.
type LastError struct {
	Time  time.Time `json:"time"`
	Dest  string    `json:"destination"`
	Error string    `json:"error"`
}

func errorPath(env *sys.Env, dest string) string {
	return filepath.Join(env.StateDir, "last-error-"+tagSafe(dest)+".json")
}

// SaveError records a failed run (shown by the status check and the menu).
func SaveError(env *sys.Env, dest string, err error) {
	if err == nil || os.MkdirAll(env.StateDir, 0o700) != nil {
		return
	}
	b, _ := json.MarshalIndent(LastError{Time: time.Now(), Dest: dest, Error: err.Error()}, "", "  ")
	for _, d := range []string{dest, "_any"} {
		_ = os.WriteFile(errorPath(env, d), b, 0o600)
	}
}

// ClearError forgets the failure after a successful run.
func ClearError(env *sys.Env, dest string) {
	_ = os.Remove(errorPath(env, dest))
	_ = os.Remove(errorPath(env, "_any"))
}

// LoadError returns the recorded failure ("" = any destination).
func LoadError(env *sys.Env, dest string) *LastError {
	if dest == "" {
		dest = "_any"
	}
	b, err := os.ReadFile(errorPath(env, dest))
	if err != nil {
		return nil
	}
	var e LastError
	if json.Unmarshal(b, &e) != nil {
		return nil
	}
	return &e
}

// Status tells how fresh the backups of a destination are.
type Status struct {
	Last   *manifest.Manifest
	Err    *LastError
	Age    time.Duration
	Stale  bool // no successful backup for longer than the reminder period
	Failed bool // the latest run failed
}

// GetStatus reads the local records ("" = any destination).
func GetStatus(env *sys.Env, dest string, remindDays int, now time.Time) Status {
	if remindDays <= 0 {
		remindDays = DefaultRemindDays
	}
	s := Status{Last: LoadLast(env, dest), Err: LoadError(env, dest)}
	if s.Last != nil {
		s.Age = now.Sub(s.Last.Created)
	}
	s.Stale = s.Last == nil || s.Age > time.Duration(remindDays)*24*time.Hour
	s.Failed = s.Err != nil && (s.Last == nil || s.Err.Time.After(s.Last.Created))
	return s
}

// Problem is a one-line warning, or "" when everything is fine.
func (s Status) Problem() string {
	switch {
	case s.Failed:
		return fmt.Sprintf(i18n.T("Az utolsó mentés nem sikerült (%s): %s"), s.Err.Time.Format("2006-01-02 15:04"), s.Err.Error)
	case s.Last == nil:
		return i18n.T("Erről a gépről még nem készült mentés.")
	case s.Stale:
		return fmt.Sprintf(i18n.T("%d napja nem volt sikeres mentés (utolsó: %s)."), int(s.Age.Hours()/24), s.Last.Created.Format("2006-01-02 15:04"))
	}
	return ""
}
