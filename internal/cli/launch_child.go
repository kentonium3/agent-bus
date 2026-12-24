package cli

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"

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
	// Only the agent id is compared; the bearer is never read out.
	if len(input.Agents) != 0 && (store.Base == nil || !slices.Contains(input.Agents, store.Base.Agent)) {
		if refusal, ok := errors.AsType[*contract.Refusal](err); err == nil || ok && refusal.Code == contract.CodeCredentialMissing {
			return launcher.ChildResult{Failure: "identity"}
		}
	}
	if err != nil {
		return failure
	}
	if input.Mode == "" {
		return launcher.ChildResult{}
	}
	if err := checkProfile(launchProfile(terminal, store.tuple(), input.Title), store, input); err != nil {
		if refusal, ok := errors.AsType[*contract.Refusal](err); ok && refusal.Code == contract.CodeStateConflict {
			return launcher.ChildResult{Failure: "continuity"}
		}
		return failure
	}
	return launcher.ChildResult{}
}

// checkProfile reads a launch profile and changes nothing.
func checkProfile(profile *Local, store bearerStore, input launcher.ChildInput) error {
	if err := checkProvisioningPath(filepath.Dir(profile.configDir), "config", true); err != nil {
		return err
	}
	if err := profile.CheckProvisioningLocations(); err != nil {
		return err
	}
	child, err := profile.loadBearers()
	if err != nil {
		return err
	}
	return checkLaunchProfile(child, store, input)
}

// attended checks the operator's base bearer and the seat's profile under the
// operator's config directory. It runs before anything is reserved, and again
// under the launch lock.
func (a *launchAccount) attended(input launcher.ChildInput) (*Local, bearerStore, error) {
	store, err := a.base(input)
	if err != nil {
		return nil, store, err
	}
	config, err := filepath.Abs(a.local.configDir) // The provider runs in the workspace, not here.
	if err != nil {
		return nil, store, unsafeLocation("config")
	}
	dir := launcher.TerminalProfileDir(filepath.Join(config, "attended"), store.Origin, store.Hat, input.Title)
	profile := NewLocal(dir, dir)
	return profile, store, checkProfile(profile, store, input)
}

// attendedLaunch gives an attended provider the seat's base-only profile
// (SP-328). Its environment is the operator's with only the client directory
// replaced, so every other tool resolves its config as in the operator's shell.
func (a *launchAccount) attendedLaunch(input launcher.ChildInput) (launcher.Launch, error) {
	profile, store, err := a.attended(input)
	if err != nil {
		return launcher.Launch{}, err
	}
	client := platform.ClientDirVariable
	spec, err := a.provider(profile, store, input, a.config.ProviderProgram, map[string]string{client: profile.configDir})
	// Nothing inherited may select a profile, carry the operator bearer or name its store.
	inherited := slices.DeleteFunc(os.Environ(), func(entry string) bool { // Windows names ignore case.
		name, value, _ := strings.Cut(entry, "=")
		return name == client || runtime.GOOS == "windows" && strings.EqualFold(name, client) ||
			namesPath(value, filepath.Clean(a.local.bearerFile()), runtime.GOOS == "windows") || store.Operator != nil && strings.Contains(value, store.Operator.Bearer)
	})
	spec.Environment = append(inherited, client+"="+profile.configDir)
	return spec, err
}

// namesPath reports whether value names path, as a whole or inside it. On
// Windows either separator and any letter case spell the same path.
func namesPath(value, path string, windows bool) bool {
	if windows {
		spell := func(s string) string { return strings.ToLower(strings.ReplaceAll(s, `\`, "/")) }
		value, path = spell(value), spell(path)
	}
	return strings.Contains(value, path)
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
	spec, err := a.provider(local, store, input, provider, map[string]string{})
	if err != nil {
		return err
	}
	home := filepath.Dir(local.configDir)
	spec.Environment = []string{"HOME=" + os.Getenv("HOME"), "XDG_CONFIG_HOME=" + home, "XDG_STATE_HOME=" + home}
	_, err = terminal.Start(ctx, spec)
	return err
}

// provider initializes the base-only profile, writes the launch material into
// it and builds the provider's launch. Both backends use it.
func (a *launchAccount) provider(local *Local, store bearerStore, input launcher.ChildInput, program string, env map[string]string) (launcher.Launch, error) {
	if err := a.initializeProfile(local, store, input); err != nil {
		return launcher.Launch{}, err
	}
	config, err := writeLaunchMaterial(local, input, env)
	if err != nil {
		return launcher.Launch{}, err
	}
	return launcher.ProviderLaunch(input, program, config)
}

// writeLaunchMaterial stores the launch proof and the private MCP config
// under the profile's config directory.
func writeLaunchMaterial(local *Local, input launcher.ChildInput, env map[string]string) (string, error) {
	dir := launchMaterial(local, input.ID)
	if err := ensureDirectory(dir, "config"); err != nil {
		return "", err
	}
	if err := platform.WriteAtomic(filepath.Join(dir, "proof"), []byte(input.Proof), 0600); err != nil {
		return "", err
	}
	binary, err := os.Executable()
	if err != nil {
		return "", err
	}
	config := filepath.Join(dir, "mcp.json")
	raw := jsonValue(map[string]any{"mcpServers": map[string]any{"agent-bus": map[string]any{
		"command": binary, "args": []string{"attach", "--launch-id", input.ID, "--conversation", input.Conversation}, "env": env,
	}}})
	return config, platform.WriteAtomic(config, raw, 0600)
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
			return (entry.Seat == input.Seat || entry.Seat == "") && (input.Conversation == "" || entry.ConversationRef == input.Conversation) && retryKey.Pattern.MatchString(entry.Bearer)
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
		foreign := func(entry sessionEntry) bool { return entry.Seat != "" && entry.Seat != input.Seat }
		changed := child.Base == nil || *child.Base != *store.Base || slices.ContainsFunc(child.Sessions, foreign)
		child.Sessions = slices.DeleteFunc(child.Sessions, foreign) // Another seat's session is never handed over.
		if child.Base == nil || child.Base.Agent != store.Base.Agent {
			child.Sessions, child.Pending = nil, nil
		}
		child.Origin, child.Hat, child.TrustRootSHA256, child.Base = store.Origin, store.Hat, store.TrustRootSHA256, store.Base
		return changed, nil
	})
}
