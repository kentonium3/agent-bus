package install

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/kentonium3/agent-bus/internal/cli"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
)

func useLiveReply(t *testing.T, bus string, stamp storeStamp) {
	t.Helper()
	setLiveReply(t, bus, cli.Reply{
		Code: contract.CodeOK, Scope: &contract.Scope{Origin: stamp.BusOrigin},
		Data: liveStoreData(t, stamp),
	}, nil)
}

func liveStoreData(t *testing.T, stamp storeStamp) json.RawMessage {
	t.Helper()
	raw, err := json.Marshal(map[string]storeStamp{"store": stamp})
	maintenanceOK(t, err)
	return raw
}

func setLiveReply(t *testing.T, bus string, reply cli.Reply, err error) {
	t.Helper()
	prior := callLiveStatus
	callLiveStatus = func(_ context.Context, request cli.Request) (cli.Reply, error) {
		if request.Operation != "controller.status" || request.Root != bus {
			t.Error("status call did not target the bus")
		}
		return reply, err
	}
	t.Cleanup(func() { callLiveStatus = prior })
}

func TestReadLiveStamp(t *testing.T) {
	bus := applyStore(t, 3)
	stamp := stampOf(readApplyEvidence(t, bus))
	raw, err := marshalEndpoint(endpoint{
		SchemaVersion: 1, Hat: stamp.Hat, Origin: stamp.BusOrigin, Listen: "localhost:1",
		TrustRoot: filepath.Join(bus, "trust.crt"), Certificate: filepath.Join(bus, "server.crt"),
		PrivateKey: filepath.Join(bus, "server.key"),
	})
	maintenanceOK(t, err)
	maintenanceOK(t, platform.WriteAtomic(filepath.Join(bus, "endpoint.json"), raw, 0600))
	for _, tc := range []struct {
		name  string
		reply cli.Reply
		err   error
	}{
		{"ok", cli.Reply{Code: contract.CodeOK, Scope: &contract.Scope{Origin: stamp.BusOrigin}, Data: liveStoreData(t, stamp)}, nil},
		{"wrong origin", cli.Reply{Code: contract.CodeOK, Scope: &contract.Scope{Origin: "https://other.example.test"}, Data: liveStoreData(t, stamp)}, nil},
		{"missing credential", cli.Reply{Code: contract.CodeCredentialMissing}, nil},
		{"transport failure", cli.Reply{}, os.ErrDeadlineExceeded},
	} {
		t.Run(tc.name, func(t *testing.T) {
			setLiveReply(t, bus, tc.reply, tc.err)
			got, _, _, err := readLiveStatus(t.Context(), bus)
			if tc.name == "ok" {
				maintenanceOK(t, err)
				if got != stamp {
					t.Fatal("status did not provide the store stamp")
				}
				return
			}
			refusal := assertReleaseRefusal(t, err, contract.CodeBusy)
			if refusal.RetryAfter != 1 || refusal.Data.(map[string]string)["reason"] != "status_unreadable" {
				t.Fatal("unreadable status did not give a retryable refusal")
			}
		})
	}
}
