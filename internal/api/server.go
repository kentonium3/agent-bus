package api

import (
	"crypto/tls"
	"errors"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
	"github.com/kentonium3/agent-bus/internal/storage"
)

type handler struct {
	store  *storage.Store
	origin string
	clock  platform.Clock
	app    *components
	routes map[string]op.Op
}

func newHandler(store *storage.Store, origin string, clock platform.Clock, app *components) http.Handler {
	ops := append(healthOps(), app.Ops...)
	return &handler{store, origin, clock, app, routes(ops)}
}

func newServer(h http.Handler, certificate tls.Certificate) *http.Server {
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
		ErrorLog:                     log.New(transportLog{}, "", 0),
		DisableGeneralOptionsHandler: true,
	}
}

type transportLog struct{}

func (transportLog) Write(p []byte) (int, error) {
	log.New(os.Stderr, "", 0).Println("HTTP transport error")
	return len(p), nil
}

func (h *handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	name := "http.unresolved"
	defer func() {
		if recover() != nil {
			log.New(os.Stderr, "", 0).Println("HTTP request panic")
			writeRefusal(w, name, contract.Refuse(contract.CodeInternalError))
		}
	}()
	operation, found := h.routes[r.URL.Path]
	if !found || r.URL.EscapedPath() != r.URL.Path {
		writeRefusal(w, name, contract.Refuse(contract.CodeNotFound))
		return
	}
	name = operation.Name
	if refusal := checkTransport(r, operation); refusal != nil {
		writeRefusal(w, name, refusal)
		return
	}
	input, err := readInput(r)
	if err != nil {
		if r.Context().Err() == nil {
			writeError(w, name, err)
		}
		return
	}
	reply, err := h.execute(r.Context(), operation, input)
	if r.Context().Err() != nil {
		return
	}
	if err != nil {
		writeError(w, name, err)
		return
	}
	writeJSON(w, reply.status, reply.body)
}

func writeError(w http.ResponseWriter, name string, err error) {
	var refusal *contract.Refusal
	if !errors.As(err, &refusal) {
		refusal = contract.Refuse(contract.CodeInternalError)
	}
	writeRefusal(w, name, refusal)
}

func writeRefusal(w http.ResponseWriter, name string, refusal *contract.Refusal) {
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
}

func writeJSON(w http.ResponseWriter, status int, body []byte) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_, _ = w.Write(body)
}
