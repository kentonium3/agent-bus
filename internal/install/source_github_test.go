package install

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
)

type releaseRoundTripper func(*http.Request) (*http.Response, error)

func (f releaseRoundTripper) RoundTrip(req *http.Request) (*http.Response, error) { return f(req) }

func githubReleaseTestClient(t *testing.T, server *httptest.Server) *http.Client {
	t.Helper()
	target, err := url.Parse(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	client := *server.Client()
	transport := client.Transport
	client.Transport = releaseRoundTripper(func(req *http.Request) (*http.Response, error) {
		if req.URL.Scheme != "https" {
			t.Errorf("unexpected request scheme: %s", req.URL.Scheme)
			return nil, errInsecureReleaseRedirect
		}
		if req.URL.Host == "github.com" {
			if !strings.HasPrefix(req.URL.Path, "/kentonium3/agent-bus/releases/download/v1.2.3/") {
				t.Errorf("release asset path = %s", req.URL.Path)
			}
			req = req.Clone(req.Context())
			req.URL.Host = target.Host
			req.Host = target.Host
		}
		if req.URL.Host != target.Host {
			t.Errorf("unexpected request target: %s", req.URL.Host)
			return nil, io.ErrUnexpectedEOF
		}
		return transport.RoundTrip(req)
	})
	return &client
}

func TestSourceGitHubTLSRedirects(t *testing.T) {
	raw := marshalReleaseFixture(t, releaseFixtureManifest([]byte("release bytes")))
	for _, tc := range []struct {
		name    string
		hops    int32
		status  int
		refusal contract.Code
	}{
		{name: "five HTTPS redirects", hops: 5, status: http.StatusOK},
		{name: "six HTTPS redirects", hops: 6, status: http.StatusOK, refusal: contract.CodeSourceUnreachable},
		{name: "in-plan-source-insecure-redirect", hops: 1, status: http.StatusOK, refusal: contract.CodeSourceUnreachable},
		{name: "non-200 response", status: http.StatusForbidden, refusal: contract.CodeSourceUnreachable},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var calls atomic.Int32
			server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
				if n := calls.Add(1); n <= tc.hops {
					location := "https://" + req.Host + "/redirect/" + strconv.Itoa(int(n))
					if tc.name == "in-plan-source-insecure-redirect" {
						location = "http://" + req.Host + "/downgrade"
					}
					http.Redirect(w, req, location, http.StatusFound)
					return
				}
				w.WriteHeader(tc.status)
				w.Write(raw)
			}))
			defer server.Close()
			_, err := loadRelease(t.Context(), "github:v1.2.3", releaseDigest(raw), githubReleaseTestClient(t, server))
			switch tc.name {
			case "in-plan-source-insecure-redirect":
				refusal := assertReleaseRefusal(t, err, tc.refusal)
				if data, ok := refusal.Data.(map[string]string); !ok || data["reason"] != "insecure_redirect" || calls.Load() != 1 {
					t.Fatalf("redirect result data = %v, requests = %d", refusal.Data, calls.Load())
				}
			case "six HTTPS redirects":
				assertReleaseRefusal(t, err, tc.refusal)
				if got := calls.Load(); got != 6 {
					t.Fatalf("requests = %d, want initial request plus five hops", got)
				}
			case "non-200 response":
				assertReleaseRefusal(t, err, tc.refusal)
			default:
				if err != nil || calls.Load() != 6 {
					t.Fatalf("allowed redirect: requests = %d, error = %v", calls.Load(), err)
				}
			}
		})
	}
}

func TestSourceGitHubDeadline(t *testing.T) {
	source := newGitHubReleaseSource("v1.2.3", nil)
	if left := time.Until(source.deadline); left > 5*time.Minute || left < 4*time.Minute {
		t.Fatalf("default deadline = %v", left)
	}
	release := make(chan struct{})
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.(http.Flusher).Flush()
		// Keep the response open until the client has checked the read error.
		select {
		case <-release:
		case <-time.After(30 * time.Second): // Safety timeout for the handler.
		}
	}))
	defer server.Close()
	defer close(release)
	source = newGitHubReleaseSource("v1.2.3", githubReleaseTestClient(t, server))
	source.deadline = time.Now().Add(time.Second)
	body, err := source.open(t.Context(), releaseManifestName)
	if err != nil {
		t.Fatal(err)
	}
	defer body.Close()
	if _, err := io.ReadAll(body); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("reading slow response: %v, want deadline exceeded", err)
	}
}

func TestSourceGitHubManifestLimit(t *testing.T) {
	raw := marshalReleaseFixture(t, releaseFixtureManifest([]byte("release bytes")))
	raw = append(raw, bytes.Repeat([]byte(" "), maxManifestSize-len(raw)+1)...)
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.(http.Flusher).Flush() // Stream without Content-Length.
		w.Write(raw)
	}))
	defer server.Close()
	_, err := loadRelease(t.Context(), "github:v1.2.3", releaseDigest(raw), githubReleaseTestClient(t, server))
	assertReleaseRefusal(t, err, contract.CodeReleaseInvalid)
}

func TestStageGitHubArtefact(t *testing.T) {
	binary := []byte("release bytes")
	manifest := releaseFixtureManifest(binary)
	raw := marshalReleaseFixture(t, manifest)
	for _, extra := range []bool{false, true} {
		name := "exact size"
		if extra {
			name = "extra bytes"
		}
		t.Run(name, func(t *testing.T) {
			const path = "/kentonium3/agent-bus/releases/download/v1.2.3/"
			server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
				switch req.URL.Path {
				case path + releaseManifestName:
					w.Write(raw)
				case path + manifest.Artefacts[0].File:
					w.(http.Flusher).Flush()
					w.Write(binary)
					if extra {
						w.Write([]byte("extra"))
					}
				default:
					http.NotFound(w, req)
				}
			}))
			defer server.Close()
			release, err := loadRelease(t.Context(), "github:v1.2.3", releaseDigest(raw), githubReleaseTestClient(t, server))
			if err != nil {
				t.Fatal(err)
			}
			final, err := stageRelease(t.Context(), t.TempDir(), stageTestOperation(t), release)
			if extra {
				assertReleaseRefusal(t, err, contract.CodeStagingFailed)
			} else if err != nil || !verifyStagedRelease(final, release) {
				t.Fatalf("stage GitHub release: %v", err)
			}
		})
	}
}
