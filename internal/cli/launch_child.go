package cli

import (
	"context"
	"errors"
	"io"
	"os"
	"os/user"
	"path/filepath"
	"slices"
	"strconv"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/launcher"
	"github.com/kentonium3/agent-bus/internal/platform"
)

func LaunchChildMain(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	var account launchAccount
	return launcher.ChildMain(args, stdin, stdout, stderr, account.programs, account.check, account.startProvider, platform.WriteAtomic)
}

type launchAccount struct {
	local  *Local
	config Config
}

func (a *launchAccount) programs() (string, string, error) {
	local, err := DefaultLocal()
	if err != nil {
		return "", "", err
	}
	cfg, err := local.ReadConfig()
	a.local, a.config = local, cfg
	return cfg.TerminalProgram, cfg.ProviderProgram, err
}

func (a *launchAccount) base(input launcher.ChildInput) (bearerStore, error) {
	var store bearerStore
	if input.Machine != a.config.Machine {
		return store, contract.Refuse(contract.CodeInsecureEndpoint)
	}
	expected := ProvisioningTuple{input.Origin, input.Hat, input.TrustRootSHA256}
	if _, err := connectTarget(a.config, nil, &expected); err != nil {
		return store, err
	}
	if input.Mode == "" { // Probe and stop establish identity but send no proof.
		return store, nil
	}
	store, err := a.local.loadBearers()
	if err != nil {
		return store, err
	}
	if store.tuple() != expected || store.Base == nil || !retryKey.Pattern.MatchString(store.Base.Bearer) {
		return store, contract.Refuse(contract.CodeCredentialMissing)
	}
	return store, nil
}

func (a *launchAccount) check(terminal launcher.Terminal, input launcher.ChildInput) launcher.ChildResult {
	failure := launcher.ChildResult{Failure: "prerequisite", Program: "launch_account"}
	store, err := a.base(input)
	if err != nil {
		return failure
	}
	if input.Mode == "" {
		return launcher.ChildResult{}
	}
	profile := launchProfile(terminal, store.tuple(), input.Title)
	if checkProvisioningPath(filepath.Dir(profile.configDir), "config", true) != nil ||
		profile.CheckProvisioningLocations() != nil {
		return failure
	}
	child, err := profile.loadBearers()
	if err != nil {
		return failure
	}
	if err := checkLaunchProfile(child, store, input); err != nil {
		if refusal, ok := errors.AsType[*contract.Refusal](err); ok && refusal.Code == contract.CodeStateConflict {
			return launcher.ChildResult{Failure: "continuity"}
		}
		return failure
	}
	return launcher.ChildResult{}
}

func launchMaterial(local *Local, id string) string {
	return filepath.Join(local.configDir, "launches", id)
}

func (a *launchAccount) startProvider(ctx context.Context, terminal launcher.Terminal, input launcher.ChildInput, provider string) error {
	if !contract.ValidLaunchID(input.ID) || !conversationRef.Pattern.MatchString(input.Conversation) ||
		!retryKey.Pattern.MatchString(input.Proof) || input.Mode != "new" && input.Mode != "resume" {
		return contract.Refuse(contract.CodeRequestInvalid)
	}
	store, err := a.base(input)
	if err != nil {
		return err
	}
	local := launchProfile(terminal, store.tuple(), input.Title)
	if err := a.initializeProfile(local, store, input); err != nil {
		return err
	}
	dir := launchMaterial(local, input.ID)
	if err := ensureDirectory(dir, "config"); err != nil {
		return err
	}
	if err := platform.WriteAtomic(filepath.Join(dir, "proof"), []byte(input.Proof), 0600); err != nil {
		return err
	}
	binary, err := os.Executable()
	if err != nil {
		return err
	}
	config := filepath.Join(dir, "mcp.json")
	raw := jsonValue(map[string]any{"mcpServers": map[string]any{"agent-bus": map[string]any{
		"command": binary, "args": []string{"attach", "--launch-id", input.ID, "--conversation", input.Conversation}, "env": map[string]string{},
	}}})
	if err := platform.WriteAtomic(config, raw, 0600); err != nil {
		return err
	}
	spec, err := launcher.ProviderLaunch(input, provider, config)
	if err != nil {
		return err
	}
	home := filepath.Dir(local.configDir)
	spec.Environment = []string{"HOME=" + os.Getenv("HOME"), "XDG_CONFIG_HOME=" + home, "XDG_STATE_HOME=" + home}
	_, err = terminal.Start(ctx, spec)
	return err
}

func launchProfile(terminal launcher.Terminal, bus ProvisioningTuple, title string) *Local {
	profile := launcher.TerminalProfileDir(filepath.Dir(terminal.Socket), bus.Origin, bus.Hat, title)
	return NewLocal(profile, profile)
}

func checkLaunchProfile(child, store bearerStore, input launcher.ChildInput) error {
	if child.SchemaVersion != 0 && (child.tuple() != store.tuple() || child.Operator != nil) {
		return contract.Refuse(contract.CodeInsecureEndpoint)
	}
	if input.Mode == "resume" && (child.Base == nil || child.Base.Agent != store.Base.Agent ||
		!slices.ContainsFunc(child.Sessions, func(entry sessionEntry) bool {
			return (input.Conversation == "" || entry.ConversationRef == input.Conversation) && retryKey.Pattern.MatchString(entry.Bearer)
		})) {
		return contract.Refuse(contract.CodeStateConflict)
	}
	return nil
}

func (a *launchAccount) initializeProfile(target *Local, store bearerStore, input launcher.ChildInput) error {
	if err := ensureDirectory(filepath.Dir(target.configDir), "config"); err != nil {
		return err
	}
	return target.mutateBearers(func(child *bearerStore) (bool, error) {
		if err := checkLaunchProfile(*child, store, input); err != nil {
			return false, err
		}
		cfg := a.config
		cfg.LaunchAccount, cfg.AccountSwitchProgram = nil, ""
		if err := target.WriteConfig(cfg, nil); err != nil {
			return false, err
		}
		changed := child.Base == nil || *child.Base != *store.Base
		if child.Base == nil || child.Base.Agent != store.Base.Agent {
			child.Sessions, child.Pending = nil, nil
		}
		child.Origin, child.Hat, child.TrustRootSHA256, child.Base = store.Origin, store.Hat, store.TrustRootSHA256, store.Base
		return changed, nil
	})
}

// HostedTargetUID resolves the controller's launch account for this suite.
func HostedTargetUID(root string) (string, error) {
	ep, err := readEndpoint(root)
	if err != nil || os.Geteuid() < 0 {
		return "", contract.Refuse(contract.CodeCouldNotCheck)
	}
	local, err := DefaultLocal()
	if err != nil {
		return "", contract.Refuse(contract.CodeCouldNotCheck)
	}
	cfg, err := local.ReadConfig()
	if err != nil {
		if refusal, ok := errors.AsType[*contract.Refusal](err); !ok || refusal.Code != contract.CodeCredentialMissing {
			return "", contract.Refuse(contract.CodeCouldNotCheck)
		}
	} else if cfg.Hat == ep.Hat && cfg.Origin == ep.Origin && cfg.LaunchAccount != nil {
		if _, err := connectTarget(cfg, ep, nil); err != nil {
			// The matching config selected a launch account whose endpoint trust could not be verified.
			return "", contract.Refuse(contract.CodeCouldNotCheck)
		}
		account, err := user.Lookup(*cfg.LaunchAccount)
		if err != nil {
			return "", contract.Refuse(contract.CodeCouldNotCheck)
		}
		return account.Uid, nil
	}
	return strconv.Itoa(os.Geteuid()), nil
}
