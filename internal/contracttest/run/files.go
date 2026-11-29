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
	"math/big"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/kentonium3/agent-bus/internal/contracttest/match"
)

const (
	clientConfigSchema = "urn:agent-bus:contract:local.client-config:1"
	bearerStoreSchema  = "urn:agent-bus:contract:local.bearer-store:1"
	attemptSchema      = "urn:agent-bus:contract:local.attempt:1"
)

func (x *executor) readFile(path, into string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return errors.New("cannot read file")
	}
	return x.bind(into, string(bytes.TrimSuffix(data, []byte("\n"))))
}

func (x *executor) changeFile(action, actor, path, content, modeText string) error {
	mode := os.FileMode(0700)
	if action == "write_file" {
		mode = 0600
	}
	if modeText != "" {
		bits, err := strconv.ParseUint(modeText, 8, 32)
		if err != nil || bits > 0777 {
			return errors.New("invalid file mode")
		}
		mode = os.FileMode(bits)
	}
	var err error
	switch action {
	case "write_file":
		err = os.WriteFile(path, []byte(content), mode)
		if err == nil && modeText != "" {
			err = os.Chmod(path, mode)
		}
	case "make_dir":
		err = os.MkdirAll(path, mode)
		if err == nil && modeText != "" {
			err = os.Chmod(path, mode)
		}
	case "loosen_config_dir":
		dirs, err := x.actor(actor)
		if err != nil {
			return err
		}
		if os.Chmod(filepath.Join(dirs.config, "agent-bus"), mode) != nil {
			return errors.New("cannot chmod actor config directory")
		}
	}
	if err != nil {
		return errors.New("cannot perform " + action)
	}
	return nil
}

func (x *executor) readAttempt(actor, into string, expectState *string) error {
	dirs, err := x.actor(actor)
	if err != nil {
		return err
	}
	dir := filepath.Join(dirs.state, "agent-bus", "attempts")
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) != 1 || !entries[0].Type().IsRegular() {
		return errors.New("expected exactly one attempt file")
	}
	data, err := os.ReadFile(filepath.Join(dir, entries[0].Name()))
	if err != nil {
		return errors.New("cannot read attempt file")
	}
	if err := x.schemas(attemptSchema, data); err != nil {
		return err
	}
	var record struct {
		Attempt, State string
		RetryKey       string `json:"retry_key"`
	}
	if json.Unmarshal(data, &record) != nil || record.Attempt == "" || record.RetryKey == "" || into == "" {
		return errors.New("invalid attempt binding")
	}
	if expectState != nil && record.State != *expectState {
		return errors.New("attempt state differs")
	}
	if strings.Contains(record.Attempt, "example") || strings.Contains(record.RetryKey, "example") {
		return errors.New("CLI-minted attempt or retry key contains the reserved infix (OI-44)")
	}
	x.vars.commit(map[string]match.Value{
		into:                {V: record.Attempt},
		into + ".retry_key": {V: record.RetryKey, Secret: true},
	})
	return nil
}

func writeOwnerFile(path string, data []byte) error {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	defer f.Close()
	if err := f.Chmod(0600); err != nil {
		return err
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
	raw, err := os.ReadFile(path)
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
	if err != nil || writeOwnerFile(path, raw) != nil {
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
	if writeOwnerFile(path, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})) != nil {
		return errors.New("cannot write replacement CA")
	}
	return x.updateClient(actor, "trust_root_file", path)
}

type cliStateArgs struct {
	Actor         string
	Conversation  *string
	Include       []string
	SessionBearer string `json:"session_bearer"`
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
		doc.data, err = json.Marshal(doc.value)
		if err != nil {
			return errors.New("cannot encode CLI state")
		}
		if err := x.schemas(doc.schema, doc.data); err != nil {
			return err
		}
	}
	dirs, err := x.actor(args.Actor)
	if err != nil {
		return err
	}
	dir := filepath.Join(dirs.config, "agent-bus")
	if os.MkdirAll(dir, 0700) != nil {
		return errors.New("cannot create CLI config directory")
	}
	for _, doc := range docs {
		if writeOwnerFile(filepath.Join(dir, doc.file), doc.data) != nil {
			return errors.New("cannot write CLI state")
		}
	}
	return nil
}

func (x *executor) buildCLIState(args cliStateArgs) (map[string]any, map[string]any, error) {
	trust := x.vars.storedString("trust_root_file")
	if trust == "" {
		return nil, nil, errors.New("no trust root")
	}
	pemBytes, err := os.ReadFile(trust)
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
	session, err := entry(map[string]string{"session": args.Actor + ".session", "bearer": bearer})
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
