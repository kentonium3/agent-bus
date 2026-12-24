//go:build hostedintegration && (linux || darwin)

package cli

import (
	"io"
	"net/http"
	"path/filepath"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
)

// Risk: the longest heartbeat a settings file allows, one hour, is read as
// "no renewal answered", so the keeper renews every 30 seconds for good.
func TestHostedMaintainKeepsHourHeartbeat(t *testing.T) {
	f := newHostedFixture(t, "codex", "fresh")
	f.expect(false, contract.CodeOK, hostedCreated)
	root := filepath.Dir(f.config.TrustRootFile)
	if err := platform.WriteAtomic(filepath.Join(root, "endpoint.json"), jsonValue(contract.EndpointFile{
		SchemaVersion: 1, Hat: f.config.Hat, Origin: f.config.Origin, Listen: "localhost:8443",
		TrustRoot: platform.ToContractPath(f.config.TrustRootFile), Certificate: platform.ToContractPath(filepath.Join(root, "server.crt")),
		PrivateKey: platform.ToContractPath(filepath.Join(root, "server.key")),
	}), 0600); err != nil {
		t.Fatal(err)
	}
	f.view["state"] = "ready"
	f.view["reservation"] = map[string]any{"launch_id": evidenceLaunch, "conversation_ref": wpConversation, "mode": "new",
		"dispatch": "confirmed", "join_deadline": contract.FormatTime(time.Now().Add(time.Minute)), "redeemed": true}
	renewals := 0
	f.agent = func(req *http.Request) (int, []byte) {
		if req.URL.Path != "/v1/seat/renew" {
			t.Fatalf("unexpected controller operation %s", req.URL.Path)
		}
		renewals++
		return 200, wpOK("seat.renew", map[string]any{
			"lease_deadline": contract.FormatTime(time.Now().Add(2 * time.Hour)), "heartbeat_seconds": 3600, "session": map[string]any{"id": wpSession}})
	}
	next, exit := f.maintainHosted(t.Context(), root, io.Discard, io.Discard, 30*time.Second)
	if exit != 0 || renewals != 1 || next != time.Hour {
		t.Fatalf("exit %d after %d renewals, next tick in %s, want one hour", exit, renewals, next)
	}
}
