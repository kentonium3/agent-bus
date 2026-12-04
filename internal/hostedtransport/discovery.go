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
	"syscall"
	"time"
)

const maxMessage = 16 << 20
const probeLimit, shortLimit = 2500 * time.Millisecond, 5 * time.Second

type Environment struct{ id, origin string }

var directClient = &http.Client{
	Transport: &http.Transport{DisableKeepAlives: true, DisableCompression: true,
		DialContext: (&net.Dialer{Timeout: shortLimit}).DialContext},
	CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
}

func (e Environment) ID() string { return e.id }
func Discover(ctx context.Context, explicitBase, cwd string) (Environment, error) {
	base := discoveryBase(explicitBase, cwd)
	for _, variant := range []string{"userdata", "dev"} {
		var state struct {
			Version, PID int32
			Origin       string
		}
		if base == "" || json.Unmarshal(localFile(filepath.Join(base, variant, "server-runtime.json")), &state) != nil || state.Version != 1 || state.PID <= 0 {
			continue
		}
		if err := syscall.Kill(int(state.PID), 0); err != nil && err != syscall.EPERM {
			continue
		}
		e := Environment{origin: loopbackOrigin(state.Origin)}
		if e.origin != "" && e.bind(ctx) == nil {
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
func localFile(path string) []byte {
	f, err := os.OpenFile(path, os.O_RDONLY|syscall.O_NONBLOCK, 0)
	if err != nil {
		return nil
	}
	defer f.Close()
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

func (e Environment) Verify(ctx context.Context) error { return e.bind(ctx) }
