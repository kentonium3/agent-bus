// Package settingstest builds admin settings values for tests, through the
// same encoder and parser the controller uses.
package settingstest

import (
	"testing"

	"github.com/kentonium3/agent-bus/internal/adminsettings"
	"github.com/kentonium3/agent-bus/internal/core"
)

// Hat is the hat a file gets when the test names none.
const Hat = "example"

// Of returns the validated settings value of file.
func Of(t testing.TB, file adminsettings.File) *adminsettings.Settings {
	t.Helper()
	if file.Hat == "" {
		file.Hat = Hat
	}
	settings, failures := adminsettings.Parse(adminsettings.Encode(file), file.Hat)
	if len(failures) != 0 {
		t.Fatalf("settings fixture is not valid: %+v", failures)
	}
	return settings
}

// Write puts file into root as its settings file and returns the bytes.
func Write(t testing.TB, root string, file adminsettings.File) []byte {
	t.Helper()
	data := Of(t, file).Bytes()
	if err := adminsettings.Replace(root, data); err != nil {
		t.Fatal(err)
	}
	return data
}

// BuiltIn returns every timer at its built-in value: what a reader gets from
// governance when no file sets anything. Fakes of that read start from it.
func BuiltIn() core.Expiry { return (*adminsettings.Settings)(nil).Effective("", nil).Expiry }
