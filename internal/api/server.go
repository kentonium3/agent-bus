package api

import (
	"crypto/tls"
	"errors"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
	"github.com/kentonium3/agent-bus/internal/storage"
)

type handler struct {
	store         *storage.Store
	origin        string
	clock         platform.Clock
	app           *components
	routes        map[string]op.Op
	afterPollScan func(*http.Request) error
}

func newHandler(store *storage.Store, origin string, clock platform.Clock, app *components) http.Handler {
	table := routes(append(healthOps(), app.Ops...))
	table["/"] = table["/v1/controller/status"]
	return &handler{store: store, origin: origin, clock: clock, app: app, routes: table}
}

func newServer(h http.Handler, certificate tls.Certificate) *http.Server {
	var logger *platform.Logger
	if handler, ok := h.(*handler); ok {
		logger = handler.app.Logger
	}
	return &http.Server{
		Handler: h,
		TLSConfig: &tls.Config{
			MinVersion:   tls.VersionTLS12,
			NextProtos:   []string{"http/1.1"},
			Certificates: []tls.Certificate{certificate},
		},
		ReadHeaderTimeout:            30 * time.Second,
		ReadTimeout:                  30 * time.Second,
		TLSNextProto:                 make(map[string]func(*http.Server, *tls.Conn, http.Handler)),
		ErrorLog:                     log.New(transportLog{logger}, "", 0),
		DisableGeneralOptionsHandler: true,
	}
}

type transportLog struct{ logger *platform.Logger }

func (l transportLog) Write(p []byte) (int, error) {
	l.logger.Log("error", "api", "transport_error", platform.Fields{})
	return len(p), nil
}

func (h *handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	name, code, started := "http.unresolved", contract.CodeInternalError, time.Now()
	defer func() { h.observe(name, code, started) }()
	defer func() {
		if recover() != nil {
			h.app.Logger.Log("error", "api", "request_panic", platform.Fields{Operation: name})
			code = writeRefusal(w, name, contract.Refuse(contract.CodeInternalError))
		}
	}()
	operation := h.routes[r.URL.Path]
	if operation.Name == "" || r.URL.EscapedPath() != r.URL.Path {
		code = writeRefusal(w, name, contract.Refuse(contract.CodeNotFound))
		return
	}
	name = operation.Name
	if refusal := checkTransport(r, operation); refusal != nil {
		code = writeRefusal(w, name, refusal)
		return
	}
	input, err := readInput(r)
	var reply reply
	if err == nil {
		if h.afterPollScan != nil && operation.Wait != nil {
			input.afterPollScan = func() error { return h.afterPollScan(r) }
		}
		reply, err = h.execute(r.Context(), operation, input)
	}
	if err != nil {
		if r.Context().Err() == nil {
			code = writeError(w, name, err)
		}
		return
	}
	code = reply.result.Code
	if r.Context().Err() != nil {
		return
	}
	if r.URL.Path == "/" {
		if err := writePage(w, reply.result.Data); err != nil {
			code = writeError(w, name, err)
		}
		return
	}
	writeJSON(w, reply.status, reply.body)
}

func writeError(w http.ResponseWriter, name string, err error) contract.Code {
	var refusal *contract.Refusal
	if !errors.As(err, &refusal) {
		refusal = contract.Refuse(contract.CodeInternalError)
	}
	return writeRefusal(w, name, refusal)
}

func writeRefusal(w http.ResponseWriter, name string, refusal *contract.Refusal) contract.Code {
	body := contract.RefusalEnvelope(name, refusal)
	status := contract.HTTPStatus(refusal.Code, 0)
	for header, values := range refusal.Header {
		for _, value := range values {
			w.Header().Add(header, value)
		}
	}
	if status == http.StatusUnauthorized {
		w.Header().Set("WWW-Authenticate", "Bearer")
	}
	if refusal.Code == contract.CodeBusy {
		w.Header().Set("Retry-After", strconv.Itoa(refusal.RetryAfter))
	}
	writeJSON(w, status, body)
	return refusal.Code
}

func writeJSON(w http.ResponseWriter, status int, body []byte) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_, _ = w.Write(body)
}
