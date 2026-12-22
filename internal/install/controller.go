package install

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"

	"github.com/kentonium3/agent-bus/internal/adminsettings"
	"github.com/kentonium3/agent-bus/internal/cli"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/identity"
	"github.com/kentonium3/agent-bus/internal/platform"
	"github.com/kentonium3/agent-bus/internal/storage"
)

type endpoint = contract.EndpointFile

var (
	slugShape   = contract.PatternedString(`^[a-z][a-z0-9-]{0,47}$`)
	originShape = contract.PatternedString(`^https://[a-z0-9]([a-z0-9.-]{0,251}[a-z0-9])?(:[0-9]{1,5})?$`)
	listenShape = contract.PatternedString(`^[A-Za-z0-9.-]+:[0-9]{1,5}$`)
	pathShape   = &contract.Shape{Kind: contract.String, Pattern: regexp.MustCompile(`^/[^\r\n\x{2028}\x{2029}]*$`), HasMaxLen: true, MaxLen: 4096}
	// nativePathShape is common.native_abs_path: an absolute path the OS or a
	// provider consumes directly (POSIX, drive-letter or UNC form). Contract
	// paths elsewhere stay slash-rooted (pathShape) via platform.ToContractPath.
	nativePathShape = &contract.Shape{Kind: contract.String, Pattern: regexp.MustCompile(`^(/|[A-Za-z]:[\\/]|\\\\[^\\/\r\n\x{2028}\x{2029}]+[\\/])[^\r\n\x{2028}\x{2029}]*$`), HasMaxLen: true, MaxLen: 4096}
	endpointShape   = contract.EndpointFileShape
)

func unsafeLocation(role string) *contract.Refusal {
	return contract.Refuse(contract.CodeUnsafeLocation).WithData(map[string]string{"role": role})
}

func ControllerConfigureWithHosted(families []storage.Family, snapshot HostedSnapshot, check HostedTargetCheck) cli.Handler {
	return controllerConfigure(families, writeOperator, snapshot, check)
}

type operatorWriter func(*storage.Store, *storage.Tx, string, string) (string, error)

func writeOperator(store *storage.Store, tx *storage.Tx, bearer, origin string) (string, error) {
	service := identity.New(store.Owner("identity"), platform.SystemClock{}, identity.Deps{})
	return service.CreateOperator(tx, fmt.Sprintf("%x", sha256.Sum256([]byte(bearer))), origin)
}

func controllerConfigure(families []storage.Family, first operatorWriter, snapshot HostedSnapshot, check HostedTargetCheck) cli.Handler {
	return func(ctx context.Context, options map[string]string, _ io.Reader) (contract.Result, error) {
		if _, hosted := options["hosted-backend"]; hosted {
			return configureHosted(ctx, options, snapshot, check, platform.WriteAtomicStrict)
		}
		if options["hosted-program"] != "" || options["hosted-home"] != "" {
			return contract.Result{}, contract.Refuse(contract.CodeUsageInvalid)
		}
		root, err := filepath.Abs(options["root"])
		if err != nil || options["root"] == "" || !slugShape.Pattern.MatchString(options["hat"]) ||
			!originShape.Pattern.MatchString(options["origin"]) || !listenShape.Pattern.MatchString(options["listen"]) {
			return contract.Result{}, contract.Refuse(contract.CodeUsageInvalid)
		}
		root, err = physicalRoot(root)
		if err != nil {
			return contract.Result{}, unsafeLocation("root")
		}
		ep := endpoint{
			SchemaVersion: 1, Hat: options["hat"], Origin: options["origin"], Listen: options["listen"],
			TrustRoot: filepath.Join(root, "trust-root.crt"), Certificate: filepath.Join(root, "tls-server.crt"),
			PrivateKey: filepath.Join(root, "tls-server.private"),
		}
		endpointFile := filepath.Join(root, "endpoint.json")
		bearerFile := filepath.Join(root, "operator.bearer")
		result := contract.Result{Code: contract.CodeOK}
		var id string
		switch _, err := os.Lstat(endpointFile); {
		case err == nil:
			ep, id, result.Code, err = reconfigure(root, endpointFile, ep, families)
			if err != nil {
				return contract.Result{}, err
			}
		case errors.Is(err, os.ErrNotExist):
			id, err = configureRoot(root, endpointFile, bearerFile, ep, families, first)
			if err != nil {
				return contract.Result{}, err
			}
		default:
			return contract.Result{}, unsafeLocation("root")
		}
		result.Data = map[string]string{
			"root": root, "hat": ep.Hat, "origin": ep.Origin, "listen": ep.Listen,
			"trust_root_file": ep.TrustRoot, "operator_bearer_file": bearerFile,
			"endpoint_file": endpointFile, "operator_id": id,
		}
		return result, nil
	}
}

func physicalRoot(root string) (string, error) {
	info, err := os.Lstat(root)
	if errors.Is(err, os.ErrNotExist) {
		// Configure creates only the root itself. Its parent must already exist.
		parent, err := filepath.EvalSymlinks(filepath.Dir(root))
		if err != nil {
			return "", err
		}
		return filepath.Join(parent, filepath.Base(root)), nil
	}
	if err != nil {
		return "", err
	}
	if !info.IsDir() {
		return "", os.ErrPermission
	}
	return filepath.EvalSymlinks(root)
}

func reconfigure(root, path string, requested endpoint, families []storage.Family) (ep endpoint, id string, code contract.Code, err error) {
	if platform.CheckOwnerOnly(root) != nil {
		return ep, "", "", unsafeLocation("root")
	}
	raw, err := platform.ReadOwnerFile(path)
	if err != nil {
		return ep, "", "", unsafeLocation("root")
	}
	if err := decodeMachine(raw, endpointShape, &ep); err != nil {
		return ep, "", "", err
	}
	for _, files := range []struct {
		saved     *string
		requested string
	}{
		{&ep.TrustRoot, requested.TrustRoot}, {&ep.Certificate, requested.Certificate}, {&ep.PrivateKey, requested.PrivateKey},
	} {
		*files.saved, err = platform.FromContractPath(*files.saved)
		if err != nil {
			return ep, "", "", contract.Refuse(contract.CodeStateConflict)
		}
		if rel, err := filepath.Rel(files.requested, *files.saved); err != nil || rel != "." {
			return ep, "", "", contract.Refuse(contract.CodeStateConflict)
		}
		*files.saved = files.requested
	}
	if ep.Hat != requested.Hat || ep.Origin != requested.Origin {
		return ep, "", "", contract.Refuse(contract.CodeStateConflict)
	}
	store, err := storage.Open(root, families, storage.Options{ReadOnly: true})
	if err != nil {
		return ep, "", "", err
	}
	defer func() { err = errors.Join(err, store.Close()) }()
	service := identity.New(store.Owner("identity"), platform.SystemClock{}, identity.Deps{})
	if err := store.View(func(tx *storage.Tx) error {
		id, err = service.OperatorID(tx)
		return err
	}); err != nil {
		return ep, "", "", err
	}
	if ep.Listen == requested.Listen {
		return ep, id, contract.CodeUnchanged, nil
	}
	ep.Listen = requested.Listen
	raw, err = marshalEndpoint(ep)
	if err != nil {
		return ep, "", "", err
	}
	return ep, id, contract.CodeOK, platform.WriteAtomic(path, append(raw, '\n'), 0600)
}

func configureRoot(root, endpointFile, bearerFile string, ep endpoint, families []storage.Family, first operatorWriter) (id string, err error) {
	// Check the machine-file shape before creating the root or generating keys.
	raw, err := marshalEndpoint(ep)
	if err != nil {
		return "", unsafeLocation("root")
	}
	if _, refusal := contract.Decode(raw, endpointShape); refusal != nil {
		return "", unsafeLocation("root")
	}
	if err := platform.CreateOwnerOnlyDir(root); err != nil && !errors.Is(err, os.ErrExist) {
		return "", unsafeLocation("root")
	}
	entries, err := os.ReadDir(root)
	if err != nil || platform.CheckOwnerOnly(root) != nil {
		return "", unsafeLocation("root")
	}
	// A failed first transaction can leave the stable store lock behind.
	if len(entries) != 0 && (len(entries) != 1 || entries[0].Name() != platform.StoreLockFile ||
		!entries[0].Type().IsRegular() || platform.CheckOwnerOnly(filepath.Join(root, platform.StoreLockFile)) != nil) {
		return "", unsafeLocation("root")
	}
	// Reserve the first file exclusively. Another configure that saw the same
	// empty directory cannot publish into it or clean up this call's files.
	reservation, err := platform.CreateOwnerOnly(ep.TrustRoot)
	if err != nil {
		return "", unsafeLocation("root")
	}
	created := []string{ep.TrustRoot}
	defer func() {
		if err == nil {
			return
		}
		for i := len(created) - 1; i >= 0; i-- {
			if removeErr := os.Remove(created[i]); removeErr != nil && !errors.Is(removeErr, os.ErrNotExist) {
				err = errors.Join(err, removeErr)
			}
		}
	}()
	if err := reservation.Close(); err != nil {
		return "", err
	}
	ca, cert, key, err := certificates(ep.Hat, ep.Origin)
	if err != nil {
		return "", err
	}
	bearer, err := cli.GenerateSecret()
	if err != nil {
		return "", err
	}
	for _, file := range []struct {
		path string
		data []byte
	}{
		{ep.TrustRoot, ca}, {ep.Certificate, cert}, {ep.PrivateKey, key}, {bearerFile, []byte(bearer + "\n")},
	} {
		if file.path != ep.TrustRoot {
			created = append(created, file.path)
		}
		if err := platform.WriteAtomic(file.path, file.data, 0600); err != nil {
			return "", err
		}
	}
	store, err := storage.Create(root, storage.Meta{Hat: ep.Hat, BusOrigin: ep.Origin}, families, func(s *storage.Store, tx *storage.Tx) error {
		var writeErr error
		id, writeErr = first(s, tx, bearer, ep.Origin)
		return writeErr
	})
	if err != nil {
		return "", err
	}
	created = append(created, filepath.Join(root, "store.db"))
	if err := store.Close(); err != nil {
		return "", err
	}
	// The settings file comes before endpoint.json, the completion marker, so
	// a configured root always has it. Only a new root gets one here.
	settings := adminsettings.Encode(adminsettings.Default(ep.Hat))
	if err := adminsettings.Create(root, settings); err != nil {
		return "", err
	}
	created = append(created, endpointFile)
	if err = platform.WriteAtomic(endpointFile, append(raw, '\n'), 0600); err != nil {
		// The settings file is the admin's from the moment it exists. Take it
		// back only while it still holds the bytes this call wrote; a file
		// another writer published or changed is never removed.
		if current, readErr := platform.ReadOwnerFile(adminsettings.Path(root)); readErr == nil && bytes.Equal(current, settings) {
			created = append(created, adminsettings.Path(root))
		}
		return "", err
	}
	return id, nil
}

func marshalEndpoint(ep endpoint) ([]byte, error) {
	for _, path := range []*string{&ep.TrustRoot, &ep.Certificate, &ep.PrivateKey} {
		*path = platform.ToContractPath(*path)
		if _, err := platform.FromContractPath(*path); err != nil {
			return nil, err
		}
	}
	return json.Marshal(ep)
}

func decodeMachine(raw []byte, shape *contract.Shape, dest any) error {
	return cli.DecodeMachine(raw, shape, dest, contract.Refuse(contract.CodeStateConflict))
}
