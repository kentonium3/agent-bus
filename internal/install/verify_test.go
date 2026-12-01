package install

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/kentonium3/agent-bus/internal/contract"
)

func TestVerifyInstallRejectsAlteredExecutable(t *testing.T) {
	options, plan := approvedApply(t, "")
	useApplyChild(t, applyFixtureChild)
	applyFixture(t, options, contract.CodeOK)
	verify := map[string]string{"install-root": options["install-root"]}
	handler := Handlers()["install.verify"]
	result, err := handler(t.Context(), verify, nil)
	maintenanceOK(t, err)
	if result.Code != contract.CodeOK {
		t.Fatalf("verify result = %s", result.Code)
	}
	path := filepath.Join(options["install-root"], "releases", plan.Release.ID, installedBinaryName())
	maintenanceOK(t, os.WriteFile(path, []byte("altered release"), 0700))
	_, err = handler(t.Context(), verify, nil)
	assertReleaseRefusal(t, err, contract.CodeReleaseInvalid)
	assertApplyPointer(t, options["install-root"], plan.Release.ID)
}

func TestVerifyBinaryOnlyRejectsFailedHelpProbe(t *testing.T) {
	options, _ := approvedApply(t, "")
	useApplyChild(t, applyFixtureChild)
	applyFixture(t, options, contract.CodeOK)
	var probed bool
	useApplyChild(t, func(_ context.Context, _ string, args ...string) ([]byte, error) {
		probed = slices.Equal(args, []string{"--help"})
		return nil, errors.New("child exited with status 1")
	})
	_, err := verifyInstall(t.Context(), options, nil)
	assertReleaseRefusal(t, err, contract.CodeReleaseInvalid)
	if !probed {
		t.Fatal("verify did not probe --help")
	}
}
