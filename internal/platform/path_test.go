package platform

import "testing"

func TestContractPathRoundTrip(t *testing.T) {
	for _, tt := range []struct {
		name, input, wire, native string
		windows                   bool
	}{
		{"drive", "C:\\a\\b", "/C:/a/b", "C:\\a\\b", true},
		{"drive root", "d:\\", "/d:/", "d:\\", true},
		{"UNC", "\\\\example.test\\share\\x", "//example.test/share/x", "\\\\example.test\\share\\x", true},
		{"mixed separators", "d:/a\\b", "/d:/a/b", "d:\\a\\b", true},
		{"POSIX backslash", "/a/b\\c", "/a/b\\c", "/a/b\\c", false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			wire := ContractPathFor(tt.input, tt.windows)
			if wire != tt.wire {
				t.Errorf("encoded %q, want %q", wire, tt.wire)
			}
			native, err := fromContractPath(tt.wire, tt.windows)
			if err != nil || native != tt.native {
				t.Errorf("decoded %q, %v, want %q", native, err, tt.native)
			}
		})
	}
}

func TestWindowsContractPathRejectsNonVolumePaths(t *testing.T) {
	for _, path := range []string{"", "/a/b", "C:/a/b", "/C:relative", "/C:/a\\b", "//example.test", "//example.test/", "///share/x", "//?/C:/x", "//./pipe/x"} {
		if _, err := fromContractPath(path, true); err == nil {
			t.Errorf("accepted %q", path)
		}
	}
}
