package api

import (
	"github.com/kentonium3/agent-bus/internal/adminsettings"
	"github.com/kentonium3/agent-bus/internal/governance"
)

// ConvertExport converts a governance export to version 3 for the local
// convert command. With a root it compares the dropped values with that
// root's settings file; a root or file that cannot be read and validated
// leaves the comparison unchecked. It writes nothing and opens no store.
func ConvertExport(export []byte, root string) (governance.Conversion, error) {
	var settings *adminsettings.Settings
	if root != "" {
		if ep, err := readEndpoint(root); err == nil {
			if loaded, failures, err := adminsettings.Load(root, ep.Hat); err == nil && len(failures) == 0 {
				settings = loaded
			}
		}
	}
	return governance.ConvertExport(export, settings)
}
