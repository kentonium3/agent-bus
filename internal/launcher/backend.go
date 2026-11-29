package launcher

import (
	"context"

	"github.com/kentonium3/agent-bus/internal/contract"
)

func (Terminal) Start(context.Context, Launch) (Process, error) {
	return Process{}, contract.Refuse(contract.CodeUnsupported)
}

func (Terminal) Probe(context.Context, Process) (bool, error) {
	return false, contract.Refuse(contract.CodeUnsupported)
}

func (Terminal) Stop(context.Context, Process) error {
	return contract.Refuse(contract.CodeUnsupported)
}
