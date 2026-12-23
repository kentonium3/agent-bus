package install

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"

	"github.com/kentonium3/agent-bus/internal/cli"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/launcher"
	"github.com/kentonium3/agent-bus/internal/platform"
)

type launchPrintData map[string]any

func (d launchPrintData) TextOutput() string { return d["command"].(string) }

func launchPrint(ctx context.Context, opts map[string]string, _ io.Reader) (contract.Result, error) {
	usage := contract.Refuse(contract.CodeUsageInvalid)
	wake, explicit := opts["wake-config"], opts["workspace"]
	if !filepath.IsAbs(wake) || launchLineBreak(wake) || launchLineBreak(explicit) {
		return contract.Result{}, usage
	}
	if _, present := opts["workspace"]; present {
		if explicit == "" {
			return contract.Result{}, usage
		}
		// Only an explicit value is resolved; an omitted one never becomes the current directory (D101).
		var err error
		if explicit, err = filepath.Abs(explicit); err != nil || launchLineBreak(explicit) {
			return contract.Result{}, usage
		}
	}
	local, err := cli.DefaultLocal()
	if err != nil {
		return contract.Result{}, err
	}
	cfg, err := local.ReadConfig()
	if err != nil {
		return contract.Result{}, err
	}
	if conflictsWithConfig(wake, local.ConfigFile()) {
		return contract.Result{}, contract.Refuse(contract.CodeStateConflict)
	}
	program, err := exec.LookPath(cfg.ProviderProgram)
	if err != nil {
		return contract.Result{}, contract.Refuse(contract.CodeUnsupported).WithData(map[string]string{"program": "provider", "minimum": launcher.ClaudeVersionFloor})
	}
	program, err = filepath.Abs(program)
	if err != nil || launchLineBreak(program) {
		return contract.Result{}, usage
	}
	if err := (launcher.ClaudeCode{}).CheckVersion(program); err != nil {
		var refusal *contract.Refusal
		if errors.As(err, &refusal) {
			return contract.Result{}, contract.Refuse(contract.CodeUnsupported).WithData(refusal.Data)
		}
		return contract.Result{}, err
	}
	publication, err := prepareWake(wake)
	if err != nil {
		return contract.Result{}, err
	}
	_, resume := opts["resume"]
	if resume && publication.fresh {
		return contract.Result{}, contract.Refuse(contract.CodeStateConflict)
	}
	workspace, warnings, err := chooseWorkspace(ctx, local, publication, explicit)
	if err != nil {
		return contract.Result{}, err
	}
	// A new reference or a replaced command is "ok"; recording only a workspace in
	// an existing file keeps "unchanged" (surfaces.md result table).
	changed := publication.content != nil
	if err := publication.recordWorkspace(explicit); err != nil {
		return contract.Result{}, err
	}
	code := contract.CodeUnchanged
	if publication.content != nil {
		if err := publication.publish(wake); err != nil {
			var refusal *contract.Refusal
			if !errors.As(err, &refusal) || refusal.Code != contract.CodeStateConflict {
				return contract.Result{}, err
			}
			// Another first publisher won. Adopt its reference without replacing it.
			publication, err = prepareWake(wake)
			if err != nil {
				return contract.Result{}, err
			}
			if publication.fresh {
				return contract.Result{}, contract.Refuse(contract.CodeStateConflict)
			}
			changed = publication.content != nil
			if err := publication.recordWorkspace(explicit); err != nil {
				return contract.Result{}, err
			}
			if publication.content != nil {
				if err := publication.publish(wake); err != nil {
					return contract.Result{}, err
				}
			}
		}
		if changed {
			code = contract.CodeOK
		}
	}
	mode := "new"
	if resume {
		mode = "resume"
	}
	argv := launcher.ProviderArgs(mode, publication.ref, wake)
	command := launchShellCommand(workspace, program, argv, runtime.GOOS == "windows")
	return contract.Result{Code: code, Warnings: warnings, Data: launchPrintData{
		"conversation_ref": publication.ref, "mode": mode, "wake_config_file": platform.ToContractPath(wake),
		"workspace": platform.ToContractPath(workspace), "executable": platform.ToContractPath(program), "argv": argv, "command": command,
	}}, nil
}

// chooseWorkspace applies the D101 source order. The current directory is never a source.
func chooseWorkspace(ctx context.Context, local *cli.Local, p wakePublication, explicit string) (string, []contract.Warning, error) {
	workspace, recorded := explicit, p.cfg.Workspace
	var warnings []contract.Warning
	if !p.fresh {
		// The seat's workspace is authoritative even against an explicit path (#238).
		seat, known := lookupSeatWorkspace(ctx, local, p.ref)
		switch {
		case explicit != "" && seat != "" && !sameDirectory(explicit, seat):
			return "", nil, contract.Refuse(contract.CodeWorkspaceMismatch).WithData(map[string]string{
				"path": platform.ToContractPath(explicit), "seat_workspace": platform.ToContractPath(seat)})
		case explicit != "":
		case seat != "":
			workspace = seat
		case !known && recorded != "":
			workspace, warnings = recorded, []contract.Warning{{Code: contract.WarnWorkspaceUnverified}}
		default:
			workspace = recorded
		}
	}
	if workspace == "" {
		return "", nil, contract.Refuse(contract.CodeWorkspaceUnknown)
	}
	if launchLineBreak(workspace) {
		return "", nil, contract.Refuse(contract.CodeUsageInvalid)
	}
	if info, err := os.Stat(workspace); (explicit == "" && !filepath.IsAbs(workspace)) || err != nil || !info.IsDir() {
		return "", nil, contract.Refuse(contract.CodeWorkspaceMissing).WithData(map[string]string{"path": platform.ToContractPath(workspace)})
	}
	return workspace, warnings, nil
}

var lookupSeatWorkspace = busSeatWorkspace

// busSeatWorkspace asks the bus for the conversation's seat workspace with the
// conversation's own session bearer. known is false when the bus could not be
// asked (no session, expired session, unreachable bus or any refusal); that is
// never read as "no seat". The bound context stops a refusal from replaying a
// pending rotation, so printing never changes or widens credentials.
func busSeatWorkspace(ctx context.Context, local *cli.Local, conversation string) (workspace string, known bool) {
	conv, err := local.ReadConversation(conversation)
	if err != nil || conv.Session == "" {
		return "", false
	}
	client := cli.NewClient(local, nil)
	if ctx, err = client.BindSession(ctx, conversation, conv.Session); err != nil {
		return "", false
	}
	reply, err := client.Call(ctx, cli.Request{Operation: "session.status", Conversation: conversation,
		Query: map[string]string{"project": conv.Project, "session": conv.Session}})
	seat, known := sessionSeat(reply, err, conv.Session)
	if seat == "" {
		return "", known
	}
	reply, err = client.Call(ctx, cli.Request{Operation: "seat.status", Conversation: conversation, Query: map[string]string{"seat": seat}})
	var data struct{ Seat struct{ Workspace *string } }
	if err != nil || reply.Code != contract.CodeOK || json.Unmarshal(reply.Data, &data) != nil {
		return "", false
	}
	if data.Seat.Workspace == nil {
		return "", true
	}
	return seatWorkspacePath(*data.Seat.Workspace, runtime.GOOS == "windows")
}

func seatWorkspacePath(value string, windows bool) (string, bool) {
	// A seat stores the native path; older records hold the contract spelling.
	if windows && nativeWindowsPath.MatchString(value) {
		return value, true
	}
	native, err := platform.FromContractPath(value)
	return native, err == nil
}

var nativeWindowsPath = regexp.MustCompile(`^(?:[A-Za-z]:[\\/]|\\\\)`)

// sessionSeat reads the caller's own seat from a session.status reply. Only an
// ok reply that lists the session is an answer; a session without a seat is "".
func sessionSeat(reply cli.Reply, err error, session string) (seat string, known bool) {
	var data struct{ Sessions []struct{ ID, Seat *string } }
	if err != nil || reply.Code != contract.CodeOK || json.Unmarshal(reply.Data, &data) != nil {
		return "", false
	}
	for _, s := range data.Sessions {
		if s.ID != nil && *s.ID == session {
			if s.Seat == nil {
				return "", true
			}
			return *s.Seat, true
		}
	}
	return "", false
}

// sameDirectory compares two paths after normalisation; a path that cannot be
// resolved is compared as written.
func sameDirectory(a, b string) bool {
	resolve := func(path string) string {
		if real, err := filepath.EvalSymlinks(path); err == nil {
			return real
		}
		return filepath.Clean(path)
	}
	return resolve(a) == resolve(b)
}

func launchLineBreak(path string) bool { return strings.ContainsAny(path, "\r\n\u2028\u2029") }
