package install

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/url"
	"time"
)

const (
	githubReleaseBase = "https://github.com/kentonium3/agent-bus/releases/download/"
	releaseTimeout    = 5 * time.Minute
)

var errInsecureReleaseRedirect = errors.New("insecure release redirect")

type githubReleaseSource struct {
	tag      string
	client   http.Client
	deadline time.Time
}

func newGitHubReleaseSource(tag string, client *http.Client) *githubReleaseSource {
	source := &githubReleaseSource{tag: tag, deadline: time.Now().Add(releaseTimeout)}
	if client != nil {
		source.client = *client
	}
	check := source.client.CheckRedirect
	source.client.CheckRedirect = func(req *http.Request, via []*http.Request) error {
		if req.URL.Scheme != "https" {
			return errInsecureReleaseRedirect
		}
		if len(via) > 5 {
			return errors.New("too many release redirects")
		}
		if check != nil {
			if err := check(req, via); err != nil {
				return err
			}
			if req.URL.Scheme != "https" {
				return errInsecureReleaseRedirect
			}
		}
		return nil
	}
	return source
}

func (s *githubReleaseSource) open(ctx context.Context, name string) (io.ReadCloser, error) {
	ctx, cancel := context.WithDeadline(ctx, s.deadline)
	asset := githubReleaseBase + url.PathEscape(s.tag) + "/" + url.PathEscape(name)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, asset, nil)
	if err != nil {
		cancel()
		return nil, sourceUnreachable(err)
	}
	resp, err := s.client.Do(req)
	if err != nil {
		cancel()
		return nil, sourceUnreachable(err)
	}
	if resp.StatusCode != http.StatusOK {
		resp.Body.Close()
		cancel()
		return nil, sourceUnreachable(nil)
	}
	return &releaseResponseBody{resp.Body, cancel}, nil
}

type releaseResponseBody struct {
	io.ReadCloser
	cancel context.CancelFunc
}

func (b *releaseResponseBody) Close() error {
	defer b.cancel()
	return b.ReadCloser.Close()
}
