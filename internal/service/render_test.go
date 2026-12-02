package service

import (
	"bytes"
	"encoding/binary"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"unicode/utf16"

	"github.com/kentonium3/agent-bus/internal/contracttest/load"
	"github.com/kentonium3/agent-bus/internal/platform"
)

func TestGolden(t *testing.T) {
	root, err := load.FindModuleRoot(".")
	if err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct {
		id, goos, file string
	}{
		{"svc-golden-systemd", "linux", "systemd.service"},
		{"svc-golden-launchd", "darwin", "launchd.plist"},
		{"svc-golden-task", "windows", "task.xml"},
	} {
		t.Run(tt.id, func(t *testing.T) {
			u := Unit{
				Exe:         "/example/install root/current/agent-bus",
				BusRoot:     "/example/bus root",
				InstallRoot: "/example/install root",
			}
			if tt.goos == "windows" {
				u.Exe = `C:\example\install root\current\agent-bus.exe`
				u.BusRoot = `C:\example\bus root`
				u.InstallRoot = `C:\example\install root`
				u.SID = "S-1-5-21-1-2-3-1001"
			}
			name, err := UnitName(DefaultPrefix, platform.ContractPathFor(u.BusRoot, tt.goos == "windows"))
			if err != nil {
				t.Fatal(err)
			}
			u.Name = name
			if tt.goos == "darwin" {
				u.Log = u.InstallRoot + "/logs/" + name + ".log"
			}
			got := renderForTest(t, tt.goos, u)
			want, err := os.ReadFile(filepath.Join(root, "docs", "design", "slice-6-contracts", "units", tt.file))
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(want, got) {
				t.Fatalf("golden mismatch\n%s", goldenDiff(tt.file, string(want), string(got)))
			}
		})
	}
}

// The fixtures are small enough for a unified diff with one full-file hunk.
func goldenDiff(name, want, got string) string {
	oldLines := strings.Split(strings.TrimSuffix(want, "\n"), "\n")
	newLines := strings.Split(strings.TrimSuffix(got, "\n"), "\n")
	var diff strings.Builder
	fmt.Fprintf(&diff, "--- %s (golden)\n+++ %s (rendered)\n@@ -1,%d +1,%d @@\n",
		name, name, len(oldLines), len(newLines))
	writeLines := func(prefix string, lines []string, text string) {
		for _, line := range lines {
			diff.WriteString(prefix + line + "\n")
		}
		if !strings.HasSuffix(text, "\n") {
			diff.WriteString("\\ No newline at end of file\n")
		}
	}
	writeLines("-", oldLines, want)
	writeLines("+", newLines, got)
	return diff.String()
}

func renderForTest(t *testing.T, goos string, u Unit) []byte {
	t.Helper()
	text, err := Render(goos, u)
	if err != nil {
		t.Fatal(err)
	}
	return text
}

func TestRenderRefusals(t *testing.T) {
	u := Unit{Name: "agent-bus-test-abc123-controller-02f6032c5e2f", Exe: "/example/controller", BusRoot: "/example/bus"}
	if text, err := Render("plan9", u); text != nil || !errors.Is(err, ErrUnsupportedOS) {
		t.Fatalf("unsupported OS: got %q, %v", text, err)
	}
	u.BusRoot += "\n"
	text, err := Render("plan9", u)
	if text != nil {
		t.Fatal("invalid unit rendered")
	}
	requirePathRefusal(t, err, "control_character")
}

func TestSystemdExecutablePath(t *testing.T) {
	u := Unit{Name: "agent-bus-test-abc123-controller-02f6032c5e2f", BusRoot: `/example/bus$$%`}
	for _, tt := range []struct{ name, exe string }{
		{"apostrophe", "/example/Sam's Tools/current/agent-bus"},
		{"quote", `/example/tools"local/current/agent-bus`},
		{"backslash", `/example/tools\local/current/agent-bus`},
		{"glob-star", "/example/tools*/current/agent-bus"},
		{"glob-question", "/example/tools?/current/agent-bus"},
		{"glob-bracket", "/example/tools[/current/agent-bus"},
		{"invalid-utf8", "/example/tools\xff/current/agent-bus"},
		{"noncharacter", "/example/tools\ufdd0/current/agent-bus"},
		{"relative", "example/current/agent-bus"},
		{"directory", "/example/tools/"},
		{"dot", "/example/tools/."},
		{"dot-dot", "/example/tools/.."},
		{"long-component", "/example/" + strings.Repeat("x", 256) + "/agent-bus"},
		{"long-path", strings.Repeat("/"+strings.Repeat("x", 255), 16)},
	} {
		t.Run(tt.name, func(t *testing.T) {
			u := u
			u.Exe = tt.exe
			requirePathRefusal(t, u.Check("linux"), "unrepresentable_path")
			text, err := Render("linux", u)
			requirePathRefusal(t, err, "unrepresentable_path")
			if text != nil {
				t.Fatal("invalid executable rendered")
			}
		})
	}

	t.Run("literal-dollar", func(t *testing.T) {
		u := u
		u.Exe = `/example/tools$local ${local}%/current/agent-bus`
		text := renderForTest(t, "linux", u)
		_, line, _ := strings.Cut(string(text), "\nExecStart=")
		line, _, _ = strings.Cut(line, "\n")
		const want = `:"/example/tools$local ${local}%%/current/agent-bus" "controller" "run" "--root" "/example/bus$$%%"`
		if line != want {
			t.Fatalf("ExecStart = %q, want %q", line, want)
		}
	})
}

func TestRenderQuotedPaths(t *testing.T) {
	u := Unit{
		Name:    "agent-bus-test-abc123-controller-02f6032c5e2f",
		Exe:     `/example/install root/current/agent-bus`,
		BusRoot: `/example/bus \"'$%&<’>`,
		Log:     `/example/log "'&<>’.log`,
	}
	want := []string{u.Exe, "controller", "run", "--root", u.BusRoot}

	t.Run("systemd", func(t *testing.T) {
		text := renderForTest(t, "linux", u)
		_, start, _ := strings.Cut(string(text), "\nExecStart=")
		start, _, _ = strings.Cut(start, "\n")
		words := regexp.MustCompile(`"([^"\\]|\\.)*"`).FindAllString(start, -1)
		if strings.Join(words, " ") != start || len(words) != len(want) {
			t.Fatalf("invalid ExecStart: %q", start)
		}
		for i, word := range words {
			if got := unquoteSystemd(t, word); got != want[i] {
				t.Errorf("ExecStart word %d = %q, want %q", i, got, want[i])
			}
		}
	})

	t.Run("launchd", func(t *testing.T) {
		var plist struct {
			Args    []string `xml:"dict>array>string"`
			Strings []string `xml:"dict>string"`
		}
		if err := xml.Unmarshal(renderForTest(t, "darwin", u), &plist); err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(plist.Args, want) || !slices.Equal(plist.Strings, []string{u.Name, "Background", u.Log, u.Log}) {
			t.Fatalf("wrong plist values: %+v", plist)
		}
	})

	t.Run("task", func(t *testing.T) {
		u := u
		u.Exe = `C:\example\install & root\current\agent-bus.exe`
		u.BusRoot = `C:\example\bus "$'&<’>\`
		u.Log = ""
		var task struct {
			Command string `xml:"Actions>Exec>Command"`
			Args    string `xml:"Actions>Exec>Arguments"`
		}
		decoder := xml.NewDecoder(bytes.NewReader(renderForTest(t, "windows", u)))
		// Render supplies UTF-8 text with the encoding declaration for the disk copy.
		decoder.CharsetReader = func(charset string, r io.Reader) (io.Reader, error) {
			if charset != "UTF-16" {
				return nil, fmt.Errorf("unexpected encoding %q", charset)
			}
			return r, nil
		}
		if err := decoder.Decode(&task); err != nil {
			t.Fatal(err)
		}
		want := `controller run --root "C:\example\bus \"$'&<’>\\"`
		if task.Command != u.Exe || task.Args != want {
			t.Fatalf("task command = %q, arguments = %q, want %q and %q", task.Command, task.Args, u.Exe, want)
		}
	})
}

func unquoteSystemd(t *testing.T, word string) string {
	t.Helper()
	var unexpanded strings.Builder
	for i := 0; i < len(word); i++ {
		c := word[i]
		if c == '$' || c == '%' {
			if i+1 == len(word) || word[i+1] != c {
				t.Fatalf("undoubled %q in %q", c, word)
			}
			i++
		}
		unexpanded.WriteByte(c)
	}
	text, err := strconv.Unquote(unexpanded.String())
	if err != nil {
		t.Fatal(err)
	}
	return text
}

func TestQuoteWindowsArg(t *testing.T) {
	for _, tt := range []struct{ arg, want string }{
		{"", `""`},
		{`C:\bus\`, `C:\bus\`},
		{`C:\bus\"quote`, `C:\bus\\\"quote`},
		{`C:\bus root\`, `"C:\bus root\\"`},
		{"bus\troot", "\"bus\troot\""},
	} {
		if got := quoteWindowsArg(tt.arg); got != tt.want {
			t.Errorf("quoteWindowsArg(%q) = %q, want %q", tt.arg, got, tt.want)
		}
	}
}

func TestEncodeTaskFile(t *testing.T) {
	const text = `<?xml version="1.0" encoding="UTF-16"?><Description>bus ’ 🧪</Description>`
	encoded := EncodeTaskFile([]byte(text))
	if !bytes.HasPrefix(encoded, []byte{0xff, 0xfe, '<', 0}) || len(encoded)%2 != 0 {
		t.Fatalf("expected UTF-16LE with BOM, got % x", encoded)
	}
	var words []uint16
	for i := 2; i < len(encoded); i += 2 {
		words = append(words, binary.LittleEndian.Uint16(encoded[i:]))
	}
	if got := string(utf16.Decode(words)); got != text {
		t.Errorf("UTF-16 round trip = %q, want %q", got, text)
	}
}
