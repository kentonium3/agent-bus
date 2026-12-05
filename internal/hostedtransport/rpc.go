//go:build hostedintegration && (linux || darwin)

package hostedtransport

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"time"

	"github.com/coder/websocket"
)

// AfterLaunchWrite is installed only by the tagged test harness.
var AfterLaunchWrite func()

// BeforeLaunchWrite lets the tagged test harness observe or refuse the launch write and retain the decode target.
var BeforeLaunchWrite func([]byte, *createResult) error

const launchMethod = "orchestration.launchThread"

var rpcLimits = map[bool]time.Duration{false: shortLimit, true: 15 * time.Second}
var httpRefusals = map[int]Kind{400: AuthRefused, 401: AuthRefused, 403: AuthRefused, 426: VersionUnsupported}

func (e Environment) readJSON(ctx context.Context, method, path string, form io.Reader, limit time.Duration, out any) error {
	ctx, cancel := context.WithTimeout(ctx, limit)
	defer cancel()
	req, _ := http.NewRequestWithContext(ctx, method, e.origin+path, form)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := directClient.Do(req)
	if err != nil {
		return wireError(ctx, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode/100 != 2 {
		return cmp.Or(httpRefusals[resp.StatusCode], Unavailable)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxMessage+1))
	if err != nil {
		return wireError(ctx, err)
	}
	if len(body) > maxMessage || json.Unmarshal(body, out) != nil {
		return ResponseInvalid
	}
	return nil
}
func wireError(ctx context.Context, err error) Kind {
	if ctx.Err() == context.DeadlineExceeded || errors.Is(err, context.DeadlineExceeded) {
		return TimedOut
	}
	if errors.Is(err, websocket.ErrMessageTooBig) {
		return ResponseInvalid
	}
	return Disconnected
}
func (e Environment) rpc(ctx context.Context, c Credential, method string, payload []byte, out any, lookupID string,
	prepare func(context.Context) ([]byte, error),
) error {
	launch := method == launchMethod
	possibleWrite := launch || method == dispatchMethod || method == forceStopMethod
	if err := e.Verify(ctx); err != nil {
		return err
	}
	if err := c.check(e.id); err != nil {
		return err
	}
	upgrade, stop := context.WithTimeout(ctx, shortLimit)
	conn, response, err := websocket.Dial(upgrade, e.origin+"/ws?orchestrationProtocol=2", &websocket.DialOptions{
		HTTPClient: directClient, HTTPHeader: http.Header{"Authorization": {"Bearer " + c.accessToken}},
	})
	defer stop()
	if err != nil {
		if response != nil {
			return cmp.Or(httpRefusals[response.StatusCode], wireError(upgrade, err))
		}
		return wireError(upgrade, err)
	}
	defer conn.CloseNow()
	conn.SetReadLimit(maxMessage)
	call, cancel := context.WithTimeout(ctx, rpcLimits[possibleWrite])
	defer cancel()
	if launch {
		payload, err = prepare(call)
		if err != nil {
			return err
		}
		if !json.Valid(payload) {
			return ResponseInvalid
		}
	}
	if err := c.check(e.id); err != nil {
		return err
	}
	// Append the persisted payload verbatim.
	frame := append([]byte(`{"_tag":"Request","id":"0","tag":"`+method+`","headers":[],"payload":`), payload...)
	if launch && BeforeLaunchWrite != nil {
		if err := BeforeLaunchWrite(payload, out.(*createResult)); err != nil {
			return err
		}
	}
	if err := conn.Write(call, websocket.MessageText, append(frame, '}')); err != nil {
		return RPCError{wireError(call, err), possibleWrite}
	}
	if launch && AfterLaunchWrite != nil {
		AfterLaunchWrite()
	}
	typ, data, err := conn.Read(call)
	if err != nil {
		return RPCError{wireError(call, err), possibleWrite}
	}
	var reply struct {
		Tag       string `json:"_tag"`
		RequestID string
		Exit      struct {
			Tag   string `json:"_tag"`
			Value json.RawMessage
			Cause []struct {
				Tag   string `json:"_tag"`
				Error struct {
					Tag      string `json:"_tag"`
					ThreadID string
					Message  *string
					Reason   json.RawMessage
				}
			}
		}
	}
	if typ != websocket.MessageText || json.Unmarshal(data, &reply) != nil || reply.Tag != "Exit" || reply.RequestID != "0" {
		return RPCError{ResponseInvalid, possibleWrite}
	}
	if reply.Exit.Tag == "Success" && json.Unmarshal(reply.Exit.Value, out) == nil {
		return nil
	}
	cause := reply.Exit.Cause
	if reply.Exit.Tag == "Failure" && len(cause) > 0 {
		if lookupID != "" && len(cause) == 1 && cause[0].Tag == "Fail" && cause[0].Error.Tag == "OrchestrationV2GetThreadProjectionError" &&
			cause[0].Error.ThreadID == lookupID && cause[0].Error.Message != nil {
			return ProjectionMissing
		}
		if method == forceStopMethod && len(cause) == 1 && cause[0].Tag == "Fail" &&
			cause[0].Error.Tag == "OrchestrationV2ForceStopThreadError" {
			var reason string
			if json.Unmarshal(cause[0].Error.Reason, &reason) == nil && reason == "superseded" {
				return RPCError{Superseded, possibleWrite}
			}
		}
		return RPCError{RPCFailed, possibleWrite}
	}
	return RPCError{ResponseInvalid, possibleWrite}
}
