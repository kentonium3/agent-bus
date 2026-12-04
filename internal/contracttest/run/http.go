package run

import (
	"bytes"
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"errors"
	"maps"
	"net"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/kentonium3/agent-bus/internal/contracttest/fixture"
	"github.com/kentonium3/agent-bus/internal/contracttest/match"
	"github.com/kentonium3/agent-bus/internal/contracttest/model"
)

const (
	origin         = "https://bus.example.test:8443"
	maxHTTPBody    = fixture.MaxHTTPBody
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

var requestBody = fixture.RequestBody

type relayHTTPKey struct{}

func (x *executor) sendHTTP(ctx context.Context, step *model.HTTPStep, query string, omitContentType bool) (match.HTTPResponse, error) {
	client, err := x.client()
	if err != nil {
		return match.HTTPResponse{}, err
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
	return fixture.SendHTTP(ctx, client, origin, step, query, omitContentType, func(name string) (any, error) {
		value, err := x.vars.Lookup(name)
		return value.V, err
	}, "")
}
