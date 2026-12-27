package api

import (
	"encoding/json"
	"fmt"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/adminsettings"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage/storagetest"
)

// Risk (NFR-002): two joins that run at once get one number, or one is
// skipped. 20 conversations join one project and role through the HTTP
// pipeline at the same moment; all are admitted, and their names carry
// exactly the numbers 1 to 20.
func TestJoinNumbersRace(t *testing.T) {
	const joins = 20
	f := newWiringFixtureWithConfig(t, storagetest.TempStore(t, Families(), nil), Config{
		Root: t.TempDir(), Clock: fixedClock(time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)),
		settings: settingsWith(t, func(file *adminsettings.File) { file.Projects[wiringProject].RoleLimits["worker"] = joins }),
	})
	names, failures := make([]string, joins), make([]string, joins)
	var group sync.WaitGroup
	for i := range joins {
		group.Go(func() {
			bearer := fmt.Sprintf("example-race-%02d", i)
			var joined struct {
				Data struct{ Intent core.IntentView }
			}
			w := f.post("session/join", wiringBase, bearer, map[string]any{"conversation_ref": bearer, "project": wiringProject,
				"role": "worker", "workspace_ref": "example-race-workspace", "bearer_sha256": wiringHash(bearer)})
			if err := json.Unmarshal(w.Body.Bytes(), &joined); err != nil || w.Code != 200 {
				failures[i] = fmt.Sprintf("join: HTTP %d, %v: %s", w.Code, err, w.Body)
				return
			}
			var minted struct {
				Data struct{ Session core.SessionView }
			}
			w = f.post("governance/acknowledge", wiringBase, "mint-"+bearer, map[string]any{"intent": joined.Data.Intent.ID, "digest": f.digest})
			if err := json.Unmarshal(w.Body.Bytes(), &minted); err != nil || w.Code != 200 || minted.Data.Session.Seat == nil {
				failures[i] = fmt.Sprintf("acknowledge: HTTP %d, %v: %s", w.Code, err, w.Body)
				return
			}
			names[i] = *minted.Data.Session.Seat
		})
	}
	group.Wait()
	var want []string
	for n := 1; n <= joins; n++ {
		want = append(want, fmt.Sprintf("example-workstation-%s-worker-%d", wiringProject, n))
	}
	slices.Sort(names)
	slices.Sort(want)
	if !slices.Equal(names, want) {
		t.Fatalf("names = %q\nwant %q\nfailures %q", names, want, failures)
	}
}
