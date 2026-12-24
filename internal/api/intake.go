package api

import (
	"encoding/json"
	"io"
	"net/http"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
)

const (
	targetLimit = 8192
	bodyLimit   = 262144
)

type requestInput struct {
	poll                     platform.PollTiming
	held                     *op.HeldScan
	body                     json.RawMessage
	rawQuery, peer           string
	getBody                  bool
	checkOnly                bool
	authorization, retryKeys []string
	sessionAuthorization     []string // every value, so two are refused; never logged or stored
}

func readInput(r *http.Request) (requestInput, error) {
	input := requestInput{
		rawQuery:      r.URL.RawQuery,
		peer:          peerKey(r),
		checkOnly:     r.Header.Get(contract.SeatStartCheckOnlyHeader) == "true",
		authorization: r.Header.Values("Authorization"),
		retryKeys:     r.Header.Values("Idempotency-Key"),

		sessionAuthorization: r.Header.Values(contract.SessionAuthorizationHeader),
	}
	if len(r.RequestURI) > targetLimit {
		return input, tooLarge(targetLimit)
	}
	if r.Method == http.MethodGet {
		input.getBody = r.ContentLength != 0 || len(r.TransferEncoding) != 0
		return input, nil
	}
	if r.ContentLength > bodyLimit {
		if r.Body != nil {
			_, _ = io.CopyN(io.Discard, r.Body, 2*bodyLimit)
		}
		return input, tooLarge(bodyLimit)
	}
	if r.Body != nil {
		body, err := io.ReadAll(io.LimitReader(r.Body, bodyLimit+1))
		if len(body) > bodyLimit {
			_, _ = io.CopyN(io.Discard, r.Body, 2*bodyLimit)
			return input, tooLarge(bodyLimit)
		}
		if err != nil {
			return input, err
		}
		input.body = body
	}
	return input, nil
}

func tooLarge(limit int) *contract.Refusal {
	return contract.Refuse(contract.CodeRequestTooLarge).WithData(map[string]int{"limit_bytes": limit})
}
