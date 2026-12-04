//go:build hostedintegration && (linux || darwin)

package hostedtransport

import (
	"context"
	"encoding/base64"
	"fmt"
	"log"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/hostedtransport/t3double"
)

func TestDiscoveryRefusals(t *testing.T) {
	for _, tc := range []struct {
		name, mode   string
		fallback, ok bool
		probes       int
	}{
		{"userdata", "", false, true, 1},
		{"hostname", "hostname", false, false, 0},
		{"non-loopback", "non-loopback", false, false, 0},
		{"https", "https", false, false, 0},
		{"redirect", "redirect", false, false, 1},
		{"stale-pid-with-dev-fallback", "stale", true, true, 1},
		{"failed-probe-with-dev-fallback", "unavailable", true, true, 2},
		{"group-writable-record", "group-writable-record", true, false, 0},
		{"group-writable-directory", "group-writable-directory", true, false, 0},
		{"nested-identity", "nested", false, false, 1},
		{"descriptor-deadline", "stall", false, false, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var f *t3double.Fixture
			f = t3double.New(func(stage string) t3double.Action {
				if stage == "descriptor" && f.Counts().Descriptor == 1 {
					return t3double.Action{Mode: tc.mode, Status: map[string]int{"unavailable": 503}[tc.mode], Body: map[string]string{"nested": `{"environment":{"environmentId":"fixture"}}`}[tc.mode]}
				}
				return t3double.Action{}
			})
			base := f.Base(t)
			path := filepath.Join(base, "userdata", "server-runtime.json")
			origin, pid := f.Origin(), os.Getpid()
			if replacement := map[string]string{"hostname": "http://" + strings.Repeat("x", 2), "non-loopback": "http://" + net.IPv4bcast.String(), "https": strings.Replace(origin, "http://", "https://", 1)}[tc.mode]; replacement != "" {
				origin = replacement
			} else if tc.mode == "stale" {
				pid = 1<<31 - 1
			}
			refusedOrigin := tc.mode == "hostname" || tc.mode == "non-loopback" || tc.mode == "https"
			data := fmt.Appendf(nil, `{"version":1,"pid":%d,"origin":%q}`, pid, origin)
			if refusedOrigin && loopbackOrigin(origin) != "" || os.WriteFile(path, data, 0600) != nil || tc.fallback && f.WriteRuntime(base, "dev") != nil {
				t.Fatal("fixture origin or runtime setup differs")
			}
			if tc.mode == "group-writable-record" && os.Chmod(path, 0620) != nil {
				t.Fatal("group-writable runtime setup failed")
			}
			if tc.mode == "group-writable-directory" && os.Chmod(filepath.Dir(path), 0720) != nil {
				t.Fatal("group-writable runtime directory setup failed")
			}
			e, err := Discover(t.Context(), base, "")
			if err != map[bool]error{false: DiscoveryRefused}[tc.ok] || (e.ID() == f.EnvironmentID()) != tc.ok || f.Counts() != (t3double.Counts{Descriptor: tc.probes}) {
				t.Fatal("discovery binding, refusal, or request counts differ")
			}
		})
	}
}

func TestRPCRefusals(t *testing.T) {
	for _, tc := range []struct {
		name, mode, body string
		status, configs  int
		want             error
	}{
		{"401", "", "", 401, 0, AuthRefused},
		{"426-no-retry", "", "", 426, 0, VersionUnsupported},
		{"malformed-reply", "", "{", 0, 1, RPCError{ResponseInvalid, false}},
		{"wrong-correlation", "wrong_id", "", 0, 1, RPCError{ResponseInvalid, false}},
		{"config-deadline", "stall", "", 0, 1, RPCError{TimedOut, false}},
		{"caller-deadline-late-reply", "late", "", 0, 1, RPCError{TimedOut, false}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := t3double.New(func(stage string) t3double.Action {
				if stage == "config" && tc.mode == "late" {
					time.Sleep(2 * time.Second)
				}
				return map[string]t3double.Action{"upgrade": {Status: tc.status}, "config": {Mode: tc.mode, Body: tc.body}}[stage]
			})
			e, c := pairFixture(t, f)
			ctx, cancel := context.WithTimeout(t.Context(), map[bool]time.Duration{true: time.Second, false: 2 * shortLimit}[tc.mode == "late"])
			defer cancel()
			id, err := e.SelectProvider(ctx, c, "codex", "codex-model")
			counts := f.Counts()
			if id != "" || err != tc.want || counts.Upgrade != 1 || counts.Protocol2 != 1 || counts.Config != tc.configs || counts.Launch != 0 || tc.mode == "stall" && ctx.Err() != nil {
				t.Fatal("RPC refusal, deadline, or request counts differ")
			}
		})
	}
}

func TestLaunchReplyValidation(t *testing.T) {
	const payload = `{"commandId":"example-command","threadId":"example-thread","projectId":"example-project","title":"Example","runtimeMode":"approval-required","interactionMode":"default","workspaceStrategy":{"type":"root"},"modelSelection":{"instanceId":"example-instance","model":"example-model"}}`
	const valid = `{"threadId":"example-thread","projection":{"thread":{"id":"example-thread"},"messages":[],"runs":[]},"resumed":false}`
	launchPayload := func(context.Context) ([]byte, error) { return []byte(payload), nil }
	check := func(t *testing.T, body string, want error) {
		t.Helper()
		f := t3double.New(func(stage string) t3double.Action {
			if stage == "launch-after-commit" {
				return t3double.Action{Body: `{"_tag":"Success","value":` + body + `}`}
			}
			return t3double.Action{}
		})
		e, c := pairFixture(t, f)
		if err := e.Launch(t.Context(), c, "example-thread", launchPayload); err != want || f.Counts().Launch != 1 {
			t.Fatalf("launch error = %v, want %v after one write", err, want)
		}
	}
	t.Run("valid", func(t *testing.T) { check(t, valid, nil) })
	invalid := RPCError{ResponseInvalid, true}
	for _, tc := range []struct{ name, old, replacement string }{
		{"top-level-id", `"threadId":"example-thread"`, `"threadId":"other-thread"`},
		{"projection-id", `"id":"example-thread"`, `"id":"other-thread"`},
		{"absent-resumed", `,"resumed":false`, ""},
		{"present-sequence", `"resumed":false`, `"resumed":false,"sequence":1`},
	} {
		t.Run(tc.name, func(t *testing.T) { check(t, strings.Replace(valid, tc.old, tc.replacement, 1), invalid) })
	}
	t.Run("null-arrays", func(t *testing.T) {
		check(t, strings.Replace(valid, `"messages":[]`, `"messages":null`, 1), invalid)
		check(t, strings.Replace(valid, `"runs":[]`, `"runs":null`, 1), invalid)
	})
}

func pairFixture(t *testing.T, f *t3double.Fixture) (Environment, Credential) {
	t.Helper()
	e, err := Discover(t.Context(), f.Base(t), "")
	c, exchange := e.Exchange(t.Context(), f.Code())
	if err != nil || e.ID() != f.EnvironmentID() || exchange != nil || c.EnvironmentID != e.ID() || c.Scopes() != [2]string{ReadGrant, OperateGrant} || f.Counts().Exchange != 1 {
		t.Fatal("fixture exchange failed")
	}
	return e, c
}

func TestCanaryChannels(t *testing.T) {
	channels := []string{"stdout", "stderr", "logs", "request-log", "errors", "result"}
	files, dir := make([]*os.File, len(channels)), t.TempDir()
	for i, ch := range channels {
		file, err := os.OpenFile(filepath.Join(dir, ch), os.O_CREATE|os.O_RDWR, 0600)
		if err != nil {
			t.Fatal("capture setup failed")
		}
		defer file.Close()
		files[i] = file
	}
	stdout, stderr, logger := os.Stdout, os.Stderr, log.Writer()
	defer func() { os.Stdout, os.Stderr = stdout, stderr; log.SetOutput(logger) }()
	os.Stdout, os.Stderr = files[0], files[1]
	log.SetOutput(files[2])
	var f *t3double.Fixture
	f = t3double.New(func(stage string) t3double.Action {
		if stage == "upgrade" && f.Counts().Upgrade == 3 {
			return t3double.Action{Status: 401, Body: f.Code() + f.Bearer()}
		}
		return t3double.Action{}
	})
	e, c := pairFixture(t, f)
	for _, tc := range []struct {
		provider, model, id string
		want                error
	}{{"claude_code", "claude-model", "claude-instance", nil}, {"codex", "codex-model", "codex-instance", nil}, {"codex", "codex-model", "", AuthRefused}} {
		id, err := e.SelectProvider(t.Context(), c, tc.provider, tc.model)
		_, errorCapture := fmt.Fprintln(files[4], err)
		_, resultCapture := fmt.Fprintf(files[5], "%v %#v %s\n", c, c, id)
		if id != tc.id || err != tc.want || errorCapture != nil || resultCapture != nil {
			t.Fatal("canary authentication control or capture differs")
		}
	}
	_, reused := e.Exchange(t.Context(), f.Code())
	_, requestCapture := fmt.Fprint(files[3], f.RequestLog())
	if _, err := fmt.Fprintln(files[4], reused); err != nil || requestCapture != nil || reused != AuthRefused || f.Counts().Exchange != 2 {
		t.Fatal("code reuse or capture differs")
	}
	canary := f.Bearer()
	plants := []string{"", canary, fmt.Sprintf(`\u%04x%s`, canary[0], canary[1:]), url.QueryEscape(canary), base64.StdEncoding.EncodeToString([]byte(canary))}
	for i, file := range files {
		for j, plant := range plants {
			if j > 0 && os.WriteFile(file.Name(), []byte(plant), 0600) != nil {
				t.Fatalf("capture plant failed for %s case %d", channels[i], j)
			}
			data, err := os.ReadFile(file.Name())
			if err != nil || f.CleanText(string(data)) != (j == 0) {
				t.Fatalf("capture check failed for %s case %d", channels[i], j)
			}
		}
	}
}
