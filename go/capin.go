// Package capin is a client for the Capin captcha solving API.
//
//	client, err := capin.New(os.Getenv("CAPIN_API_KEY"))
//	result, err := client.Turnstile(ctx, capin.TurnstileParams{
//		Sitekey: "0x...", Siteurl: "https://example.com",
//	})
package capin

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/rand"
	"net"
	"net/http"
	"strings"
	"time"
)

const (
	Version        = "0.2.0"
	DefaultBaseURL = "https://capin.web.id"
)

// Kind classifies a Capin error.
type Kind string

const (
	KindAPI       Kind = "api"
	KindAuth      Kind = "auth"
	KindCredit    Kind = "credit"
	KindRateLimit Kind = "rate_limit"
	KindServer    Kind = "server"
	KindTimeout   Kind = "timeout"
	KindNetwork   Kind = "network"
)

// Sentinels for errors.Is checks against an *Error of the matching kind.
var (
	ErrAuth      = errors.New("capin: auth error")
	ErrCredit    = errors.New("capin: credit error")
	ErrRateLimit = errors.New("capin: rate limit error")
	ErrServer    = errors.New("capin: server error")
	ErrTimeout   = errors.New("capin: timeout")
	ErrNetwork   = errors.New("capin: network error")
)

// Error is returned for HTTP errors, success:false bodies, timeouts,
// and network failures. Use errors.As to read its fields.
type Error struct {
	Kind      Kind
	Status    int // 0 when no HTTP response was received
	Code      string
	Body      map[string]any
	Retryable bool
	Message   string
	Err       error // underlying transport error, if any
}

// CapinError is an alias for Error.
type CapinError = Error

func (e *Error) Error() string {
	if e.Status != 0 {
		return fmt.Sprintf("capin: %s (HTTP %d)", e.Message, e.Status)
	}
	return "capin: " + e.Message
}

func (e *Error) Unwrap() error { return e.Err }

func (e *Error) Is(target error) bool {
	switch target {
	case ErrAuth:
		return e.Kind == KindAuth
	case ErrCredit:
		return e.Kind == KindCredit
	case ErrRateLimit:
		return e.Kind == KindRateLimit
	case ErrServer:
		return e.Kind == KindServer
	case ErrTimeout:
		return e.Kind == KindTimeout
	case ErrNetwork:
		return e.Kind == KindNetwork
	}
	return false
}

// Result is a solver response. Raw holds the full decoded body because
// each solver returns different extra fields.
type Result struct {
	Success *bool          `json:"success,omitempty"`
	Token   string         `json:"token,omitempty"`
	Raw     map[string]any `json:"-"`
	RawBody []byte         `json:"-"`
}

// Get returns a raw response field, or nil when absent.
func (r *Result) Get(key string) any {
	if r == nil || r.Raw == nil {
		return nil
	}
	return r.Raw[key]
}

type TurnstileParams struct {
	Sitekey string `json:"sitekey,omitempty"`
	Siteurl string `json:"siteurl,omitempty"`
	Action  string `json:"action,omitempty"`
	Timeout int    `json:"timeout,omitempty"`
}

type TurnstileMaxParams struct {
	URL     string `json:"url,omitempty"`
	Timeout int    `json:"timeout,omitempty"`
}

type RecaptchaV3Params struct {
	Sitekey string `json:"sitekey,omitempty"`
	Siteurl string `json:"siteurl,omitempty"`
	Timeout int    `json:"timeout,omitempty"`
}

type RecaptchaV2Params struct {
	Siteurl string `json:"siteurl,omitempty"`
	Sitekey string `json:"sitekey,omitempty"`
	Timeout int    `json:"timeout,omitempty"`
}

type HcaptchaParams struct {
	Sitekey string `json:"sitekey,omitempty"`
	Siteurl string `json:"siteurl,omitempty"`
	Timeout int    `json:"timeout,omitempty"`
}

type AltchaParams struct {
	// Challenge is passed through as given; the API accepts the
	// challenge payload issued by the target site.
	Challenge any `json:"challenge,omitempty"`
}

type FriendlyParams struct {
	Sitekey string `json:"sitekey,omitempty"`
	Timeout int    `json:"timeout,omitempty"`
}

type GeetestV4Params struct {
	CaptchaID string `json:"captchaId,omitempty"`
	RiskType  string `json:"riskType,omitempty"`
	Lang      string `json:"lang,omitempty"`
	Timeout   int    `json:"timeout,omitempty"`
	Attempts  int    `json:"attempts,omitempty"`
}

type LeminParams struct {
	CaptchaID string  `json:"captchaId,omitempty"`
	Domain    string  `json:"domain,omitempty"`
	Timeout   int     `json:"timeout,omitempty"`
	Attempts  int     `json:"attempts,omitempty"`
	Jitter    float64 `json:"jitter,omitempty"`
}

type ArcaptchaParams struct {
	SiteKey  string `json:"siteKey,omitempty"`
	Domain   string `json:"domain,omitempty"`
	Lang     string `json:"lang,omitempty"`
	Timeout  int    `json:"timeout,omitempty"`
	Attempts int    `json:"attempts,omitempty"`
}

type ArvancloudParams struct {
	URL      string `json:"url,omitempty"`
	Timeout  int    `json:"timeout,omitempty"`
	Attempts int    `json:"attempts,omitempty"`
}

type AliyunExtractParams struct {
	URL string `json:"url,omitempty"`
}

type GetSitekeyParams struct {
	URL string `json:"url,omitempty"`
}

type AliyunParams struct {
	SceneID string `json:"sceneId,omitempty"`
	Prefix  string `json:"prefix,omitempty"`
	Region  string `json:"region,omitempty"`
	Mode    string `json:"mode,omitempty"`
	Timeout int    `json:"timeout,omitempty"`
}

type KasadaParams struct {
	URL      string `json:"url,omitempty"`
	WaitTime int    `json:"waitTime,omitempty"`
}

// Client talks to the Capin API. Safe for concurrent use.
type Client struct {
	apiKey      string
	baseURL     string
	timeout     time.Duration
	getRetries  int
	postRetries int
	retryDelay  time.Duration
	httpClient  *http.Client
}

type Option func(*Client)

func WithBaseURL(baseURL string) Option {
	return func(c *Client) { c.baseURL = strings.TrimRight(baseURL, "/") }
}

// WithTimeout sets the per-attempt timeout. Zero or less disables it;
// the caller's context still applies.
func WithTimeout(timeout time.Duration) Option {
	return func(c *Client) { c.timeout = timeout }
}

// WithRetries sets retries for both GET and POST. POST retries default
// to 0 because a retried solve can be charged twice.
func WithRetries(retries int) Option {
	return func(c *Client) {
		c.getRetries = max(retries, 0)
		c.postRetries = max(retries, 0)
	}
}

func WithGetRetries(retries int) Option {
	return func(c *Client) { c.getRetries = max(retries, 0) }
}

func WithPostRetries(retries int) Option {
	return func(c *Client) { c.postRetries = max(retries, 0) }
}

// WithRetryDelay sets the base backoff delay; it doubles per retry
// with jitter added.
func WithRetryDelay(delay time.Duration) Option {
	return func(c *Client) { c.retryDelay = max(delay, 0) }
}

func WithHTTPClient(httpClient *http.Client) Option {
	return func(c *Client) {
		if httpClient != nil {
			c.httpClient = httpClient
		}
	}
}

func New(apiKey string, opts ...Option) (*Client, error) {
	if strings.TrimSpace(apiKey) == "" {
		return nil, &Error{Kind: KindAuth, Message: "api key is required"}
	}
	c := &Client{
		apiKey:      apiKey,
		baseURL:     DefaultBaseURL,
		timeout:     70 * time.Second,
		getRetries:  2,
		postRetries: 0,
		retryDelay:  500 * time.Millisecond,
		httpClient:  &http.Client{},
	}
	for _, opt := range opts {
		opt(c)
	}
	return c, nil
}

func (c *Client) Health(ctx context.Context) (*Result, error) {
	return c.request(ctx, http.MethodGet, "/api/health", nil)
}

func (c *Client) Status(ctx context.Context) (*Result, error) {
	return c.request(ctx, http.MethodGet, "/api/status", nil)
}

func (c *Client) Turnstile(ctx context.Context, p TurnstileParams) (*Result, error) {
	return c.request(ctx, http.MethodPost, "/api/turnstile", p)
}

func (c *Client) TurnstileMax(ctx context.Context, p TurnstileMaxParams) (*Result, error) {
	return c.request(ctx, http.MethodPost, "/api/turnstile-max", p)
}

func (c *Client) RecaptchaV3(ctx context.Context, p RecaptchaV3Params) (*Result, error) {
	return c.request(ctx, http.MethodPost, "/api/captchav3", p)
}

func (c *Client) RecaptchaV2(ctx context.Context, p RecaptchaV2Params) (*Result, error) {
	return c.request(ctx, http.MethodPost, "/api/recaptcha-v2", p)
}

func (c *Client) Hcaptcha(ctx context.Context, p HcaptchaParams) (*Result, error) {
	return c.request(ctx, http.MethodPost, "/api/hcaptcha", p)
}

func (c *Client) Altcha(ctx context.Context, p AltchaParams) (*Result, error) {
	return c.request(ctx, http.MethodPost, "/api/altcha", p)
}

func (c *Client) Friendly(ctx context.Context, p FriendlyParams) (*Result, error) {
	return c.request(ctx, http.MethodPost, "/api/friendly", p)
}

func (c *Client) GeetestV4(ctx context.Context, p GeetestV4Params) (*Result, error) {
	return c.request(ctx, http.MethodPost, "/api/geetest-v4", p)
}

func (c *Client) Lemin(ctx context.Context, p LeminParams) (*Result, error) {
	return c.request(ctx, http.MethodPost, "/api/lemin", p)
}

func (c *Client) Arcaptcha(ctx context.Context, p ArcaptchaParams) (*Result, error) {
	return c.request(ctx, http.MethodPost, "/api/arcaptcha", p)
}

func (c *Client) Arvancloud(ctx context.Context, p ArvancloudParams) (*Result, error) {
	return c.request(ctx, http.MethodPost, "/api/arvancloud", p)
}

func (c *Client) AliyunExtract(ctx context.Context, p AliyunExtractParams) (*Result, error) {
	return c.request(ctx, http.MethodPost, "/api/aliyun-extract", p)
}

func (c *Client) GetSitekey(ctx context.Context, p GetSitekeyParams) (*Result, error) {
	return c.request(ctx, http.MethodPost, "/api/get-sitekey", p)
}

func (c *Client) Aliyun(ctx context.Context, p AliyunParams) (*Result, error) {
	return c.request(ctx, http.MethodPost, "/api/aliyun", p)
}

func (c *Client) Kasada(ctx context.Context, p KasadaParams) (*Result, error) {
	return c.request(ctx, http.MethodPost, "/api/kasada", p)
}

func (c *Client) request(ctx context.Context, method, path string, params any) (*Result, error) {
	retries := c.postRetries
	if method == http.MethodGet {
		retries = c.getRetries
	}
	var lastErr error
	for attempt := 0; attempt <= retries; attempt++ {
		if attempt > 0 {
			if err := sleep(ctx, c.backoff(attempt)); err != nil {
				return nil, err
			}
		}
		result, err := c.attempt(ctx, method, path, params)
		if err == nil {
			return result, nil
		}
		lastErr = err
		var capinErr *Error
		if !errors.As(err, &capinErr) || !capinErr.Retryable || ctx.Err() != nil {
			return nil, err
		}
	}
	return nil, lastErr
}

func (c *Client) backoff(attempt int) time.Duration {
	delay := c.retryDelay << (attempt - 1)
	if delay <= 0 {
		return 0
	}
	return delay + time.Duration(rand.Int63n(int64(delay)))
}

func sleep(ctx context.Context, d time.Duration) error {
	if d <= 0 {
		return ctx.Err()
	}
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

func (c *Client) attempt(ctx context.Context, method, path string, params any) (*Result, error) {
	var body io.Reader
	if method == http.MethodPost {
		encoded, err := json.Marshal(params)
		if err != nil {
			return nil, &Error{Kind: KindAPI, Message: "encode request: " + err.Error(), Err: err}
		}
		body = bytes.NewReader(encoded)
	}

	attemptCtx := ctx
	cancel := context.CancelFunc(func() {})
	if c.timeout > 0 {
		attemptCtx, cancel = context.WithTimeout(ctx, c.timeout)
	}
	defer cancel()

	req, err := http.NewRequestWithContext(attemptCtx, method, c.baseURL+path, body)
	if err != nil {
		return nil, &Error{Kind: KindAPI, Message: err.Error(), Err: err}
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-API-Key", c.apiKey)
	req.Header.Set("User-Agent", "capin-go-sdk/"+Version)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, transportError(ctx, attemptCtx, method, path, c.timeout, err)
	}
	defer resp.Body.Close()

	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, transportError(ctx, attemptCtx, method, path, c.timeout, err)
	}

	var decoded map[string]any
	_ = json.Unmarshal(raw, &decoded) // non-JSON bodies stay in RawBody

	// success:false is an error even on HTTP 200.
	failed := resp.StatusCode >= 400
	if decoded != nil {
		if success, ok := decoded["success"].(bool); ok && !success {
			failed = true
		}
	}
	if failed {
		return nil, apiError(method, path, resp.StatusCode, decoded)
	}

	result := &Result{Raw: decoded, RawBody: raw}
	if decoded != nil {
		_ = json.Unmarshal(raw, result)
		result.Raw = decoded
		result.RawBody = raw
	}
	return result, nil
}

func apiError(method, path string, status int, body map[string]any) *Error {
	kind := KindAPI
	switch {
	case status == 401 || status == 403:
		kind = KindAuth
	case status == 402:
		kind = KindCredit
	case status == 429:
		kind = KindRateLimit
	case status >= 500:
		kind = KindServer
	}
	message := ""
	code := ""
	if body != nil {
		message = firstString(body, "error", "message")
		code = firstString(body, "code", "error_code")
	}
	if message == "" {
		message = fmt.Sprintf("request failed (%s %s)", method, path)
	}
	return &Error{
		Kind:      kind,
		Status:    status,
		Code:      code,
		Body:      body,
		Retryable: status == 502 || status == 503 || status == 504,
		Message:   message,
	}
}

func firstString(body map[string]any, keys ...string) string {
	for _, key := range keys {
		if value, ok := body[key].(string); ok && value != "" {
			return value
		}
	}
	return ""
}

func transportError(ctx, attemptCtx context.Context, method, path string, timeout time.Duration, err error) *Error {
	// Caller cancellation is not retryable and not a Capin timeout.
	if ctx.Err() != nil {
		return &Error{Kind: KindNetwork, Message: ctx.Err().Error(), Err: err}
	}
	var netErr net.Error
	if errors.Is(err, context.DeadlineExceeded) || attemptCtx.Err() == context.DeadlineExceeded ||
		(errors.As(err, &netErr) && netErr.Timeout()) {
		return &Error{
			Kind:      KindTimeout,
			Code:      "CLIENT_TIMEOUT",
			Retryable: true,
			Message:   fmt.Sprintf("request timed out after %s (%s %s)", timeout, method, path),
			Err:       err,
		}
	}
	return &Error{
		Kind:      KindNetwork,
		Code:      "NETWORK_ERROR",
		Retryable: true,
		Message:   fmt.Sprintf("request failed (%s %s): %v", method, path, err),
		Err:       err,
	}
}
