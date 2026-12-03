package run

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"io/fs"
	"math/big"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/kentonium3/agent-bus/internal/contracttest/match"
	"github.com/kentonium3/agent-bus/internal/platform"
)

const (
	clientConfigSchema = "urn:agent-bus:contract:local.client-config:1"
	bearerStoreSchema  = "urn:agent-bus:contract:local.bearer-store:1"
	attemptSchema      = "urn:agent-bus:contract:local.attempt:1"
)

// workspacePath accepts paths relative to the workspace and absolute paths within it.
func (x *executor) workspacePath(path string) (string, error) {
	if runtime.GOOS == "windows" && strings.HasPrefix(path, "/") && !filepath.IsAbs(path) {
		native, err := platform.FromContractPath(path)
		if err != nil {
			return "", errors.New("file path is outside the vector workspace")
		}
		path = native
	}
	if filepath.IsAbs(path) {
		var err error
		path, err = filepath.Rel(x.tmp, path)
		if err != nil {
			return "", errors.New("file path is outside the vector workspace")
		}
	}
	if !filepath.IsLocal(path) {
		return "", errors.New("file path is outside the vector workspace")
	}
	return path, nil
}

func (x *executor) workspaceRead(path string) ([]byte, error) {
	relative, err := x.workspacePath(path)
	if err != nil {
		return nil, err
	}
	return x.workspace.ReadFile(relative)
}

func (x *executor) workspaceMkdir(path string, mode os.FileMode) error {
	relative, err := x.workspacePath(path)
	if err != nil {
		return err
	}
	if err := x.workspace.MkdirAll(relative, mode); err != nil {
		return x.fixtureFileError("create workspace directory", path, relative, err)
	}
	return nil
}

func (x *executor) readFile(path, into string) error {
	data, err := x.workspaceRead(path)
	if err != nil {
		return errors.New("cannot read file")
	}
	return x.bind(into, string(bytes.TrimSuffix(data, []byte("\n"))))
}

func harnessFileMode(action, modeText string) (os.FileMode, error) {
	mode := os.FileMode(0700)
	if action == "write_file" {
		mode = 0600
	}
	if modeText != "" {
		bits, err := strconv.ParseUint(modeText, 8, 32)
		if err != nil || bits > 0777 {
			return 0, errors.New("invalid file mode")
		}
		mode = os.FileMode(bits)
	}
	return mode, nil
}

func (x *executor) changeFile(action, actor, path, content, modeText string) error {
	mode, err := harnessFileMode(action, modeText)
	if err != nil {
		return fmt.Errorf("%s: %w", action, err)
	}
	windows := runtime.GOOS == "windows"
	if windows && !supportedWindowsFileMode(action, mode) {
		return fmt.Errorf("%s: unsupported Windows fixture mode", action)
	}
	if action == "loosen_config_dir" {
		dirs, err := x.actor(actor)
		if err != nil {
			return fmt.Errorf("%s: %w", action, err)
		}
		path = filepath.Join(dirs.config, "agent-bus")
	}
	relative, err := x.workspacePath(path)
	if err != nil {
		return fmt.Errorf("%s: %w", action, err)
	}
	switch action {
	case "write_file":
		if windows && modeText != "" {
			err = x.writePrivateWorkspaceFile(relative, []byte(content))
			if err == nil && mode == 0640 {
				err = x.workspaceChmod(relative, mode)
			}
		} else {
			err = x.workspaceWrite(path, []byte(content), mode, modeText != "")
		}
	case "make_dir":
		if windows {
			// Windows ignores the Unix mode when creating a directory.
			parent := filepath.Dir(relative)
			if err := x.workspace.MkdirAll(parent, 0700); err != nil {
				return x.fixtureFileError(action+" (create parent directories)", path, parent, err)
			}
			err = x.makePrivateWorkspaceDir(relative)
			if err == nil && mode == 0775 {
				err = x.workspaceChmod(relative, mode)
			}
		} else {
			err = x.workspace.MkdirAll(relative, mode)
			if err == nil && modeText != "" {
				err = x.workspaceChmod(relative, mode)
			}
		}
	case "loosen_config_dir":
		err = x.workspaceChmod(relative, mode)
	}
	if err != nil {
		return x.fixtureFileError(action, path, relative, err)
	}
	return nil
}

func (x *executor) fixtureFileError(action, inputPath, relative string, err error) error {
	path := filepath.ToSlash(relative)
	// Rel and ToSlash may have changed the spelling of a secret binding.
	if x.vars.redact(inputPath) != inputPath || x.vars.redact(relative) != relative || x.vars.redact(path) != path {
		path = "<secret>"
	}
	return fmt.Errorf("%s %q: %w", action, path, fixtureFileCause(err))
}

// Keep the operation and underlying error without printing the OS paths,
// which can include the absolute workspace or a randomly named staging file.
func fixtureFileCause(err error) error {
	switch err := err.(type) {
	case *os.PathError:
		return fmt.Errorf("%s: %w", err.Op, fixtureFileCause(err.Err))
	case *os.LinkError:
		return fmt.Errorf("%s: %w", err.Op, fixtureFileCause(err.Err))
	default:
		return err
	}
}

func (x *executor) workspaceChmod(relative string, mode os.FileMode) error {
	// Chmod the opened file so a concurrent symlink swap cannot redirect it.
	file, err := x.workspace.Open(relative)
	if err != nil {
		return err
	}
	defer file.Close()
	return chmodFixture(file, mode)
}

func (x *executor) writePrivateWorkspaceFile(relative string, data []byte) error {
	// Stage at the workspace root, then publish through the confined handle.
	name := ".private-file-" + rand.Text()
	if err := platform.WriteAtomic(filepath.Join(x.tmp, name), data, 0600); err != nil {
		return fmt.Errorf("stage owner-only file: %w", fixtureFileCause(err))
	}
	defer x.workspace.Remove(name)
	return x.workspace.Rename(name, relative)
}

type readAttemptArgs struct {
	Actor, Into  string
	ExpectState  *string `json:"expect_state"`
	ChannelNonce *string `json:"channel_nonce"`
	StartRequest bool    `json:"start_request"`
}

func (x *executor) readAttempt(raw []byte) error {
	var args readAttemptArgs
	if len(raw) != 0 && json.Unmarshal(raw, &args) != nil {
		return errors.New("invalid harness arguments")
	}
	dirs, err := x.actor(args.Actor)
	if err != nil {
		return err
	}
	dir := filepath.Join(dirs.state, "agent-bus", "attempts")
	relative, err := x.workspacePath(dir)
	if err != nil {
		return err
	}
	entries, err := fs.ReadDir(x.workspace.FS(), filepath.ToSlash(relative))
	if err != nil || len(entries) != 1 || !entries[0].Type().IsRegular() {
		return errors.New("expected exactly one attempt file")
	}
	data, err := x.workspaceRead(filepath.Join(dir, entries[0].Name()))
	if err != nil {
		return errors.New("cannot read attempt file")
	}
	if err := x.schemas(attemptSchema, data); err != nil {
		return err
	}
	var record struct {
		Attempt, State string
		RetryKey       string `json:"retry_key"`
		Intent         struct {
			Method, Path string
			Body         json.RawMessage
		}
		Local struct {
			ChannelNonce *string `json:"channel_nonce"`
		}
	}
	if json.Unmarshal(data, &record) != nil || record.Attempt == "" || record.RetryKey == "" || args.Into == "" {
		return errors.New("invalid attempt binding")
	}
	if args.ExpectState != nil && record.State != *args.ExpectState {
		return errors.New("attempt state differs")
	}
	if strings.Contains(record.Attempt, "example") || strings.Contains(record.RetryKey, "example") {
		return errors.New("CLI-minted attempt or retry key contains the reserved infix (OI-44)")
	}
	if args.ChannelNonce != nil {
		value, err := x.vars.Lookup(*args.ChannelNonce)
		nonce, ok := value.V.(string)
		if err != nil || !ok || record.Local.ChannelNonce == nil || *record.Local.ChannelNonce != nonce {
			return errors.New("attempt channel nonce differs")
		}
	}
	bindings := map[string]match.Value{
		args.Into:                {V: record.Attempt},
		args.Into + ".retry_key": {V: record.RetryKey, Secret: true},
	}
	if args.StartRequest {
		const schema = "urn:agent-bus:contract:op.seat.start.request:1"
		if record.Intent.Method != "POST" || record.Intent.Path != "/v1/seat/start" || x.schemas(schema, record.Intent.Body) != nil {
			return errors.New("attempt does not contain a valid seat start request")
		}
		body, err := match.Decode(record.Intent.Body)
		if err != nil {
			return errors.New("cannot decode seat start attempt body")
		}
		bindings[args.Into+".request"] = match.Value{V: body, Secret: true}
	}
	return x.vars.commit(bindings)
}

func (x *executor) workspaceWrite(path string, data []byte, mode os.FileMode, chmod bool) error {
	relative, err := x.workspacePath(path)
	if err != nil {
		return err
	}
	f, err := x.workspace.OpenFile(relative, os.O_CREATE|os.O_WRONLY, mode)
	if err != nil {
		return err
	}
	defer f.Close()
	if chmod {
		if err := f.Chmod(mode); err != nil {
			return err
		}
	}
	if err := f.Truncate(0); err != nil {
		return err
	}
	if _, err := f.Write(data); err != nil {
		return err
	}
	return f.Close()
}

func (x *executor) updateClient(actor, field, value string) error {
	dirs, err := x.actor(actor)
	if err != nil {
		return err
	}
	path := filepath.Join(dirs.config, "agent-bus", "client.json")
	raw, err := x.workspaceRead(path)
	if err != nil {
		return errors.New("cannot read client config")
	}
	parsed, err := match.Decode(raw)
	doc, ok := parsed.(map[string]any)
	if err != nil || !ok {
		return errors.New("invalid client config")
	}
	doc[field] = value
	raw, err = json.Marshal(doc)
	if err != nil || x.workspaceWrite(path, raw, 0600, true) != nil {
		return errors.New("cannot update client config")
	}
	return nil
}

func (x *executor) replaceTrustRoot(actor string) error {
	dirs, err := x.actor(actor)
	if err != nil {
		return err
	}
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return errors.New("cannot generate replacement CA key")
	}
	now := time.Now()
	ca := &x509.Certificate{
		SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "Runner replacement CA"},
		NotBefore: now.Add(-time.Hour), NotAfter: now.Add(time.Hour),
		IsCA: true, BasicConstraintsValid: true, KeyUsage: x509.KeyUsageCertSign,
	}
	der, err := x509.CreateCertificate(rand.Reader, ca, ca, &key.PublicKey, key)
	if err != nil {
		return errors.New("cannot generate replacement CA")
	}
	path := filepath.Join(dirs.config, "agent-bus", "replacement-ca.pem")
	if x.workspaceWrite(path, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}), 0600, true) != nil {
		return errors.New("cannot write replacement CA")
	}
	return x.updateClient(actor, "trust_root_file", path)
}

type cliStateArgs struct {
	Actor         string
	Conversation  *string
	Include       []string
	SessionBearer string `json:"session_bearer"`
	Programs      string
	LaunchAccount *string `json:"launch_account"`
	Session       string
}

func (x *executor) writeCLIState(raw []byte) error {
	var args cliStateArgs
	if json.Unmarshal(raw, &args) != nil {
		return errors.New("invalid CLI state arguments")
	}
	client, store, err := x.buildCLIState(args)
	if err != nil {
		return err
	}
	if args.Programs != "" {
		switch args.Programs {
		case "fake", "logged_out", "missing_terminal", "probe_denied":
		default:
			return errors.New("invalid CLI state programs")
		}
		launchPrograms := filepath.Base(x.pkgRoot) == "slice-4-contracts"
		provider := x.providerPath()
		if launchPrograms && args.Programs == "logged_out" {
			provider, err = x.signedOutProvider()
		} else {
			err = x.configureProviderProgram(args.Programs == "logged_out")
		}
		if err != nil {
			return err
		}
		client["provider_program"] = provider
		if launchPrograms {
			if err := x.configureLaunchPrograms(args, client); err != nil {
				return err
			}
		}
	}
	return x.writeCLIStateDocs(args.Actor, client, store)
}

// An explicit same-account launch uses two bus principals on one synthetic
// host. Provision the invocation profile with the worker's base identity so
// the actual launch child can build its own operator-free context.
func (x *executor) provisionSameAccountLaunch(actor, worker string) error {
	workerClient, workerStore, err := x.buildCLIState(cliStateArgs{Actor: worker, Include: []string{"base"}})
	if err != nil || workerStore["base"] == nil {
		return errors.New("same-account launch requires a worker base identity")
	}
	dirs, err := x.actor(actor)
	if err != nil {
		return err
	}
	var client, store map[string]any
	dir := filepath.Join(dirs.config, "agent-bus")
	for name, doc := range map[string]*map[string]any{"client.json": &client, "bearers.json": &store} {
		raw, err := x.workspaceRead(filepath.Join(dir, name))
		if err != nil || json.Unmarshal(raw, doc) != nil {
			return errors.New("same-account launch requires initialized actor state")
		}
	}
	if client["launch_account"] != nil || store["operator"] == nil {
		return errors.New("same-account launch requires the invoking operator context")
	}
	client["machine"], store["base"] = workerClient["machine"], workerStore["base"]
	return x.writeCLIStateDocs(actor, client, store)
}

func (x *executor) writeCLIStateDocs(actor string, client, store map[string]any) error {
	docs := []struct {
		file, schema string
		value        map[string]any
		data         []byte
	}{
		{file: "client.json", schema: clientConfigSchema, value: client},
		{file: "bearers.json", schema: bearerStoreSchema, value: store},
	}
	for i := range docs {
		doc := &docs[i]
		data, err := json.Marshal(doc.value)
		if err != nil {
			return errors.New("cannot encode CLI state")
		}
		if err := x.schemas(doc.schema, data); err != nil {
			return err
		}
		doc.data = data
	}
	dirs, err := x.actor(actor)
	if err != nil {
		return err
	}
	dir, err := x.workspacePath(filepath.Join(dirs.config, "agent-bus"))
	if err != nil || x.makePrivateWorkspaceDir(dir) != nil {
		return errors.New("cannot create CLI config directory")
	}
	for _, doc := range docs {
		if x.publishCLIStateFile(filepath.Join(dir, doc.file), doc.data) != nil {
			return errors.New("cannot write CLI state")
		}
	}
	return nil
}

func (x *executor) makePrivateWorkspaceDir(dir string) error {
	info, err := x.workspace.Lstat(dir)
	if err == nil {
		if !info.IsDir() {
			return errors.New("expected a workspace directory")
		}
		return nil
	}
	if !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	// Create with owner-only permissions in the workspace top level, then use
	// a rooted rename to keep publication confined to the workspace.
	name := ".private-dir-" + rand.Text()
	if err := platform.CreateOwnerOnlyDir(filepath.Join(x.tmp, name)); err != nil {
		return fmt.Errorf("stage owner-only directory: %w", fixtureFileCause(err))
	}
	defer x.workspace.Remove(name)
	return x.workspace.Rename(name, dir)
}

func (x *executor) publishCLIStateFile(path string, data []byte) error {
	name := ".cli-state-" + rand.Text()
	file, err := platform.CreateOwnerOnly(filepath.Join(x.tmp, name))
	if err != nil {
		return err
	}
	defer x.workspace.Remove(name)
	_, err = file.Write(data)
	if err := errors.Join(err, file.Close()); err != nil {
		return err
	}
	return x.workspace.Rename(name, path)
}

func (x *executor) buildCLIState(args cliStateArgs) (map[string]any, map[string]any, error) {
	trust := x.vars.storedString("trust_root_file")
	if trust == "" {
		return nil, nil, errors.New("no trust root")
	}
	pemBytes, err := x.workspaceRead(trust)
	if err != nil {
		return nil, nil, errors.New("cannot read trust root")
	}
	digest := sha256.Sum256(pemBytes)
	client := map[string]any{
		"schema_version": json.Number("1"), "origin": origin, "hat": "example-hat",
		"machine": "example-machine-" + args.Actor, "connect": x.vars.storedString("relay.connect"),
		"trust_root_file": trust, "terminal_program": "tmux", "provider_program": "claude",
		"launch_account": nil, "account_switch_program": "sudo",
	}
	store := map[string]any{
		"schema_version": json.Number("1"), "origin": origin, "hat": "example-hat",
		"trust_root_sha256": hex.EncodeToString(digest[:]), "operator": nil, "base": nil,
		"sessions": []any{}, "pending": []any{},
	}
	entry := func(fields map[string]string) (map[string]any, error) {
		doc := make(map[string]any, len(fields))
		for field, name := range fields {
			value, err := x.vars.Lookup(name)
			if err != nil {
				return nil, err
			}
			doc[field] = value.V
		}
		return doc, nil
	}
	switch {
	case args.Include != nil && len(args.Include) == 0:
	case args.Actor == "operator":
		store["operator"], err = entry(map[string]string{"id": "operator.id", "bearer": "operator.bearer"})
	default:
		if args.Include == nil || slices.Contains(args.Include, "base") {
			store["base"], err = entry(map[string]string{
				"id": args.Actor + ".base", "agent": args.Actor + ".agent", "bearer": args.Actor + ".base_bearer",
			})
		}
		if err == nil && (args.Include == nil || slices.Contains(args.Include, "session")) {
			session, sessionErr := x.buildSessionEntry(args, entry)
			if sessionErr != nil {
				return nil, nil, sessionErr
			}
			store["sessions"] = []any{session}
		}
	}
	if err != nil {
		return nil, nil, err
	}
	return client, store, nil
}

func (x *executor) buildSessionEntry(args cliStateArgs, entry func(map[string]string) (map[string]any, error)) (map[string]any, error) {
	if args.Conversation == nil {
		return nil, errors.New("session entry requires a conversation")
	}
	bearer := args.SessionBearer
	if bearer == "" {
		bearer = args.Actor + ".session_bearer"
	}
	sessionBinding := args.Session
	if sessionBinding == "" {
		sessionBinding = args.Actor + ".session"
	}
	session, err := entry(map[string]string{"session": sessionBinding, "bearer": bearer})
	if err != nil {
		return nil, err
	}
	id, _ := session["session"].(string)
	scope := x.vars.session(id)
	if scope.Project == "" || scope.Role == "" {
		return nil, errors.New("no matched scope for CLI session")
	}
	session["conversation_ref"], session["project"], session["role"] = *args.Conversation, scope.Project, scope.Role
	return session, nil
}
