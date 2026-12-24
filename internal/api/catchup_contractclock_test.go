//go:build contractclock

package api

import (
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/adminsettings/settingstest"
	"github.com/kentonium3/agent-bus/internal/storage"
)

// CatchUpOperator is the operator bearer of a SeedCatchUpRoot controller.
const CatchUpOperator = wiringOperator

// SeedCatchUpRoot makes a stopped controller root with one live session per
// bearer. The tests in api_test start it with the harness's configuration.
func SeedCatchUpRoot(t *testing.T, at time.Time, bearers ...string) string {
	t.Helper()
	root, _ := controllerFixture(t, nil)
	settingstest.Write(t, root, wiringSettings())
	store, err := storage.Open(root, Families(), storage.Options{})
	attachMust(t, err)
	f := newWiringFixtureWithConfig(t, store, Config{Root: root, Clock: fixedClock(at)})
	for _, bearer := range bearers {
		f.mint(f.join(bearer, "example-workspace"), bearer)
	}
	attachMust(t, store.Close())
	return root
}

// Risk: a controller that nobody asked to wrap serves something else than its
// ordinary handler, or the wrapper gets no working delayed flush.
func TestCatchUpWrapsOnlyOnRequest(t *testing.T) {
	store, app := fixture(t)
	h := testHandler(store, app)
	if got := (Config{}).withCatchUp(h, store); got != h {
		t.Fatalf("handler without a wrapper = %T", got)
	}
	var cfg Config
	wrapped := http.NewServeMux()
	cfg.CatchUp = func(next http.Handler, deferSync func(func() error) error) http.Handler {
		ran := false
		if err := deferSync(func() error {
			ran = true
			// Only the store's own delayed flush refuses a second one.
			if err := store.DeferSync(func() error { return nil }); !errors.Is(err, storage.ErrSyncDeferred) {
				t.Errorf("a second delayed flush during the wrapper's: %v", err)
			}
			return nil
		}); err != nil || !ran || next != h {
			t.Errorf("wrapper got handler %T, flush %v, ran %t", next, err, ran)
		}
		return wrapped
	}
	if got := cfg.withCatchUp(h, store); got != wrapped {
		t.Fatalf("handler with a wrapper = %T", got)
	}
}
