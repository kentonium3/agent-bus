//go:build hostedintegration && (linux || darwin)

package cli

import (
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
)

// InstallHostedCreate configures the existing tagged fixture workers.
func InstallHostedCreate(suiteRoot, base, cwd string, checkpoint func(string),
	acquire func(root, hat, origin string) (func() error, contract.Code),
	load func(root, hat, origin, environment string) (string, time.Time, contract.Code),
) {
	hostedAttachHook, hostedPreallow = nil, false
	installHostedCreate(suiteRoot, base, cwd, checkpoint, acquire, load, nativeHostedCreateInputs, true)
}
