package api

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	jsonv2 "encoding/json/v2"
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
)

const runRecordName, stopRequestName = "controller.run", "controller.stop"

func publishRunRecord(root *os.Root, clock platform.Clock) (string, error) {
	if err := accessStopRequest(root, nil); err != nil {
		return "", err
	}
	if err := accessRunFile(root, runRecordName, false, nil); err != nil {
		return "", err
	}
	if info, err := root.Stat("."); err != nil || platform.MatchOwnerPath(root.Name(), info) != nil {
		return "", unsafeRunFile()
	}
	var random [16]byte
	rand.Read(random[:])
	id := hex.EncodeToString(random[:])
	raw, _ := jsonv2.Marshal(map[string]any{
		"schema_version": 1, "run_id": id, "pid": os.Getpid(), "started_at": contract.FormatTime(clock.Now()),
	})
	// The path-based write assumes the owning OS user keeps the verified root in place.
	return id, platform.WriteAtomicStrict(filepath.Join(root.Name(), runRecordName), raw, 0600)
}

func unsafeRunFile() *contract.Refusal {
	return contract.Refuse(contract.CodeUnsafeLocation).WithData(map[string]string{"role": "root"})
}

func accessStopRequest(root *os.Root, read func(io.Reader)) error {
	// Claim the published name before reading so cleanup cannot remove the next request.
	claimed := "." + stopRequestName + "-" + rand.Text()
	err := root.Rename(stopRequestName, claimed)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	return accessRunFile(root, claimed, true, read)
}

// Match the owner-checked handle against the entry anchored in root. Only the
// claimed stop file may be discarded when nonregular, by removing its name.
func accessRunFile(root *os.Root, name string, remove bool, read func(io.Reader)) error {
	info, err := root.Lstat(name)
	switch {
	case os.IsNotExist(err):
		return nil
	case err != nil:
		return err
	case !info.Mode().IsRegular():
		if name != runRecordName && root.Remove(name) == nil && read != nil {
			return nil
		}
		return unsafeRunFile()
	}
	f, err := platform.OpenOwnerOnly(filepath.Join(root.Name(), name))
	if err != nil {
		return unsafeRunFile()
	}
	opened, err := f.Stat()
	if err != nil || !os.SameFile(info, opened) {
		f.Close()
		return unsafeRunFile()
	}
	if read != nil {
		read(f)
	}
	f.Close()
	if !remove {
		return nil
	}
	current, err := root.Lstat(name)
	if err != nil || !os.SameFile(info, current) {
		return unsafeRunFile()
	}
	return root.Remove(name)
}

func matchesStopRequest(f io.Reader, id string) bool {
	const limit = 1024
	raw, err := io.ReadAll(io.LimitReader(f, limit+1))
	var request map[string]string
	return err == nil && len(raw) <= limit &&
		jsonv2.Unmarshal(raw, &request) == nil && len(request) == 1 && request["run_id"] == id
}

func pollStopRequest(ctx context.Context, root *os.Root, id string, logger *platform.Logger) error {
	tick := time.NewTicker(500 * time.Millisecond)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-tick.C:
			var match bool
			err := accessStopRequest(root, func(f io.Reader) { match = matchesStopRequest(f, id) })
			if err != nil {
				logger.Log("warn", "api", "transport_error", platform.Fields{Code: "unsafe_location"})
			} else if match {
				return nil
			}
		}
	}
}
