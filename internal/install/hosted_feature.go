package install

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/kentonium3/agent-bus/internal/cli"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/launcher"
	"github.com/kentonium3/agent-bus/internal/platform"
)

const (
	hostedFeatureFile = "hosted-feature.json"
	hostedFeatureLock = "hosted-feature.lock"
	hostedFileLimit   = 64 << 10
)

type HostedFeature struct {
	Version int    `json:"schema_version"`
	Hat     string `json:"hat"`
	Origin  string `json:"origin"`
	Enabled bool   `json:"enabled"`
	Program string `json:"program"`
	Home    string `json:"home"`
}

var hostedFeatureShape = &contract.Shape{Kind: contract.ObjectKind, Version: true, Members: []contract.Member{
	contract.RequiredMember("hat", slugShape), contract.RequiredMember("origin", originShape), contract.RequiredMember("enabled", &contract.Shape{Kind: contract.Boolean}),
	contract.RequiredMember("program", pathShape), contract.RequiredMember("home", pathShape),
}}

type HostedSeat = contract.HostedSeat

// HostedSnapshot returns one complete, unfiltered snapshot scoped to this
// provisioned tuple. An authoritative empty snapshot must be non-nil.
type HostedSnapshot func(ctx context.Context, root, hat, origin string) ([]HostedSeat, error)

// HostedTargetCheck validates the configured contract-encoded paths for a suite.
type HostedTargetCheck func(root, program, home string) error

func CheckHostedTarget(root, program, home string) error {
	return (HostedTargetAccess{}).Check(root, program, home)
}

// HostedTargetAccess separates the selected UID from observed path ownership.
// Empty fields use the controller configuration and POSIX file metadata.
type HostedTargetAccess struct {
	LaunchUID func(root string) string
	PathOwner func(path string, info os.FileInfo) string
}

func (access HostedTargetAccess) Check(root, program, home string) error {
	if runtime.GOOS != "linux" && runtime.GOOS != "darwin" {
		// The switch can still be staged where native hosted launch is unavailable.
		return nil
	}
	program, pErr := platform.FromContractPath(program)
	home, hErr := platform.FromContractPath(home)
	if pErr != nil || hErr != nil {
		return contract.Refuse(contract.CodeCouldNotCheck)
	}
	if access.LaunchUID != nil {
		return launcher.CheckHostedTarget(program, home, access.LaunchUID(root), access.PathOwner)
	}
	failure := contract.Refuse(contract.CodeCouldNotCheck)
	ep, err := cli.ReadEndpoint(root)
	if err != nil || os.Geteuid() < 0 {
		return failure
	}
	cfg, err := cli.ReadDefaultConfig()
	if refusal, ok := errors.AsType[*contract.Refusal](err); err != nil && (!ok || refusal.Code != contract.CodeCredentialMissing) {
		return failure
	}
	if cfg.Hat != ep.Hat || cfg.Origin != ep.Origin {
		cfg.LaunchAccount = nil
	}
	if cfg.LaunchAccount != nil && ep.CheckTrust(cfg) != nil {
		return failure
	}
	account, err := launcher.ResolveLaunchAccount(cfg.LaunchAccount, false)
	if err != nil {
		return failure
	}
	return launcher.CheckHostedTarget(program, home, account.Uid, access.PathOwner)
}

type hostedSuite struct {
	root, hat, origin      string
	rootInfo, endpointInfo os.FileInfo
}

func openHostedSuite(root, hat, origin string) (hostedSuite, error) {
	if root == "" || strings.Contains("/"+filepath.ToSlash(root)+"/", "/../") {
		return hostedSuite{}, unsafeLocation("root")
	}
	dir, err := platform.OpenOwnerRoot(root)
	if err != nil {
		return hostedSuite{}, unsafeLocation("root")
	}
	defer dir.Close()
	root = dir.Name()
	info, err := dir.Stat(".")
	if err != nil {
		return hostedSuite{}, unsafeLocation("root")
	}
	db, err := platform.OpenOwnerOnly(filepath.Join(root, "store.db"))
	if err != nil {
		return hostedSuite{}, unsafeLocation("root")
	}
	db.Close()
	raw, epInfo, health := readHostedFile(filepath.Join(root, "endpoint.json"), platform.OpenVerifiedOwner)
	var ep endpoint
	if health != "ok" || decodeMachine(raw, endpointShape, &ep) != nil ||
		(hat != "" || origin != "") && (ep.Hat != hat || ep.Origin != origin) ||
		ep.TrustRoot != platform.ToContractPath(filepath.Join(root, "trust-root.crt")) ||
		ep.Certificate != platform.ToContractPath(filepath.Join(root, "tls-server.crt")) ||
		ep.PrivateKey != platform.ToContractPath(filepath.Join(root, "tls-server.private")) {
		return hostedSuite{}, unsafeLocation("root")
	}
	suite := hostedSuite{root, ep.Hat, ep.Origin, info, epInfo}
	if !suite.current() {
		return hostedSuite{}, unsafeLocation("root")
	}
	return suite, nil
}

func (s hostedSuite) current() bool {
	return platform.MatchOwnerPath(s.root, s.rootInfo) == nil && platform.CheckOwnerOnly(s.root) == nil &&
		sameHostedDestination(filepath.Join(s.root, "endpoint.json"), s.endpointInfo)
}

func readHostedFile(path string, open func(string, os.FileInfo) (*os.File, os.FileInfo, error)) ([]byte, os.FileInfo, string) {
	before, err := platform.CaptureIdentity(path)
	if err == nil && hostedFeatureSwapHook != nil {
		err = hostedFeatureSwapHook("read", path, before)
	}
	switch {
	case errors.Is(err, os.ErrNotExist):
		return nil, nil, "ok"
	case err != nil && runtime.GOOS == "windows":
		// Only confirmed absence is benign; any other failed capture is unsafe.
		return nil, nil, "unsafe"
	case err != nil:
		return nil, nil, "unreadable"
	case !before.Mode().IsRegular() || runtime.GOOS != "windows" &&
		before.Mode().Perm() != 0 && before.Mode().Perm() != 0600:
		return nil, nil, "unsafe"
	}
	file, info, err := open(path, before)
	if err != nil {
		// The verifier reports its ownership/identity check with the sentinel.
		// The OS can also deny opening another owner's protected file.
		if err == os.ErrPermission || errors.Is(err, os.ErrPermission) && before.Mode().Perm() != 0 ||
			platform.MatchOwnerPath(path, before) != nil {
			return nil, nil, "unsafe"
		}
		return nil, nil, "unreadable"
	}
	defer file.Close()
	if runtime.GOOS != "windows" && info.Mode().Perm() == 0 {
		return nil, nil, "unreadable"
	}
	if platform.CheckOwnerOnlyFile(file) != nil || info.Mode()&(os.ModeSetuid|os.ModeSetgid|os.ModeSticky) != 0 {
		return nil, nil, "unsafe"
	}
	raw, err := io.ReadAll(io.LimitReader(file, hostedFileLimit+1))
	switch {
	case err != nil:
		return nil, nil, "unreadable"
	case len(raw) > hostedFileLimit:
		return nil, nil, "corrupt"
	}
	return raw, info, "ok"
}

func (s hostedSuite) readFeature() (record HostedFeature, info os.FileInfo, health string) {
	raw, info, health := readHostedFile(filepath.Join(s.root, hostedFeatureFile), platform.OpenVerifiedOwner)
	if !s.current() {
		return record, nil, "unsafe"
	}
	if info == nil {
		return record, nil, health
	}
	if decodeMachine(raw, hostedFeatureShape, &record) != nil || record.Hat != s.hat || record.Origin != s.origin ||
		!hostedPath(record.Program) || !hostedPath(record.Home) {
		return HostedFeature{}, nil, "corrupt"
	}
	return record, info, "ok"
}

func hostedPath(path string) bool {
	native, err := platform.FromContractPath(path)
	return err == nil && pathShape.Pattern.MatchString(path) && !strings.ContainsRune(path, 0) && filepath.IsAbs(native)
}

func validHostedOperand(path string) bool {
	encoded := platform.ToContractPath(path)
	return filepath.IsAbs(path) && utf8.ValidString(path) && int64(utf8.RuneCountInString(encoded)) <= pathShape.MaxLen && hostedPath(encoded)
}

func hostedProjection(record HostedFeature, health string) (string, string, string) {
	switch {
	case health != "ok":
		return "unknown", "feature_record", health
	case record.Version == 0:
		return "off", "default", health
	case record.Enabled:
		return "on", "feature_record", health
	default:
		return "off", "feature_record", health
	}
}

// hostedFeatureSwapHook is a test seam, nil in production. It runs
// synchronously once a coherent hosted capture has closed its handle, at the
// "read" and "lock" boundaries, where a returned error stands for a failed
// capture, and just before lock acquisition at "acquire".
var hostedFeatureSwapHook func(boundary, path string, info os.FileInfo) error

// ReadHostedStatus is a read-only projection of the last published record.
func ReadHostedStatus(root, hat, origin string) (setting, source, health string) {
	suite, err := openHostedSuite(root, hat, origin)
	if err != nil {
		return hostedProjection(HostedFeature{}, "unsafe")
	}
	record, _, health := suite.readFeature()
	return hostedProjection(record, health)
}

func (s hostedSuite) lock(shared bool) (func() error, os.FileInfo, error) {
	path := filepath.Join(s.root, hostedFeatureLock)
	before, err := platform.CaptureIdentity(path)
	if err == nil && hostedFeatureSwapHook != nil {
		err = hostedFeatureSwapHook("lock", path, before)
	}
	if errors.Is(err, os.ErrNotExist) {
		before = nil
	} else if err != nil {
		// Only confirmed absence may create the lock; never acquire otherwise.
		return nil, nil, unsafeLocation("config")
	}
	if hostedFeatureSwapHook != nil {
		_ = hostedFeatureSwapHook("acquire", path, before)
	}
	release, err := platform.LockWithin(path, shared, 0)
	if errors.Is(err, platform.ErrLockTimeout) {
		return nil, nil, installBusy("")
	}
	if err != nil {
		return nil, nil, unsafeLocation("config")
	}
	current, err := platform.CaptureIdentity(path)
	if err != nil || !current.Mode().IsRegular() || !s.current() || before != nil && !os.SameFile(before, current) {
		_ = release()
		return nil, nil, unsafeLocation("config")
	}
	return release, current, nil
}

// AcquireHostedFeature leaves the shared fence with the caller through
// commit or rollback. Program and Home use the record's contract encoding.
func AcquireHostedFeature(root, hat, origin string) (HostedFeature, string, func() error, error) {
	suite, err := openHostedSuite(root, hat, origin)
	if err != nil {
		return HostedFeature{}, "", nil, err
	}
	release, _, err := suite.lock(true)
	if err != nil {
		return HostedFeature{}, "", nil, err
	}
	record, _, health := suite.readFeature()
	return record, health, release, nil
}

func configureHosted(ctx context.Context, opts map[string]string, snapshot HostedSnapshot, check HostedTargetCheck,
	publish func(string, []byte, os.FileMode) error) (contract.Result, error) {
	on := opts["hosted-backend"] == "on"
	program, home := opts["hosted-program"], opts["hosted-home"]
	if opts["root"] == "" || !on && opts["hosted-backend"] != "off" ||
		opts["hat"] != "" || opts["origin"] != "" || opts["listen"] != "" ||
		(program == "") != (home == "") || program != "" &&
		(!on || !validHostedOperand(program) || !validHostedOperand(home)) {
		return contract.Result{}, contract.Refuse(contract.CodeUsageInvalid)
	}
	suite, err := openHostedSuite(opts["root"], "", "")
	if err != nil {
		return contract.Result{}, err
	}
	release, lockInfo, err := suite.lock(false)
	if err != nil {
		return contract.Result{}, err
	}
	defer release()
	old, info, health := suite.readFeature()
	switch health {
	case "unsafe", "unreadable":
		return contract.Result{}, unsafeLocation("config")
	case "corrupt":
		return contract.Result{}, contract.Refuse(contract.CodeRecordCorrupt).WithData(map[string]string{
			"bucket": "install", "family": "hosted_feature",
		})
	}
	next := old
	if on && program != "" {
		next = HostedFeature{1, suite.hat, suite.origin, true, platform.ToContractPath(program), platform.ToContractPath(home)}
	} else if on && old.Version == 0 {
		return contract.Result{}, contract.Refuse(contract.CodeUsageInvalid)
	} else {
		next.Enabled = on
	}
	if on {
		if check == nil {
			return contract.Result{}, contract.Refuse(contract.CodeCouldNotCheck)
		}
		if err := check(suite.root, next.Program, next.Home); err != nil {
			if refusal, ok := errors.AsType[*contract.Refusal](err); ok && refusal.Code == contract.CodeUnsafeLocation {
				return contract.Result{}, unsafeLocation("config")
			}
			return contract.Result{}, contract.Refuse(contract.CodeCouldNotCheck)
		}
	} else if err := suite.checkDisable(ctx, snapshot); err != nil {
		return contract.Result{}, err
	}
	path := filepath.Join(suite.root, hostedFeatureFile)
	if !suite.current() || !sameHostedDestination(path, info) ||
		!sameHostedDestination(filepath.Join(suite.root, hostedFeatureLock), lockInfo) {
		return contract.Result{}, unsafeLocation("config")
	}
	code := contract.CodeUnchanged
	if next != old {
		raw, err := json.Marshal(next)
		if err != nil {
			return contract.Result{}, contract.Refuse(contract.CodeInternalError)
		}
		if err := publish(path, append(raw, '\n'), 0600); err != nil {
			return contract.Result{}, contract.Refuse(contract.CodeCouldNotCheck)
		}
		code = contract.CodeOK
	}
	setting, source, health := hostedProjection(next, "ok")
	return contract.Result{Code: code, Data: map[string]any{"hosted_backend": map[string]string{
		"setting": setting, "source": source, "health": health,
	}}}, nil
}

func sameHostedDestination(path string, info os.FileInfo) bool {
	if info != nil {
		return platform.MatchOwnerPath(path, info) == nil && platform.CheckOwnerOnly(path) == nil
	}
	_, err := os.Lstat(path)
	return errors.Is(err, os.ErrNotExist)
}

func (s hostedSuite) checkDisable(ctx context.Context, snapshot HostedSnapshot) error {
	if snapshot == nil {
		return contract.Refuse(contract.CodeCouldNotCheck)
	}
	seats, err := snapshot(ctx, s.root, s.hat, s.origin)
	if err != nil || seats == nil {
		return contract.Refuse(contract.CodeCouldNotCheck)
	}
	var blockers []string
	for _, seat := range seats {
		if !slugShape.Pattern.MatchString(seat.ID) || seat.Backend != "terminal" && seat.Backend != "hosted" && seat.Backend != "attended" {
			return contract.Refuse(contract.CodeCouldNotCheck)
		}
		if seat.Backend == "hosted" && (seat.Live || seat.Away || seat.Outstanding || seat.Unresolved) {
			blockers = append(blockers, seat.ID)
		}
	}
	slices.Sort(blockers)
	var choices []map[string]any
	for _, id := range slices.Compact(blockers) {
		add := func(label string, command any) {
			choices = append(choices, map[string]any{
				"number": len(choices) + 1, "label": label, "command": command, "approver": "operator",
			})
		}
		add("Pause "+id, launcher.ShellCommand("agent-bus", "seat", "pause", "--seat", id))
		add("Inspect "+id, launcher.ShellCommand("agent-bus", "seat", "status", "--seat", id))
		add("Managed stop for "+id+" is deferred", nil)
	}
	if len(choices) != 0 {
		return contract.Refuse(contract.CodeStateConflict).WithData(map[string]any{"choices": choices})
	}
	return nil
}
