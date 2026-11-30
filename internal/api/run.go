package api

import (
	"context"
	"errors"
	"io/fs"
	"net"
	"net/http"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
	"github.com/kentonium3/agent-bus/internal/storage"
	"github.com/kentonium3/agent-bus/internal/storage/migrate"
)

// Run opens the controller store, applies startup rules, and serves HTTPS until
// cancellation. The CLI renders the final controller.run envelope.
func Run(ctx context.Context, cfg Config) error {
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
	clock := cfg.Clock
	if clock == nil {
		clock = platform.SystemClock{}
	}
	store, err := storage.Open(root.Name(), Families(), storage.Options{OpenFile: platform.VerifiedDatabase(root)})
	if errors.Is(err, fs.ErrNotExist) {
		return rootNotFound(cfg.Root)
	}
	if err != nil {
		return err
	}
	defer store.Close()
	certificate, err := controllerCertificate(ep)
	if err != nil {
		return errors.New("cannot load server TLS key pair")
	}
	app := wire(store, clock, ep.Origin, ep.Hat, nil, root.Name())
	if err := startup(store, clock, app.Sweeper.CatchUp, app.Membership.RestartFloor, app.Manager.PublishOpenAlerts); err != nil {
		return err
	}
	if ctx.Err() != nil {
		return nil
	}

	address := ep.Listen
	if cfg.Listen != "" {
		address = cfg.Listen
	}
	server := newServer(newHandler(store, ep.Origin, clock, app), certificate)
	listener, err := net.Listen("tcp", address)
	if err != nil {
		return errors.New("cannot listen for HTTPS")
	}
	defer listener.Close()
	return serve(ctx, server, listener, app.Sweeper.Run)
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

func serve(ctx context.Context, server *http.Server, listener net.Listener, sweep func(context.Context) error) error {
	running, cancel := context.WithCancel(ctx)
	defer cancel()
	// Shutdown waits for active handlers. Cancel their contexts to end held
	// reads while requests that are already in a transaction can finish it.
	server.BaseContext = func(net.Listener) context.Context { return running }
	served, swept := make(chan error, 1), make(chan error, 1)
	go func() { served <- server.ServeTLS(listener, "", "") }()
	go func() { swept <- sweep(running) }()

	var serveErr, sweepErr error
	select {
	case serveErr = <-served:
		served = nil
	case sweepErr = <-swept:
		swept = nil
	case <-ctx.Done():
	}
	cancel()
	shutdownErr := server.Shutdown(context.Background())
	if served != nil {
		serveErr = <-served
	}
	if swept != nil {
		sweepErr = <-swept
	}
	if errors.Is(serveErr, http.ErrServerClosed) {
		serveErr = nil
	}
	if errors.Is(sweepErr, context.Canceled) {
		sweepErr = nil
	}
	return errors.Join(serveErr, sweepErr, shutdownErr)
}
