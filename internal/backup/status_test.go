package backup

import (
	"errors"
	"io"
	"log"
	"strings"
	"testing"
	"time"

	"github.com/gaborkis11/omarchy-backup-restore/internal/manifest"
	"github.com/gaborkis11/omarchy-backup-restore/internal/sys"
)

func TestStatus(t *testing.T) {
	env := &sys.Env{StateDir: t.TempDir(), Log: log.New(io.Discard, "", 0)}
	now := time.Now()
	if st := GetStatus(env, "nas", 3, now); st.Problem() == "" {
		t.Error("mentés nélkül figyelmeztetni kell")
	}
	m := manifest.New("r1")
	m.Created = now.Add(-24 * time.Hour)
	if err := SaveLast(env, "nas", m); err != nil {
		t.Fatal(err)
	}
	if p := GetStatus(env, "nas", 3, now).Problem(); p != "" {
		t.Errorf("friss mentés, mégis: %s", p)
	}
	if st := GetStatus(env, "nas", 3, now.Add(4*24*time.Hour)); !st.Stale || !strings.Contains(st.Problem(), "5") {
		t.Errorf("régi mentés: %+v %s", st, st.Problem())
	}
	SaveError(env, "nas", errors.New("NAS offline"))
	if st := GetStatus(env, "", 3, now); !st.Failed || !strings.Contains(st.Problem(), "NAS offline") {
		t.Errorf("hibás futás: %s", st.Problem())
	}
	ClearError(env, "nas")
	if st := GetStatus(env, "nas", 3, now); st.Failed {
		t.Error("siker után a hibát el kell felejteni")
	}
}
