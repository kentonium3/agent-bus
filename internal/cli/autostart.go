package cli

import (
	"path/filepath"

	"github.com/kentonium3/agent-bus/internal/contract"
)

// The autostart commands are local operator commands and no agent surface (P18).
// internal/install handles these two; autostart run registers itself likewise.
func init() {
	classes[operator] += " autostart.enable autostart.disable"
	commands = append(commands,
		define("autostart.enable", "", noBearer, 0, false, installRootOption, ""),
		define("autostart.disable", "", noBearer, 0, false, installRootOption, ""))
	commandDescriptions["autostart.enable"] = "Register the unit that starts or resumes this profile's autostart seats on this machine at boot or login. It starts nothing now."
	commandDescriptions["autostart.disable"] = "Remove this profile's autostart unit. Running seats keep running."
}

// Homes returns the profile's configuration and state homes, which an
// autostart unit hands to its runner as XDG_CONFIG_HOME and XDG_STATE_HOME.
func (l *Local) Homes() (config, state string) {
	return filepath.Dir(l.configDir), filepath.Dir(l.stateDir)
}

// OperatorConfig reads the profile's client configuration for a command that
// acts as the operator. With no configuration or no operator credential it
// refuses credential_missing, naming the profile and the command to rerun.
func (l *Local) OperatorConfig(rerun string) (Config, error) {
	cfg, err := l.ReadConfig()
	if err == nil {
		var st bearerStore
		if st, err = l.loadBearers(); err == nil && (st.Operator == nil || st.Operator.Bearer == "") {
			err = contract.Refuse(contract.CodeCredentialMissing)
		}
	}
	if bare, ok := err.(*contract.Refusal); ok && bare.Code == contract.CodeCredentialMissing && bare.Data == nil {
		profile := l.OperatorProfile()
		err = contract.Refuse(contract.CodeCredentialMissing).WithData(map[string]any{"profile": profile}).
			WithCommand(OperatorCommand(profile, rerun))
	}
	return cfg, err
}
