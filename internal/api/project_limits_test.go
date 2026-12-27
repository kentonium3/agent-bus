package api

import (
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/adminsettings"
	"github.com/kentonium3/agent-bus/internal/storage"
	"github.com/kentonium3/agent-bus/internal/storage/storagetest"
)

// Risk (NFR-005, C-001): project.limits answers a credential that is not the
// operator's, so an agent reads every project's limits; or the read makes a
// domain write. Each non-operator kind is refused by name below. The
// pipeline's own lockout bookkeeping on authentication is not a domain write
// and is left out of the comparison.
func TestProjectLimitsOperatorOnly(t *testing.T) {
	const (
		open         = "example-open"
		session      = "example-limits-session"
		registration = "example-limits-registration"
	)
	f := newWiringFixtureWithConfig(t, storagetest.TempStore(t, Families(), nil), Config{
		Root: t.TempDir(), Clock: fixedClock(time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)),
		settings: settingsWith(t, func(file *adminsettings.File) {
			entry := file.Projects[wiringProject]
			entry.SeatMaximum = new(3)
			file.Projects[wiringProject] = entry
			file.SignalDelivery = map[string]map[string]adminsettings.SignalLevel{"power": {}}
		}),
	})
	f.ok(f.post("project/configure", wiringOperator, "limits-open", map[string]any{"action": "create", "project": open}), http.StatusOK, nil)
	f.mint(f.join(session, "example-limits-workspace"), session)
	f.ok(f.post("identity/issue", wiringOperator, "limits-registration", map[string]any{
		"bearer_sha256": wiringHash(registration), "max_registrations": 1, "expires_in_seconds": 600,
	}), http.StatusCreated, nil)
	f.ok(f.post("signal/issue", wiringOperator, "limits-producer", map[string]any{
		"name": "ups", "types": []string{"power"}, "bearer_sha256": wiringHash(signalProducer),
	}), http.StatusCreated, nil)
	read := func(bearer string) *httptest.ResponseRecorder {
		return respond(f.h, onConnection(request(http.MethodGet, "/v1/project/limits", "", bearer), hostPeer, controllerAddr))
	}
	// domain is every family's record count and newest write, except the
	// lockout rows. No write at all leaves the store generation where it was.
	domain := func() (stats []storage.FamilyStat, generation uint64) {
		t.Helper()
		if err := f.store.View(func(tx *storage.Tx) error {
			all, err := tx.FamilyStats()
			for _, stat := range all {
				if stat.Name != "identity/lockouts" {
					stats = append(stats, stat)
				}
			}
			generation = tx.Generation()
			return err
		}); err != nil {
			t.Fatal(err)
		}
		return stats, generation
	}
	before, generation := domain()

	type limit struct {
		Value  *int
		Source string
	}
	var data struct {
		Projects []struct {
			Project     string
			SeatMaximum limit `json:"seat_maximum"`
			Roles       []struct {
				Role, Source string
				Limit        int
			}
		}
	}
	w := read(wiringOperator)
	f.ok(w, http.StatusOK, &data)
	if len(data.Projects) != 2 || data.Projects[0].Project != open || data.Projects[1].Project != wiringProject {
		t.Fatalf("projects: %s", w.Body)
	}
	if got := data.Projects[0]; got.SeatMaximum.Value != nil || got.SeatMaximum.Source != adminsettings.SourceBuiltIn || len(got.Roles) != 0 {
		t.Errorf("a project with no maximum and no policy: %s", w.Body)
	}
	got := data.Projects[1]
	if got.SeatMaximum.Value == nil || *got.SeatMaximum.Value != 3 || got.SeatMaximum.Source != adminsettings.SourceProjects {
		t.Errorf("seat maximum: %s", w.Body)
	}
	if len(got.Roles) != 1 || got.Roles[0].Role != "worker" || got.Roles[0].Limit != 4 || got.Roles[0].Source != adminsettings.SourceProjects {
		t.Errorf("roles: %s", w.Body)
	}
	if _, after := domain(); after != generation {
		t.Errorf("the operator's read wrote to the store: generation %d, was %d", after, generation)
	}

	for _, tc := range []struct{ risk, bearer string }{
		{"an agent with no session reads the limits with its base credential", wiringBase},
		{"a seated agent reads the limits with its session credential", session},
		{"a machine that is not yet enrolled reads the limits with a registration credential", registration},
		{"a signal producer reads the limits with its producer credential", signalProducer},
	} {
		t.Run(tc.risk, func(t *testing.T) {
			assertRefusal(t, read(tc.bearer), "project.limits", forbidden("operator"))
		})
	}
	f.ok(read(wiringOperator), http.StatusOK, nil)
	if after, _ := domain(); !reflect.DeepEqual(after, before) {
		t.Errorf("the reads changed a domain family:\n got %+v\nwant %+v", after, before)
	}
	// There is no write surface: the route answers no other method.
	if w := f.post("project/limits", wiringOperator, "limits-write", map[string]any{"project": wiringProject, "seat_maximum": 9}); w.Code != http.StatusMethodNotAllowed {
		t.Errorf("POST: HTTP %d %s", w.Code, w.Body)
	}
}
