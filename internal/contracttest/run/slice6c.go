package run

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/kentonium3/agent-bus/internal/cli"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/contracttest/load"
	"github.com/kentonium3/agent-bus/internal/contracttest/match"
	"github.com/kentonium3/agent-bus/internal/contracttest/model"
	"github.com/kentonium3/agent-bus/internal/platform"
	"github.com/kentonium3/agent-bus/internal/service"
	"github.com/kentonium3/agent-bus/internal/storage/migrate"
)

func init() {
	register(registration{"install_fixture", withProviderArgs(handleInstallFixture), managedOnly})
	register(registration{"install_command", withProviderArgs(handleInstallCommand), managedOnly})
}

// Walk the components without following links, including links to another
// location in the same workspace. Missing suffixes are useful assertions.
func (x *executor) installPath(path string) (string, error) {
	if slices.Contains(strings.Split(filepath.ToSlash(path), "/"), "..") {
		return "", errors.New("install harness path contains a parent segment")
	}
	relative, err := x.workspacePath(path)
	if err != nil || filepath.Clean(relative) == "." {
		return "", errors.New("invalid install harness path")
	}
	relative = filepath.Clean(relative)
	var prefix string
	for _, component := range strings.Split(relative, string(filepath.Separator)) {
		prefix = filepath.Join(prefix, component)
		info, err := x.workspace.Lstat(prefix)
		if errors.Is(err, fs.ErrNotExist) {
			break
		}
		if err != nil || info.Mode()&(os.ModeSymlink|os.ModeIrregular) != 0 ||
			(!info.IsDir() && !info.Mode().IsRegular()) {
			return "", errors.New("unsafe install harness path")
		}
	}
	return relative, nil
}

func (x *executor) installRoots(args installInspectArgs) (map[string]string, error) {
	roots := make(map[string]string, len(args.Roots))
	seen := make(map[string]bool, len(args.Roots))
	for label, path := range args.Roots {
		relative, err := x.installPath(path)
		if err != nil {
			return nil, fmt.Errorf("invalid suite root binding %q", label)
		}
		info, err := x.workspace.Lstat(relative)
		if err != nil || !info.IsDir() {
			return nil, fmt.Errorf("suite root unavailable for %q", label)
		}
		native := filepath.Join(x.tmp, relative)
		key := native
		if runtime.GOOS == "windows" {
			key = strings.ToLower(key)
		}
		if seen[key] {
			return nil, fmt.Errorf("duplicate suite root at %q", label)
		}
		seen[key], roots[label] = true, native
	}
	return roots, nil
}

func journalSteps(journal map[string]any) []any {
	steps, _ := journal["steps"].([]any)
	return steps
}

func stepMembers(value any) map[string]any {
	step, _ := value.(map[string]any)
	return step
}

func (x *executor) inspectSuites(ctx context.Context, install string, args installInspectArgs, want, got map[string]any) error {
	roots, err := x.installRoots(args)
	if err != nil {
		return err
	}
	journal := stepMembers(got["journal"])
	for _, kind := range []string{"runs", "registrations", "service_steps"} {
		expected, ok := want[kind].(map[string]any)
		if !ok {
			continue
		}
		observed := make(map[string]any, len(expected))
		for label, criterion := range expected {
			root := roots[label]
			if root == "" {
				return fmt.Errorf("missing suite binding %q", label)
			}
			var evidence any
			switch kind {
			case "registrations":
				evidence, err = x.inspectRegistration(install, root)
			case "runs":
				if x.service == nil {
					return errServiceAllocation
				}
				x.service.mu.Lock()
				unit := x.service.allocatedUnit(root, filepath.Join(x.tmp, install))
				owned := x.service.units[unit] && x.service.ownsUnit(unit)
				x.service.mu.Unlock()
				if !owned {
					return errServiceAllocation
				}
				evidence, err = x.inspectServiceRun(ctx, root, label, stepMembers(criterion), journal)
			case "service_steps":
				if journal == nil {
					return errors.New("missing journal for service steps")
				}
				stop, start := 0, 0
				for _, value := range journalSteps(journal) {
					step := stepMembers(value)
					if step["bus_root"] != platform.ToContractPath(root) {
						continue
					}
					switch step["name"] {
					case "controller_stopping":
						stop++
					case "controller_starting":
						start++
					}
				}
				evidence = map[string]any{"stop": json.Number(strconv.Itoa(stop)), "start": json.Number(strconv.Itoa(start))}
			}
			if err != nil {
				return fmt.Errorf("cannot verify %s for suite %q: %w", kind, label, err)
			}
			observed[label] = evidence
		}
		got[kind] = observed
	}
	return nil
}

func (x *executor) inspectRegistration(install, bus string) (any, error) {
	name, _ := service.UnitName(service.DefaultPrefix, platform.ToContractPath(bus))
	if x.service != nil {
		name = x.service.unitName(bus)
	}
	path, err := x.installPath(filepath.Join(install, "units", name+".json"))
	if err != nil {
		return nil, err
	}
	record, err := inspectJSON(x.workspace, path)
	if record == nil || err != nil {
		return nil, err
	}
	if record["unit"] != name || record["bus_root"] != platform.ToContractPath(bus) ||
		record["install_root"] != platform.ToContractPath(filepath.Join(x.tmp, install)) {
		return nil, errors.New("unit record identity did not match")
	}
	return record, nil
}

func (x *executor) inspectServiceRun(ctx context.Context, root, label string, want, journal map[string]any) (any, error) {
	for _, name := range []string{"controller.run", "endpoint.json"} {
		if _, err := x.installPath(filepath.Join(root, name)); err != nil {
			return nil, err
		}
	}
	endpointPath, _ := x.workspacePath(filepath.Join(root, "endpoint.json"))
	endpoint, err := inspectJSON(x.workspace, endpointPath)
	if err != nil {
		return nil, err
	}
	trust, _ := endpoint["trust_root_file"].(string)
	if _, err := x.installPath(trust); err != nil {
		return nil, err
	}
	run, err := service.ReadRun(root)
	if err != nil {
		return nil, errors.New("cannot read controller run record")
	}
	_, readyErr := cli.RootReady(ctx, root)
	observation := map[string]any{"ready": run != nil && readyErr == nil}
	if run != nil {
		observation["run_id"] = run.RunID
	}
	if previous, ok := want["fresh_from"]; ok {
		before := stepMembers(stepMembers(stepMembers(previous)["runs"])[label])
		id, _ := before["run_id"].(string)
		if run == nil || id == "" || id == run.RunID || before["ready"] != true || readyErr != nil {
			return nil, errors.New("expected a fresh, ready controller run")
		}
		delete(want, "fresh_from")
	}
	if want["fresh_from_journal"] == true {
		if readyErr != nil || !freshFromJournal(journal, platform.ToContractPath(root), run) {
			return nil, errors.New("expected a fresh run relative to journal")
		}
		observation["fresh_from_journal"] = true
	}
	return observation, nil
}

// Match the run ID format required by service.ReadRun.
var journalRunID = regexp.MustCompile(`^[0-9a-f]{32}$`)

func freshFromJournal(journal map[string]any, busRoot string, run *service.RunRecord) bool {
	if run == nil {
		return false
	}
	for _, value := range slices.Backward(journalSteps(journal)) {
		step := stepMembers(value)
		if step["bus_root"] == busRoot && step["name"] == "controller_starting" {
			outcome, _ := step["outcome"].(string)
			if outcome == "prior_run:none" {
				// A graceful stop removed controller.run. The new run must
				// date from the persisted start intent or later.
				at, _ := step["at"].(string)
				intent, intentErr := contract.ParseTime(at)
				started, startErr := contract.ParseTime(run.StartedAt)
				return intentErr == nil && startErr == nil && !started.Before(intent)
			}
			id, ok := strings.CutPrefix(outcome, "prior_run:")
			return ok && journalRunID.MatchString(id) && id != run.RunID
		}
	}
	return false
}

type installCommandArgs struct {
	Actor, Command, Operation, Code string
	InstallRoot                     string `json:"install_root"`
}

// Decode exactly the literal command spelling emitted by the installer.
// No shell is involved, and there is no expansion or operator syntax.
func splitInstallCommand(command string, windows bool) ([]string, error) {
	invalid := errors.New("invalid displayed install command")
	if windows {
		var ok bool
		command, ok = strings.CutPrefix(command, "& ")
		if !ok {
			return nil, invalid
		}
	}
	var args []string
	for command != "" {
		if command[0] != '\'' {
			return nil, invalid
		}
		command = command[1:]
		var arg strings.Builder
		for {
			index := strings.IndexAny(command, "'‘’‚‛")
			if !windows {
				index = strings.IndexByte(command, '\'')
			}
			if index < 0 {
				return nil, invalid
			}
			arg.WriteString(command[:index])
			command = command[index:]
			if windows {
				r, size := utf8DecodeQuote(command)
				if strings.HasPrefix(command[size:], r) {
					arg.WriteString(r)
					command = command[2*size:]
					continue
				}
				if r != "'" {
					return nil, invalid
				}
			} else if strings.HasPrefix(command, `'\''`) {
				arg.WriteByte('\'')
				command = command[4:]
				continue
			}
			command = command[1:]
			break
		}
		args = append(args, arg.String())
		if command != "" {
			var ok bool
			command, ok = strings.CutPrefix(command, " ")
			if !ok || command == "" {
				return nil, invalid
			}
		}
	}
	if len(args) < 3 {
		return nil, invalid
	}
	return args, nil
}

func utf8DecodeQuote(s string) (string, int) {
	for _, quote := range []string{"'", "‘", "’", "‚", "‛"} {
		if strings.HasPrefix(s, quote) {
			return quote, len(quote)
		}
	}
	panic("expected quote")
}

func (x *executor) displayedInstallArgs(command, operation, install string) ([]string, error) {
	args, err := splitInstallCommand(command, runtime.GOOS == "windows")
	if err != nil || strings.Join(args[1:3], ".") != operation {
		return nil, errors.New("displayed operation did not match")
	}
	if args[0] == "agent-bus" && args[1] == "install" {
		args[0] = x.cli
	} else {
		exe, err := x.installPath(args[0])
		if err != nil || !strings.EqualFold(filepath.Base(exe), releaseExecutable()) ||
			!strings.HasPrefix(exe, install+string(filepath.Separator)) ||
			!allowedInstallBinary(install, exe) {
			return nil, errors.New("displayed executable is outside the install allocation")
		}
		file, err := openRegular(x.workspace, exe, os.O_RDONLY)
		if err != nil {
			return nil, errors.New("displayed executable is unavailable")
		}
		file.Close()
		if filepath.Dir(filepath.Dir(exe)) == filepath.Join(install, "installer") {
			digest, err := fileSHA256(x.workspace, exe)
			if err != nil || len(digest) < 12 || filepath.Base(filepath.Dir(exe)) != digest[:12] {
				return nil, errors.New("displayed retained executable failed its digest")
			}
		}
		args[0] = filepath.Join(x.tmp, exe)
	}
	allowed := map[string][]string{
		"install.apply":      {"--install-root", "--source", "--sha256", "--root", "--approve"},
		"install.remove":     {"--install-root", "--root", "--approve"},
		"install.rollback":   {"--install-root", "--root", "--approve"},
		"controller.migrate": {"--root"},
		"controller.restore": {"--root", "--snapshot"},
	}
	seen := make(map[string]bool)
	for i := 3; i < len(args); i++ {
		flag := args[i]
		if seen[flag] {
			return nil, errors.New("repeated displayed option")
		}
		seen[flag] = true
		if flag == "--json" || flag == "--yes" && args[1] == "install" {
			continue
		}
		i++
		if i == len(args) || !slices.Contains(allowed[operation], flag) {
			return nil, errors.New("invalid displayed option")
		}
		switch flag {
		case "--install-root", "--root", "--source":
			path, err := x.installPath(args[i])
			if err != nil || flag == "--install-root" && path != install {
				return nil, errors.New("invalid displayed path")
			}
			args[i] = filepath.Join(x.tmp, path)
		case "--snapshot":
			if !filepath.IsLocal(args[i]) || filepath.Base(args[i]) != args[i] {
				return nil, errors.New("invalid displayed snapshot")
			}
		}
	}
	if args[1] == "install" && (!seen["--install-root"] || !seen["--approve"] || !seen["--yes"]) ||
		args[1] == "controller" && !seen["--root"] ||
		operation == "controller.restore" && !seen["--snapshot"] ||
		operation == "install.apply" && (!seen["--source"] || !seen["--sha256"]) {
		return nil, errors.New("displayed command omitted its scope")
	}

	return args, nil
}

func allowedInstallBinary(install, exe string) bool {
	dir := filepath.Dir(filepath.Dir(exe))
	return dir == filepath.Join(install, "releases") || dir == filepath.Join(install, "installer")
}

func (x *executor) installReply(ctx context.Context, actor, executable, operation string, argv []string, code string) (map[string]any, error) {
	if !slices.Contains(argv, "--json") {
		argv = append(slices.Clone(argv), "--json")
	}
	step := &model.CLIStep{Actor: actor, Argv: append([]string{"agent-bus"}, argv...)}
	if x.service != nil {
		step.Env = map[string]string{runtimeVariable: x.service.runtimeDir}
	}
	result, err := x.runCLIWithBinary(ctx, executable, step, "")
	if err != nil {
		return nil, err
	}
	schemas := x.schemas
	if operation == "controller.restore" {
		restore, findings := load.Load(filepath.Join(filepath.Dir(x.pkgRoot), "slice-5-contracts"))
		if len(findings) != 0 {
			return nil, errors.New("cannot load slice-5 restore contract")
		}
		schemas = newSchemaCheck(restore)
	}
	if err := schemas("urn:agent-bus:contract:cli."+operation+".response:1", result.Stdout); err != nil {
		return nil, err
	}
	var reply struct {
		Operation, Code string
		Data            json.RawMessage
	}
	if json.Unmarshal(result.Stdout, &reply) != nil || reply.Operation != operation || reply.Code != code {
		return nil, fmt.Errorf("displayed %s command did not return %s", operation, code)
	}
	if result.Exit != contract.ExitCode(contract.Code(code)) {
		return nil, fmt.Errorf("unexpected exit for %s", operation)
	}
	data, err := match.Decode(reply.Data)
	return stepMembers(data), err
}

func handleInstallCommand(ctx context.Context, x *executor, args installCommandArgs) error {
	switch args.Operation + ":" + args.Code {
	case "install.apply:ok", "install.apply:restart_required", "install.remove:ok",
		"install.rollback:ok", "controller.migrate:ok", "controller.restore:confirmation_required":
	default:
		return errors.New("unexpected install command operation or code")
	}
	install, err := x.installPath(args.InstallRoot)
	if err != nil {
		return err
	}
	argv, err := x.displayedInstallArgs(args.Command, args.Operation, install)
	if err != nil {
		return err
	}
	_, err = x.installReply(ctx, args.Actor, argv[0], args.Operation, argv[1:], args.Code)
	return err
}

type installFixtureArgs struct {
	Kind, Root, Path, Scope, Approval, Command string
	InstallRoot                                string `json:"install_root"`
}

func handleInstallFixture(ctx context.Context, x *executor, args installFixtureArgs) error {
	required := map[string][]string{
		"compatible_snapshot": {"root"},
		"unready_restart":     {"root"},
		"provider_assets":     {"root"},
		"repair_retention":    {"root", "path"},
		"repair_unsafe":       {},
		"damage_previous":     {"root", "path"},
		"closed_unreadable":   {},
		"partial_remove":      {"approval", "command", "scope", "root"},
	}
	fields, ok := required[args.Kind]
	if !ok || args.Kind == "partial_remove" && args.Scope != "suite" {
		return errors.New("invalid install fixture kind or scope")
	}
	for field, value := range map[string]string{"root": args.Root, "path": args.Path, "approval": args.Approval, "command": args.Command, "scope": args.Scope} {
		if slices.Contains(fields, field) != (value != "") {
			return fmt.Errorf("invalid install fixture field %q", field)
		}
	}
	install, err := x.installPath(args.InstallRoot)
	if err != nil {
		return err
	}
	var bus, path string
	if args.Root != "" {
		bus, err = x.installPath(args.Root)
		if err != nil || bus == install {
			return errors.New("invalid fixture suite root")
		}
	}
	if args.Path != "" {
		path, err = x.installPath(args.Path)
		if err != nil {
			return err
		}
	}
	switch args.Kind {
	case "compatible_snapshot":
		return x.verifyCompatibleSnapshot(bus)
	case "closed_unreadable":
		return x.obscureClosedJournal(install)
	case "damage_previous":
		record, err := inspectJSON(x.workspace, filepath.Join(install, "install-pointer.json"))
		id, _ := stepMembers(record["current"])["release_id"].(string)
		if err != nil || id == "" || path != filepath.Join(install, "releases", id) {
			return errors.New("previous-release fixture path did not match current record")
		}
		binary, err := x.installPath(filepath.Join(path, releaseExecutable()))
		if err != nil {
			return err
		}
		return x.workspace.Remove(binary)
	case "unready_restart":
		if x.service == nil {
			return errServiceAllocation
		}
		x.service.mu.Lock()
		defer x.service.mu.Unlock()
		unit := x.service.allocatedUnit(filepath.Join(x.tmp, bus), filepath.Join(x.tmp, install))
		if !x.service.units[unit] || !x.service.ownsUnit(unit) {
			return errServiceAllocation
		}
		return x.writePrivateWorkspaceFile(filepath.Join(bus, "fixture-unready"), nil)
	case "provider_assets":
		return x.installProviderAssets(ctx, install, bus)
	case "partial_remove":
		return x.partialRemoval(ctx, install, bus, args)
	default:
		return x.repairFixture(install, path, args.Kind == "repair_unsafe")
	}
}

func (x *executor) verifyCompatibleSnapshot(bus string) error {
	dir, err := x.installPath(filepath.Join(bus, "snapshots"))
	if err != nil {
		return err
	}
	stamp, err := migrate.ReadStamp(filepath.Join(x.tmp, bus))
	if err != nil {
		return errors.New("cannot read fixture store stamp")
	}
	entries, err := fs.ReadDir(x.workspace.FS(), filepath.ToSlash(dir))
	if err != nil {
		return errors.New("cannot list fixture snapshots")
	}
	for _, entry := range entries {
		if !strings.HasSuffix(entry.Name(), ".db") {
			continue
		}
		name := filepath.Join(dir, entry.Name())
		if _, err := x.installPath(name); err != nil {
			return err
		}
		manifest, err := migrate.ReadManifest(filepath.Join(x.tmp, dir), entry.Name())
		if err == nil && manifest.FormatVersion == 2 && manifest.Hat == stamp.Hat && manifest.Origin == stamp.BusOrigin {
			digest, err := fileSHA256(x.workspace, name)
			if err == nil && digest == manifest.SHA256 {
				return nil
			}
		}
	}
	return errors.New("migration did not produce a compatible format-2 snapshot")
}

// The product's recoverable closure header ends at the comma after steps.
func closedJournalHeader(raw []byte, id string) int {
	if !fixtureOperationID.MatchString(id) {
		return 0
	}
	prefix := []byte(`{"schema_version":1,"operation_id":"` + id + `","state":"closed","steps":`)
	tail, ok := bytes.CutPrefix(raw, prefix)
	if !ok {
		return 0
	}
	var steps []struct{ At time.Time }
	decoder := json.NewDecoder(bytes.NewReader(tail))
	if decoder.Decode(&steps) != nil || len(steps) == 0 || steps[len(steps)-1].At.IsZero() {
		return 0
	}
	end := int(decoder.InputOffset())
	if end == len(tail) || tail[end] != ',' {
		return 0
	}
	return len(prefix) + end + 1
}

func (x *executor) obscureClosedJournal(install string) error {
	dir, err := x.installPath(filepath.Join(install, "journal"))
	if err != nil {
		return err
	}
	entries, err := fs.ReadDir(x.workspace.FS(), filepath.ToSlash(dir))
	if err != nil {
		return errors.New("cannot list fixture journal history")
	}
	for _, entry := range entries {
		id, ok := strings.CutSuffix(entry.Name(), ".json")
		if !ok || !fixtureOperationID.MatchString(id) {
			continue
		}
		path, err := x.installPath(filepath.Join(dir, entry.Name()))
		if err != nil {
			return err
		}
		raw, err := readInstallRecord(x.workspace, path)
		if err != nil {
			return err
		}
		end := closedJournalHeader(raw, id)
		if end == 0 {
			continue
		}
		if !json.Valid(raw) || platform.CheckOwnerOnly(filepath.Join(x.tmp, path)) != nil {
			return errors.New("cannot verify closed journal fixture")
		}
		return x.writePrivateWorkspaceFile(path, append(raw[:end], '!'))
	}
	return errors.New("no verified closed journal to obscure")
}

func (x *executor) installProviderAssets(ctx context.Context, install, bus string) error {
	endpoint, err := inspectJSON(x.workspace, filepath.Join(bus, "endpoint.json"))
	origin, _ := endpoint["origin"].(string)
	hat, _ := endpoint["hat"].(string)
	if err != nil || origin == "" || hat == "" {
		return errors.New("missing configured provider fixture suite")
	}
	if err := x.configureProviderProgram(false); err != nil {
		return err
	}
	for _, dir := range []string{filepath.Join(install, "providers"), filepath.Join(install, "providers", "wake"), filepath.Join(install, "providers", "skills"), providerOutside} {
		relative, err := x.installPath(dir)
		if err != nil {
			return err
		}
		if err := x.makePrivateWorkspaceDir(relative); err != nil {
			return err
		}
	}
	for _, dir := range []string{filepath.Join(install, "providers", "wake"), providerOutside} {
		wake := filepath.Join(x.tmp, dir, "fixture.json")
		argv := []string{"install", "configure", "--origin", origin, "--hat", hat,
			"--machine", "fixture-operator", "--trust-root-file", filepath.Join(x.tmp, bus, "trust-root.crt"),
			"--operator-bearer-file", filepath.Join(x.tmp, bus, "operator.bearer"),
			"--provider-program", x.providerPath(), "--wake-config", wake, "--json"}
		if _, err := x.installReply(ctx, "operator", x.cli, "install.configure", argv, "ok"); err != nil {
			return err
		}
	}
	for _, dir := range []string{filepath.Join(install, "providers", "skills"), providerOutside} {
		if err := x.writePrivateWorkspaceFile(filepath.Join(dir, "SKILL.md"), []byte("Packaged skill fixture\n")); err != nil {
			return err
		}
	}
	*x.providerFixtureSeeded() = true
	return nil
}

func (x *executor) providerFixtureSeeded() *bool {
	return x.state("install.provider-fixture", func() any { return new(bool) }).(*bool)
}

var fixtureOperationID = regexp.MustCompile(`^[a-z]-[0-9a-z]{26}$`)

const providerOutside = "outside-providers"

const updateJournalSchema = "urn:agent-bus:contract:local.update-journal:1"

func (x *executor) writeHarnessJSON(path string, value any, schema string) error {
	relative, err := x.installPath(path)
	if err != nil {
		return err
	}
	raw, err := json.Marshal(value)
	if err != nil {
		return errors.New("cannot encode install fixture")
	}
	if schema != "" {
		if err := x.schemas(schema, raw); err != nil {
			return err
		}
	}
	return x.writePrivateWorkspaceFile(relative, raw)
}

func (x *executor) partialRemoval(ctx context.Context, install, bus string, args installFixtureArgs) error {
	argv := []string{"install", "remove", "--install-root", filepath.Join(x.tmp, install),
		"--root", filepath.Join(x.tmp, bus)}
	data, err := x.installReply(ctx, "operator", x.cli, "install.remove", argv, "ok")
	if err != nil {
		return err
	}
	plan := stepMembers(data["plan"])
	scope := stepMembers(plan["scope"])
	if plan["digest"] != args.Approval || scope["kind"] != args.Scope {
		return errors.New("removal preview changed before fixture setup")
	}
	choices, _ := data["choices"].([]any)
	if len(choices) != 1 || stepMembers(choices[0])["command"] != args.Command {
		return errors.New("removal preview command changed before fixture setup")
	}
	displayed, err := splitInstallCommand(args.Command, runtime.GOOS == "windows")
	root, _ := plan["install_root"].(string)
	busRoot, _ := scope["bus_root"].(string)
	nativeInstall, installErr := platform.FromContractPath(root)
	nativeBus, busErr := platform.FromContractPath(busRoot)
	boundInstall, installPathErr := x.installPath(nativeInstall)
	boundBus, busPathErr := x.installPath(nativeBus)
	resumeArgs := []string{"install", "remove", "--install-root", nativeInstall,
		"--root", nativeBus, "--approve", args.Approval, "--yes"}
	if err != nil || installErr != nil || busErr != nil || installPathErr != nil || busPathErr != nil ||
		boundInstall != install || boundBus != bus || !slices.Equal(displayed[1:], resumeArgs) {
		return errors.New("partial removal command did not match approval and scope")
	}
	delete(plan, "digest")
	canonical, err := contract.Canonical(plan)
	if err != nil || fmt.Sprintf("%x", sha256.Sum256(canonical)) != args.Approval {
		return errors.New("removal inventory did not reproduce the approval")
	}
	exe, err := x.retainedFixtureInstaller(install)
	if err != nil {
		return err
	}
	words := append([]string{exe}, resumeArgs...)
	resume := map[string]any{"executable": platform.ToContractPath(exe), "argv": resumeArgs, "command": quoteFixtureCommand(words)}
	id, err := contract.NewID('o')
	if err != nil {
		return err
	}
	at := contract.FormatTime(time.Now())
	steps := []any{map[string]any{"name": "approved", "at": at, "outcome": "ok", "code": nil}}
	effects := []string{}
	add := func(name, outcome string, target map[string]any) {
		steps = append(steps, map[string]any{
			"name": name, "outcome": outcome, "target": target, "at": at, "code": nil, "bus_root": busRoot,
		})
	}
	targets, _ := plan["remove"].([]any)
	if len(targets) == 0 {
		return errors.New("partial removal fixture has no scoped target")
	}
	// Interrupt after the first effect. A managed suite has a unit before its
	// registration; a record-only suite has only the registration.
	target := stepMembers(targets[0])
	targetPath, _ := target["path"].(string)
	var effectTarget string
	var removeUnit *serviceUnit
	switch target["kind"] {
	case "unit":
		if x.service == nil {
			return errServiceAllocation
		}
		x.service.mu.Lock()
		defer x.service.mu.Unlock()
		unit := x.service.allocatedUnit(nativeBus, nativeInstall)
		if !x.service.units[unit] || !x.service.ownsUnit(unit) {
			return errServiceAllocation
		}
		file, err := x.service.unitFile(ctx, unit)
		if err != nil || platform.ToContractPath(file) != targetPath {
			return errServiceAllocation
		}
		removeUnit = &unit
		add("controller_stopping", "pending", target)
		add("controller_stopped", "ok", target)
		add("unit_removing", "pending", target)
		add("unit_removed", "ok", target)
		effects = append(effects, "controller", "unit")
	case "registration":
		path, err := x.installPath(targetPath)
		if err != nil || filepath.Dir(path) != filepath.Join(install, "units") {
			return errors.New("partial removal registration target is outside install")
		}
		registration, err := inspectJSON(x.workspace, path)
		if err != nil || registration["manager"] != "none" || registration["bus_root"] != busRoot ||
			platform.CheckOwnerOnly(filepath.Join(x.tmp, path)) != nil {
			return errors.New("partial removal fixture requires an owned record-only suite")
		}
		// The unlink happened before its completion was journalled.
		add("registration_removing", "pending", target)
		effectTarget = path
	default:
		return errors.New("partial removal fixture has an unexpected target")
	}
	journal := map[string]any{"schema_version": 1, "operation_id": id, "operation": "install.remove", "state": "open",
		"result": nil, "resume": resume, "approval": map[string]any{"digest": args.Approval, "approved_at": at, "approver": "operator"},
		"plan": plan, "steps": steps, "effects": effects}
	dir := filepath.Join(install, "journal")
	if _, err := x.installPath(dir); err != nil {
		return err
	}
	if err := x.makePrivateWorkspaceDir(dir); err != nil {
		return err
	}
	if open, err := inspectJournal(x.workspace, dir, ""); err != nil || stepMembers(open)["state"] == "open" {
		return errors.New("cannot create partial removal beside an open operation")
	}
	raw, err := json.Marshal(journal)
	if err != nil {
		return errors.New("cannot encode partial removal fixture")
	}
	if err := x.schemas(updateJournalSchema, raw); err != nil {
		return err
	}
	if removeUnit != nil {
		if err := x.service.remove(ctx, *removeUnit); err != nil {
			return err
		}
	}
	if effectTarget != "" {
		if err := x.workspace.Remove(effectTarget); err != nil {
			return err
		}
	}
	return x.writePrivateWorkspaceFile(filepath.Join(dir, id+".json"), raw)
}

func (x *executor) retainedFixtureInstaller(install string) (string, error) {
	dir, err := x.installPath(filepath.Join(install, "installer"))
	if err != nil {
		return "", err
	}
	entries, err := fs.ReadDir(x.workspace.FS(), filepath.ToSlash(dir))
	if err != nil {
		return "", errors.New("cannot list retained installers")
	}
	for _, entry := range entries {
		if !entry.IsDir() || len(entry.Name()) != 12 {
			continue
		}
		path, err := x.installPath(filepath.Join(dir, entry.Name(), releaseExecutable()))
		if err != nil {
			return "", err
		}
		info, err := x.workspace.Lstat(path)
		if err != nil || !info.Mode().IsRegular() {
			continue
		}
		native := filepath.Join(x.tmp, path)
		file, info, err := platform.OpenVerifiedOwner(native, info)
		if err != nil {
			continue
		}
		// Retained binaries use executable mode on Unix and an owner-only DACL on Windows.
		private := info.Mode() == 0700
		if runtime.GOOS == "windows" {
			private = platform.CheckOwnerOnlyFile(file) == nil
		}
		if !private {
			file.Close()
			continue
		}
		digest := sha256.New()
		_, hashErr := io.Copy(digest, file)
		closeErr := file.Close()
		if hashErr == nil && closeErr == nil && entry.Name() == fmt.Sprintf("%x", digest.Sum(nil)[:6]) {
			return native, nil
		}
	}
	return "", errors.New("no retained fixture installer")
}

func quoteFixtureCommand(words []string) string {
	windows := runtime.GOOS == "windows"
	quoted := make([]string, 0, len(words))
	for _, word := range words {
		if windows {
			word = strings.NewReplacer("'", "''", "‘", "‘‘", "’", "’’", "‚", "‚‚", "‛", "‛‛").Replace(word)
		} else {
			word = strings.ReplaceAll(word, "'", `'\''`)
		}
		quoted = append(quoted, "'"+word+"'")
	}
	result := strings.Join(quoted, " ")
	if windows {
		return "& " + result
	}
	return result
}

const retentionFixturePrefix = "u-000000000000000000000000"
const unrelatedFixtureJournal = retentionFixturePrefix + "00"

func (x *executor) unrelatedJournal(install string) *string {
	return x.state("retention.unrelated."+install, func() any { id := unrelatedFixtureJournal; return &id }).(*string)
}

func (x *executor) repairFixture(install, outside string, unsafe bool) error {
	jdir, err := x.installPath(filepath.Join(install, "journal"))
	if err != nil {
		return err
	}
	record, err := inspectJSON(x.workspace, filepath.Join(install, "install-pointer.json"))
	id, _ := record["operation_id"].(string)
	if err != nil || id == "" || !fixtureOperationID.MatchString(id) {
		return errors.New("missing pointer-linked fixture journal")
	}
	original, err := inspectJSON(x.workspace, filepath.Join(jdir, id+".json"))
	if err != nil || original["state"] != "closed" {
		return errors.New("pointer-linked fixture journal is not closed")
	}
	now := time.Now().UTC()
	writeClosed := func(id string, journal map[string]any, at time.Time) error {
		steps := journalSteps(journal)
		if len(steps) == 0 || stepMembers(steps[len(steps)-1]) == nil {
			return errors.New("closed fixture journal has no final step")
		}
		stepMembers(steps[len(steps)-1])["at"] = contract.FormatTime(at)
		journal["operation_id"] = id
		return x.writeHarnessJSON(filepath.Join(jdir, id+".json"), journal, updateJournalSchema)
	}
	if err := writeClosed(id, original, now.Add(-48*time.Hour)); err != nil {
		return err
	}
	first := 0
	entries, err := fs.ReadDir(x.workspace.FS(), filepath.ToSlash(jdir))
	if err != nil {
		return errors.New("cannot list repair fixture history")
	}
	for _, entry := range entries {
		other, ok := strings.CutSuffix(entry.Name(), ".json")
		if !ok || other == id || !fixtureOperationID.MatchString(other) {
			continue
		}
		history, err := inspectJSON(x.workspace, filepath.Join(jdir, entry.Name()))
		if err != nil {
			return err
		}
		if history["state"] == "closed" && history["operation_id"] == other {
			*x.unrelatedJournal(install) = other
			if err := writeClosed(other, history, now.Add(-24*time.Hour)); err != nil {
				return err
			}
			first = 1
			break
		}
	}
	for i := first; i <= 20; i++ {
		id := fmt.Sprintf("%s%02d", retentionFixturePrefix, i)
		at := now.Add(-time.Duration(21-i) * time.Minute)
		if i == 0 {
			at = now.Add(-24 * time.Hour)
		}
		if err := writeClosed(id, original, at); err != nil {
			return err
		}
	}
	dirs, err := x.actor("operator")
	if err != nil {
		return err
	}
	config, err := x.installPath(filepath.Join(dirs.config, "agent-bus"))
	if err != nil {
		return err
	}
	if err := x.workspaceChmod(install, 0775); err != nil {
		return errors.New("cannot loosen fixture install root")
	}
	if unsafe {
		// Make the credential location a link/junction to an in-allocation
		// directory. The permission pass must refuse without following it.
		target := filepath.Join(filepath.Dir(config), "unrelated")
		if err := x.makePrivateWorkspaceDir(target); err != nil {
			return err
		}
		if err := platform.SwapPointer(filepath.Join(x.tmp, filepath.Dir(config)), filepath.Base(config), filepath.Base(target)); err != nil {
			return errors.New("cannot create unsafe credential fixture")
		}
		return nil
	}
	if err := x.makePrivateWorkspaceDir(config); err != nil {
		return err
	}
	if err := x.workspaceChmod(config, 0775); err != nil {
		return errors.New("cannot loosen fixture credential store")
	}
	if filepath.Dir(outside) != releaseFixtureDir {
		return errors.New("outside release fixture is not in source directory")
	}
	if err := x.workspaceChmod(outside, 0775); err != nil {
		return errors.New("cannot loosen outside release fixture")
	}
	return nil
}

func (x *executor) inspectRetention(install string, record, journal map[string]any) (map[string]any, error) {
	dir := filepath.Join(install, "journal")
	present := func(path string) (bool, error) {
		relative, err := x.installPath(path)
		if err != nil {
			return false, err
		}
		_, err = x.workspace.Lstat(relative)
		if errors.Is(err, fs.ErrNotExist) {
			return false, nil
		}
		return err == nil, err
	}
	evidence := make(map[string]any)
	for _, key := range []string{"current", "previous"} {
		id, _ := stepMembers(record[key])["release_id"].(string)
		if id == "" {
			evidence[key] = false
			continue
		}
		exists, err := present(filepath.Join(install, "releases", id, releaseExecutable()))
		if err != nil {
			return nil, err
		}
		evidence[key] = exists
	}
	id, _ := record["operation_id"].(string)
	pinned, err := present(filepath.Join(dir, id+".json"))
	if err != nil {
		return nil, err
	}
	evidence["pointer_linked_journal"] = pinned
	old, err := present(filepath.Join(dir, *x.unrelatedJournal(install)+".json"))
	if err != nil {
		return nil, err
	}
	evidence["unrelated_old_journal"] = old
	recent := 0
	for i := 1; i <= 20; i++ {
		id := fmt.Sprintf("%s%02d", retentionFixturePrefix, i)
		history, err := inspectJSON(x.workspace, filepath.Join(dir, id+".json"))
		if err != nil {
			return nil, err
		}
		if history["state"] == "closed" && history["operation_id"] == id {
			recent++
		}
	}
	evidence["recent_closed"] = json.Number(strconv.Itoa(recent))
	resume, _ := stepMembers(journal["resume"])["executable"].(string)
	retained := false
	if journal["state"] == "open" && resume != "" {
		retained, err = present(resume)
		if err != nil {
			return nil, err
		}
	}
	evidence["open_dependencies"] = retained
	return evidence, nil
}

func (x *executor) inspectTargets(install string, want, journal map[string]any) error {
	items, ok := want["items"].([]any)
	kinds, kindsOK := want["required_kinds"].([]any)
	if !ok || !kindsOK || len(items) == 0 {
		return errors.New("missing removal target observations")
	}
	seen := make(map[string]bool)
	var last string
	var completed []any
	for _, value := range journalSteps(journal) {
		step := stepMembers(value)
		switch step["name"] {
		case "unit_removed", "registration_removed", "asset_removed":
			completed = append(completed, step["target"])
		}
	}
	for _, value := range items {
		target := stepMembers(value)
		kind, _ := target["kind"].(string)
		path, _ := target["path"].(string)
		if kind == "" || path == "" {
			return errors.New("invalid removal target observation")
		}
		if kind != "unit" {
			if kind == "pointer" && filepath.Base(path) == "current" {
				path = filepath.Dir(path) // current is an intentional link
			}
			if _, err := x.installPath(path); err != nil {
				return err
			}
		}
		if journal["operation"] == "install.remove" && !slices.ContainsFunc(completed, func(v any) bool { same, _ := match.Equal(v, target); return same }) {
			return errors.New("removal target missing from journal completion steps")
		}
		seen[kind], last = true, kind
	}
	for _, value := range kinds {
		kind, _ := value.(string)
		if !seen[kind] {
			return fmt.Errorf("missing removal target kind %q", kind)
		}
	}
	if kind, ok := want["last_kind"].(string); ok {
		if kind != last {
			return errors.New("final removal target kind did not match")
		}
		_, err := x.workspace.Lstat(install)
		if kind == "install_root" && !errors.Is(err, fs.ErrNotExist) {
			return errors.New("whole removal left an install root")
		}
	}
	return nil
}
