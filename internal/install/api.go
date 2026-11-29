package install

import "github.com/kentonium3/agent-bus/internal/cli"

type ControllerConfig struct {
	Root, Hat, Origin, Listen, OperatorBearerFile string
}
type ClientConfig struct {
	Origin, Hat, Machine, TrustRootFile                      string
	Connect, WakeConfig, ProviderProgram, OperatorBearerFile string
}

var _ cli.Handler = Configure
