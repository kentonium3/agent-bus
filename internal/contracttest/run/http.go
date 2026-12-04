package run

import (
	"bytes"
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"errors"
	"io"
	"maps"
	"net"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/kentonium3/agent-bus/internal/contracttest/match"
	"github.com/kentonium3/agent-bus/internal/contracttest/model"
)

const (
	origin         = "https://bus.example.test:8443"
	maxHTTPBody    = 16 << 20
	maxLongPoll    = 60 * time.Second
	responseMargin = 30 * time.Second // Default response_timeout_seconds.
	httpTimeout    = maxLongPoll + responseMargin
)

func (x *executor) client() (*http.Client, error) {
	x.httpMu.Lock()
	defer x.httpMu.Unlock()
	if x.httpClient != nil {
		return x.httpClient, nil
	}
	trust := x.vars.storedString("trust_root_file")
	if trust == "" {
		return nil, errors.New("no trust root")
	}
	pem, err := x.workspaceRead(trust)
	roots := x509.NewCertPool()
	if err != nil || !roots.AppendCertsFromPEM(pem) {
		return nil, errors.New("invalid trust root")
	}
	dialer := &net.Dialer{Timeout: 5 * time.Second}
	addr := x.vars.storedString("server.listen")
	x.httpClient = &http.Client{
		Timeout: httpTimeout,
		Transport: &http.Transport{
			DisableKeepAlives: true,
			TLSClientConfig:   &tls.Config{ServerName: "bus.example.test", RootCAs: roots},
			DialContext: func(ctx context.Context, network, _ string) (net.Conn, error) {
				return dialer.DialContext(ctx, network, addr)
			},
		},
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	return x.httpClient, nil
}

func (x *executor) closeHTTP() {
	if x.httpClient != nil {
		x.httpClient.CloseIdleConnections()
	}
}

func encodeQuery(original []byte, query map[string]json.RawMessage) (string, error) {
	if len(query) == 0 {
		return "", nil
	}
	var wire struct {
		HTTP struct{ Query json.RawMessage }
	}
	if json.Unmarshal(original, &wire) != nil {
		return "", errors.New("invalid query")
	}
	// A map is used for substituted values. Read the original key order
	// separately so the wire query preserves the contract document's order.
	remaining := maps.Clone(query)
	var parts []string
	appendValues := func(key string) error {
		raw, ok := remaining[key]
		if !ok {
			return nil
		}
		delete(remaining, key)
		value, err := match.Decode(raw)
		if err != nil {
			return errors.New("invalid query parameter")
		}
		values, ok := value.([]any)
		if !ok {
			values = []any{value}
		}
		for _, item := range values {
			switch item.(type) {
			case string, json.Number, bool:
				text, _ := valueText(item)
				parts = append(parts, url.QueryEscape(key)+"="+url.QueryEscape(text))
			default:
				return errors.New("invalid query parameter")
			}
		}
		return nil
	}
	decoder := json.NewDecoder(bytes.NewReader(wire.HTTP.Query))
	nextToken := (*json.Decoder).Token
	if start, _ := nextToken(decoder); start == json.Delim('{') {
		for decoder.More() {
			key, err := nextToken(decoder)
			var discard json.RawMessage
			if err != nil || decoder.Decode(&discard) != nil {
				return "", errors.New("invalid query")
			}
			if err := appendValues(key.(string)); err != nil {
				return "", err
			}
		}
	}
	for _, key := range slices.Sorted(maps.Keys(remaining)) {
		if err := appendValues(key); err != nil {
			return "", err
		}
	}
	return strings.Join(parts, "&"), nil
}

func requestBody(step *model.HTTPStep) ([]byte, error) {
	if step.PadToBytes != nil {
		value, err := match.Decode(step.Body)
		object, ok := value.(map[string]any)
		if err != nil || !ok || step.BodyText != nil {
			return nil, errors.New("body padding requires a JSON object")
		}
		object["padding"] = ""
		raw, err := json.Marshal(object)
		if err != nil || *step.PadToBytes < len(raw) {
			return nil, errors.New("body padding target is too small")
		}
		if *step.PadToBytes > maxHTTPBody {
			return nil, errors.New("body padding target exceeds the runner limit")
		}
		object["padding"] = strings.Repeat("x", *step.PadToBytes-len(raw))
		return json.Marshal(object)
	}
	if step.BodyText != nil {
		return []byte(*step.BodyText), nil
	}
	return step.Body, nil
}

type relayHTTPKey struct{}

func (x *executor) sendHTTP(ctx context.Context, step *model.HTTPStep, query string, omitContentType bool) (match.HTTPResponse, error) {
	var result match.HTTPResponse
	client, err := x.client()
	if err != nil {
		return result, err
	}
	if !strings.HasPrefix(step.Path, "/") {
		return result, errors.New("invalid HTTP path")
	}
	body, err := requestBody(step)
	if err != nil {
		return result, err
	}
	req, err := http.NewRequestWithContext(ctx, step.Method, origin+step.Path, bytes.NewReader(body))
	if err != nil {
		return result, errors.New("invalid HTTP request")
	}
	req.URL.RawQuery = query
	for name, value := range step.Headers {
		req.Header.Set(name, value)
	}
	if step.Method == http.MethodPost {
		if omitContentType {
			req.Header.Del("Content-Type")
		} else {
			req.Header.Set("Content-Type", "application/json")
		}
	}
	if step.IdempotencyKey != nil {
		req.Header.Set("Idempotency-Key", *step.IdempotencyKey)
	} else {
		req.Header.Del("Idempotency-Key")
	}
	if len(step.Auth) != 0 && string(step.Auth) != "null" {
		var auth struct{ Bearer, Literal *string }
		if json.Unmarshal(step.Auth, &auth) != nil || (auth.Bearer == nil) == (auth.Literal == nil) {
			return result, errors.New("invalid HTTP authorization")
		}
		if auth.Bearer != nil {
			value, err := x.vars.Lookup(*auth.Bearer)
			if err != nil {
				return result, errors.New("/http/auth/bearer: undefined variable")
			}
			bearer, ok := value.V.(string)
			if !ok {
				return result, errors.New("bearer variable is not text")
			}
			req.Header.Set("Authorization", "Bearer "+bearer)
		} else {
			req.Header.Set("Authorization", "Bearer "+*auth.Literal)
		}
	}
	if _, viaRelay := ctx.Value(relayHTTPKey{}).(bool); viaRelay {
		transport := client.Transport.(*http.Transport).Clone()
		transport.DialContext = func(ctx context.Context, network, _ string) (net.Conn, error) {
			return (&net.Dialer{Timeout: 5 * time.Second}).DialContext(ctx, network, x.vars.storedString("relay.connect"))
		}
		defer transport.CloseIdleConnections()
		relayClient := *client
		relayClient.Transport = transport
		client = &relayClient
	}
	start := time.Now()
	resp, err := client.Do(req)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			return result, errors.New("HTTP timeout")
		}
		return result, errors.New("HTTP request failed")
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxHTTPBody+1))
	if err != nil {
		return result, errors.New("cannot read HTTP response")
	}
	if len(data) > maxHTTPBody {
		return result, errors.New("HTTP response exceeds size limit")
	}
	return match.HTTPResponse{Status: resp.StatusCode, Header: resp.Header, Body: data, Elapsed: time.Since(start)}, nil
}
