//go:build hostedintegration && (linux || darwin)

package hostedtransport

import (
	"context"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"

	"golang.org/x/sys/unix"
)

const maxMessage = 16 << 20
const probeLimit, shortLimit = 2500 * time.Millisecond, 5 * time.Second

type Environment struct {
	id, origin string
	binding    *OriginBinding
}

// OriginBinding retains the first origin for each environment in one hook installation.
type OriginBinding struct{ origins sync.Map }

func (e Environment) originMatches() bool {
	if e.binding == nil {
		return true
	}
	origin, _ := e.binding.origins.LoadOrStore(e.id, e.origin)
	return origin == e.origin
}

var directClient = &http.Client{
	Transport: &http.Transport{DisableKeepAlives: true, DisableCompression: true,
		DialContext: (&net.Dialer{Timeout: shortLimit}).DialContext},
	CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
}

func (e Environment) ID() string { return e.id }
func Discover(ctx context.Context, explicitBase, cwd string) (Environment, error) {
	return (*OriginBinding)(nil).Discover(ctx, explicitBase, cwd)
}

func (b *OriginBinding) Discover(ctx context.Context, explicitBase, cwd string) (Environment, error) {
	base := discoveryBase(explicitBase, cwd)
	if base == "" {
		return Environment{}, DiscoveryRefused
	}
	for _, variant := range []string{"userdata", "dev"} {
		data, err := readRuntime(filepath.Join(base, variant))
		if os.IsNotExist(err) {
			continue
		}
		if err != nil || data == nil {
			return Environment{}, DiscoveryRefused
		}
		var state struct {
			Version, PID int32
			Origin       string
		}
		if json.Unmarshal(data, &state) != nil || state.Version != 1 || state.PID <= 0 {
			continue
		}
		if err := syscall.Kill(int(state.PID), 0); err != nil && err != syscall.EPERM {
			continue
		}
		e := Environment{origin: loopbackOrigin(state.Origin), binding: b}
		if e.origin != "" && e.bind(ctx) == nil {
			if !e.originMatches() {
				return Environment{}, EnvironmentChanged
			}
			return e, nil
		}
	}
	return Environment{}, DiscoveryRefused
}
func discoveryBase(explicit, cwd string) string {
	if explicit != "" {
		return explicit
	}
	dir, _ := filepath.Abs(cwd)
	for remaining := len(dir) + 1; remaining > 0; remaining, dir = remaining-1, filepath.Dir(dir) {
		marker := filepath.Join(dir, ".git")
		if _, err := os.Lstat(marker); err == nil {
			target, ok := strings.CutPrefix(strings.TrimSpace(string(localFile(marker))), "gitdir:")
			gitdir := filepath.Clean(strings.ReplaceAll(strings.TrimSpace(target), "\\", "/"))
			if ok && filepath.Base(filepath.Dir(gitdir)) == "worktrees" {
				return filepath.Join(dir, ".t3")
			}
			break
		} else if !os.IsNotExist(err) {
			return ""
		}
	}
	if base := os.Getenv("T3CODE_HOME"); base != "" {
		return base
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, ".t3")
}
func readRuntime(dir string) ([]byte, error) {
	before, err := os.Lstat(dir)
	if err != nil {
		return nil, err
	}
	parent, err := os.OpenFile(dir, os.O_RDONLY|syscall.O_DIRECTORY|syscall.O_NOFOLLOW, 0)
	if err != nil {
		return nil, DiscoveryRefused
	}
	defer parent.Close()
	info, err := parent.Stat()
	uid := uint32(os.Getuid())
	if err != nil || !os.SameFile(before, info) || info.Mode().Perm()&0022 != 0 || info.Sys().(*syscall.Stat_t).Uid != uid {
		return nil, DiscoveryRefused
	}
	const record = "server-runtime.json"
	fd, err := unix.Openat(int(parent.Fd()), record, unix.O_RDONLY|unix.O_NOFOLLOW|unix.O_NONBLOCK|unix.O_CLOEXEC, 0)
	if err != nil {
		return nil, err
	}
	f := os.NewFile(uintptr(fd), record)
	defer f.Close()
	info, err = f.Stat()
	if err != nil || !info.Mode().IsRegular() || info.Mode().Perm()&0022 != 0 || info.Sys().(*syscall.Stat_t).Uid != uid {
		return nil, DiscoveryRefused
	}
	return readLocalFile(f), nil
}
func localFile(path string) []byte {
	f, err := os.OpenFile(path, os.O_RDONLY|syscall.O_NONBLOCK, 0)
	if err != nil {
		return nil
	}
	defer f.Close()
	return readLocalFile(f)
}
func readLocalFile(f *os.File) []byte {
	b, err := io.ReadAll(io.LimitReader(f, maxMessage+1))
	if err != nil || len(b) > maxMessage {
		return nil
	}
	return b
}
func loopbackOrigin(origin string) string {
	u, err := url.Parse(origin)
	if err != nil || u.Scheme != "http" || u.User != nil || u.ForceQuery || u.RawQuery != "" ||
		(u.EscapedPath() != "" && u.EscapedPath() != "/") || strings.Contains(origin, "#") || !net.ParseIP(u.Hostname()).IsLoopback() {
		return ""
	}
	return "http://" + u.Host
}
func (e *Environment) bind(ctx context.Context) error {
	var descriptor struct{ EnvironmentID string }
	if err := e.readJSON(ctx, http.MethodGet, "/.well-known/t3/environment", nil, probeLimit, &descriptor); err != nil {
		return err
	}
	if strings.TrimSpace(descriptor.EnvironmentID) == "" {
		return ResponseInvalid
	}
	if e.id == "" || e.id == descriptor.EnvironmentID {
		e.id = descriptor.EnvironmentID
		return nil
	}
	return EnvironmentChanged
}

func (e Environment) Verify(ctx context.Context) error {
	if !e.originMatches() {
		return EnvironmentChanged
	}
	return e.bind(ctx)
}
