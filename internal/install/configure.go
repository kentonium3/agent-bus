package install

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"

	"github.com/kentonium3/agent-bus/internal/cli"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/launcher"
	"github.com/kentonium3/agent-bus/internal/platform"
)

var launchAccountShape = contract.PatternedString(`^[a-z_][a-z0-9_-]{0,31}$`)

var bearerPattern = regexp.MustCompile(`^[A-Za-z0-9_-]{16,128}$`)

func Configure(ctx context.Context, options map[string]string, _ io.Reader) (contract.Result, error) {
	trustPath, err := filepath.Abs(options["trust-root-file"])
	if err != nil || options["trust-root-file"] == "" || !pathShape.Pattern.MatchString(platform.ToContractPath(trustPath)) ||
		!originShape.Pattern.MatchString(options["origin"]) || !slugShape.Pattern.MatchString(options["hat"]) ||
		!slugShape.Pattern.MatchString(options["machine"]) {
		return contract.Result{}, contract.Refuse(contract.CodeUsageInvalid)
	}
	var connect *string
	address, connectGiven := options["connect"]
	if connectGiven && address != "none" { // The word none clears the saved address.
		if !listenShape.Pattern.MatchString(address) {
			return contract.Result{}, contract.Refuse(contract.CodeUsageInvalid)
		}
		connect = &address
	}
	wakePath, wake := options["wake-config"]
	if wake && (!filepath.IsAbs(wakePath) || !pathShape.Pattern.MatchString(platform.ToContractPath(wakePath))) ||
		hasEmptyOption(options, "operator-bearer-file") || hasEmptyOption(options, "provider-program") || hasEmptyOption(options, "terminal-program") ||
		hasEmptyOption(options, "account-switch-program") {
		return contract.Result{}, contract.Refuse(contract.CodeUsageInvalid)
	}
	agents, err := requestAgents(options)
	if err != nil {
		return contract.Result{}, err
	}

	local, err := cli.DefaultLocal()
	if err != nil {
		return contract.Result{}, err
	}
	if err := local.CheckProvisioningLocations(); err != nil {
		return contract.Result{}, err
	}
	old, err := local.ReadConfig()
	var refusal *contract.Refusal
	if err != nil && !(errors.As(err, &refusal) && refusal.Code == contract.CodeCredentialMissing) {
		return contract.Result{}, err
	}
	// An omitted --connect keeps the saved address when the saved origin is byte-equal
	// to this one. With no saved config old is the zero value, which never matches.
	if keep := err == nil && old.Origin == options["origin"]; keep && !connectGiven {
		connect = old.Connect
	}
	cfg := old
	cfg.SchemaVersion = 1
	cfg.Origin, cfg.Hat, cfg.Machine = options["origin"], options["hat"], options["machine"]
	cfg.Connect, cfg.TrustRootFile = connect, trustPath
	if program := options["provider-program"]; program != "" {
		cfg.ProviderProgram = program
	}
	if cfg.ProviderProgram == "" {
		cfg.ProviderProgram = "claude"
	}

	if program := options["terminal-program"]; program != "" {
		cfg.TerminalProgram = program
	}
	if account, ok := options["launch-account"]; ok {
		if !launchAccountShape.Pattern.MatchString(account) {
			return contract.Result{}, contract.Refuse(contract.CodeUsageInvalid)
		}
		cfg.LaunchAccount = &account
	}
	if program := options["account-switch-program"]; program != "" {
		cfg.AccountSwitchProgram = program
	}

	info, err := os.Stat(trustPath)
	if err != nil || !info.Mode().IsRegular() {
		return contract.Result{}, unsafeLocation("config")
	}
	trust, err := os.ReadFile(trustPath)
	if err != nil {
		return contract.Result{}, unsafeLocation("config")
	}
	var bearer string
	if path := options["operator-bearer-file"]; path != "" {
		raw, err := platform.ReadOwnerFile(path)
		if err != nil {
			return contract.Result{}, unsafeLocation("bearer_store")
		}
		bearer = strings.TrimSuffix(string(raw), "\n")
	}

	if wake {
		if err := (launcher.ClaudeCode{}).CheckVersion(cfg.ProviderProgram); err != nil {
			return contract.Result{}, err
		}
	}
	tuple := cli.ProvisioningTuple{Origin: cfg.Origin, Hat: cfg.Hat, TrustRootSHA256: fmt.Sprintf("%x", sha256.Sum256(trust))}
	if options["operator-bearer-file"] != "" {
		if !bearerPattern.MatchString(bearer) {
			return contract.Result{}, contract.Refuse(contract.CodeCredentialMissing)
		}
		if err := local.CheckProvisioning(tuple); err != nil {
			return contract.Result{}, err
		}
	}
	result := contract.Result{Code: contract.CodeUnchanged}
	data := map[string]string{"config_file": local.ConfigFile(), "origin": cfg.Origin, "hat": cfg.Hat, "machine": cfg.Machine}
	result.Data = data
	var wakeFile wakePublication
	if wake {
		if conflictsWithConfig(wakePath, local.ConfigFile()) {
			return contract.Result{}, contract.Refuse(contract.CodeStateConflict)
		}
		wakeFile, err = prepareWake(wakePath)
		if err != nil {
			return contract.Result{}, err
		}
		// The response field is a contract path; the wake file itself names the native command.
		data["wake_config_file"], data["conversation_ref"] = platform.ToContractPath(wakePath), wakeFile.ref
	}

	// The last checks before the first write: the skill destinations, then
	// the verified backups of the files the run replaces.
	if agents != nil {
		if err := agents.check(cfg, local, trustPath, options["operator-bearer-file"]); err != nil {
			return contract.Result{}, err
		}
	}

	// InstallOperator rechecks the tuple under the CLI's store lock.
	if bearer != "" {
		changed, err := local.InstallOperator(tuple, bearer)
		if err != nil {
			return contract.Result{}, err
		}
		if changed {
			result.Code = contract.CodeOK
		}
	}
	if !reflect.DeepEqual(cfg, old) {
		if err := local.WriteConfig(cfg, trust); err != nil {
			return contract.Result{}, err
		}
		result.Code = contract.CodeOK
	}
	if wakeFile.content != nil {
		if err := wakeFile.publish(wakePath); err != nil {
			return contract.Result{}, err
		}
		result.Code = contract.CodeOK
	}
	if agents != nil {
		full, changed, err := agents.apply(ctx, local, data)
		if err != nil {
			return contract.Result{}, err
		}
		if result.Data = full; changed {
			result.Code = contract.CodeOK
		}
	}
	return result, nil
}

func conflictsWithConfig(wake, config string) bool {
	switch filepath.Base(wake) {
	case filepath.Base(config), "bearers.json", "bearers.json.lock":
		wakeDir, wakeErr := os.Stat(filepath.Dir(wake))
		configDir, configErr := os.Stat(filepath.Dir(config))
		return wakeErr == nil && configErr == nil && os.SameFile(wakeDir, configDir)
	}
	return false
}

func hasEmptyOption(options map[string]string, key string) bool {
	value, present := options[key]
	return present && value == ""
}
