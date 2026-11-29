package api

import (
	"context"
	"crypto/tls"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/storage"
)

type fixedClock time.Time

func (clock fixedClock) Now() time.Time { return time.Time(clock) }

func TestStartupTransaction(t *testing.T) {
	store := tempStore(t, nil, nil)
	before := generation(t, store)
	restart := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	var caught *storage.Tx
	catchUp := func(tx *storage.Tx, at time.Time) error {
		if !at.Equal(restart) || !tx.Now().Equal(restart) {
			t.Fatal("catch-up got the wrong restart instant")
		}
		caught = tx
		tx.SetNow(at.Add(-time.Minute))
		tx.Change(storage.Change{By: "rule", Name: "retirement"})
		return writeExample(tx, exampleKey)
	}
	floor := func(tx *storage.Tx, at time.Time) error {
		if tx != caught || !tx.Now().Equal(restart) || !at.Equal(restart) || tx.Generation() != before+1 {
			t.Fatal("floor did not follow catch-up in the same transaction at restart")
		}
		return nil
	}
	if err := startup(store, fixedClock(restart), catchUp, floor); err != nil {
		t.Fatal(err)
	}
	if generation(t, store) != before+1 {
		t.Fatal("startup did not commit")
	}
}

func TestRunMissingAndBusy(t *testing.T) {
	root := t.TempDir()
	ctx := context.Background()
	assertRootNotFound(t, root, Run(ctx, Config{Root: root}))
	writeEndpoint(t, root, endpointFixture)
	assertRootNotFound(t, root, Run(ctx, Config{Root: root}))
	store, err := storage.Create(root, storage.Meta{Hat: "example", BusOrigin: testOrigin}, Families(), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	err = Run(ctx, Config{Root: root})
	var refusal *contract.Refusal
	if !errors.As(err, &refusal) || refusal.Code != contract.CodeBusy || refusal.RetryAfter != 1 {
		t.Fatalf("second run: %v", err)
	}
}

func startServer(t *testing.T, handler http.Handler, certificate tls.Certificate) (*http.Server, string, testDialer, func()) {
	t.Helper()
	listener, dial := testListener(t)
	server := newServer(handler, certificate)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	var err error
	go func() {
		defer close(done)
		err = serve(ctx, server, listener, func(ctx context.Context) error {
			<-ctx.Done()
			return ctx.Err()
		})
	}()
	stop := func() {
		cancel()
		receive(t, done)
		if err != nil {
			t.Errorf("server shutdown: %v", err)
		}
	}
	t.Cleanup(stop)
	return server, listener.Addr().String(), dial, stop
}

func TestServeHealthAndCancelDuringHeldRead(t *testing.T) {
	reading := make(chan struct{})
	operation := pollOperation(time.Minute, func() []string {
		close(reading)
		return []string{}
	})
	store, app := fixture(t, operation)
	if err := startup(store, fixedClock(time.Now()),
		func(tx *storage.Tx, _ time.Time) error {
			tx.Change(storage.Change{By: "rule", Name: "retirement"})
			return writeExample(tx, exampleKey)
		},
		func(*storage.Tx, time.Time) error { return nil }); err != nil {
		t.Fatal(err)
	}
	_, address, dial, stop := startServer(t, testHandler(store, app), testCertificate(t))
	transport := &http.Transport{DialContext: dial, TLSClientConfig: &tls.Config{InsecureSkipVerify: true}}
	defer transport.CloseIdleConnections()
	client := &http.Client{Transport: transport, Timeout: 4 * time.Second}
	root := "https://" + address
	response, err := client.Get(root + "/v1/health/ready")
	if err != nil {
		t.Fatal(err)
	}
	body, err := io.ReadAll(response.Body)
	response.Body.Close()
	if err != nil || response.StatusCode != 200 || !strings.Contains(string(body), `"generation":2`) {
		t.Fatalf("ready after startup: %d, %s, %v", response.StatusCode, body, err)
	}
	req, err := http.NewRequest("GET", root+"/v1/message/read", nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Authorization", "Bearer example-session")
	finished := make(chan struct{})
	go func() {
		defer close(finished)
		response, err := client.Do(req)
		if err == nil {
			response.Body.Close()
		}
	}()
	receive(t, reading)
	stop()
	receive(t, finished)
}

func TestServeBusyEnvelope(t *testing.T) {
	operation := pollOperation(0, nil)
	refusal := contract.Refuse(contract.CodeBusy)
	refusal.RetryAfter = 1
	store, app := fixture(t, operation)
	app.Authenticator = &fakeAuthenticator{LookupFunc: func(*storage.Tx, op.BearerKind, string) (op.Principal, error) {
		return op.Principal{}, refusal
	}}
	w := respond(testHandler(store, app), request("GET", "/v1/message/read", "", "example-session"))
	assertRefusal(t, w, operation.Name, refusal)
	if w.Header().Get("Retry-After") != "1" {
		t.Fatal("missing Retry-After")
	}
}
