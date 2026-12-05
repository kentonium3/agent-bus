package e2e

import (
	"bytes"
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptrace"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
)

const (
	oiSessions     = 50
	oiMessages     = 5000
	oiObligations  = 500
	oiObservations = 100

	oiPopulationConcurrency = 8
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
	// The 15 s timeout is per request, including time queued on the store writer lock (#149).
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
	const (
		connectionNew = iota + 1
		connectionReused
	)
	var connection atomic.Uint32
	req = req.WithContext(httptrace.WithClientTrace(req.Context(), &httptrace.ClientTrace{
		GotConn: func(info httptrace.GotConnInfo) {
			if info.Reused {
				connection.Store(connectionReused)
			} else {
				connection.Store(connectionNew)
			}
		},
	}))
	start := time.Now()
	timing := func() string {
		reuse := "unassigned"
		switch connection.Load() {
		case connectionNew:
			reuse = "new"
		case connectionReused:
			reuse = "reused"
		}
		return fmt.Sprintf("duration=%s connection=%s", time.Since(start), reuse)
	}
	resp, err := client.Do(req)
	if err != nil {
		return envelope{}, fmt.Errorf("%s HTTP request failed (%s %s)", operation, sanitizedRehearsalHTTPError(err), timing())
	}
	defer resp.Body.Close()
	var reply envelope
	raw, err := io.ReadAll(http.MaxBytesReader(nil, resp.Body, 1<<20))
	if err != nil {
		return envelope{}, fmt.Errorf("%s could not read the response (HTTP %d %s %s)",
			operation, resp.StatusCode, sanitizedRehearsalHTTPError(err), timing())
	}
	if err := json.Unmarshal(raw, &reply); err != nil {
		return envelope{}, fmt.Errorf("%s returned invalid JSON (HTTP %d %s %s)",
			operation, resp.StatusCode, sanitizedRehearsalHTTPError(err), timing())
	}
	if reply.SchemaVersion != 1 || reply.Operation != operation || reply.Status != "ok" ||
		reply.Code != contract.CodeOK || resp.StatusCode != wantStatus {
		return envelope{}, fmt.Errorf("%s expected HTTP %d and an ok envelope, got HTTP %d (%s)",
			operation, wantStatus, resp.StatusCode, timing())
	}
	return reply, nil
}

func sanitizedRehearsalHTTPError(err error) string {
	// The error text can contain the URL, socket addresses, or response data.
	inner := err
	for next := errors.Unwrap(inner); next != nil; next = errors.Unwrap(inner) {
		inner = next
	}
	class := fmt.Sprintf("%T", inner)
	var networkError net.Error
	switch {
	case errors.Is(err, context.Canceled):
		class = "canceled"
	case errors.Is(err, context.DeadlineExceeded), errors.As(err, &networkError) && networkError.Timeout():
		class = "timeout"
	case errors.Is(err, io.EOF):
		class = "EOF"
	case errors.Is(err, io.ErrUnexpectedEOF):
		class = "unexpected_EOF"
	}
	var errno syscall.Errno
	if errors.As(err, &errno) {
		return fmt.Sprintf("inner_error=%s errno=%d", class, errno)
	}
	return fmt.Sprintf("inner_error=%s errno=none", class)
}

type rehearsalRoundTripper func(*http.Request) (*http.Response, error)

func (send rehearsalRoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	return send(req)
}

func TestRehearsalRequestSanitizesTransportFailure(t *testing.T) {
	const sensitive = "private-endpoint"
	r := rehearsal{listen: sensitive}
	client := &http.Client{Transport: rehearsalRoundTripper(func(req *http.Request) (*http.Response, error) {
		if trace := httptrace.ContextClientTrace(req.Context()); trace != nil {
			trace.GotConn(httptrace.GotConnInfo{Reused: true})
		}
		return nil, &net.OpError{Op: sensitive, Err: &os.SyscallError{Syscall: sensitive, Err: syscall.ECONNRESET}}
	})}
	_, err := r.request(t.Context(), client, "message.send", "", "", []byte("{}"), http.StatusCreated)
	if err == nil {
		t.Fatal("expected the injected transport failure")
	}
	diagnostic := err.Error()
	if strings.Contains(diagnostic, sensitive) {
		t.Fatal("transport diagnostic exposed request or socket details")
	}
	for _, want := range []string{
		"inner_error=syscall.Errno", fmt.Sprintf("errno=%d", syscall.ECONNRESET), "duration=", "connection=reused",
	} {
		if !strings.Contains(diagnostic, want) {
			t.Errorf("transport diagnostic %q is missing %q", diagnostic, want)
		}
	}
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
	r.runPopulationWrites(t, ctx, oiObservations, oiPopulationConcurrency, func(ctx context.Context, i int) error {
		subject, value := "wake_readiness", "ready"
		if i%2 == 1 {
			subject, value = "wake_notification", "notified"
		}
		body, _ := json.Marshal(map[string]any{"schema_version": 1, "observation_id": fmt.Sprintf("o-%026d", i+1),
			"subject": subject, "value": value, "observed_at": stamp, "interval_seconds": 3600})
		_, err := r.request(ctx, client, "observation.report", bearers[i/2], "", body, http.StatusOK)
		return err
	})
	r.runPopulationWrites(t, ctx, oiObligations, oiPopulationConcurrency, func(ctx context.Context, i int) error {
		_, err := r.request(ctx, client, "work.assign", bearers[0], fmt.Sprintf("oi56-assignment-%06d", i),
			assignBodies[i%len(assignBodies)], http.StatusCreated)
		return err
	})
	// work.assign contributes one request message per obligation.
	r.runPopulationWrites(t, ctx, oiMessages-oiObligations, oiPopulationConcurrency, func(ctx context.Context, i int) error {
		_, err := r.request(ctx, client, "message.send", bearers[0], fmt.Sprintf("oi56-discussion-%06d", i),
			sendBodies[i%len(sendBodies)], http.StatusCreated)
		return err
	})
}

func (r *rehearsal) runPopulationWrites(t *testing.T, parent context.Context, count int, concurrency int, write func(context.Context, int) error) {
	t.Helper()
	if concurrency < 1 {
		t.Fatalf("population write concurrency must be at least 1, got %d", concurrency)
	}
	ctx, cancel := context.WithCancelCause(parent)
	defer cancel(nil)
	phaseStart := time.Now()
	var wg sync.WaitGroup
	var statsMu sync.Mutex
	var inFlight, completed int
	var failureStats string
	for offset := range concurrency {
		wg.Go(func() {
			for i := offset; i < count && ctx.Err() == nil; i += concurrency {
				statsMu.Lock()
				startOffset := time.Since(phaseStart)
				inFlight++
				atStart := inFlight
				statsMu.Unlock()
				err := write(ctx, i)
				statsMu.Lock()
				if err != nil && failureStats == "" {
					failureStats = fmt.Sprintf(" (start_offset=%s in_flight_at_start=%d in_flight_at_failure=%d completed_at_failure=%d)",
						startOffset, atStart, inFlight, completed)
				}
				inFlight--
				if err != nil {
					cancel(err)
					statsMu.Unlock()
					return
				}
				completed++
				statsMu.Unlock()
			}
		})
	}
	wg.Wait()
	if err := context.Cause(ctx); err != nil {
		status := "exit not observed"
		select {
		case <-r.server.done:
			status = r.server.cmd.ProcessState.String()
		default:
		}
		t.Fatalf("population write phase failed (completed=%d/%d controller_status=%q): %v%s", completed, count, status, err, failureStats)
	}
}

func TestOI56StrictReopen(t *testing.T) {
	if runtime.GOOS != "linux" {
		// The 8-way population would hit #149 on Windows if this skip were relaxed.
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
