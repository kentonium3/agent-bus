package install

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/identity"
	"github.com/kentonium3/agent-bus/internal/platform"
)

// hostedCaptureLazy states which capture the hosted caller uses. The legacy
// lstatPinned path stat deferred the identity to its own self-comparison,
// which ran after the hook; the coherent platform capture loads it from one
// handle, closed before the hook runs.
const hostedCaptureLazy = false

var errHostedCaptureFixture = errors.New("fixture capture failure")

// setHostedFeatureSwapHook installs a synchronous hook for one serial test.
func setHostedFeatureSwapHook(t *testing.T, hook func(boundary, path string, info os.FileInfo) error) {
	t.Helper()
	previous := hostedFeatureSwapHook
	hostedFeatureSwapHook = hook
	t.Cleanup(func() { hostedFeatureSwapHook = previous })
}

// hostedSwapFixture is an original entry at path and an equivalent twin with
// its own identity, each observed through an independent, closed handle.
type hostedSwapFixture struct {
	path, twin, moved     string
	original, replacement os.FileInfo
}

func hostedFixtureID(t *testing.T, path string) os.FileInfo {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	info, err := f.Stat()
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		t.Fatal(err)
	}
	return info
}

func newHostedSwapFixture(t *testing.T, path string, create func(string)) hostedSwapFixture {
	t.Helper()
	fx := hostedSwapFixture{path: path, twin: path + ".twin", moved: path + ".moved"}
	create(fx.path)
	create(fx.twin)
	fx.original, fx.replacement = hostedFixtureID(t, fx.path), hostedFixtureID(t, fx.twin)
	if os.SameFile(fx.original, fx.replacement) {
		t.Fatal("original and twin share an identity")
	}
	a, aErr := os.ReadFile(fx.path)
	b, bErr := os.ReadFile(fx.twin)
	if aErr != nil || bErr != nil || !bytes.Equal(a, b) || !fx.original.Mode().IsRegular() ||
		fx.original.Mode().Type() != fx.replacement.Mode().Type() {
		t.Fatal("original and twin differ in type or contents")
	}
	if hostedSecurity(t, fx.path) != hostedSecurity(t, fx.twin) {
		t.Fatal("original and twin differ in owner or DACL")
	}
	return fx
}

// swap renames the original aside and the twin into its name, and confirms
// both renames before the caller resumes.
func (fx hostedSwapFixture) swap(t *testing.T) {
	t.Helper()
	if err := os.Rename(fx.path, fx.moved); err != nil {
		t.Fatalf("rename original aside: %v", err)
	}
	if err := os.Rename(fx.twin, fx.path); err != nil {
		t.Fatalf("rename twin into place: %v", err)
	}
	if !os.SameFile(hostedFixtureID(t, fx.path), fx.replacement) || !os.SameFile(hostedFixtureID(t, fx.moved), fx.original) {
		t.Fatal("the names do not identify the intended objects after the swap")
	}
}

// requireCaptured checks the capture handed to the hook without resolving a
// deferred identity: the legacy stat must still defer it, while a coherent
// capture already identifies the original.
func (fx hostedSwapFixture) requireCaptured(t *testing.T, info os.FileInfo) {
	t.Helper()
	pending, ok := hostedIdentityPending(info)
	if !ok {
		t.Fatal("cannot observe whether the capture deferred its identity")
	}
	if pending != hostedCaptureLazy {
		t.Fatalf("capture deferred its identity = %t, want %t", pending, hostedCaptureLazy)
	}
	if !hostedCaptureLazy && !os.SameFile(info, fx.original) {
		t.Fatal("coherent capture did not identify the original")
	}
}

// requireResolved checks the identity the caller holds after its own
// comparison ran. Only the legacy swap arm resolves the replacement.
func (fx hostedSwapFixture) requireResolved(t *testing.T, info os.FileInfo, swapped bool) {
	t.Helper()
	if pending, ok := hostedIdentityPending(info); !ok || pending {
		t.Errorf("caller identity is still deferred (observable %t)", ok)
		return
	}
	want, other, name := fx.original, fx.replacement, "original"
	if swapped && hostedCaptureLazy {
		want, other, name = fx.replacement, fx.original, "replacement"
	}
	if !os.SameFile(info, want) || os.SameFile(info, other) {
		t.Errorf("caller identity did not resolve to the %s", name)
		return
	}
	t.Logf("caller identity resolved to the %s", name)
}

var hostedSwapArms = []struct {
	name string
	swap bool
}{{"swap", true}, {"unchanged", false}}

// SC-001 pair 6: the record is replaced after its capture and before the real
// verified read.
func TestHostedFeatureRecordSwap(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("hosted swap pairs exercise Windows identity capture")
	}
	for _, arm := range hostedSwapArms {
		t.Run(arm.name, func(t *testing.T) {
			root := provisionHostedSuite(t)
			if _, err := ControllerConfigureWithHosted(identity.Families(), nil, CheckHostedTarget)(t.Context(), hostedOptions(root, "on", true), nil); err != nil {
				t.Fatal("cannot enable hosted fixture")
			}
			path := filepath.Join(root, hostedFeatureFile)
			body := snapshot(t, path).data
			fx := newHostedSwapFixture(t, path, func(name string) {
				if err := platform.WriteAtomicStrict(name, body, 0600); err != nil {
					t.Fatal(err)
				}
			})
			captured := 0
			setHostedFeatureSwapHook(t, func(boundary, got string, info os.FileInfo) error {
				if boundary == "read" && got == path {
					captured++
					fx.requireCaptured(t, info)
					if arm.swap {
						fx.swap(t)
					}
				}
				return nil
			})
			raw, info, health := readHostedFile(path, func(got string, before os.FileInfo) (*os.File, os.FileInfo, error) {
				fx.requireResolved(t, before, arm.swap)
				return platform.OpenVerifiedOwner(got, before)
			})
			if captured != 1 {
				t.Fatalf("record capture boundary reached %d times, want 1", captured)
			}
			t.Logf("record read health %s", health)
			if arm.swap {
				if health != "unsafe" || raw != nil || info != nil {
					t.Fatalf("record read accepted the replacement (health %s, replacement %t)",
						health, info != nil && os.SameFile(info, fx.replacement))
				}
				return
			}
			if health != "ok" || !bytes.Equal(raw, body) || info == nil || !os.SameFile(info, fx.original) {
				t.Fatalf("unchanged record read = health %s, want the original", health)
			}
		})
	}
}

// SC-001 pair 7: the existing lock is replaced after its capture and before
// acquisition, since the held lock denies delete sharing.
func TestHostedFeatureLockSwap(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("hosted swap pairs exercise Windows identity capture")
	}
	for _, arm := range hostedSwapArms {
		t.Run(arm.name, func(t *testing.T) {
			root := provisionHostedSuite(t)
			suite, err := openHostedSuite(root, "", "")
			if err != nil {
				t.Fatal("cannot open hosted fixture")
			}
			path := filepath.Join(root, hostedFeatureLock)
			if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
				t.Fatal(err)
			}
			fx := newHostedSwapFixture(t, path, func(name string) {
				f, err := platform.CreateOwnerOnly(name)
				if err != nil {
					t.Fatal(err)
				}
				if err := f.Close(); err != nil {
					t.Fatal(err)
				}
			})
			captured, attempts := 0, 0
			setHostedFeatureSwapHook(t, func(boundary, got string, info os.FileInfo) error {
				switch {
				case got != path:
				case boundary == "lock":
					captured++
					fx.requireCaptured(t, info)
					if arm.swap {
						fx.swap(t)
					}
				case boundary == "acquire":
					attempts++
					if info == nil {
						t.Error("lock acquisition attempted without a baseline")
					} else {
						fx.requireResolved(t, info, arm.swap)
					}
				}
				return nil
			})
			release, current, err := suite.lock(false)
			if err == nil {
				defer release()
			}
			if captured != 1 || attempts != 1 {
				t.Fatalf("lock reached capture %d and acquisition %d times, want 1 each", captured, attempts)
			}
			if arm.swap {
				if err == nil {
					t.Fatalf("lock acquired the replacement (replacement %t)", os.SameFile(current, fx.replacement))
				}
				requireRefusal(t, err, contract.CodeUnsafeLocation, map[string]string{"role": "config"})
				again, err := platform.LockWithin(path, false, 0)
				if err != nil || again() != nil {
					t.Fatal("refused lock was not released")
				}
				return
			}
			if err != nil || !os.SameFile(current, fx.original) {
				t.Fatalf("unchanged lock was not acquired on the original: %v", err)
			}
			if release() != nil {
				t.Fatal("cannot release the unchanged lock")
			}
		})
	}
}

// A record capture error other than confirmed absence must not read as an
// absent record.
func TestHostedFeatureRecordCaptureFailure(t *testing.T) {
	if errors.Is(errHostedCaptureFixture, os.ErrNotExist) {
		t.Fatal("fixture error must not confirm absence")
	}
	root := provisionHostedSuite(t)
	if _, err := ControllerConfigureWithHosted(identity.Families(), nil, CheckHostedTarget)(t.Context(), hostedOptions(root, "on", true), nil); err != nil {
		t.Fatal("cannot enable hosted fixture")
	}
	path := filepath.Join(root, hostedFeatureFile)
	setHostedFeatureSwapHook(t, func(boundary, got string, _ os.FileInfo) error {
		if boundary == "read" && got == path {
			return errHostedCaptureFixture
		}
		return nil
	})
	t.Run("capture-error", func(t *testing.T) {
		health := "unsafe"
		if runtime.GOOS != "windows" {
			health = "unreadable" // Unix keeps its Lstat classification.
		}
		requireHostedSetting(t, root, "unknown", "feature_record", health)
	})
	t.Run("absent", func(t *testing.T) {
		if err := os.Remove(path); err != nil {
			t.Fatal(err)
		}
		requireHostedSetting(t, root, "off", "default", "ok")
	})
}

// A lock capture error other than confirmed absence must refuse before any
// acquisition attempt; confirmed absence still creates and acquires the lock.
func TestHostedFeatureLockCaptureFailure(t *testing.T) {
	root := provisionHostedSuite(t)
	suite, err := openHostedSuite(root, "", "")
	if err != nil {
		t.Fatal("cannot open hosted fixture")
	}
	path := filepath.Join(root, hostedFeatureLock)
	fail, attempts := false, 0
	setHostedFeatureSwapHook(t, func(boundary, got string, _ os.FileInfo) error {
		switch {
		case got != path:
		case boundary == "lock" && fail:
			return errHostedCaptureFixture
		case boundary == "acquire":
			attempts++
		}
		return nil
	})
	reset := func(t *testing.T) {
		t.Helper()
		if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
			t.Fatal(err)
		}
	}
	t.Run("capture-error", func(t *testing.T) {
		reset(t)
		f, err := platform.CreateOwnerOnly(path)
		if err != nil || f.Close() != nil {
			t.Fatal("cannot create lock fixture")
		}
		fail, attempts = true, 0
		release, _, err := suite.lock(false)
		if err == nil {
			_ = release()
		}
		if attempts != 0 {
			t.Errorf("lock acquisition attempted %d times after a capture error", attempts)
		}
		requireRefusal(t, err, contract.CodeUnsafeLocation, map[string]string{"role": "config"})
	})
	t.Run("absent", func(t *testing.T) {
		reset(t)
		fail, attempts = false, 0
		release, current, err := suite.lock(false)
		if err != nil {
			t.Fatalf("absent lock was not created and acquired: %v", err)
		}
		defer release()
		if attempts != 1 || !current.Mode().IsRegular() {
			t.Fatalf("absent lock acquisition attempts %d, want 1 on a regular file", attempts)
		}
		if release() != nil {
			t.Fatal("cannot release the created lock")
		}
	})
}
