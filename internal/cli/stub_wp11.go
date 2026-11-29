package cli

import (
	"context"
	"io"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
)

func Main(args []string, stdin io.Reader, stdout, stderr io.Writer) int { panic(contract.ErrNotBuilt) }
func MainWithHandlers(args []string, stdin io.Reader, stdout, stderr io.Writer, handlers Handlers) int {
	panic(contract.ErrNotBuilt)
}
func NewLocal(configDir, stateDir string) *Local           { panic(contract.ErrNotBuilt) }
func DefaultLocal() (*Local, error)                        { return nil, contract.ErrNotBuilt }
func NewClient(local *Local, clock platform.Clock) *Client { panic(contract.ErrNotBuilt) }

func (c *Client) Call(ctx context.Context, request Request) (Reply, error) {
	return Reply{}, contract.ErrNotBuilt
}
func (l *Local) ReadConfig() (Config, error)                    { return Config{}, contract.ErrNotBuilt }
func (l *Local) WriteConfig(cfg Config, trustRoot []byte) error { return contract.ErrNotBuilt }

// ConfigFile returns the resolved path to client.json used by ReadConfig and
// WriteConfig. Install configure includes it in its result.
func (l *Local) ConfigFile() string { panic(contract.ErrNotBuilt) }

// CheckProvisioningLocations checks the config directory, client config,
// bearer store and lock for owner-only directory or regular-file access.
// Missing locations are permitted at preflight. This call writes nothing and
// is used before the provider-floor and tuple checks.
func (l *Local) CheckProvisioningLocations() error {
	return contract.ErrNotBuilt
}
func (l *Local) ReadConversation(conversation string) (Conversation, error) {
	return Conversation{}, contract.ErrNotBuilt
}

// CheckProvisioning validates the tuple against the existing bearer store.
// InstallOperator repeats that check under the locked update.
func (l *Local) CheckProvisioning(tuple ProvisioningTuple) error {
	return contract.ErrNotBuilt
}
