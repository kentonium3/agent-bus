package api

import (
	"cmp"
	"context"
	"errors"
	"io/fs"
	"net"
	"net/http"
	"os"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
	"github.com/kentonium3/agent-bus/internal/storage"
	"github.com/kentonium3/agent-bus/internal/storage/migrate"
)

type Config struct {
	Root       string
	Listen     string
	Clock      platform.Clock
	PollClock  func(*http.Request) platform.PollClock
	RunSweeper func(context.Context, func(time.Time) error) error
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
	store, err := storage.Open(root.Name(), Families(), storage.Options{OpenFile: platform.VerifiedDatabase(root)})
	if errors.Is(err, fs.ErrNotExist) {
		return rootNotFound(cfg.Root)
	}
	if err != nil {
		return err
	}
	defer store.Close()
	logger := serverLogger(os.Stderr, clock)
	logger.Log("info", "api", "start", platform.Fields{})
	certificate, err := controllerCertificate(ep)
	if err != nil {
		return errors.New("cannot load server TLS key pair")
	}
	app := wire(store, clock, ep.Origin, ep.Hat, logger, root.Name())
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

	handler := cfg.newHandler(store, ep.Origin, app)
	server := newServer(handler, certificate)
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
