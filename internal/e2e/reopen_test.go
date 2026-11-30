package e2e

import (
	"bytes"
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
)

const (
	oiSessions     = 50
	oiMessages     = 5000
	oiObligations  = 500
	oiObservations = 100
)

type rehearsalStatus struct {
	Store struct {
		Generation uint64
		ReopenMS   int64 `json:"last_reopen_ms"`
	}
	Families []struct {
		Name    string
		Records int
	}
}

func (r *rehearsal) status(t *testing.T) rehearsalStatus {
	t.Helper()
	var data rehearsalStatus
	decodeData(t, runOK(t, r.operator, "read controller status", "controller", "status"), &data)
	return data
}

func (s rehearsalStatus) counts() map[string]int {
	counts := make(map[string]int, len(s.Families))
	for _, family := range s.Families {
		counts[family.Name] = family.Records
	}
	return counts
}

func assertOIPopulation(t *testing.T, status rehearsalStatus) {
	t.Helper()
	counts := status.counts()
	for name, want := range map[string]int{
		"membership/sessions":   oiSessions,
		"messaging/messages":    oiMessages,
		"messaging/obligations": oiObligations,
		"status/observations":   oiObservations,
	} {
		if counts[name] != want {
			t.Errorf("OI-56 %s count = %d, want %d", name, counts[name], want)
		}
	}
	if t.Failed() {
		t.FailNow()
	}
}

type rehearsalCredentials struct {
	Base     struct{ Agent, Bearer string }
	Sessions []struct {
		Ref     string `json:"conversation_ref"`
		Session string
		Bearer  string
	}
}

func (s rehearsalSession) credentials(t *testing.T) rehearsalCredentials {
	t.Helper()
	var data rehearsalCredentials
	if json.Unmarshal(readRehearsalFile(t, filepath.Join(s.home, "config", "agent-bus", "bearers.json")), &data) != nil ||
		data.Base.Agent == "" || data.Base.Bearer == "" {
		t.Fatal("could not load CLI-provisioned credentials")
	}
	return data
}

func (s rehearsalSession) sessionBearer(t *testing.T) string {
	t.Helper()
	for _, auth := range s.credentials(t).Sessions {
		if auth.Ref == s.ref && auth.Session == s.id && auth.Bearer != "" {
			return auth.Bearer
		}
	}
	t.Fatal("could not load the joined session credential")
	return ""
}

func (r *rehearsal) httpClient(t *testing.T) *http.Client {
	t.Helper()
	roots := x509.NewCertPool()
	if !roots.AppendCertsFromPEM(readRehearsalFile(t, r.trust)) {
		t.Fatal("could not load the controller's TLS trust root")
	}
	transport := &http.Transport{TLSClientConfig: &tls.Config{
		RootCAs: roots, ServerName: serverName, MinVersion: tls.VersionTLS12,
	}, MaxIdleConnsPerHost: 8}
	t.Cleanup(transport.CloseIdleConnections)
	return &http.Client{Transport: transport, Timeout: 15 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
}

func (r *rehearsal) request(ctx context.Context, client *http.Client, operation, bearer, key string,
	body []byte, wantStatus int,
) (envelope, error) {
	method := http.MethodGet
	if body != nil {
		method = http.MethodPost
	}
	route := strings.NewReplacer(".", "/", "_", "-").Replace(operation)
	req, err := http.NewRequestWithContext(ctx, method, "https://"+r.listen+"/v1/"+route, bytes.NewReader(body))
	if err != nil {
		return envelope{}, fmt.Errorf("%s could not construct the HTTP request", operation)
	}
	req.Host = strings.TrimPrefix(origin, "https://")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if bearer != "" {
		req.Header.Set("Authorization", "Bearer "+bearer)
	}
	if key != "" {
		req.Header.Set("Idempotency-Key", key)
	}
	resp, err := client.Do(req)
	if err != nil {
		return envelope{}, fmt.Errorf("%s HTTP request failed (%T)", operation, err)
	}
	defer resp.Body.Close()
	var reply envelope
	raw, err := io.ReadAll(http.MaxBytesReader(nil, resp.Body, 1<<20))
	if err != nil || json.Unmarshal(raw, &reply) != nil {
		return envelope{}, fmt.Errorf("%s returned invalid JSON (HTTP %d)", operation, resp.StatusCode)
	}
	if reply.SchemaVersion != 1 || reply.Operation != operation || reply.Status != "ok" ||
		reply.Code != contract.CodeOK || resp.StatusCode != wantStatus {
		return envelope{}, fmt.Errorf("%s expected HTTP %d and an ok envelope, got HTTP %d", operation, wantStatus, resp.StatusCode)
	}
	return reply, nil
}

func (r *rehearsal) readyGeneration(ctx context.Context, client *http.Client) (uint64, error) {
	reply, err := r.request(ctx, client, "health.ready", "", "", nil, http.StatusOK)
	if err != nil {
		return 0, err
	}
	var data struct {
		Store      string
		Generation uint64
	}
	if json.Unmarshal(reply.Data, &data) != nil || data.Store != "ready" || data.Generation == 0 {
		return 0, fmt.Errorf("health.ready did not report a ready store and generation")
	}
	return data.Generation, nil
}

func sendRequestBody(t *testing.T, sender, recipient, body string) []byte {
	t.Helper()
	return marshal(t, map[string]any{"schema_version": 1, "project": project, "session": sender,
		"kind": "question", "to": []string{recipient}, "body": body})
}

func (r *rehearsal) buildOIPopulation(t *testing.T, ctx context.Context) {
	t.Helper()
	client := r.httpClient(t)
	sessions := []rehearsalSession{r.lead, r.worker}
	key := r.issue(t, oiSessions-len(sessions))
	for len(sessions) < oiSessions {
		if ctx.Err() != nil {
			t.Fatal("OI-56 population budget expired while provisioning sessions")
		}
		sessions = append(sessions, r.join(t, key, "worker", newRef(t)))
	}
	bearers := make([]string, len(sessions))
	assignBodies, sendBodies := make([][]byte, oiSessions-1), make([][]byte, oiSessions-1)
	for i, session := range sessions {
		bearers[i] = session.sessionBearer(t)
		if i > 0 {
			assignBodies[i-1] = marshal(t, map[string]any{"schema_version": 1, "assignee": session.id,
				"subject": "Example assignment", "body": noteBody, "allow_not_wake_ready": true})
			sendBodies[i-1] = sendRequestBody(t, r.lead.id, session.id, noteBody)
		}
	}
	stamp := contract.FormatTime(time.Now())
	runPopulationWrites(t, ctx, oiObservations, func(ctx context.Context, i int) error {
		subject, value := "wake_readiness", "ready"
		if i%2 == 1 {
			subject, value = "wake_notification", "notified"
		}
		body, _ := json.Marshal(map[string]any{"schema_version": 1, "observation_id": fmt.Sprintf("o-%026d", i+1),
			"subject": subject, "value": value, "observed_at": stamp, "interval_seconds": 3600})
		_, err := r.request(ctx, client, "observation.report", bearers[i/2], "", body, http.StatusOK)
		return err
	})
	runPopulationWrites(t, ctx, oiObligations, func(ctx context.Context, i int) error {
		_, err := r.request(ctx, client, "work.assign", bearers[0], fmt.Sprintf("oi56-assignment-%06d", i),
			assignBodies[i%len(assignBodies)], http.StatusCreated)
		return err
	})
	// work.assign contributes one request message per obligation.
	runPopulationWrites(t, ctx, oiMessages-oiObligations, func(ctx context.Context, i int) error {
		_, err := r.request(ctx, client, "message.send", bearers[0], fmt.Sprintf("oi56-discussion-%06d", i),
			sendBodies[i%len(sendBodies)], http.StatusCreated)
		return err
	})
}

func runPopulationWrites(t *testing.T, parent context.Context, count int, write func(context.Context, int) error) {
	t.Helper()
	ctx, cancel := context.WithCancelCause(parent)
	defer cancel(nil)
	var wg sync.WaitGroup
	const concurrency = 8
	for offset := range concurrency {
		wg.Go(func() {
			for i := offset; i < count && ctx.Err() == nil; i += concurrency {
				if err := write(ctx, i); err != nil {
					cancel(err)
					return
				}
			}
		})
	}
	wg.Wait()
	if err := context.Cause(ctx); err != nil {
		t.Fatalf("population write phase (%d operations) did not complete: %v", count, err)
	}
}

func TestOI56StrictReopen(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("OI-56 specifies the full-population reopen and status timing rehearsal on Linux CI")
	}
	bin, moduleRoot := buildBinarySuffixed(t)
	ctx, cancel := context.WithTimeout(t.Context(), 4*time.Minute)
	defer cancel()
	r := setupRehearsal(t, bin, moduleRoot, oiSessions-1, 16)
	r.buildOIPopulation(t, ctx)
	assertOIPopulation(t, r.status(t))
	stopRehearsal(t, r.server)

	generation, readyTime := r.restart(t)
	start := time.Now()
	reply := runOK(t, r.operator, "time controller status", "controller", "status")
	statusTime := time.Since(start)
	var measured rehearsalStatus
	decodeData(t, reply, &measured)
	statusAfter := r.status(t)
	t.Logf("OI-56 population sessions=%d messages=%d obligations=%d observations=%d reopen_ms=%d status_ms=%d ready_ms=%d goos=%s goarch=%s cpus=%d",
		oiSessions, oiMessages, oiObligations, oiObservations, measured.Store.ReopenMS, statusTime.Milliseconds(), readyTime.Milliseconds(),
		runtime.GOOS, runtime.GOARCH, runtime.NumCPU())
	assertOIPopulation(t, measured)
	if generation != measured.Store.Generation || generation != statusAfter.Store.Generation {
		t.Errorf("controller status changed the generation (%d, %d, %d)", generation, measured.Store.Generation, statusAfter.Store.Generation)
	}
	if runtime.GOOS == "linux" && (measured.Store.ReopenMS >= 1000 || statusTime >= time.Second) {
		t.Errorf("Linux reopen and status must each take under 1 s (reopen %d ms, status %v)", measured.Store.ReopenMS, statusTime)
	}
	stopRehearsal(t, r.server)
}
