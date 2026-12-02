package launcher

import "context"

const (
	ClaudeVersionFloor  = "1.0.0"
	ClaudeChannelMethod = "notifications/claude/channel"
)

type Provider interface {
	Name() string
	VersionFloor() string
	CheckVersion(program string) error
	ChannelMethod() string
}
type ClaudeCode struct{}
type Launch struct {
	ID, Program, Directory, Title string
	Args, Environment             []string
}
type Process struct{ ID string }
type Backend interface {
	Start(ctx context.Context, spec Launch) (Process, error)
	Probe(ctx context.Context, process Process) Observation
	Stop(ctx context.Context, process Process) error
}

var _ Provider = ClaudeCode{}
var _ Backend = Terminal{}
