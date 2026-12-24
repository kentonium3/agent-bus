package cli

import (
	"bufio"
	"bytes"
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"io"
	"net"
	"net/http"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
)

const responseLimit = 4194304

type outcome uint8

const (
	notConnected outcome = iota
	interruptedBeforeWrite
	insecureEndpoint
	partial
	writtenNoReply
	redirect
	tooLarge
	invalidReply
	completeReply
)

type request struct {
	method, path, bearer, retryKey string
	body                           []byte
	wait                           time.Duration
	sent                           func() error // Publish the fully written state before reading the reply.
	checkOnly                      bool
	// sessionBearer is a session's current bearer, sent as a subject proof. Its
	// caller fills it from memory, never from an attempt intent, and it is never
	// copied into an attempt record, a journal or a log line.
	sessionBearer string
}

type transportReply struct {
	outcome outcome
	written int
	status  int
	body    []byte
}

type dialFunc func(context.Context, target) (net.Conn, error)

func dialTLS(ctx context.Context, destination target) (net.Conn, error) {
	conn, err := (&net.Dialer{}).DialContext(ctx, "tcp", destination.address)
	if err != nil {
		return nil, err
	}
	secured := tls.Client(conn, destination.tls)
	if err := secured.HandshakeContext(ctx); err != nil {
		conn.Close()
		return nil, err
	}
	return secured, nil
}

var readDial = dialTLS

func send(ctx context.Context, destination target, req request) transportReply {
	return sendWithDial(ctx, destination, req, readDial)
}

func sendWithDial(ctx context.Context, destination target, req request, dial dialFunc) transportReply {
	if ctx.Err() != nil {
		return transportReply{outcome: interruptedBeforeWrite}
	}
	httpReq, err := http.NewRequest(req.method, req.path, bytes.NewReader(req.body))
	if err != nil {
		return transportReply{outcome: notConnected}
	}
	httpReq.Host, httpReq.Close = destination.host, true
	if req.bearer != "" {
		httpReq.Header.Set("Authorization", "Bearer "+req.bearer)
	}
	if req.retryKey != "" {
		httpReq.Header.Set("Idempotency-Key", req.retryKey)
	}
	if req.sessionBearer != "" {
		httpReq.Header.Set(contract.SessionAuthorizationHeader, "Bearer "+req.sessionBearer)
	}
	if req.checkOnly {
		httpReq.Header.Set(contract.SeatStartCheckOnlyHeader, "true")
	}
	if req.method == post {
		httpReq.Header.Set("Content-Type", "application/json")
	}
	var wire bytes.Buffer
	if err := httpReq.Write(&wire); err != nil {
		return transportReply{outcome: notConnected}
	}

	dialCtx, cancel := context.WithTimeout(ctx, destination.timeout)
	defer cancel()
	conn, err := dial(dialCtx, destination)
	if err != nil {
		var verify *tls.CertificateVerificationError
		var authority x509.UnknownAuthorityError
		var name x509.HostnameError
		var cert x509.CertificateInvalidError
		switch {
		case ctx.Err() != nil:
			return transportReply{outcome: interruptedBeforeWrite}
		case errors.As(err, &verify), errors.As(err, &authority), errors.As(err, &name), errors.As(err, &cert):
			return transportReply{outcome: insecureEndpoint}
		default:
			return transportReply{outcome: notConnected}
		}
	}
	closeConnection := conn.Close
	if secured, ok := conn.(*tls.Conn); ok {
		// Close the owned socket without waiting to send a TLS close alert.
		closeConnection = secured.NetConn().Close
	}
	defer closeConnection()
	stop := context.AfterFunc(ctx, func() { closeConnection() })
	defer stop()
	deadlineErr := conn.SetWriteDeadline(time.Now().Add(destination.timeout))
	if ctx.Err() != nil {
		return transportReply{outcome: interruptedBeforeWrite}
	}
	if deadlineErr != nil {
		return transportReply{outcome: notConnected}
	}

	result := transportReply{}
	for result.written < wire.Len() {
		n, err := conn.Write(wire.Bytes()[result.written:])
		result.written += n
		if err != nil || n == 0 {
			break
		}
	}
	switch {
	case result.written == 0:
		result.outcome = notConnected
		if ctx.Err() != nil {
			result.outcome = interruptedBeforeWrite
		}
		return result
	case result.written < wire.Len():
		result.outcome = partial
		return result
	}

	result.outcome = writtenNoReply
	if req.sent != nil && req.sent() != nil {
		return result
	}
	if err := conn.SetReadDeadline(time.Now().Add(destination.timeout + req.wait)); err != nil {
		return result
	}
	res, err := http.ReadResponse(bufio.NewReader(conn), nil)
	if err != nil {
		var networkError net.Error
		if ctx.Err() == nil && !errors.Is(err, io.EOF) && !errors.Is(err, io.ErrUnexpectedEOF) &&
			!errors.As(err, &networkError) {
			result.outcome = invalidReply
		}
		return result
	}
	result.status = res.StatusCode
	switch {
	case res.StatusCode >= 300 && res.StatusCode < 400:
		result.outcome = redirect
	case res.ContentLength > responseLimit:
		result.outcome = tooLarge
	default:
		body, err := io.ReadAll(io.LimitReader(res.Body, responseLimit+1))
		switch {
		case len(body) > responseLimit:
			result.outcome = tooLarge
		case err == nil:
			result.outcome, result.body = completeReply, body
		}
	}
	// The owned connection is closed on return, including for replies whose
	// bodies are unread or only partly consumed.
	return result
}

func (r transportReply) readError() error {
	var code contract.Code
	switch r.outcome {
	case completeReply:
		return nil
	case interruptedBeforeWrite:
		code = contract.CodeInterrupted
	case insecureEndpoint:
		code = contract.CodeInsecureEndpoint
	case redirect:
		code = contract.CodeRedirectRefused
	case tooLarge:
		code = contract.CodeResponseTooLarge
	case invalidReply:
		code = contract.CodeResponseInvalid
	default:
		code = contract.CodeBusUnreachable
	}
	return contract.Refuse(code)
}
