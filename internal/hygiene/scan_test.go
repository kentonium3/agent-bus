package hygiene

import (
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"
)

func TestDetectors(t *testing.T) {
	t.Chdir(t.TempDir())
	long := strings.Repeat("aZ7", 10)
	fixtureID := "c-" + strings.Repeat("0", 25) + "1"
	fixtureAssignment := `CredentialID: "` + fixtureID + `"`
	genericIP := "100.128." + "1.2"
	for _, test := range []struct {
		name string
		line string
		want string
	}{
		{"IPv4", "address: " + strings.Join([]string{"10", "20", "30", "40"}, "."), "ipv4"},
		{"IPv4 allowed", "192.0.2.1 198.51.100.1 203.0.113.1 127.0.0.1 0.0.0.0 999.12.1.1", ""},
		{"IPv6", "address: " + strings.Join([]string{"fd12", "", "abcd"}, ":"), "ipv6"},
		{"IPv6 allowed", "[::1] [2001:db8::9] [fe80::abcd] 12:34:56 :: std::string", ""},
		{"IPv6 mapped documentation", "[::ffff:192.0.2.1]", ""},
		{"home Linux", "/home/" + "sampleperson/file", "home_path"},
		{"home macOS", "/Users/" + "sampleperson/file", "home_path"},
		{"home Windows", `C:\Users\` + `sampleperson\file`, "home_path"},
		{"home tilde", "~/" + "sampleproject/file", "home_path"},
		{"home placeholders", "<home>/file $HOME/file ${HOME}/file $XDG_CONFIG_HOME/file /home/user/file /Users/user/file C:\\Users\\user\\file ~/.config/file", ""},
		{"email", "contact person@" + "example.test.invaliddomain", "email"},
		{"email allowed", "hi@example.com hi@example.org hi@example.net hi@bus.example.test hi@test.invalid noreply@anthropic.com hi@users.noreply.github.com", ""},
		{"tailnet name", "node.example" + ".ts.net", "tailnet_name"},
		{"tailnet name allowed", "node.example.test ts.net", ""},
		{"tailnet IP", "100.64." + "1.2", "tailnet_ip"},
		{"outside tailnet IP", genericIP, "ipv4"},
		{"UUID", "12345678-" + "1234-4321-8123-123456789abc", "uuid"},
		{"UUID allowed", "00000000-0000-4000-8000-000000009999 00000000-0000-0000-0000-000000000000", ""},
		{"issue ref", "see #" + "123", "bare_issue_ref"},
		{"qualified issue ref", "owner/repo#" + "123 api#" + "123", ""},
		{"Markdown heading", "## Release #" + "123", ""},
		{"Markdown anchor", "[Section](guide.md#" + "123)", ""},
		{"GitHub token", "ghp_" + long, "api_token"},
		{"GitHub OAuth token", "gho_" + long, "api_token"},
		{"GitHub server token", "ghs_" + long, "api_token"},
		{"GitHub fine grained token", "github_pat_" + long, "api_token"},
		{"OpenAI token", "sk-" + long + "-", "api_token"},
		{"Anthropic token", "sk-ant-" + long, "api_token"},
		{"AWS token", "AKIA" + strings.Repeat("A1", 8), "api_token"},
		{"Slack token", "xoxb-" + long, "api_token"},
		{"Google token", "AIza" + strings.Repeat("Z7", 17) + "-", "api_token"},
		{"PEM header", "-----BEGIN " + "OPENSSH PRIVATE KEY-----", "api_token"},
		{"assigned token", `api_key = "` + long + `"`, "api_token"},
		{"legacy seat fixture ID", fixtureAssignment, ""},
		{"other credential ID assignment", `CredentialID: "` + long + `"`, "api_token"},
		{"fixture ID in token field", `token: "` + fixtureID + `"`, "api_token"},
		{"assigned token alongside fixture ID", fixtureAssignment + `, token: "` + long + `"`, "api_token"},
		{"short and example tokens", `ghp_short sk-short api_key = "example-sample-123456789" password = "short"`, ""},
		{"marked tailnet IP still blocks", "100.64." + "1.2 " + allowMarker, "tailnet_ip"},
		{"marked generic IPv4 is cleared", genericIP + " " + allowMarker, ""},
	} {
		t.Run(test.name, func(t *testing.T) {
			writeFixture(t, "sample.txt", "fixture\r\n"+test.line+"\r\n")
			result, err := Scan([]string{"sample.txt"}, Options{})
			if err != nil {
				t.Fatal(err)
			}
			want := []Hit{}
			if test.want != "" {
				blocking := test.want != "home_path" && test.want != "email" && test.want != "uuid" && test.want != "bare_issue_ref"
				want = append(want, Hit{Path: "sample.txt", Line: 2, Detector: test.want, Blocking: blocking})
			}
			if result.Files != 1 || !reflect.DeepEqual(result.Hits, want) {
				t.Fatalf("result = %+v, want one file and hits %v", result, want)
			}
		})
	}
}

func TestCredentialPathPunctuation(t *testing.T) {
	path := "/etc/" + "credentials.json"
	spacedPath := "/srv/team keys/" + "credentials.json"
	tests := []struct {
		name string
		line string
		want bool
	}{
		{"Markdown bold", "**" + path + "**", true},
		{"Markdown emphasis", "_" + path + "_", true},
		{"Markdown emphasis with underscore in filename", "_~/.ssh/" + "id_rsa_", true},
		{"question mark", "checked " + path + "?", true},
		{"parentheses", "(" + path + ")", true},
		{"period", path + ".", true},
		{"Go format string", `fmt.Errorf("` + path + `: %w", err)`, true},
		{"Go format string with spaces in path", `fmt.Errorf("` + spacedPath + `: %w", err)`, true},
		{"quoted path with colon in directory", `"/srv/team: keys/` + `credentials.json"`, true},
		{"quoted prose", `fmt.Errorf("` + path + ` is missing")`, true},
		{"longer extension", path + ".bak?", false},
		{"relative glob", "*/" + "credentials.json", false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := hasCredentialPath(test.line); got != test.want {
				t.Errorf("hasCredentialPath(%q) = %v, want %v", test.line, got, test.want)
			}
		})
	}
}

func TestCredentialPathInGoCommentsAndHTTPRoutes(t *testing.T) {
	tests := []struct {
		name string
		line string
		want bool
	}{
		{"compact comment", "//dec.Token()", false},
		{"spaced comment", "// dec.Token()", false},
		{"inline comment", "log.Print(err) //dec.Token()", false},
		{"rooted path in comment", "// check /etc/" + "token", true},
		{"POST route", `mux.HandleFunc("POST /oauth/` + `token", issueToken)`, false},
		{"GET route", "GET /v1/" + "token", false},
		{"rooted token file", "/etc/" + "token", true},
		{"credential filename in route", "GET /v1/" + "credentials.json", true},
		{"credential extension in route", "GET /v1/" + "saved.token", true},
		{"credential file after route", `check("GET /v1/` + `token", "/etc/` + `token")`, true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := hasCredentialPath(test.line); got != test.want {
				t.Errorf("hasCredentialPath(%q) = %v, want %v", test.line, got, test.want)
			}
		})
	}
}

func TestPrivatePatternsAndPaths(t *testing.T) {
	t.Chdir(t.TempDir())
	host := "example" + "host"
	writeFixture(t, "test-regexes.txt", "# Test patterns\r\n\r\n"+`\bexamplehost\b`+" # fixture\r\n"+"\r\n")

	dir := "fixtures"
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	writeFixture(t, filepath.Join(dir, host+".txt"), "ordinary\n")
	writeFixture(t, filepath.Join(dir, "sample.txt"), "ordinary\n"+host+"\n"+host+" "+allowMarker+"\n")
	writeFixture(t, filepath.Join(dir, "image.png"), "\xff"+host)

	result, err := Scan([]string{dir, filepath.Join(dir, "sample.txt")}, Options{PatternsFile: "test-regexes.txt"})
	if err != nil {
		t.Fatal(err)
	}
	if result.Files != 2 || len(result.Hits) != 3 {
		t.Fatalf("unexpected result: %+v", result)
	}
	pathHit := result.Hits[0]
	if pathHit.Line != 0 || pathHit.Detector != "pattern:3" || !pathHit.Blocking || !strings.HasPrefix(pathHit.Path, "<redacted-name-") ||
		strings.Contains(pathHit.Path, host) {
		t.Fatalf("unexpected path hit: %+v", pathHit)
	}
	if want := []Hit{
		{Path: "fixtures/sample.txt", Line: 2, Detector: "pattern:3", Blocking: true},
		{Path: "fixtures/sample.txt", Line: 3, Detector: "pattern:3", Blocking: true},
	}; !reflect.DeepEqual(result.Hits[1:], want) {
		t.Fatalf("hits = %+v, want %+v", result.Hits[1:], want)
	}
}

func TestGitBinaryAttributes(t *testing.T) {
	gitFixture(t)
	writeFixture(t, ".gitattributes", "*.raw binary\nforced.txt diff\n")
	writeFixture(t, "marked.raw", "\xff")
	writeFixture(t, "inferred.txt", "\x00\xff")
	writeFixture(t, "forced.txt", "\x00\xff")
	result, err := Scan([]string{"marked.raw", "inferred.txt"}, Options{})
	if err != nil || result.Files != 0 || len(result.Hits) != 0 {
		t.Fatalf("binary input: result %+v, error %v", result, err)
	}
	if _, err := Scan([]string{"forced.txt"}, Options{}); err == nil {
		t.Fatal("Git-forced text should fail UTF-8 validation")
	}
}

func TestAllowlist(t *testing.T) {
	gitFixture(t)
	writeFixture(t, ".hygiene-allow", "# Test rules\r\n\r\n"+
		"files/*.txt uuid # Ignore random identifiers here\r\n"+
		"**/nested/sample.txt ipv4\r\n"+
		"**/any.txt uuid\r\n")
	id := "12345678-" + "1234-4321-8123-123456789abc"
	address := "10.20." + "30.40"
	for _, dir := range []string{"files/nested", "nested"} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	writeFixture(t, "files/sample.txt", id+"\n"+address+"\n")
	writeFixture(t, "files/nested/sample.txt", id+"\n"+address+"\n")
	writeFixture(t, "nested/sample.txt", address+"\n")
	writeFixture(t, "any.txt", id+"\n")
	writeFixture(t, "files/any.txt", id+"\n")
	writeFixture(t, "files/"+id+".txt", id+"\n")
	result, err := Scan([]string{"files", "nested", "any.txt", ".hygiene-allow"}, Options{})
	want := []Hit{
		{Path: "files/nested/sample.txt", Line: 1, Detector: "uuid"},
		{Path: "files/sample.txt", Line: 2, Detector: "ipv4", Blocking: true},
	}
	if err != nil || result.Files != 7 || !reflect.DeepEqual(result.Hits, want) {
		t.Fatalf("scan result = %+v, error = %v, want hits %v", result, err, want)
	}

	t.Run("symlinked checkout", func(t *testing.T) {
		root, err := os.Getwd()
		if err != nil {
			t.Fatal(err)
		}
		alias := filepath.Join(t.TempDir(), "alias")
		if err := os.Symlink(root, alias); err != nil {
			t.Skip("symlinking a directory is unavailable")
		}
		result, err := Scan([]string{filepath.Join(alias, "any.txt")}, Options{})
		if err != nil || result.Files != 1 || len(result.Hits) != 0 {
			t.Fatalf("scan through alias = %+v, error = %v", result, err)
		}
	})

	t.Chdir("files")
	result, err = Scan([]string{"sample.txt"}, Options{})
	if want := []Hit{{Path: "sample.txt", Line: 2, Detector: "ipv4", Blocking: true}}; err != nil || !reflect.DeepEqual(result.Hits, want) {
		t.Fatalf("scan below root = %+v, error = %v, want hits %v", result, err, want)
	}
}

func TestInvalidAllowlist(t *testing.T) {
	gitFixture(t)
	writeFixture(t, "sample.txt", "ordinary\n")
	for _, rule := range []string{
		"*.txt pattern:1",
		"*.txt pattern:*",
		"*.txt",
		"[ uuid",
		"**/ uuid",
	} {
		writeFixture(t, ".hygiene-allow", "# Test rules\n"+rule+"\n")
		if _, err := Scan([]string{"sample.txt"}, Options{}); err == nil ||
			!strings.HasPrefix(err.Error(), ".hygiene-allow:2:") {
			t.Errorf("rule %q: expected an error on line 2, got %v", rule, err)
		}
	}
}

func gitFixture(t *testing.T) {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("Git is unavailable")
	}
	t.Chdir(t.TempDir())
	// Make a minimal worktree fixture without invoking a Git write command.
	for _, dir := range []string{".git/objects", ".git/refs/heads"} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	writeFixture(t, ".git/HEAD", "ref: refs/heads/main\n")
}

func writeFixture(t *testing.T, path, text string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestCredentialPathInAnyFileType(t *testing.T) {
	tokenFile := "--token" + "-file"
	secretOut := "--secret" + "-out"
	tests := []struct {
		name string
		text string
		want bool
	}{
		{"absolute", "/run/" + "secrets/token", true},
		{"drive backslash", `C:\Users\u\` + "saved.token", true},
		{"drive slash", "C:/Users/u/" + "saved.token", true},
		{"UNC", `\\host\share\` + "c.token", true},
		{"encoded slash", "%2Fetc%2F" + "credentials.json", true},
		{"encoded drive", "C%3a%5cUsers%5C" + "saved.Token", true},
		{"encoded UNC", "%5c%5Chost%5Cshare%5c" + "c.token", true},
		{"encoded tilde", "%7e%2F.ssh%2f" + "id_rsa", true},
		{"encoded HOME", "%24HOME%2f.ssh%2F" + "id_rsa", true},
		{"HOME", "$HOME/.ssh/" + "id_rsa", true},
		{"flag space", tokenFile + " /home/u/" + "x.token", true},
		{"flag equals", tokenFile + "=/home/u/" + "Saved.Token", true},
		{"flag with arbitrary filename", secretOut + "=/home/u/" + "output.bin", true},
		{"flag with quoted spaces", secretOut + "='/home/u/team keys/" + "output.bin'", true},
		{"flag with double-quoted spaces", secretOut + `="/home/u/team keys/` + `output.bin"`, true},
		{"quoted filename with spaces", `"/srv/team keys/` + "saved." + `token"`, true},
		{"sentence punctuation", "Read /etc/" + "credentials.json. Then exit.", true},
		{"tilde", "~/.ssh/" + "id_ed25519", true},
		{"MSYS", "/c/Users/Kent/.config/agent-bus/" + "bearers.json", true},
		{"secret segment", "/var/lib/" + "secrets", true},
		{"store family", "identity/credentials", false},
		{"bare store file", "bearers.json", false},
		{"bare token file", "x.token", false},
		{"dot relative", "./x.token", false},
		{"relative", "a/b/token", false},
		{"relative encoded", "a%2fb%2Ftoken", false},
		{"relative credentials file", "folder/credentials.json", false},
		{"drive relative", "C:saved.token", false},
		{"UNC missing share", `\\host.token`, false},
		{"config placeholder", "$XDG_CONFIG_HOME/agent-bus/bearers.json", false},
		{"state placeholder", "$XDG_STATE_HOME/agent-bus/bearers.json", false},
		{"braced placeholder", "${XDG_CONFIG_HOME}/agent-bus/bearers.json", false},
		{"home placeholder", "<home>/.ssh/id_ed25519", false},
		{"method call", "dec.Token()", false},
		{"relative flag argument", tokenFile + " ./x.token", false},
		{"placeholder flag argument", secretOut + "=$XDG_STATE_HOME/output.bin", false},
		{"empty flag argument", tokenFile + "=", false},
		{"non-final credential segment", "/run/" + "secrets/README.md", false},
		{"unlisted filename", "/srv/" + ".netrc", false},
		{"public key", "/srv/" + "id_rsa.pub", false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Chdir(t.TempDir())
			goText := "package fixture\nconst value = " + strconv.Quote(test.text) + "\n"
			jsonText := "{\"file\":" + strconv.Quote(test.text) + "}\n"
			writeFixture(t, "a.go", goText)
			writeFixture(t, "a.md", test.text+"\n")
			writeFixture(t, "a.jsonl", jsonText)

			result, err := Scan([]string{"a.go", "a.md", "a.jsonl"}, Options{})
			if err != nil {
				t.Fatal(err)
			}
			var matched []string
			for _, hit := range result.Hits {
				if hit.Detector == "credential_path" {
					matched = append(matched, hit.Path)
				}
			}
			var want []string
			if test.want {
				want = []string{"a.go", "a.jsonl", "a.md"}
			}
			if result.Files != 3 || !reflect.DeepEqual(matched, want) {
				t.Errorf("%q: scanned %d files, credential_path matched %v, want %v", test.text, result.Files, matched, want)
			}
		})
	}
}
