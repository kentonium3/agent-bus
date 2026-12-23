package install

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"

	"github.com/kentonium3/agent-bus/internal/cli"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
	"github.com/kentonium3/agent-bus/internal/service"
	"github.com/kentonium3/agent-bus/internal/storage"
	"github.com/kentonium3/agent-bus/internal/storage/migrate"
)

type suiteStore struct {
	Format int    `json:"format"`
	Hat    string `json:"hat"`
	Origin string `json:"bus_origin"`
}

type machineSuite struct {
	journalSuite
	planController
	Store  suiteStore        `json:"store"`
	Action map[string]string `json:"store_action"`
}

var probeRootStatus = cli.ProbeRootStatus

var probeRootStamp = cli.ProbeRootStamp

func suiteBusy(bus, reason, instruction string) *contract.Refusal {
	return installBusy(reason).WithData(map[string]string{
		"reason": reason, "bus_root": platform.ToContractPath(bus), "instruction": instruction,
	})
}

func (p *approvalPlan) machineChoices(ctx context.Context, root string, record *pointerRecord) error {
	records, err := service.List(root)
	if err != nil || len(records) == 0 {
		return err
	}
	if record != nil && compareReleaseVersions(p.Release.Version, record.Current.Version) < 0 {
		return downgradeRefusal(record.Current.Version)
	}
	slices.SortFunc(records, func(a, b service.Record) int { return strings.Compare(a.BusRoot, b.BusRoot) })
	p.Steps = []string{"stage", "stop", "switch", "check", "start"}
	for _, rec := range records {
		bus, err := platform.FromContractPath(rec.BusRoot)
		if err != nil {
			return err
		}
		suite := machineSuite{journalSuite: journalSuite{rec.BusRoot, "stopped"}, planController: planController{rec.Unit, rec.Manager}}
		if err := suite.observe(ctx, root, bus, &rec); err != nil {
			return err
		}
		if suite.Store.Format != p.TargetFormat {
			kind := "migrate"
			args := []string{"--root", bus}
			if suite.Store.Format > p.TargetFormat {
				kind = "restore"
				snapshot := compatibleSnapshot(bus, suite.Store, p.TargetFormat)
				if snapshot == "" {
					return contract.Refuse(contract.CodeDowngradeRefused).WithData(map[string]any{
						"floor": suite.Store.Format, "bus_root": rec.BusRoot, "reason": "no_compatible_snapshot",
					})
				}
				args = append(args, "--snapshot", snapshot)
			}
			exe := filepath.Join(root, "releases", p.Release.ID, installedBinaryName())
			suite.Action = map[string]string{"kind": kind, "command": cli.ShellCommand(exe, append([]string{"controller", kind}, args...), runtime.GOOS == "windows")}
		}
		p.Suites = append(p.Suites, suite)
	}
	return nil
}

func (s *machineSuite) observe(ctx context.Context, root, bus string, rec *service.Record) error {
	stamp, err := offlinePlanStamp(bus)
	if err != nil && !errors.Is(err, storage.ErrServerRunning) {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, serviceStepTimeout)
	defer cancel()
	m, _, state := recordedUnit(ctx, root, bus, rec)
	if err == nil {
		if rec.Manager != service.NoManager && (m == nil || state == service.Unknown) {
			return installBusy("")
		}
		s.Store = suiteStore{stamp.Format, stamp.Hat, stamp.BusOrigin}
		if serviceRunning(state) {
			s.State = "running"
		}
		return nil
	}
	if m == nil || !service.OwnsRun(ctx, m, rec.Unit, bus, serviceStepTimeout) {
		return suiteBusy(bus, "controller_running", "Stop the controller for data.bus_root where it was started, then retry.")
	}
	format, hat, origin, err := probeRootStatus(ctx, bus)
	if err != nil {
		return suiteBusy(bus, "status_unreadable", "Restore operator status access for data.bus_root, then retry.")
	}
	s.State, s.Store = "running", suiteStore{format, hat, origin}
	return nil
}

func compatibleSnapshot(bus string, store suiteStore, target int) string {
	dir := filepath.Join(bus, "snapshots")
	entries, _ := os.ReadDir(dir)
	var best, taken string
	for _, entry := range entries {
		name, ok := strings.CutSuffix(entry.Name(), ".manifest.json")
		if !ok {
			continue
		}
		m, err := migrate.ReadManifest(dir, name)
		if err == nil && m.FormatVersion == target && m.Hat == store.Hat && m.Origin == store.Origin &&
			(m.TakenAt > taken || m.TakenAt == taken && name > best) {
			best, taken = name, m.TakenAt
		}
	}
	return best
}
