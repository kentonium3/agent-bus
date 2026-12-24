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
	adoptMode     = "adopt" // seat add --conversation (D122)
	// Client.Adopt keeps this file in the seat's directory from before it
	// stages a credential until it has settled the attempt.
	adoptionProof = "adoption-source.sha256"
)

// seatProvision is the local provisioning checkpoint (local.seat-provision).
// The adoption members are shared with start; none of them holds a secret.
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
	cli.AdoptCheckpoint
}

type seatAddData struct {
	Seat         string        `json:"seat"`
	Workspace    string        `json:"workspace"`
	Backend      string        `json:"backend"`
	Autostart    bool          `json:"autostart"`
	LaunchLine   string        `json:"launch_line"`
	Conversation string        `json:"conversation"`
	Machine      string        `json:"machine"`
	Adoption     *seatAdoption `json:"adoption,omitempty"`
}

// seatAdoption is an adoption's result as seat add reports it. It names no
// bearer and no bearer's digest.
type seatAdoption struct {
	Session     string  `json:"session"`
	Credential  string  `json:"credential"` // moved | pending
	Reason      *string `json:"reason"`
	SourceEntry *string `json:"source_entry"`
}

func (d seatAddData) TextOutput() string {
	if a := d.Adoption; a != nil && a.Reason != nil && *a.Reason == "session_live" {
		return d.LaunchLine + "\nThe session's provider is still running. The seat starts once it has stopped."
	}
	return d.LaunchLine
}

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
	if want.Seat == "" {
		want.Seat = want.Project + "-" + want.Role + "-" + want.Machine
	}
	_, hasRepo := opts["repo"]
	workspace, hasWorkspace := opts["workspace"]
	conversation, adopting := opts["conversation"]
	want.ProviderExited = opts["provider-exited"] != ""
	if !slugShape.Pattern.MatchString(want.Seat) || !slugShape.Pattern.MatchString(want.Project) || !slugShape.Pattern.MatchString(want.Role) ||
		hasRepo && (hasWorkspace || adopting || !repoShape.Pattern.MatchString(want.Repo)) || hasWorkspace && workspace == "" ||
		adopting && !conversationShape.Pattern.MatchString(conversation) || want.ProviderExited && !adopting {
		return contract.Result{}, usage
	}
	if hasWorkspace {
		if want.Workspace, err = filepath.Abs(workspace); err != nil || launchLineBreak(want.Workspace) {
			return contract.Result{}, usage
		}
	}
	if adopting {
		// An adopted session keeps the workspace it joined from: the operator names it, and it must be there.
		want.Mode, want.Conversation = adoptMode, conversation
		named := want
		named.Workspace = "<workspace>"
		if !hasWorkspace {
			choice := map[string]any{"number": 1, "label": "Name the session's workspace", "command": named.recipe(), "approver": "operator"}
			return contract.Result{}, contract.Refuse(contract.CodeChoiceRequired).WithData(map[string]any{"seat": want.Seat, "choices": []any{choice}})
		}
		if info, err := os.Stat(want.Workspace); err != nil || !info.IsDir() {
			return contract.Result{}, contract.Refuse(contract.CodeWorkspaceMissing).
				WithData(map[string]string{"path": platform.ToContractPath(want.Workspace)}).WithCommand(named.recipe())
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

func provisionSeat(ctx context.Context, local *cli.Local, cfg cli.Config, dir string, want seatProvision) (contract.Result, error) {
	client := cli.NewClient(local, nil)
	file := filepath.Join(dir, "provision.json")
	conflict := contract.Refuse(contract.CodeStateConflict).WithData(map[string]string{"seat": want.Seat, "path": platform.ToContractPath(file)})
	var source cli.Conversation // The hand profile's entry for an adopted conversation.
	if want.Mode == adoptMode {
		var err error
		if source, err = local.ReadConversation(want.Conversation); err != nil {
			return contract.Result{}, err
		}
		want.AdoptSession = source.Session
	}
	var p seatProvision
	raw, err := platform.ReadOwnerFile(file)
	resumed := err == nil
	switch {
	case errors.Is(err, os.ErrNotExist):
	case err != nil || json.Unmarshal(raw, &p) != nil || !p.sameRecipe(want):
		// Changed inputs never re-point a seat that is part-way provisioned.
		if want.ProviderExited = false; p.Step == "approved" && p.Outcome != nil && p.Outcome.Credential == "pending" && p.sameRecipe(want) {
			// Only the declaration was added to a finished add: moving the credential belongs to start.
			conflict.WithCommand(cli.OperatorCommand(p.OperatorProfile, "agent-bus start --seat "+p.Seat+" --provider-exited"))
		}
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
		switch {
		case want.Mode != adoptMode:
			err = resolveSeat(ctx, local, client, cfg, &want, final)
			want.Conversation = contract.NewConversationRef()
		case source.Session == "":
			// Run from the profile that joined the conversation.
			err = contract.Refuse(contract.CodeCredentialMissing).WithData(map[string]any{"profile": want.OperatorProfile})
		case !launcher.CheckWorkspace(final):
			err = unsafeWorkspace(final)
		default:
			err = want.terminalReady(cfg)
		}
		if err != nil {
			return contract.Result{}, err
		}
		p = want
		if err := p.newKeys(); err != nil {
			return contract.Result{}, err
		}
		if err := save("resolved"); err != nil {
			return contract.Result{}, err
		}
	}
	if err := p.terminalReady(cfg); resumed && err != nil {
		return contract.Result{}, err
	}
	if p.Step == "approved" {
		// A finished add only repeats its answer: the seat may have moved on since.
		return contract.Result{Code: contract.CodeUnchanged, Data: p.answer(final)}, nil
	}
	if p.Mode == adoptMode {
		return p.adopt(ctx, client, dir, source.Agent, resumed, save)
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
	if resumed {
		if err := p.conversationKept(ctx, client); err != nil {
			return contract.Result{}, err
		}
	}
	if err := p.configure(ctx, client, 1, final); err != nil {
		return contract.Result{}, err
	}
	return contract.Result{Code: contract.CodeOK, Data: p.answer(final)}, save("approved")
}

// adopt runs the adoption steps (D122): resolved, adopted, promoted when the
// credential moved, approved. seat.adopt creates the seat with its workspace
// and approval in one write, so no seat.configure is sent. Client.Adopt
// reconciles an interrupted attempt before it sends anything.
func (p *seatProvision) adopt(ctx context.Context, client *cli.Client, dir, agent string, resumed bool, save func(string) error) (contract.Result, error) {
	if resumed && p.Step == "resolved" {
		if err := p.conversationKept(ctx, client); err != nil {
			return contract.Result{}, err
		}
	}
	reference, err := cli.WorkspaceReference(p.Workspace)
	if err != nil {
		return contract.Result{}, unsafeWorkspace(p.Workspace)
	}
	// Client.Adopt saves the outcome before it cleans up; the step follows it.
	checkpoint := func() error {
		if p.Outcome != nil {
			p.Step = "adopted"
			if p.Outcome.Credential == "moved" {
				p.Step = "promoted"
			}
		}
		return save(p.Step)
	}
	request := cli.AdoptRequest{Seat: p.Seat, Conversation: p.Conversation, Session: p.AdoptSession, Agent: agent,
		Project: p.Project, Role: p.Role, Machine: p.Machine, Workspace: p.Workspace, WorkspaceRef: reference,
		Config:         &cli.AdoptSeatConfig{Provider: "claude_code", Autostart: p.Autostart, OperatorProfile: p.OperatorProfile},
		ProviderExited: p.ProviderExited, RetryKey: p.RetryKeys[0]}
	outcome, reply, err := client.Adopt(ctx, request, &p.AdoptCheckpoint, checkpoint)
	if errors.Is(err, cli.ErrAdoptionRestart) {
		// The hand provider rejoined and nothing committed: once more, under new keys.
		if err = p.newKeys(); err == nil {
			err = save(p.Step)
		}
		if request.RetryKey = p.RetryKeys[0]; err == nil {
			outcome, reply, err = client.Adopt(ctx, request, &p.AdoptCheckpoint, checkpoint)
		}
	}
	if err == nil && outcome.Credential == "" {
		err = refused(reply)
	}
	if err != nil {
		if _, proof := os.Lstat(filepath.Join(dir, adoptionProof)); p.Step == "resolved" && errors.Is(proof, os.ErrNotExist) {
			// Nothing is staged or recorded, and the bus wrote no seat: the corrected command starts a new checkpoint.
			_ = os.Remove(filepath.Join(dir, "provision.json"))
		}
		return contract.Result{}, err
	}
	// Only an accepted adoption gets a wake file.
	if err := publishSeatWake(filepath.Join(dir, "wake.json"), p.Conversation); err != nil {
		return contract.Result{}, err
	}
	return contract.Result{Code: contract.CodeOK, Data: p.answer(p.Workspace)}, save("approved")
}

// answer is seat add's result: the seat, and the one line that starts it. A
// pending adoption whose provider exit nobody declared names the declaration.
func (p seatProvision) answer(workspace string) seatAddData {
	data := seatAddData{Seat: p.Seat, Workspace: workspace, Backend: p.Backend, Conversation: p.Conversation, Machine: p.Machine}
	line := "agent-bus start --seat " + p.Seat
	if o := p.Outcome; o != nil {
		optional := func(value string) *string {
			if value == "" {
				return nil
			}
			return &value
		}
		data.Adoption = &seatAdoption{p.AdoptSession, o.Credential, optional(o.Reason), optional(o.SourceEntry)}
		if o.Reason == "provider_exit_unconfirmed" {
			line += " --provider-exited"
		}
	}
	data.LaunchLine = cli.OperatorCommand(p.OperatorProfile, line)
	return data
}

func (p *seatProvision) newKeys() (err error) {
	for i := range p.RetryKeys {
		if p.RetryKeys[i], err = cli.GenerateSecret(); err != nil {
			return err
		}
	}
	return nil
}

// conversationKept is the read before a resumed add's final write (FR-009): a
// seat that another operator profile gave a different conversation meanwhile
// is not overwritten. The write checks the same in its own transaction.
func (p seatProvision) conversationKept(ctx context.Context, client *cli.Client) error {
	reply, err := client.Call(ctx, cli.Request{Operation: "seat.status", Query: map[string]string{"seat": p.Seat}})
	if err != nil {
		return err
	}
	var current struct {
		Seat struct {
			Conversation *string `json:"conversation_ref"`
		}
	}
	if reply.Code == contract.CodeOK && json.Unmarshal(reply.Data, &current) == nil && current.Seat.Conversation != nil && *current.Seat.Conversation != p.Conversation {
		return contract.Refuse(contract.CodeStateConflict).WithData(map[string]string{"seat": p.Seat}).
			WithCommand(cli.OperatorCommand(p.OperatorProfile, "agent-bus seat status --seat "+p.Seat))
	}
	return nil
}

// sameRecipe compares a checkpoint with a new run's inputs. A run that names no
// repo or workspace repeats the choice the project's list made the first time.
// A new seat's conversation was generated; an adopted one was asked for, so it
// is compared, with the session and the declaration. What an adoption learned
// since (its outcome) is not an input.
func (p seatProvision) sameRecipe(want seatProvision) bool {
	if want.Repo == "" && want.Workspace == "" {
		want.Repo = p.Repo
	}
	if p.Mode != adoptMode {
		want.Conversation = p.Conversation
	}
	if want.AdoptSession == "" {
		want.AdoptSession = p.AdoptSession // After a move the hand profile has no entry left to name it.
	}
	want.RetryKeys, want.Step, want.OperatorProfile = p.RetryKeys, p.Step, p.OperatorProfile
	want.Outcome, want.SeatProfileCreated = p.Outcome, p.SeatProfileCreated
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
			return unsafeWorkspace(want.Workspace)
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

func unsafeWorkspace(path string) *contract.Refusal {
	return contract.Refuse(contract.CodeUnsafeLocation).WithData(map[string]string{"role": "workspace", "path": platform.ToContractPath(path)})
}

// recipe is the command that runs this same add again.
func (p seatProvision) recipe() string {
	command := "agent-bus seat add --project " + p.Project + " --role " + p.Role + " --seat " + p.Seat
	if p.Mode == adoptMode {
		command += " --conversation " + p.Conversation
	}
	if p.Workspace != "" {
		command += " --workspace " + cli.OperatorWord(p.Workspace)
	} else {
		command += " --repo " + p.Repo
	}
	if p.ProviderExited {
		command += " --provider-exited"
	}
	return cli.OperatorCommand(p.OperatorProfile, command)
}

// terminalReady holds for a fresh add and for a resumed one. Slice 1 adds
// terminal seats only: an attended provider would start inside the operator's
// profile (agent-bus#328), so there is no fallback to one.
func (p seatProvision) terminalReady(cfg cli.Config) error {
	program := cmp.Or(cfg.TerminalProgram, "tmux")
	if _, err := exec.LookPath(program); err != nil || runtime.GOOS != "linux" && runtime.GOOS != "darwin" {
		return launcher.MissingProgram(program, "").WithCommand(p.recipe())
	}
	return nil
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
		// The bus refuses the write if the seat got another conversation meanwhile (FR-009).
		body["if_conversation"] = p.Conversation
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
