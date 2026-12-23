package run

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/kentonium3/agent-bus/internal/contracttest/model"
	"github.com/kentonium3/agent-bus/internal/platform"
)

const maxStoreFixtureBytes = 64 << 20

var errFixtureMissing = errors.New("cannot inspect store fixture")

type storeFixtureArgs struct {
	Fixture string `json:"fixture"`
	SHA256  string `json:"sha256"`
}

func handleLoadStoreFixture(_ context.Context, x *executor, step model.Step, _ []byte, _ string) error {
	invalidArgs := errors.New("invalid store fixture arguments")
	raw := step.Harness.Args
	var members map[string]json.RawMessage
	if json.Unmarshal(raw, &members) != nil || len(members) != 2 || members["fixture"] == nil || members["sha256"] == nil {
		return invalidArgs
	}
	var args storeFixtureArgs
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	if decoder.Decode(&args) != nil || args.Fixture == "" || len(args.SHA256) != sha256.Size*2 {
		return invalidArgs
	}
	expected, err := hex.DecodeString(args.SHA256)
	if err != nil || len(expected) != sha256.Size || args.SHA256 != strings.ToLower(args.SHA256) {
		return invalidArgs
	}

	// Keep server_start from racing the stopped check and database replacement.
	x.serverMu.Lock()
	defer x.serverMu.Unlock()
	if x.serverRunningLocked() {
		return errors.New("server is running")
	}
	if err := x.historicalRoot(); err != nil {
		return err
	}

	outside := errors.New("store root is outside the vector workspace")
	tmp, err := filepath.EvalSymlinks(x.tmp)
	if err != nil {
		return outside
	}
	root, err := filepath.EvalSymlinks(x.vars.storedString("root"))
	if err != nil {
		return outside
	}
	relative, err := filepath.Rel(tmp, root)
	if err != nil || !filepath.IsLocal(relative) {
		return outside
	}
	if info, err := os.Stat(root); err != nil || !info.IsDir() {
		return errors.New("store root is not a directory")
	}

	data, err := readPackageStoreFixture(x.pkgRoot, args.Fixture)
	if err != nil {
		return err
	}
	actual := sha256.Sum256(data)
	if !bytes.Equal(actual[:], expected) {
		return fmt.Errorf("store fixture %q SHA-256 mismatch: got %x, want %.12s", args.Fixture, actual[:6], args.SHA256)
	}

	target, err := x.workspace.OpenRoot(relative)
	if err != nil {
		return errors.New("cannot open store root")
	}
	defer target.Close()
	return replaceStoreFixture(target, data)
}

func readPackageStoreFixture(pkgRoot, name string) ([]byte, error) {
	data, err := readStoreFixture(pkgRoot, name)
	if !errors.Is(err, errFixtureMissing) {
		return data, err
	}
	manifest, readErr := os.ReadFile(filepath.Join(pkgRoot, "package.json"))
	var declaration struct{ Base string }
	if readErr != nil || json.Unmarshal(manifest, &declaration) != nil {
		return nil, err
	}
	parent, sibling := filepath.Split(filepath.FromSlash(declaration.Base))
	if parent != ".."+string(filepath.Separator) || sibling == "." || !filepath.IsLocal(sibling) {
		return nil, err
	}
	return readStoreFixture(filepath.Join(pkgRoot, parent, sibling), name)
}

func readStoreFixture(pkgRoot, name string) ([]byte, error) {
	if !filepath.IsLocal(name) || strings.ContainsRune(name, '\\') {
		return nil, errors.New("invalid store fixture path")
	}
	dir, err := os.OpenRoot(filepath.Join(pkgRoot, "vectors", "fixtures"))
	if errors.Is(err, os.ErrNotExist) {
		return nil, errFixtureMissing
	}
	if err != nil {
		return nil, errors.New("cannot open store fixtures directory")
	}
	defer dir.Close()

	// Check before opening to avoid blocking on a named pipe.
	info, err := dir.Stat(name)
	if errors.Is(err, os.ErrNotExist) {
		return nil, errFixtureMissing
	}
	if err != nil {
		return nil, errors.New("cannot inspect store fixture")
	}
	if !info.Mode().IsRegular() {
		return nil, errors.New("store fixture is not a regular file")
	}
	file, err := dir.Open(name)
	if err != nil {
		return nil, errors.New("cannot open store fixture")
	}
	defer file.Close()
	info, err = file.Stat()
	if err != nil || !info.Mode().IsRegular() {
		return nil, errors.New("store fixture is not a regular file")
	}
	oversize := errors.New("store fixture exceeds 64 MiB")
	if info.Size() > maxStoreFixtureBytes {
		return nil, oversize
	}
	data, err := io.ReadAll(io.LimitReader(file, maxStoreFixtureBytes+1))
	if err != nil {
		return nil, errors.New("cannot read store fixture")
	}
	if len(data) > maxStoreFixtureBytes {
		return nil, oversize
	}
	return data, nil
}

func replaceStoreFixture(root *os.Root, data []byte) error {
	name := ".store-fixture-" + rand.Text()
	file, err := platform.CreateOwnerOnly(filepath.Join(root.Name(), name))
	if err != nil {
		return errors.New("cannot create temporary store fixture")
	}
	defer root.Remove(name)
	_, writeErr := file.Write(data)
	if writeErr == nil {
		writeErr = file.Sync()
	}
	if closeErr := file.Close(); writeErr != nil || closeErr != nil {
		return errors.New("cannot write temporary store fixture")
	}
	// Replace an existing store.db atomically with the verified fixture.
	if err := root.Rename(name, "store.db"); err != nil {
		return errors.New("cannot replace store.db")
	}
	return nil
}
