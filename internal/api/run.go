package api

import (
	"cmp"
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/kentonium3/agent-bus/internal/adminsettings"
	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/membership"
	"github.com/kentonium3/agent-bus/internal/messaging"
	"github.com/kentonium3/agent-bus/internal/platform"
	"github.com/kentonium3/agent-bus/internal/storage"
	"github.com/kentonium3/agent-bus/internal/storage/migrate"
)

type Config struct {
	Root          string
	Listen        string
	Clock         platform.Clock
	PollClock     func(*http.Request) platform.PollClock
	RunSweeper    func(context.Context, func(time.Time) error) error
	ProviderProof messaging.ProviderProof
	// Hosted and HostedStatus are supplied at the binary boundary (slice 4c).
	Hosted       *HostedAdmission
	HostedStatus func(root, hat, origin string) (setting, source, health string)
	// settings is the admin settings value Run loaded. It is set once, before
	// wire, and nothing changes it afterwards: a restart applies an edit.
	settings *adminsettings.Settings

	catchUpConfig // empty without the build tag contractclock
}

func (cfg Config) clock() platform.Clock {
	return cmp.Or(cfg.Clock, platform.Clock(platform.SystemClock{}))
}

// Run opens the controller store, applies startup rules, and serves HTTPS until
// cancellation.
func Run(ctx context.Context, cfg Config) (err error) {
	if cfg.Root == "" {
		return contract.Refuse(contract.CodeUsageInvalid)
	}
	if err := migrate.Validate(); err != nil {
		return err
	}
	root, err := platform.OpenOwnerRoot(cfg.Root)
	if errors.Is(err, fs.ErrNotExist) {
		return rootNotFound(cfg.Root)
	}
	if err != nil {
		return errors.New("cannot open owner-only controller root")
	}
	defer root.Close()
	ep, err := readEndpoint(root.Name())
	var refusal *contract.Refusal
	if errors.As(err, &refusal) && refusal.Code == contract.CodeRootNotFound {
		return rootNotFound(cfg.Root)
	}
	if err != nil {
		return err
	}
	clock := cfg.clock()
	// The service log opens before the store, so a refused start reaches it.
	// Nothing else is captured where a service manager runs the controller.
	var logWriter io.Writer = os.Stderr
	if exe, err := os.Executable(); err == nil {
		var closeLog func() error
		logWriter, closeLog = platform.ServiceLog(exe, os.Stderr, root.Name())
		defer closeLog()
	}
	logger := serverLogger(logWriter, clock)
	store, err := storage.Open(root.Name(), Families(), storage.Options{OpenFile: platform.VerifiedDatabase(root)})
	if errors.Is(err, fs.ErrNotExist) {
		return rootNotFound(cfg.Root)
	}
	if err != nil {
		var format *storage.FormatError
		var pending *storage.RestorePending
		if errors.As(err, &pending) {
			// An unfinished restore comes before the format and the settings.
			err = adminsettings.RestorePending(pending.Record, cfg.Root)
		} else if errors.As(err, &format) {
			err = formatRefused(format.Version, cfg.Root)
		} else if errors.Is(err, storage.ErrNotAStore) {
			// A store cut short. The snapshot to restore is the admin's choice.
			err = contract.Refuse(contract.CodeRecordCorrupt).WithData(map[string]any{"role": "store"}).WithCommand("agent-bus controller restore --help")
		}
		return startRefused(logger, err)
	}
	defer store.Close()
	// The store's format is settled first; then the settings file is required.
	if cfg.settings, err = adminsettings.Require(root.Name(), ep.Hat, cfg.Root); err != nil {
		return startRefused(logger, err)
	}
	logger.Log("info", "api", "start", platform.Fields{})
	certificate, err := controllerCertificate(ep)
	if err != nil {
		return errors.New("cannot load server TLS key pair")
	}
	app := wire(store, store.Owner("membership"), clock, ep.Origin, ep.Hat, logger, root.Name(), cfg)
	logger.SetOperations(logOperations(app.Ops))
	if err := app.start(store, clock); err != nil {
		return err
	}
	var runID string
	defer func() {
		err = errors.Join(err, app.Status.WriteCarry())
		if err == nil && runID != "" {
			err = accessRunFile(root, runRecordName, true, nil)
		}
		logger.Log("info", "api", "shutdown", platform.Fields{})
	}()
	if ctx.Err() != nil {
		return nil
	}

	server := newServer(cfg.controllerHandler(store, ep.Origin, app), certificate)
	server.Handler = cfg.withCatchUp(server.Handler, store)
	listener, err := net.Listen("tcp", cmp.Or(cfg.Listen, ep.Listen))
	if err != nil {
		return errors.New("cannot listen for HTTPS")
	}
	defer listener.Close()
	if runID, err = publishRunRecord(root, clock); err != nil {
		return err
	}
	logger.Log("info", "api", "ready", platform.Fields{})
	sweep := app.Sweeper.Run
	if cfg.RunSweeper != nil {
		sweep = func(ctx context.Context) error { return cfg.RunSweeper(ctx, app.Sweeper.Sweep) }
	}
	return serve(ctx, server, listener, sweep, func(ctx context.Context) error {
		return app.Status.Maintain(ctx, store)
	}, func(ctx context.Context) error {
		return pollStopRequest(ctx, root, runID, logger)
	})
}

const (
	hostedSnapshotPath  = "/_internal/hosted-seat-snapshot"
	hostedSnapshotLimit = 4 << 20
)

func (cfg Config) controllerHandler(store *storage.Store, origin string, app *components) *handler {
	h := cfg.newHandler(store, origin, app)
	// Use the normal operator authorization and seat.status bookkeeping for
	// this private projection. Keep it outside the public transport table.
	h.routes[hostedSnapshotPath] = op.Op{
		Name: "seat.status", Method: http.MethodGet, Bearers: op.Operator, PureRead: true,
		OK: http.StatusOK, Shape: &contract.Shape{Kind: contract.ObjectKind},
		Handle: func(call *op.Call) (contract.Result, error) {
			rows, err := app.Membership.HostedSeatSnapshot(call.Tx)
			return contract.Result{Code: contract.CodeOK, Data: map[string]any{"seats": rows}}, err
		},
	}
	return h
}

// HostedSeatSnapshot reads the unfiltered seat menu. Switch callers hold the
// exclusive suite fence. A held store lock requires an authenticated read from
// the running controller.
func HostedSeatSnapshot(path string) ([]core.HostedSeat, error) {
	return hostedSeatSnapshot(path, (&net.Dialer{}).DialContext)
}

func hostedSeatSnapshot(path string, dial func(context.Context, string, string) (net.Conn, error)) (rows []core.HostedSeat, err error) {
	root, err := platform.OpenOwnerRoot(path)
	if err != nil {
		return nil, err
	}
	defer root.Close()
	store, err := storage.Open(root.Name(), Families(), storage.Options{ReadOnly: true, OpenFile: platform.VerifiedDatabase(root)})
	if errors.Is(err, storage.ErrServerRunning) {
		return runningHostedSeatSnapshot(root, dial)
	}
	if err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, store.Close()) }()
	members := membership.New(store.Owner("membership"), nil, membership.Deps{})
	err = store.View(func(tx *storage.Tx) error {
		rows, err = members.HostedSeatSnapshot(tx)
		return err
	})
	return rows, err
}

func runningHostedSeatSnapshot(root *os.Root, dial func(context.Context, string, string) (net.Conn, error)) ([]core.HostedSeat, error) {
	failure := errors.New("cannot verify hosted seats on the running controller")
	ep, err := readEndpoint(root.Name())
	if err != nil {
		return nil, failure
	}
	trust, err := readHostedRootFile(root, "trust-root.crt")
	if err != nil {
		return nil, failure
	}
	pool := x509.NewCertPool()
	if !pool.AppendCertsFromPEM(trust) {
		return nil, failure
	}
	raw, err := readHostedRootFile(root, "operator.bearer")
	bearer := strings.TrimSuffix(string(raw), "\n")
	if err != nil || !bearerSyntax.MatchString(bearer) {
		return nil, failure
	}
	req, err := http.NewRequest(http.MethodGet, ep.Origin+hostedSnapshotPath, nil)
	if err != nil {
		return nil, failure
	}
	req.Header.Set("Authorization", "Bearer "+bearer)
	transport := &http.Transport{
		DialContext: func(ctx context.Context, network, _ string) (net.Conn, error) {
			return dial(ctx, network, ep.Listen)
		},
		TLSClientConfig: &tls.Config{RootCAs: pool, MinVersion: tls.VersionTLS12},
	}
	defer transport.CloseIdleConnections()
	client := http.Client{
		Transport: transport, Timeout: 5 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	response, err := client.Do(req)
	if err != nil {
		return nil, failure
	}
	defer response.Body.Close()
	var result struct {
		Operation string
		Code      contract.Code
		Data      struct{ Seats []core.HostedSeat }
	}
	body, err := io.ReadAll(io.LimitReader(response.Body, hostedSnapshotLimit+1))
	if err != nil || len(body) > hostedSnapshotLimit || response.StatusCode != http.StatusOK ||
		json.Unmarshal(body, &result) != nil || result.Operation != "seat.status" ||
		result.Code != contract.CodeOK || result.Data.Seats == nil {
		return nil, failure
	}
	return result.Data.Seats, nil
}

func readHostedRootFile(root *os.Root, name string) ([]byte, error) {
	file, err := platform.OpenOwnerOnly(filepath.Join(root.Name(), name))
	if err != nil {
		return nil, err
	}
	defer file.Close()
	raw, err := io.ReadAll(io.LimitReader(file, bodyLimit+1))
	if len(raw) > bodyLimit {
		return nil, errors.New("hosted snapshot input exceeds the read limit")
	}
	return raw, err
}

func (app *components) start(store *storage.Store, clock platform.Clock) error {
	return startup(store, clock, func(tx *storage.Tx, _ time.Time) error {
		return errors.Join(app.beforeWrite(tx), app.Status.LoadCounters(tx))
	}, app.Sweeper.CatchUp, app.Membership.RestartFloor, app.Manager.PublishOpenAlerts)
}

type startupRule func(*storage.Tx, time.Time) error

func startup(store *storage.Store, clock platform.Clock, rules ...startupRule) error {
	return store.Update(func(tx *storage.Tx) error {
		restart := clock.Now()
		for _, rule := range rules {
			tx.SetNow(restart)
			if err := rule(tx, restart); err != nil {
				return err
			}
		}
		return nil
	})
}

func serve(ctx context.Context, server *http.Server, listener net.Listener, loops ...func(context.Context) error) error {
	running, cancel := context.WithCancel(ctx)
	defer cancel()
	// Any exit cancels held reads before Shutdown waits for active handlers.
	server.BaseContext = func(net.Listener) context.Context { return running }
	loops = append(loops, func(context.Context) error { return server.ServeTLS(listener, "", "") })
	stopped := make(chan error, len(loops))
	for _, loop := range loops {
		go func() {
			defer cancel()
			stopped <- loop(running)
		}()
	}
	<-running.Done()
	err := server.Shutdown(context.Background())
	for range loops {
		if exit := <-stopped; !errors.Is(exit, http.ErrServerClosed) && !errors.Is(exit, context.Canceled) {
			err = errors.Join(err, exit)
		}
	}
	return err
}
