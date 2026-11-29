package api

import (
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
)

func TestIntakeLimits(t *testing.T) {
	for _, size := range []int{targetLimit, targetLimit + 1} {
		req := request("GET", "/"+strings.Repeat("a", size-1), "", "")
		_, err := readInput(req)
		if (err == nil) != (size == targetLimit) {
			t.Fatalf("target length %d: %v", size, err)
		}
	}
	operation := testOp("message.send", "POST", op.Session)
	store, app := fixture(t, operation)
	req := request("POST", "/v1/message/send", strings.Repeat(" ", bodyLimit+1), "")
	req.ContentLength = -1
	assertRefusal(t, respond(testHandler(store, app), req), operation.Name, tooLarge(bodyLimit))
}

func TestOversizedBodyDrain(t *testing.T) {
	operation := testOp("message.send", "POST", op.Session)
	store, app := fixture(t, operation)
	handler := testHandler(store, app)
	const size = 4 * bodyLimit
	for _, tc := range []struct {
		name         string
		length       int64
		wantConsumed int
	}{
		{"content length", size, 2 * bodyLimit},
		{"over-read", -1, 3*bodyLimit + 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			body := strings.NewReader(strings.Repeat(" ", size))
			req := request("POST", "/v1/message/send", "", "")
			req.ContentLength, req.Body = tc.length, io.NopCloser(body)
			assertRefusal(t, respond(handler, req), operation.Name, tooLarge(bodyLimit))
			if consumed := size - body.Len(); consumed != tc.wantConsumed {
				t.Errorf("consumed %d bytes, want %d", consumed, tc.wantConsumed)
			}
		})
	}
}

func TestSlowBodyHoldsNoWriter(t *testing.T) {
	operation := testOp("message.send", "POST", op.Operator)
	operation.Handle = func(c *op.Call) (contract.Result, error) {
		return contract.Result{Code: contract.CodeOK}, writeExample(c.Tx, "key-"+string(c.Body))
	}
	store, app := fixture(t, operation)
	h := testHandler(store, app)
	before := generation(t, store)
	reader, writer := io.Pipe()
	started := make(chan struct{})
	slow := request("POST", "/v1/message/send", "", "example-operator")
	slow.ContentLength = -1
	slow.Body = &firstRead{ReadCloser: reader, started: started}
	upload := make(chan int, 1)
	go func() { upload <- respond(h, slow).Code }()
	defer reader.Close()
	defer writer.Close()
	select {
	case <-started:
	case <-time.After(time.Second):
		t.Fatal("first request never started reading")
	}
	fast := make(chan int, 1)
	go func() {
		fast <- respond(h, request("POST", "/v1/message/send", "{}", "example-operator")).Code
	}()
	select {
	case status := <-fast:
		if status != http.StatusOK || generation(t, store) != before+1 {
			t.Fatal("second request failed to commit")
		}
	case <-time.After(time.Second):
		t.Fatal("slow request held the writer")
	}
	_, _ = io.WriteString(writer, "{ }")
	_ = writer.Close()
	if status := <-upload; status != http.StatusOK {
		t.Fatalf("slow upload returned %d", status)
	}
}

type firstRead struct {
	io.ReadCloser
	started chan struct{}
}

func (r *firstRead) Read(p []byte) (int, error) {
	if r.started != nil {
		close(r.started)
		r.started = nil
	}
	return r.ReadCloser.Read(p)
}
