package cli

import (
	"context"
	jsonv2 "encoding/json/v2"
	"path/filepath"
	"strings"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
)

// ProbeRootStatus uses a matching client credential or the suite's private bearer.
func ProbeRootStatus(ctx context.Context, root string) (format int, hat, origin string, err error) {
	format, _, hat, origin, err = probeRootStore(ctx, root)
	return format, hat, origin, err
}

// ProbeRootStamp is ProbeRootStatus with the store's generation.
func ProbeRootStamp(ctx context.Context, root string) (format int, generation uint64, hat, origin string, err error) {
	format, seen, hat, origin, err := probeRootStore(ctx, root)
	if err == nil && seen == nil {
		err = contract.Refuse(contract.CodeCredentialMissing)
	}
	if err != nil {
		return 0, 0, "", "", err
	}
	return format, *seen, hat, origin, nil
}

func probeRootStore(ctx context.Context, root string) (format int, generation *uint64, hat, origin string, err error) {
	failure := contract.Refuse(contract.CodeCredentialMissing)
	ep, err := readEndpoint(root)
	if err != nil {
		return 0, nil, "", "", failure
	}
	input := Request{Operation: "controller.status", Root: root}
	cmd, _ := commandFor(input.Operation)
	var reply Reply
	if local, err := DefaultLocal(); err == nil {
		client := NewClient(local, nil)
		if run, _, err := client.writeTarget(ctx, cmd, &root, "", nil); err == nil {
			reply, _ = callTarget(ctx, cmd, input, run.dst, run.bearer)
		}
	}
	if reply.Code != contract.CodeOK {
		raw, err := platform.ReadOwnerFile(filepath.Join(root, "operator.bearer"))
		bearer := strings.TrimSuffix(string(raw), "\n")
		if err != nil || !retryKey.Pattern.MatchString(bearer) {
			return 0, nil, "", "", failure
		}
		dst, err := connectTarget(Config{Origin: ep.Origin, Hat: ep.Hat, TrustRootFile: ep.TrustRootFile, ResponseTimeoutSeconds: 30}, ep, nil)
		if err != nil {
			return 0, nil, "", "", failure
		}
		reply, err = callTarget(ctx, cmd, input, dst, bearer)
		if err != nil {
			return 0, nil, "", "", failure
		}
	}
	// Matched by exact name: another member "Store" must not replace store.
	var data struct {
		Store struct {
			Format     int     `json:"format"`
			Generation *uint64 `json:"generation"`
		} `json:"store"`
	}
	if reply.Code != contract.CodeOK || reply.Scope == nil || reply.Scope.Origin != ep.Origin ||
		jsonv2.Unmarshal(reply.Data, &data) != nil || data.Store.Format < 1 {
		return 0, nil, "", "", failure
	}
	return data.Store.Format, data.Store.Generation, ep.Hat, ep.Origin, nil
}
