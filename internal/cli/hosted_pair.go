//go:build linux || darwin

package cli

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	t3 "github.com/kentonium3/agent-bus/internal/hostedtransport"
	"github.com/kentonium3/agent-bus/internal/platform"
)

func NativeHostedPair(
	publish func(string, string, string, func() (string, string, time.Time, contract.Code), func() (string, contract.Code)) contract.Code,
	get, setAndFlush uint,
) HostedPairHandler {
	return func(root string, models []string, stdin io.Reader) contract.Code {
		local, err := DefaultLocal()
		if err != nil {
			return contract.CodeUnsafeLocation
		}
		updates := make(map[string]string)
		for _, setting := range models {
			provider, model, _ := strings.Cut(setting, "=")
			if (provider != "claude_code" && provider != "codex") || strings.TrimSpace(model) == "" {
				return contract.CodeUsageInvalid
			}
			updates[provider] = model
		}
		if root != "" {
			cfg, err := local.ReadConfig()
			if err != nil {
				return err.(*contract.Refusal).Code
			}
			ctx := context.Background()
			env, err := t3.Discover(ctx, "", "")
			if err != nil {
				return contract.CodeCouldNotCheck
			}
			code := publish(root, cfg.Hat, cfg.Origin, func() (string, string, time.Time, contract.Code) {
				tty, _ := stdin.(*os.File)
				input, ok := ReadHostedTTY(ctx, tty, "T3 pairing code: ", get, setAndFlush)
				if !ok {
					return "", "", time.Time{}, contract.CodeInterrupted
				}
				credential, err := env.Exchange(ctx, input)
				if err != nil {
					return "", "", time.Time{}, contract.CodeRePairRequired
				}
				return env.ID(), credential.AccessToken(), credential.ExpiresAt, contract.CodeOK
			}, func() (string, contract.Code) {
				if env.Verify(ctx) != nil {
					return "", contract.CodeCouldNotCheck
				}
				return env.ID(), contract.CodeOK
			})
			if code != contract.CodeOK {
				return code
			}
		}
		if len(updates) == 0 {
			return contract.CodeOK
		}
		path := filepath.Join(local.configDir, hostedConfigFile)
		if ensureDirectory(local.configDir, "config") != nil {
			return contract.CodeUnsafeLocation
		}
		unlock, err := platform.Lock(path + ".lock")
		if err != nil {
			return contract.CodeUnsafeLocation
		}
		defer unlock()
		config := localHostedConfig{Models: make(map[string]string)}
		raw, err := platform.ReadOwnerFile(path)
		switch {
		case errors.Is(err, os.ErrNotExist):
		case err != nil:
			return contract.CodeUnsafeLocation
		case json.Unmarshal(raw, &config) != nil || config.Models == nil:
			return contract.CodeRecordCorrupt
		}
		maps.Copy(config.Models, updates)
		raw, _ = json.Marshal(config)
		if platform.WriteAtomicStrict(path, raw, 0600) != nil {
			return contract.CodeCouldNotCheck
		}
		return contract.CodeOK
	}
}
