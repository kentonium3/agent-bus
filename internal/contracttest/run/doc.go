// Package run executes contract vectors against one managed or external target.
//
// The action registry shares capability checks between preflight and execution.
// Managed runs support a fault-injecting TLS relay, a loopback CONNECT proxy,
// the fake provider and attach lifecycle, an in-process provider double,
// and stopped-store access through stoppedstore. The HTTP client and
// heartbeat steps share the target trust configuration.
//
// Preflight reports the rehearsal actions rule_sweep_hold, fault_injector,
// reboot_client and attempt_files_assert as harness-pending. Platform limits
// report os:windows. Steps that need a managed target report managed-only
// in external mode.
//
// External HTTP still requires a bound or preset trust_root_file. A caller's
// explicit trust_root_file preset is a trusted external CA input, copied
// into the workspace. Target-provided file paths are confined to the workspace.
//
// replace_trust_root writes an unrelated CA in the actor's config directory and
// updates that actor's client.json. The bus root's trust file is shared.
// On Windows server_stop requests graceful shutdown with CTRL_BREAK. A
// fallback kill fails the step. Deliberate crashes use a hard kill.
// The isolated CLI environment includes PATH, HOME, XDG_CONFIG_HOME and
// XDG_STATE_HOME. On Windows it adds SystemRoot. Scheduler steps also keep
// PSModuleAnalysisCachePath when non-empty to reduce PowerShell runtime.
// Service vectors' Windows scheduler steps get the runner environment with
// the base PATH, HOME and XDG entries appended. File mode and timed signal
// steps are pending on Windows.
//
// Explicit bindings replace earlier entries. Differs only compares.
// CLI state uses project and role from the previously matched session record.
// OI-44 exempts menu.choice, an echoed command checked by a template.
package run
