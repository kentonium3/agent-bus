package api

import (
	"crypto/sha256"
	"crypto/tls"
	"encoding/hex"
	"errors"
	"io"
	"maps"
	"os"
	"path/filepath"
	"slices"

	"github.com/kentonium3/agent-bus/internal/adminsettings"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/governance"
	"github.com/kentonium3/agent-bus/internal/manager"
	"github.com/kentonium3/agent-bus/internal/platform"
	"github.com/kentonium3/agent-bus/internal/status"
	"github.com/kentonium3/agent-bus/internal/storage"
)

// startRefused writes a refused start to the service log and returns it. A
// store another controller holds is not logged: that controller is serving.
func startRefused(logger *platform.Logger, err error) error {
	var refusal *contract.Refusal
	if errors.As(err, &refusal) && !errors.Is(err, storage.ErrServerRunning) {
		logger.Log("error", "api", "start", platform.Fields{Status: "refused", Code: string(refusal.Code)})
	}
	return err
}

// formatRefused is the run's refusal of a store at another format. Every
// start path decides in one place: the migrate command is named for a format
// that command accepts, and for no other. The run's response has no member
// for a command past 300 characters, so that one is left out and
// from_version remains.
func formatRefused(version any, requested string) error {
	err := adminsettings.StoreFormat(version, storage.CurrentFormat, requested)
	var refusal *contract.Refusal
	if errors.As(err, &refusal) && refusal.Command == "" {
		delete(refusal.Data.(map[string]any), "command")
	}
	return err
}

// settingsFacts reads from the store what a settings file is compared with:
// every project with the roles of its policy, every program with its
// projects, and the active commitments each role owns.
func settingsFacts(tx *storage.Tx, policies *governance.Service, commitments *manager.Service) (adminsettings.Facts, error) {
	facts := adminsettings.Facts{Roles: map[string][]string{}, Programs: map[string][]string{}, Owned: map[string]map[string][]string{}}
	each := func(family string, visit func(id string) error) error {
		for after := ""; ; {
			page, err := tx.InspectRecords(family, after, 100)
			if err != nil {
				return err
			}
			for _, item := range page.Items {
				if err := visit(item.ID); err != nil {
					return err
				}
			}
			if after = page.Next; after == "" {
				return nil
			}
		}
	}
	err := each("governance/projects", func(project string) error {
		roles, err := policies.ProjectRoles(tx, project)
		facts.Roles[project], facts.Owned[project] = []string{}, map[string][]string{}
		for _, role := range roles {
			facts.Roles[project] = append(facts.Roles[project], role.Role)
			owned, err := commitments.Owned(tx, project, core.SessionView{Role: role.Role})
			if err != nil {
				return err
			}
			facts.Owned[project][role.Role] = owned
		}
		return err
	})
	if err != nil {
		return facts, err
	}
	return facts, each("governance/programs", func(program string) error {
		view, _, err := policies.Program(tx, program)
		facts.Programs[program] = view.Projects
		return err
	})
}

// SettingsFacts reads those facts from the store of a stopped controller. It
// returns nil when the store cannot be read now: a controller holds it, or it
// is not at the format this binary runs.
func SettingsFacts(path string) (facts *adminsettings.Facts, err error) {
	root, err := platform.OpenOwnerRoot(path)
	if err != nil {
		return nil, err
	}
	defer root.Close()
	store, err := storage.Open(root.Name(), Families(), storage.Options{ReadOnly: true, OpenFile: platform.VerifiedDatabase(root)})
	var format *storage.FormatError
	if errors.Is(err, storage.ErrServerRunning) || errors.As(err, &format) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, store.Close()) }()
	policies := governance.New(store.Owner("governance"), nil, governance.Deps{})
	commitments := manager.New(store.Owner("manager"), nil, manager.Deps{})
	err = store.View(func(tx *storage.Tx) error {
		read, err := settingsFacts(tx, policies, commitments)
		facts = &read
		return err
	})
	return facts, err
}

// settingsStatus is the status read of the loaded settings. The file part is
// fixed at start: status reports what the controller runs on, whatever the
// file on disk says now. The findings are read afresh, so a project, program
// or commitment created since start is counted.
func settingsStatus(root string, settings *adminsettings.Settings, policies *governance.Service, commitments *manager.Service) func(*storage.Tx) (status.Settings, error) {
	if abs, err := filepath.Abs(root); err == nil {
		root = abs
	}
	digest := sha256.Sum256(settings.Bytes())
	file := status.SettingsFile{Path: platform.ToContractPath(adminsettings.Path(root)), SHA256: hex.EncodeToString(digest[:]), SchemaVersion: adminsettings.SchemaVersion}
	return func(tx *storage.Tx) (status.Settings, error) {
		out := status.Settings{File: file}
		facts, err := settingsFacts(tx, policies, commitments)
		if err != nil {
			return out, err
		}
		findings := settings.Findings(facts)
		for _, u := range findings.Unmatched {
			out.Unmatched = append(out.Unmatched, status.SettingsUnmatched(u))
		}
		for _, c := range findings.Constrained {
			out.Constrained = append(out.Constrained, status.SettingsConstrained(c))
		}
		for _, r := range findings.DefaultLimit {
			out.DefaultLimit = append(out.DefaultLimit, status.SettingsRole(r))
		}
		for _, w := range settings.Warnings(slices.Collect(maps.Keys(facts.Roles))) {
			if w.Kind == adminsettings.KindShortLease {
				out.ShortLease = append(out.ShortLease, status.SettingsWarning{Project: w.Project, Reason: w.Reason, Seconds: w.Seconds})
			} else {
				out.Combinations = append(out.Combinations, status.SettingsWarning{Project: w.Project, Reason: w.Reason, Pointers: w.Pointers})
			}
		}
		return out, nil
	}
}

func controllerCertificate(ep endpoint) (tls.Certificate, error) {
	path, err := platform.VerifiedPath(ep.PrivateKey)
	if err != nil {
		return tls.Certificate{}, err
	}
	key, err := platform.OpenOwnerOnly(path)
	if err != nil {
		return tls.Certificate{}, err
	}
	defer key.Close()
	info, err := key.Stat()
	if err == nil {
		err = platform.MatchOwnerPath(path, info)
	}
	if err != nil {
		return tls.Certificate{}, err
	}
	private, err := io.ReadAll(key)
	if err != nil {
		return tls.Certificate{}, err
	}
	cert, err := os.ReadFile(ep.Certificate)
	if err != nil {
		return tls.Certificate{}, err
	}
	return tls.X509KeyPair(cert, private)
}
