package launcher

import (
	"context"

	"github.com/kentonium3/agent-bus/internal/contract"
)

func (ClaudeCode) Name() string                      { panic(contract.ErrNotBuilt) }
func (ClaudeCode) VersionFloor() string              { panic(contract.ErrNotBuilt) }
func (ClaudeCode) CheckVersion(program string) error { return contract.ErrNotBuilt }
func (ClaudeCode) ChannelMethod() string             { panic(contract.ErrNotBuilt) }
func ProviderFor(name string) (Provider, error)      { return nil, contract.ErrNotBuilt }
func (Terminal) Start(ctx context.Context, spec Launch) (Process, error) {
	return Process{}, contract.ErrNotBuilt
}
func (Terminal) Probe(ctx context.Context, process Process) (bool, error) {
	return false, contract.ErrNotBuilt
}
func (Terminal) Stop(ctx context.Context, process Process) error { return contract.ErrNotBuilt }
