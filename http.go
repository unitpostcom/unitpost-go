package unitpost

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/unitpostcom/unitpost-go/generated"
)

const (
	SDKVersion     = "0.14.0"
	DefaultBaseURL = "https://www.unitpost.com"
)

// Error is a structured API error. Returned as the error value of resource
// methods — never a panic for an API-level failure.
type Error struct {
	Code      string
	Message   string
	Status    int
	RequestID string
	// Details holds per-field problems: each entry has "field" and
	// "message", plus an optional machine-readable "code" (e.g. the SMS
	// skip word on "to": "out_of_reach"). A 429 sending cap names which cap in
	// its code: "daily_quota_exceeded", "monthly_quota_exceeded",
	// "risk_throttled", ...
	Details []map[string]any
	// DocURL links the guide that explains the error and how to fix it
	// (e.g. the rate-limits guide on a 429). Empty when the API sent none.
	DocURL string
	// RetryAfterSeconds is the server's Retry-After (on a 429 or 503) in
	// whole seconds, rounded up. Set on the error you get after the SDK's own
	// retries ran out, so you can schedule the next try. Nil when the
	// response sent none (and on network errors).
	RetryAfterSeconds *int
}

func (e *Error) Error() string { return e.Code + ": " + e.Message }

type httpClient struct {
	apiKey         string
	baseURL        string
	http           *http.Client
	maxRetries     int
	retryBaseDelay time.Duration
	maxRetryDelay  time.Duration
}

func newHTTP(opts Options) *httpClient {
	apiKey := opts.APIKey
	if apiKey == "" {
		apiKey = os.Getenv("UNITPOST_API_KEY")
	}
	if apiKey == "" {
		panic(&Error{Code: "missing_api_key", Message: "No API key provided. Pass APIKey or set UNITPOST_API_KEY."})
	}
	base := opts.BaseURL
	if base == "" {
		base = os.Getenv("UNITPOST_BASE_URL")
	}
	if base == "" {
		base = DefaultBaseURL
	}
	base = strings.TrimRight(base, "/")
	timeout := opts.Timeout
	if timeout == 0 {
		timeout = 30 * time.Second
	}
	maxRetries := 2
	if opts.MaxRetriesSet {
		maxRetries = opts.MaxRetries
	}
	hc := opts.HTTPClient
	if hc == nil {
		hc = &http.Client{Timeout: timeout}
	}
	return &httpClient{
		// A key read from a file or a Windows .env often ends in a line break.
		apiKey:         strings.TrimSpace(apiKey),
		baseURL:        base,
		http:           hc,
		maxRetries:     maxRetries,
		retryBaseDelay: 500 * time.Millisecond,
		maxRetryDelay:  20 * time.Second,
	}
}

func (c *httpClient) request(ctx context.Context, method, path string, query url.Values, body any, idempotencyKey string) (any, error) {
	retrySafe := method == http.MethodGet || idempotencyKey != ""
	var lastErr error
	for attempt := 0; ; attempt++ {
		data, err, retryAfter := c.attempt(ctx, method, path, query, body, idempotencyKey)
		if err == nil {
			return data, nil
		}
		lastErr = err
		ue, ok := err.(*Error)
		retryable := ok && (ue.Status == 0 || ue.Status == 429 || (ue.Status >= 500 && ue.Status <= 599)) && !isCapRefusal(ue)
		if !retryable || !retrySafe || attempt >= c.maxRetries {
			return nil, lastErr
		}
		delay := c.backoff(attempt, retryAfter)
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(delay):
		}
	}
}

func (c *httpClient) attempt(ctx context.Context, method, path string, query url.Values, body any, idempotencyKey string) (any, error, time.Duration) {
	u := c.baseURL + "/api/" + generated.APIVersion + path
	if len(query) > 0 {
		u += "?" + query.Encode()
	}
	var payload io.Reader
	if body != nil && method != http.MethodGet {
		b, err := json.Marshal(body)
		if err != nil {
			return nil, &Error{Code: "encode_error", Message: err.Error()}, noRetryAfter
		}
		payload = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, u, payload)
	if err != nil {
		return nil, &Error{Code: "network_error", Message: err.Error()}, noRetryAfter
	}
	req.Header.Set("Authorization", "Bearer "+c.apiKey)
	req.Header.Set("User-Agent", "unitpost-go/"+SDKVersion)
	req.Header.Set("Accept", "application/json")
	if idempotencyKey != "" {
		req.Header.Set("Idempotency-Key", idempotencyKey)
	}
	if payload != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	res, err := c.http.Do(req)
	if err != nil {
		return nil, &Error{Code: "network_error", Message: err.Error()}, noRetryAfter
	}
	defer res.Body.Close()
	raw, readErr := io.ReadAll(res.Body)
	if readErr != nil {
		// The connection broke mid-answer: whether it worked is unknown, so it
		// is a network_error (retried when that is safe), never an empty success.
		return nil, &Error{Code: "network_error", Message: "The response was cut off: " + readErr.Error()}, noRetryAfter
	}
	retryAfter := noRetryAfter
	if d, ok := parseRetryAfter(res.Header.Get("Retry-After"), time.Now()); ok {
		retryAfter = d
	}
	if res.StatusCode == http.StatusNoContent {
		return nil, nil, noRetryAfter
	}
	var parsed any
	var parseErr error
	if len(raw) > 0 {
		parseErr = json.Unmarshal(raw, &parsed)
	}
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		code, msg := "http_error", fmt.Sprintf("Request failed with status %d.", res.StatusCode)
		var details []map[string]any
		docURL := ""
		if m, ok := parsed.(map[string]any); ok {
			if e, ok := m["error"].(map[string]any); ok {
				if s, ok := e["code"].(string); ok {
					code = s
				}
				if s, ok := e["message"].(string); ok {
					msg = s
				}
				if s, ok := e["doc_url"].(string); ok {
					docURL = s
				}
				if list, ok := e["details"].([]any); ok {
					for _, item := range list {
						if d, ok := item.(map[string]any); ok {
							details = append(details, d)
						}
					}
				}
			}
		}
		var retryAfterSeconds *int
		if retryAfter >= 0 {
			// Capped at math.MaxInt: a huge header is MaxInt64 ns (~9.2e9 s),
			// more than a 32-bit int holds.
			secs := math.MaxInt
			if ceil := math.Ceil(retryAfter.Seconds()); ceil < float64(math.MaxInt) {
				secs = int(ceil)
			}
			retryAfterSeconds = &secs
		}
		return nil, &Error{Code: code, Message: msg, Status: res.StatusCode, RequestID: res.Header.Get("X-Request-Id"), Details: details, DocURL: docURL, RetryAfterSeconds: retryAfterSeconds}, retryAfter
	}
	if parseErr != nil {
		return nil, &Error{Code: "invalid_response", Message: "The response is not JSON.", Status: res.StatusCode, RequestID: res.Header.Get("X-Request-Id")}, noRetryAfter
	}
	return parsed, nil, noRetryAfter
}

// noRetryAfter marks a response that carried no usable Retry-After header.
// It is negative so that "Retry-After: 0" (retry now) stays distinguishable.
const noRetryAfter time.Duration = -1

// parseRetryAfter reads a Retry-After header: delta-seconds ("3", "1.5") or an
// HTTP date ("Wed, 21 Oct 2026 07:28:00 GMT"). It returns how long to wait from
// now, and false when the header is absent or unreadable. A date in the past
// means retry now. backoff clamps the result to maxRetryDelay.
func parseRetryAfter(v string, now time.Time) (time.Duration, bool) {
	v = strings.TrimSpace(v)
	if v == "" {
		return 0, false
	}
	if secs, err := strconv.ParseFloat(v, 64); err == nil {
		if math.IsNaN(secs) || math.IsInf(secs, 0) {
			return 0, false
		}
		if secs <= 0 {
			return 0, true
		}
		if secs >= float64(math.MaxInt64)/float64(time.Second) {
			return time.Duration(math.MaxInt64), true
		}
		return time.Duration(secs * float64(time.Second)), true
	}
	if t, err := http.ParseTime(v); err == nil {
		if d := t.Sub(now); d > 0 {
			return d, true
		}
		return 0, true
	}
	return 0, false
}

// backoff is the wait before the next retry: the server's Retry-After when it
// sent one, else exponential backoff (retryBaseDelay * 2^attempt) with full
// jitter. Both are capped at maxRetryDelay.
func (c *httpClient) backoff(attempt int, retryAfter time.Duration) time.Duration {
	if retryAfter >= 0 {
		if retryAfter > c.maxRetryDelay {
			return c.maxRetryDelay
		}
		return retryAfter
	}
	ceiling := c.retryBaseDelay * time.Duration(1<<attempt)
	if ceiling > c.maxRetryDelay {
		ceiling = c.maxRetryDelay
	}
	if ceiling <= 0 {
		return 0
	}
	var b [8]byte
	if _, err := rand.Read(b[:]); err != nil {
		return ceiling
	}
	n := binary.BigEndian.Uint64(b[:]) % uint64(ceiling+1)
	return time.Duration(n)
}

func enc(s string) string { return url.PathEscape(s) }

func newID() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		// Without randomness two keys could repeat and one request would get
		// another's stored response. crypto/rand does not fail on supported
		// platforms; stop rather than send a guessable key.
		panic("unitpost: crypto/rand failed; can't make an idempotency key: " + err.Error())
	}
	return hex.EncodeToString(b[:])
}

// isCapRefusal: a 429 that is a sending cap, not a request rate — the plan's
// (quota_exceeded, overage_cap_exceeded) or the account review's daily cap
// (quota_exceeded with details[].code risk_throttled). Its window is hours
// away, so it is returned at once instead of retried.
func isCapRefusal(e *Error) bool {
	return e.Status == 429 && (e.Code == "quota_exceeded" || e.Code == "overage_cap_exceeded")
}
