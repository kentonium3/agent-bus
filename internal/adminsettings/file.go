package adminsettings

import (
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/kentonium3/agent-bus/internal/platform"
)

// Path returns the settings file of a bus root.
func Path(root string) string { return filepath.Join(root, FileName) }

// Load reads and validates the settings file of root. The owner-only check
// runs first, on the opened file. An absent file is the only error, and it
// matches fs.ErrNotExist; every other problem is a failure. unsafe_mode means
// a regular file that fails the owner or mode check, which a mode repair of
// that file can fix; anything else that cannot be read is unreadable.
// Known limitation: a regular file whose open is denied also reports unsafe_mode.
func Load(root, hat string) (*Settings, []Failure, error) {
	path := Path(root)
	data, err := platform.ReadOwnerFile(path)
	reason := ReasonUnreadable
	switch {
	case err == nil:
		settings, failures := Parse(data, hat)
		return settings, failures, nil
	case errors.Is(err, fs.ErrNotExist):
		return nil, nil, err
	case errors.Is(err, fs.ErrPermission):
		// The refusal came from the opened handle; this only names its reason.
		if info, err := os.Lstat(path); err == nil && info.Mode().IsRegular() {
			reason = ReasonUnsafeMode
		}
	}
	return nil, []Failure{{Pointer: "", Reason: reason, Data: map[string]any{"path": platform.ToContractPath(path)}}}, nil
}

// Encode is the one encoder of the file: sorted members, two-space indent
// and a final newline, so equal values give equal bytes. The first three
// groups are always written, and the signal group only when the file has it.
// It does not validate; Parse does.
func Encode(file File) []byte {
	ints := func(set map[string]int) map[string]any {
		out := map[string]any{}
		for name, value := range set {
			out[name] = value
		}
		return out
	}
	projects, floors := map[string]any{}, map[string]any{}
	for id, project := range file.Projects {
		entry := ints(project.Timers)
		if len(project.RoleLimits) != 0 {
			entry[roleLimits] = ints(project.RoleLimits)
		}
		if len(project.RoleCapacity) != 0 {
			entry[roleCapacity] = ints(project.RoleCapacity)
		}
		if project.SeatMaximum != nil {
			entry[seatMaximum] = *project.SeatMaximum
		}
		projects[id] = entry
	}
	for id, entry := range file.ProgramFloors {
		floors[id] = ints(entry)
	}
	document := map[string]any{
		"schema_version": SchemaVersion, "hat": file.Hat,
		SourceDefaults: ints(file.Defaults), SourceProjects: projects, programFloors: floors,
	}
	if file.SignalDelivery != nil {
		document[SourceSignalDelivery] = encodeSignals(file.SignalDelivery)
	}
	out, err := json.MarshalIndent(document, "", "  ")
	if err != nil {
		panic(err) // Strings and integers always encode.
	}
	return append(out, '\n')
}

// Create durably publishes data as the settings file of root, owner-only. It
// never replaces: when a file is already there the error matches fs.ErrExist.
func Create(root string, data []byte) error {
	dir, err := platform.OpenPublicationDir(root)
	if err != nil {
		return err
	}
	defer dir.Close()
	return dir.Publish(func(w io.Writer) error {
		_, err := w.Write(data)
		return err
	}, func() (string, error) { return FileName, nil })
}

// Replace replaces the settings file of root with data, owner-only, and
// reports success only when the replacement is durable.
func Replace(root string, data []byte) error {
	return platform.WriteAtomicStrict(Path(root), data, 0600)
}
