package install

import (
	"context"
	"encoding/json"
	"path/filepath"

	"github.com/kentonium3/agent-bus/internal/cli"
	"github.com/kentonium3/agent-bus/internal/contract"
)

var callLiveStatus = func(ctx context.Context, request cli.Request) (cli.Reply, error) {
	local, err := cli.DefaultLocal()
	if err != nil {
		return cli.Reply{}, err
	}
	return cli.NewClient(local, nil).Call(ctx, request)
}

func readLiveStamp(ctx context.Context, bus string) (storeStamp, error) {
	stamp, _, _, err := readLiveStatus(ctx, bus)
	return stamp, err
}

func readLiveStatus(ctx context.Context, bus string) (storeStamp, int, string, error) {
	reply, err := callLiveStatus(ctx, cli.Request{Operation: "controller.status", Root: bus})
	if err != nil || reply.Code != contract.CodeOK || reply.Scope == nil {
		return storeStamp{}, 0, "", installBusy("status_unreadable")
	}
	var ep endpoint
	var data struct {
		Store struct {
			Format       int
			Generation   *uint64
			BinaryFormat int `json:"binary_format"`
		}
		Server struct{ Version string }
	}
	raw, err := readOwnerFile(filepath.Join(bus, "endpoint.json"))
	if err != nil || decodeMachine(raw, endpointShape, &ep) != nil ||
		reply.Scope.Origin != ep.Origin || json.Unmarshal(reply.Data, &data) != nil ||
		data.Store.Format < 1 || data.Store.Generation == nil {
		return storeStamp{}, 0, "", installBusy("status_unreadable")
	}
	return storeStamp{data.Store.Format, *data.Store.Generation, ep.Hat, ep.Origin}, data.Store.BinaryFormat, data.Server.Version, nil
}

func installBusy(reason string) *contract.Refusal {
	refusal := contract.Refuse(contract.CodeBusy)
	refusal.RetryAfter = 1
	if reason != "" {
		refusal.WithData(map[string]string{"reason": reason})
	}
	return refusal
}
