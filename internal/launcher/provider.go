package launcher

import "github.com/kentonium3/agent-bus/internal/contract"

func ProviderFor(name string) (Provider, error) {
	if name == (ClaudeCode{}).Name() {
		return ClaudeCode{}, nil
	}
	return nil, contract.Refuse(contract.CodeUnsupported)
}
