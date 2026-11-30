package match

import (
	"bytes"
	"encoding/json"
	"maps"
	"math/big"
	"mime"
	"net/http"
	"slices"
	"strings"
	"time"
)

// HTTPResponse holds the status, headers, body, and elapsed time of an HTTP step.
type HTTPResponse struct {
	Status  int
	Header  http.Header
	Body    []byte
	Elapsed time.Duration
}

// MatchHTTP checks status, headers, elapsed time, and the body. An explicitly
// expected HTML content type uses expect.body as a raw text marker.
func MatchHTTP(exp Expectation, resp HTTPResponse, env Env, opt Options) (Result, error) {
	if exp.Status == nil {
		return Result{}, Mismatch{"/status", "expected HTTP status missing"}
	}
	if resp.Status != *exp.Status {
		return Result{}, Mismatch{"/status", resultMismatch("HTTP status differs", *exp.Status, resp.Status, resp.Body, opt.Catalogue)}
	}
	headers := make(http.Header, len(resp.Header))
	for name, values := range resp.Header {
		key := http.CanonicalHeaderKey(name)
		headers[key] = append(headers[key], values...)
	}
	contentType := headers.Values("Content-Type")
	if len(contentType) != 1 {
		return Result{}, Mismatch{"/headers/Content-Type", "expected one Content-Type field"}
	}
	mediaType, _, err := mime.ParseMediaType(contentType[0])
	var rawHTML bool
	for name, value := range exp.Headers {
		if strings.EqualFold(name, "Content-Type") {
			expectedType, _, parseErr := mime.ParseMediaType(value)
			rawHTML = parseErr == nil && expectedType == "text/html" && mediaType == expectedType
			break
		}
	}
	if err != nil || (mediaType != "application/json" && !rawHTML) {
		return Result{}, Mismatch{"/headers/Content-Type", "expected application/json"}
	}
	var decoded any
	var decodedBody bool
	for _, name := range slices.Sorted(maps.Keys(exp.Headers)) {
		ptr := childPointer("/headers", name)
		values := headers.Values(name)
		if len(values) == 0 {
			return Result{}, Mismatch{ptr, "header missing"}
		}
		want := exp.Headers[name]
		switch want {
		case "*":
			continue
		case "=retry_after_seconds":
			if !decodedBody {
				decoded, err = decodeSide("actual", resp.Body)
				if err != nil {
					return Result{}, err
				}
				decodedBody = true
			}
			want, err = retryAfter(decoded)
			if err != nil {
				return Result{}, err
			}
		}
		if len(values) != 1 || values[0] != want {
			return Result{}, Mismatch{ptr, "header value differs"}
		}
	}
	if err := checkElapsed(exp.ElapsedMinSeconds, resp.Elapsed); err != nil {
		return Result{}, err
	}
	if rawHTML {
		var marker *string
		if json.Unmarshal(exp.Body, &marker) != nil || marker == nil || *marker == "" {
			return Result{}, Mismatch{"/body", "expected a nonempty HTML marker"}
		}
		if !bytes.Contains(resp.Body, []byte(*marker)) {
			return Result{}, Mismatch{"/body", "HTML marker missing"}
		}
		// The HTML schema describes a JSON string. Preserve the full response
		// for schema validation, including any forbidden-content patterns.
		body := string(resp.Body)
		actual, _ := json.Marshal(body)
		return matchBody(exp, actual, body, body, env, opt)
	}
	if !decodedBody {
		return MatchBody(exp, resp.Body, env, opt)
	}
	want, err := decodeSide("expected", exp.Body)
	if err != nil {
		return Result{}, err
	}
	return matchBody(exp, resp.Body, want, decoded, env, opt)
}

func retryAfter(body any) (string, error) {
	object, _ := body.(map[string]any)
	if value, ok := object["retry_after_seconds"].(json.Number); ok {
		if number, ok := new(big.Rat).SetString(string(value)); ok && number.IsInt() {
			return number.Num().String(), nil
		}
	}
	return "", Mismatch{"/retry_after_seconds", "expected an integer for header comparison"}
}

func checkElapsed(minimum *float64, elapsed time.Duration) error {
	if minimum != nil && elapsed.Seconds() < *minimum {
		return Mismatch{"/elapsed_min_seconds", "elapsed time below minimum"}
	}
	return nil
}
