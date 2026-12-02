package cli

import (
	"context"
	jsonv2 "encoding/json/v2"
	"errors"

	"github.com/kentonium3/agent-bus/internal/contract"
)

// Ready is a validated health.ready answer from the controller serving root.
type Ready struct {
	Generation uint64
	Origin     string
}

// RootReady reads the root's endpoint, verifies TLS with its trust root and
// origin hostname, and validates a health.ready reply obtained without a bearer.
func RootReady(ctx context.Context, root string) (Ready, error) {
	ep, err := readEndpoint(root)
	if err != nil {
		return Ready{}, errors.New("not ready: endpoint unavailable")
	}
	cfg := Config{Origin: ep.Origin, Hat: ep.Hat, TrustRootFile: ep.TrustRootFile, ResponseTimeoutSeconds: 2}
	dst, err := connectTarget(cfg, ep, nil)
	if err != nil {
		return Ready{}, errors.New("not ready: endpoint trust unavailable")
	}
	ctx, cancel := context.WithTimeout(ctx, dst.timeout)
	defer cancel()
	cmd, _ := commandFor("health.ready")
	reply, err := callTarget(ctx, cmd, Request{Operation: cmd.operation}, dst, "")
	if err != nil || reply.Code != contract.CodeOK || reply.Scope == nil || reply.Scope.Origin != ep.Origin {
		return Ready{}, errors.New("not ready: readiness check failed")
	}
	var data struct {
		Store      string `json:"store"`
		Generation uint64 `json:"generation"`
	}
	if err := jsonv2.Unmarshal(reply.Data, &data); err != nil || data.Store != "ready" {
		return Ready{}, errors.New("not ready: invalid readiness data")
	}
	return Ready{Generation: data.Generation, Origin: ep.Origin}, nil
}
