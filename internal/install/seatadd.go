package install

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"strconv"
	"strings"

	"github.com/kentonium3/agent-bus/internal/cli"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/launcher"
	"github.com/kentonium3/agent-bus/internal/platform"
)

// Constants of the seat machine, never options and never admin settings.
const (
	seatsRootName = "agent-bus-seats"     // under the user's home
	cloneURLBase  = "https://github.com/" // a full clone of the default branch
	seatMarker    = ".agent-bus-seat"
	stagingMarker = ".agent-bus-staging"
)

// seatProvision is the local provisioning checkpoint (local.seat-provision).
type seatProvision struct {
	Origin          string               `json:"bus_origin"`
	Seat            string               `json:"seat"`
	Project         string               `json:"project"`
	Role            string               `json:"role"`
	Machine         string               `json:"machine"`
	Backend         string               `json:"backend"`
	Autostart       bool                 `json:"autostart"`
	Repo            string               `json:"repo,omitempty"`
	Workspace       string               `json:"workspace,omitempty"`
	Conversation    string               `json:"conversation"`
	OperatorProfile *cli.OperatorProfile `json:"operator_profile"`
	RetryKeys       [2]string            `json:"retry_keys"`
	Step            string               `json:"step"`
}

type seatAddData struct {
	Seat         string `json:"seat"`
	Workspace    string `json:"workspace"`
	Backend      string `json:"backend"`
	Autostart    bool   `json:"autostart"`
	LaunchLine   string `json:"launch_line"`
	Conversation string `json:"conversation"`
	Machine      string `json:"machine"`
}

func (d seatAddData) TextOutput() string { return d.LaunchLine }

var (
	repoShape = contract.PatternedString(`^[A-Za-z0-9_-][A-Za-z0-9_.-]*/[A-Za-z0-9_-][A-Za-z0-9_.-]*$`)
	// provisionFault lets a test interrupt provisioning at a named point.
	provisionFault = func(string) error { return nil }
)

// seatAdd adds a seat on this machine (C-5): resolve, checkpoint, record the
// requested seat, prepare its workspace, approve it and print one launch line.
func seatAdd(ctx context.Context, opts map[string]string, _ io.Reader) (contract.Result, error) {
	local, err := cli.DefaultLocal()
	if err != nil {
		return contract.Result{}, err
	}
	result, err := addSeat(ctx, local, opts)
	// A profile with no client configuration or no operator credential gets the
	// client's bare refusal. Seat add names the profile searched and the command.
	if bare, ok := errors.AsType[*contract.Refusal](err); ok && bare.Code == contract.CodeCredentialMissing && bare.Data == nil {
		profile := local.OperatorProfile()
		return result, contract.Refuse(contract.CodeCredentialMissing).WithData(map[string]any{"profile": profile, "seat_operator_profile": profile}).
			WithCommand(cli.OperatorCommand(profile, "agent-bus install configure --origin <URL> --hat <HAT> --machine <MACHINE> --trust-root-file <FILE> --operator-bearer-file <FILE>"))
	}
	return result, err
}

func addSeat(ctx context.Context, local *cli.Local, opts map[string]string) (contract.Result, error) {
	usage := contract.Refuse(contract.CodeUsageInvalid).WithCommand("agent-bus seat add --help")
	cfg, err := local.ReadConfig()
	if err != nil {
		return contract.Result{}, err
	}
	want := seatProvision{Origin: cfg.Origin, Seat: opts["seat"], Project: opts["project"], Role: opts["role"], Machine: cfg.Machine,
		Backend: "terminal", Repo: opts["repo"], OperatorProfile: local.OperatorProfile(), Step: "resolved"}
	_, hasRepo := opts["repo"]
	workspace, hasWorkspace := opts["workspace"]
	if want.Seat != "" && !slugShape.Pattern.MatchString(want.Seat) || !slugShape.Pattern.MatchString(want.Project) || !slugShape.Pattern.MatchString(want.Role) ||
		hasRepo && (hasWorkspace || !repoShape.Pattern.MatchString(want.Repo)) || hasWorkspace && workspace == "" {
		return contract.Result{}, usage
	}
	if hasWorkspace {
		if want.Workspace, err = filepath.Abs(workspace); err != nil || launchLineBreak(want.Workspace) {
			return contract.Result{}, usage
		}
	}
	if want.Seat == "" {
		if want.Seat, err = defaultSeat(ctx, local, want); err != nil {
			return contract.Result{}, err
		}
	}
	if p := want.OperatorProfile; p != nil && (launchLineBreak(p.ConfigHome) || launchLineBreak(p.StateHome)) {
		return contract.Result{}, unsafeLocation("config")
	}
	if cfg.LaunchAccount != nil {
		// Start would run under that account; its credential and terminal are not checked here yet.
		return contract.Result{}, contract.Refuse(contract.CodeUnsupported).WithData(map[string]string{"role": "launch_account"})
	}
	dir := local.SeatDir(want.Seat)
	if err := makeParents(dir); err != nil {
		return contract.Result{}, unsafeLocation("state")
	}
	// A second add for the same seat waits here and then resumes the checkpoint.
	unlock, err := platform.Lock(filepath.Join(dir, "provision.lock"))
	if err != nil {
		return contract.Result{}, unsafeLocation("state")
	}
	defer unlock()
	return provisionSeat(ctx, local, cfg, dir, want)
}

// defaultSeat names an add that gave no seat (D135). An unfinished checkpoint
// of the same recipe is resumed first, so an interrupted add keeps its number.
// Otherwise the name is <machine>-<project>-<role>-<N>, with N one above every
// number the full seat list shows for the pair, join and retired seats included.
func defaultSeat(ctx context.Context, local *cli.Local, want seatProvision) (string, error) {
	var open []map[string]any
	var found string
	entries, _ := os.ReadDir(filepath.Dir(local.SeatDir("-")))
	for _, entry := range entries {
		var p seatProvision
		want.Seat = entry.Name()
		raw, err := platform.ReadOwnerFile(filepath.Join(local.SeatDir(want.Seat), "provision.json"))
		// Anything that is not this recipe's unfinished checkpoint is skipped.
		if err == nil && json.Unmarshal(raw, &p) == nil && p.Step != "approved" && p.sameRecipe(want) {
			found = p.Seat
			open = append(open, map[string]any{"number": len(open) + 1, "label": p.Seat, "command": p.recipe(), "approver": "operator"})
		}
	}
	if len(open) == 1 {
		return found, nil
	} else if len(open) > 1 {
		// The operator names the one to finish.
		return "", contract.Refuse(contract.CodeStateConflict).WithData(map[string]any{"choices": open})
	}
	reply, err := cli.NewClient(local, nil).Call(ctx, cli.Request{Operation: "seat.status", Query: map[string]string{"menu": "true", "all": "true"}})
	if err != nil {
		return "", err
	}
	var menu struct {
		Choices []struct{ Seat struct{ ID string } }
	}
	if reply.Code != contract.CodeOK || json.Unmarshal(reply.Data, &menu) != nil {
		return "", refused(reply)
	}
	highest := 0
	for _, choice := range menu.Choices {
		// The server's rule (bumpCounter): <slug>-<project>-<role>-<n>, n positive with no leading zero.
		id := choice.Seat.ID
		cut := strings.LastIndexByte(id, '-')
		prefix, fits := strings.CutSuffix(id[:max(cut, 0)], "-"+want.Project+"-"+want.Role)
		if n, err := strconv.Atoi(id[cut+1:]); fits && prefix != "" && err == nil && strconv.Itoa(n) == id[cut+1:] {
			highest = max(highest, n)
		}
	}
	name := want.Machine + "-" + want.Project + "-" + want.Role + "-" + strconv.Itoa(highest+1)
	if !slugShape.Pattern.MatchString(name) {
		// A seat id is a slug of at most 48 characters; --seat gives a shorter one.
		return "", contract.Refuse(contract.CodeUsageInvalid).WithData(map[string]string{"pointer": "/seat", "reason": "format"}).WithCommand("agent-bus seat add --help")
	}
	return name, nil
}

func provisionSeat(ctx context.Context, local *cli.Local, cfg cli.Config, dir string, want seatProvision) (contract.Result, error) {
	client := cli.NewClient(local, nil)
	file := filepath.Join(dir, "provision.json")
	conflict := contract.Refuse(contract.CodeStateConflict).WithData(map[string]string{"seat": want.Seat, "path": platform.ToContractPath(file)})
	var p seatProvision
	raw, err := platform.ReadOwnerFile(file)
	resumed := err == nil
	switch {
	case errors.Is(err, os.ErrNotExist):
	case err != nil || json.Unmarshal(raw, &p) != nil || !p.sameRecipe(want):
		// Changed inputs never re-point a seat that is part-way provisioned.
		return contract.Result{}, conflict
	case err == nil:
		want = p
	}
	save := func(step string) error {
		p.Step = step
		data, err := json.MarshalIndent(p, "", "  ")
		if err != nil {
			return err
		}
		return platform.WriteAtomic(file, append(data, '\n'), 0600)
	}
	final, staging, err := seatPaths(want, resumed)
	if err != nil {
		return contract.Result{}, err
	}
	if !resumed {
		// Every input is resolved before the checkpoint, so a refusal writes nothing.
		if err := resolveSeat(ctx, local, client, cfg, &want, final); err != nil {
			return contract.Result{}, err
		}
		p = want
		p.Conversation = contract.NewConversationRef()
		for i := range p.RetryKeys {
			if p.RetryKeys[i], err = cli.GenerateSecret(); err != nil {
				return contract.Result{}, err
			}
		}
		if err := save("resolved"); err != nil {
			return contract.Result{}, err
		}
	}
	if err := p.terminalReady(cfg); resumed && err != nil {
		return contract.Result{}, err
	}
	data := seatAddData{Seat: p.Seat, Workspace: final, Backend: p.Backend, Conversation: p.Conversation, Machine: p.Machine,
		LaunchLine: cli.OperatorCommand(p.OperatorProfile, "agent-bus start --seat "+p.Seat)}
	if p.Step == "approved" {
		// A finished add only repeats its answer: the seat may have moved on since.
		return contract.Result{Code: contract.CodeUnchanged, Data: data}, nil
	}
	// The requested seat first, with nothing approved: no workspace, conversation or role approval.
	if err := p.configure(ctx, client, 0, ""); err != nil {
		return contract.Result{}, err
	}
	if err := save("requested"); err != nil {
		return contract.Result{}, err
	}
	if err := publishSeatWake(filepath.Join(dir, "wake.json"), p.Conversation); err != nil {
		return contract.Result{}, err
	}
	if p.Repo != "" {
		if err := p.clone(ctx, final, staging); err != nil {
			return contract.Result{}, err
		}
	}
	if err := save("workspace_ready"); err != nil {
		return contract.Result{}, err
	}
	if err := p.configure(ctx, client, 1, final); err != nil {
		return contract.Result{}, err
	}
	return contract.Result{Code: contract.CodeOK, Data: data}, save("approved")
}

// sameRecipe compares a checkpoint with a new run's inputs. A run that names no
// repo or workspace repeats the choice the project's list made the first time.
func (p seatProvision) sameRecipe(want seatProvision) bool {
	if want.Repo == "" && want.Workspace == "" {
		want.Repo = p.Repo
	}
	want.Conversation, want.RetryKeys, want.Step, want.OperatorProfile = p.Conversation, p.RetryKeys, p.Step, p.OperatorProfile
	return p.Conversation != "" && p.RetryKeys[0] != "" && p.RetryKeys[1] != "" && reflect.DeepEqual(p, want)
}

// seatPaths names the seat's workspace and its staging parent. Neither is ever
// taken from someone else: a directory already there must carry this seat's
// marker, and the final one only counts on a resumed run. A finished add is
// not checked again; it only repeats its answer.
func seatPaths(p seatProvision, resumed bool) (final, staging string, err error) {
	if p.Workspace != "" {
		return p.Workspace, "", nil
	}
	home := os.Getenv("HOME")
	if home == "" {
		if home, err = os.UserHomeDir(); err != nil {
			return "", "", unsafeLocation("workspace")
		}
	}
	parent := filepath.Join(home, seatsRootName, p.Project)
	final, staging = filepath.Join(parent, p.Seat), filepath.Join(parent, "."+p.Seat+".staging")
	if _, err := os.Lstat(final); !errors.Is(err, os.ErrNotExist) && !(resumed && (p.Step == "approved" || p.owns(filepath.Join(final, seatMarker)))) {
		return "", "", contract.Refuse(contract.CodeWorkspaceExists).WithData(map[string]string{"path": platform.ToContractPath(final)})
	}
	if _, err := os.Lstat(staging); !errors.Is(err, os.ErrNotExist) && !p.owns(filepath.Join(staging, stagingMarker)) {
		return "", "", contract.Refuse(contract.CodeWorkspaceExists).WithData(map[string]string{"path": platform.ToContractPath(staging)})
	}
	return final, staging, nil
}

func (p seatProvision) marker() []byte {
	data, _ := json.Marshal(map[string]string{"seat": p.Seat, "bus": p.Origin})
	return append(data, '\n')
}

func (p seatProvision) owns(marker string) bool {
	raw, err := os.ReadFile(marker)
	return err == nil && string(raw) == string(p.marker())
}

// resolveSeat checks everything a fresh add depends on, with no effect.
func resolveSeat(ctx context.Context, local *cli.Local, client *cli.Client, cfg cli.Config, want *seatProvision, final string) error {
	operator := func(command string) string { return cli.OperatorCommand(want.OperatorProfile, command) }
	reply, err := client.Call(ctx, cli.Request{Operation: "seat.status", Query: map[string]string{"seat": want.Seat}})
	if err != nil {
		return err
	}
	var current struct {
		Seat struct {
			State        string
			Session      *string `json:"session_state"`
			Conversation *string `json:"conversation_ref"`
			Workspace    *string
		}
	}
	switch {
	case reply.Code == contract.CodeNotFound:
	case reply.Code != contract.CodeOK:
		return refused(reply)
	case json.Unmarshal(reply.Data, &current) != nil || current.Seat.State != "vacant" || current.Seat.Session != nil || current.Seat.Conversation != nil ||
		current.Seat.Workspace != nil && *current.Seat.Workspace != final:
		// A seat keeps the conversation and workspace it has; an add without its checkpoint never replaces them.
		return contract.Refuse(contract.CodeStateConflict).WithData(map[string]string{"seat": want.Seat}).WithCommand(operator("agent-bus seat status --seat " + want.Seat))
	}
	rerun := operator("agent-bus seat add --project " + want.Project + " --role " + want.Role + " --seat " + want.Seat)
	// The project and role are checked before anything is saved under this seat name.
	reply, err = client.Call(ctx, cli.Request{Operation: "governance.inspect", Query: map[string]string{"project": want.Project, "role": want.Role}})
	if err != nil {
		return err
	}
	var policy struct{ Repos []struct{ Repo string } }
	if reply.Code != contract.CodeOK || json.Unmarshal(reply.Data, &policy) != nil {
		return refused(reply)
	}
	listed := func(repo struct{ Repo string }) bool { return repo.Repo == want.Repo }
	switch {
	case want.Workspace != "":
		if !launcher.CheckWorkspace(want.Workspace) {
			return contract.Refuse(contract.CodeUnsafeLocation).WithData(map[string]string{"role": "workspace", "path": platform.ToContractPath(want.Workspace)})
		}
	case len(policy.Repos) == 0 || want.Repo != "" && !slices.ContainsFunc(policy.Repos, listed):
		return contract.Refuse(contract.CodeRepoUnknown)
	case want.Repo != "":
	case len(policy.Repos) == 1:
		want.Repo = policy.Repos[0].Repo
	default:
		choices := make([]map[string]any, len(policy.Repos))
		for i, repo := range policy.Repos {
			choices[i] = map[string]any{"number": i + 1, "label": repo.Repo, "command": rerun + " --repo " + repo.Repo, "approver": "operator"}
		}
		return contract.Refuse(contract.CodeChoiceRequired).WithData(map[string]any{"seat": want.Seat, "choices": choices})
	}
	// The printed line joins with this profile's base credential.
	if base, err := local.HasBaseCredential(); err != nil {
		return err
	} else if !base {
		return contract.Refuse(contract.CodeCredentialMissing).
			WithData(map[string]any{"profile": want.OperatorProfile, "seat_operator_profile": want.OperatorProfile}).
			WithCommand(operator("agent-bus identity register --registration-secret-file <FILE> --provider claude_code --model <MODEL>"))
	}
	return want.terminalReady(cfg)
}

// recipe is the command that runs this same add again.
func (p seatProvision) recipe() string {
	command := "agent-bus seat add --project " + p.Project + " --role " + p.Role + " --seat " + p.Seat
	if p.Workspace != "" {
		command += " --workspace " + cli.OperatorWord(p.Workspace)
	} else {
		command += " --repo " + p.Repo
	}
	return cli.OperatorCommand(p.OperatorProfile, command)
}

// terminalReady holds for a fresh add and for a resumed one. Slice 1 adds
// terminal seats only: an attended provider would start inside the operator's
// profile (agent-bus#328), so there is no fallback to one.
//
// The program is resolved as the start resolves it, not on the operator's
// PATH, so an add never succeeds with a program the start then refuses
// (agent-bus#329). A program found where others can write is named, with the
// command that configures it when there is one.
func (p seatProvision) terminalReady(cfg cli.Config) error {
	program := cmp.Or(cfg.TerminalProgram, "tmux")
	home, _ := os.UserHomeDir()
	if resolved := launcher.LaunchProgram(program, home); resolved != "" {
		if _, err := exec.LookPath(resolved); err == nil && (runtime.GOOS == "linux" || runtime.GOOS == "darwin") {
			return nil
		}
	} else if path, groupWriteOnly := launcher.SkippedProgram(program, home); path != "" {
		command := p.recipe()
		if configure := cli.ConfigureTerminalCommand(p.OperatorProfile, cfg, path); groupWriteOnly && configure != "" {
			command = configure
		}
		return launcher.SkippedProgramRefusal(program, path, command)
	}
	return launcher.MissingProgram(program, "").WithCommand(p.recipe())
}

func refused(reply cli.Reply) error {
	if contract.Status(reply.Code) == "ok" {
		return contract.Refuse(contract.CodeResponseInvalid)
	}
	var data any
	if len(reply.Data) != 0 {
		data = reply.Data
	}
	refusal := contract.Refuse(reply.Code).WithData(data).WithCommand(reply.Command)
	refusal.RetryAfter = reply.RetryAfter
	return refusal
}

// configure sends one of the two keyed seat writes. The first records the
// requested seat and nothing that carries authority. The second approves its
// workspace and, in the same write, records the conversation, the role
// approval and the operator profile: a failed add leaves none of them.
func (p seatProvision) configure(ctx context.Context, client *cli.Client, key int, workspace string) error {
	body := map[string]any{"schema_version": 1, "seat": p.Seat, "project": p.Project, "role": p.Role, "machine": p.Machine,
		"backend": p.Backend, "provider": "claude_code", "autostart": p.Autostart}
	if workspace != "" {
		body["workspace"], body["role_approval"], body["operator_profile"], body["conversation_ref"] = workspace, true, p.OperatorProfile, p.Conversation
	}
	raw, err := json.Marshal(body)
	if err != nil {
		return err
	}
	reply, err := client.Call(ctx, cli.Request{Operation: "seat.configure", Body: raw, RetryKey: p.RetryKeys[key]})
	if err != nil || contract.Status(reply.Code) == "ok" {
		return err
	}
	return refused(reply)
}

// clone publishes the repo as the seat's workspace: into owned staging, then
// verified and marked before one atomic rename. A workspace that already
// carries this seat's marker is only verified again.
func (p seatProvision) clone(ctx context.Context, final, staging string) error {
	url := cloneURLBase + p.Repo + ".git"
	git := func(dir string, args ...string) (string, error) {
		cmd := exec.CommandContext(ctx, "git", args...)
		cmd.Dir, cmd.Stderr = dir, os.Stderr // The operator sees git's own account of a failure; the refusal carries none of it.
		out, err := cmd.Output()
		return strings.TrimSpace(string(out)), err
	}
	// The repo is listed, so what is missing is git access to it: the same recipe is the retry.
	failed := launcher.MissingProgram("git", "").WithCommand(p.recipe())
	verify := func(dir string) error {
		_, err := git(dir, "rev-parse", "--verify", "HEAD")
		if origin, originErr := git(dir, "config", "--get", "remote.origin.url"); err != nil || originErr != nil || origin != url {
			return failed
		}
		return nil
	}
	if _, err := exec.LookPath("git"); err != nil {
		return launcher.MissingProgram("git", "")
	}
	if p.owns(filepath.Join(final, seatMarker)) {
		if err := verify(final); err != nil {
			return err
		}
		return os.RemoveAll(staging)
	}
	// Git cannot resume a clone: an incomplete owned staging tree starts again.
	repo := filepath.Join(staging, "repo")
	for _, step := range []func() error{
		func() error { return os.RemoveAll(staging) },
		func() error { return makeParents(staging) },
		func() error { return os.WriteFile(filepath.Join(staging, stagingMarker), p.marker(), 0600) },
		func() error {
			if _, err := git(staging, "clone", "--", url, repo); err != nil {
				return failed
			}
			return verify(repo)
		},
		func() error {
			exclude, err := os.OpenFile(filepath.Join(repo, ".git", "info", "exclude"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0600)
			if err != nil {
				return err
			}
			_, err = exclude.WriteString("/" + seatMarker + "\n")
			return errors.Join(err, exclude.Close())
		},
		// The marker goes in before the rename, so a crash after it is recoverable.
		// Created exclusively: a file or link the repo has there is never written through.
		func() error {
			marker, err := os.OpenFile(filepath.Join(repo, seatMarker), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
			if err != nil {
				return err
			}
			_, err = marker.Write(p.marker())
			return errors.Join(err, marker.Close())
		},
		func() error { return provisionFault("before_rename") },
		func() error { return os.Rename(repo, final) },
		func() error { return provisionFault("after_rename") },
		func() error { return os.RemoveAll(staging) },
	} {
		if err := step(); err == failed {
			return err
		} else if err != nil {
			return unsafeLocation("workspace")
		}
	}
	return nil
}
