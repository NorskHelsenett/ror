// Package httpclient provides an HTTP transport implementation for interacting with ROR APIs.
// It offers various HTTP methods (GET, POST, PUT, DELETE, HEAD) with JSON serialization/deserialization,
// authentication handling, retry mechanisms, and common HTTP client features.
//
// The client handles authentication through an injected AuthProvider interface, manages request
// timeouts, and implements rate limiting through Retry-After response headers.
//
// Rejected HTTP responses (outside 200-399) return *HTTPError from every request
// method, including HEAD and GetRaw. Callers can inspect it with errors.As.
// Request, network, context, and decoding failures retain their original error
// types; an HTTPError always indicates that an HTTP response was received.
package httpclient

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"reflect"
	"strconv"
	"time"

	"github.com/NorskHelsenett/ror/pkg/config/rorversion"
	"github.com/NorskHelsenett/ror/pkg/rlog"
	"github.com/NorskHelsenett/ror/pkg/telemetry/rortracer"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
)

// DefaultTimeout defines the default HTTP request timeout duration
var DefaultTimeout = 60 * time.Second

// HTTPError describes a rejected HTTP response. It is returned consistently for
// every status outside 200-399, independently of the request method or endpoint.
type HTTPError struct {
	StatusCode int
	Method     string
	URL        string
	// RetryAfter is zero when the response did not impose a retry delay.
	RetryAfter time.Time
	// Message preserves the human-readable response error, including retry advice.
	Message string
}

func (e *HTTPError) Error() string {
	return e.Message
}

// HttpTransportClientParams encapsulates parameters for HTTP client requests
// with a key-value structure to enable flexible configuration options.
type HttpTransportClientParams struct {
	Key   HttpTransportClientOpts
	Value any
}

// HttpTransportClientOpts represents option types for HTTP client configuration.
type HttpTransportClientOpts string

// HttpTransportClientStatus tracks the connection state and version information
// for the HTTP transport client, including retry timing information.
type HttpTransportClientStatus struct {
	Established bool      `json:"established"` // Whether a connection has been established
	ApiVersion  string    `json:"api_version"` // Version of the remote API
	LibVersion  string    `json:"lib_version"` // Version of the client library
	RetryAfter  time.Time `json:"retry_after"` // Time after which to retry if rate limited
}

// Available client configuration options
const (
	HttpTransportClientOptsNoAuth        HttpTransportClientOpts = "NOAUTH"        // Skip authentication for this request
	HttpTransportClientOptsHeaders       HttpTransportClientOpts = "HEADERS"       // Add custom headers
	HttpTransportClientOptsQuery         HttpTransportClientOpts = "QUERY"         // Add query parameters
	HttpTransportClientTimeout           HttpTransportClientOpts = "TIMEOUT"       // Set request timeout
	HttpTransportClientOptsSkipPreflight HttpTransportClientOpts = "SKIPPREFLIGHT" // Bypass the RetryAfter preflight gate (e.g. for health probes)
	HttpTransportClientOptsMaxBytes      HttpTransportClientOpts = "MAXBYTES"      // Maximum response body size (int64) for GetRaw
)

// DefaultRawMaxBytes bounds GetRaw response bodies when HttpTransportClientOptsMaxBytes is not set.
const DefaultRawMaxBytes int64 = 1 << 20

// HttpTransportClientConfig defines the configuration for the HTTP transport client.
type HttpTransportClientConfig struct {
	// BaseURL is the base URL for the API, e.g., "https://api.example.com"
	BaseURL string

	// AuthProvider handles request authentication
	AuthProvider HttpTransportAuthProvider

	// Role identifies the client's purpose or role
	Role string

	// Version identifies the client version
	Version rorversion.RorVersion

	// EnforcePQCKeyExchange restricts connections to TLS 1.3 with hybrid
	// post-quantum key exchange (ML-KEM). Servers that cannot negotiate it are
	// rejected during the handshake.
	EnforcePQCKeyExchange bool
}

// HttpTransportAuthProvider is an interface that authentication providers must implement.
type HttpTransportAuthProvider interface {
	// AddAuthHeaders adds authentication headers to the request
	AddAuthHeaders(req *http.Request)

	// GetApiSecret returns the API secret for authentication
	GetApiSecret() string
}

// HttpTransportClient implements an HTTP client with authentication, status tracking,
// and standardized request/response handling.
type HttpTransportClient struct {
	Client *http.Client               // Underlying HTTP client
	Config *HttpTransportClientConfig // Client configuration
	Status *HttpTransportClientStatus // Client connection status
}

// NewHttpTransportClientStatus creates a new client status object with default values.
// The client starts as not established with unknown versions and no retry restrictions.
func NewHttpTransportClientStatus() *HttpTransportClientStatus {
	return &HttpTransportClientStatus{
		Established: false,
		ApiVersion:  "",
		LibVersion:  "",
		RetryAfter:  time.Time{},
	}
}

// NewHttpTransportClientConfig creates a new configuration object for the HTTP transport client
// The constructor allows for validation of parameters like BaseURL to stop some of the faulty configuration possibilities.
//
// # BaseURL is the base URL for the API
// Example: https://api.example.com
//
// # AuthProvider is the provider for the authentication
//
// # Role is the role of the client
//
// # Version is the version of the client.
func NewHttpTransportClientConfig(baseUrl string, authProvider HttpTransportAuthProvider, role string, version rorversion.RorVersion) (*HttpTransportClientConfig, error) {
	config := HttpTransportClientConfig{
		BaseURL:      baseUrl,
		AuthProvider: authProvider,
		Role:         role,
		Version:      version,
	}

	err := config.ValidateUrl()
	if err != nil {
		return nil, fmt.Errorf("failed to validate provided url. %v", err)
	}

	return &config, nil
}

// validateUrl valides that BaseUrl provided passes at minimum a valid URL.
func (h *HttpTransportClientConfig) ValidateUrl() error {
	return validateUrl(h.BaseURL)
}

func NewHttpTransportClient(client *http.Client, config *HttpTransportClientConfig, status *HttpTransportClientStatus) *HttpTransportClient {
	if config.EnforcePQCKeyExchange {
		client.Transport = enforcePQCKeyExchange(client.Transport)
	}
	client.Transport = otelhttp.NewTransport(client.Transport)

	hClient := HttpTransportClient{
		Client: client,
		Config: config,
		Status: status,
	}

	return &hClient
}

type rejectingTransport struct {
	err error
}

func (t rejectingTransport) RoundTrip(*http.Request) (*http.Response, error) {
	return nil, t.err
}

// enforcePQCKeyExchange returns a copy of rt restricted to TLS 1.3 with hybrid
// ML-KEM key exchange. It copies rather than mutates because the caller's transport,
// or http.DefaultTransport when rt is nil, may be shared with other clients.
func enforcePQCKeyExchange(rt http.RoundTripper) http.RoundTripper {
	if rt == nil {
		rt = http.DefaultTransport
	}
	transport, ok := rt.(*http.Transport)
	if !ok || transport == nil {
		return rejectingTransport{err: fmt.Errorf("cannot enforce PQC key exchange on transport type %T", rt)}
	}
	if transport.DialTLS != nil || transport.DialTLSContext != nil {
		return rejectingTransport{err: fmt.Errorf("cannot enforce PQC key exchange with custom TLS dialers")}
	}
	transport = transport.Clone()
	if transport.TLSClientConfig == nil {
		transport.TLSClientConfig = &tls.Config{}
	}
	transport.TLSClientConfig.MinVersion = tls.VersionTLS13
	// Hybrid groups only: each pairs ML-KEM with a classical curve, so the
	// connection stays secure if either half is broken. Pure ML-KEM groups are
	// deliberately excluded.
	transport.TLSClientConfig.CurvePreferences = []tls.CurveID{tls.X25519MLKEM768, tls.SecP256r1MLKEM768, tls.SecP384r1MLKEM1024}
	return transport
}

// GetRole returns the configured role of the client.
func (t *HttpTransportClientConfig) GetRole() string {
	return t.Role
}

// GetJSON performs a GET request with the provided context and unmarshals
// the JSON response into the out parameter.
// If an output is expected the "out" parameter MUST be a pointer.
func (t *HttpTransportClient) GetJSON(ctx context.Context, path string, out any, params ...HttpTransportClientParams) error {
	ctx, span := rortracer.StartSpan(ctx, "httpclient.GetJSON")
	defer span.End()
	if !skipPreflight(params...) {
		if err := t.PreflightCheck(); err != nil {
			return err
		}
	}
	req, err := http.NewRequestWithContext(ctx, "GET", t.Config.BaseURL+path, nil)
	if err != nil {
		return err
	}

	t.AddCommonHeaders(req)
	t.ParseParams(req, params...)

	res, err := t.Client.Do(req)
	if err != nil {
		return err
	}
	// Errors shpulød be handled in postflight to ensure that we also capture version information and set retry after status when applicable.
	//	if res.StatusCode > 399 || res.StatusCode < 200 {
	//		return fmt.Errorf("http error: %s from %s", res.Status, res.Request.URL)
	//	}
	defer func() {
		err := res.Body.Close()
		if err != nil {
			rlog.Errorc(ctx, "failed to close body", err)
		}
	}()

	err = t.handleResponse(res, out)
	if err != nil {
		return err
	}

	return nil
}

// PostJSON performs a POST request with the provided context and input,
// then unmarshals the JSON response into the out parameter.
// If an output is expected the "out" parameter MUST be a pointer.
func (t *HttpTransportClient) PostJSON(ctx context.Context, path string, in any, out any, params ...HttpTransportClientParams) error {
	ctx, span := rortracer.StartSpan(ctx, "httpclient.PostJSON")
	defer span.End()
	if err := t.PreflightCheck(); err != nil {
		return err
	}

	jsonData, err := json.Marshal(in)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, "POST", t.Config.BaseURL+path, bytes.NewBuffer(jsonData))
	if err != nil {
		return err
	}

	t.AddCommonHeaders(req)
	t.ParseParams(req, params...)
	t.Client.Timeout = time.Second * 60
	res, err := t.Client.Do(req)
	if err != nil {
		return err
	}
	defer func() {
		err := res.Body.Close()
		if err != nil {
			rlog.Errorc(ctx, "failed to close body", err)
		}
	}()

	err = t.handleResponse(res, out)
	if err != nil {
		return err
	}

	return nil
}

// PatchJSON performs a PATCH request with the provided context and input,
// then unmarshals the JSON response into the out parameter.
// If an output is expected the "out" parameter MUST be a pointer.
func (t *HttpTransportClient) PatchJSON(ctx context.Context, path string, in any, out any, params ...HttpTransportClientParams) error {
	ctx, span := rortracer.StartSpan(ctx, "httpclient.PatchJSON")
	defer span.End()
	if err := t.PreflightCheck(); err != nil {
		return err
	}

	jsonData, err := json.Marshal(in)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, "PATCH", t.Config.BaseURL+path, bytes.NewBuffer(jsonData))
	if err != nil {
		return err
	}

	t.AddCommonHeaders(req)
	t.ParseParams(req, params...)

	res, err := t.Client.Do(req)
	if err != nil {
		return err
	}
	defer func() {
		err = res.Body.Close()
		if err != nil {
			rlog.Errorc(ctx, "failed to close body", err)
		}
	}()

	err = t.handleResponse(res, out)
	if err != nil {
		return err
	}

	return nil
}

// PutJSON performs a PUT request with the provided context and input,
// then unmarshals the JSON response into the out parameter.
// If an output is expected the "out" parameter MUST be a pointer.
func (t *HttpTransportClient) PutJSON(ctx context.Context, path string, in any, out any, params ...HttpTransportClientParams) error {
	ctx, span := rortracer.StartSpan(ctx, "httpclient.PutJSON")
	defer span.End()
	if err := t.PreflightCheck(); err != nil {
		return err
	}
	jsonData, err := json.Marshal(in)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, "PUT", t.Config.BaseURL+path, bytes.NewBuffer(jsonData))
	if err != nil {
		return err
	}

	t.AddCommonHeaders(req)
	t.ParseParams(req, params...)

	res, err := t.Client.Do(req)
	if err != nil {
		return err
	}
	defer func() {
		err := res.Body.Close()
		if err != nil {
			rlog.Errorc(ctx, "failed to close body", err)
		}
	}()

	err = t.handleResponse(res, out)
	if err != nil {
		return err
	}

	return nil
}

// Delete performs a DELETE request with the provided context and
// unmarshals the JSON response into the out parameter.
// If an output is expected the "out" parameter MUST be a pointer.
func (t *HttpTransportClient) Delete(ctx context.Context, path string, out any, params ...HttpTransportClientParams) error {
	ctx, span := rortracer.StartSpan(ctx, "httpclient.Delete")
	defer span.End()
	if err := t.PreflightCheck(); err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, "DELETE", t.Config.BaseURL+path, nil)
	if err != nil {
		return err
	}

	t.AddCommonHeaders(req)
	t.ParseParams(req, params...)

	res, err := t.Client.Do(req)
	if err != nil {
		return err
	}
	defer func() {
		err := res.Body.Close()
		if err != nil {
			rlog.Errorc(ctx, "failed to close body", err)
		}
	}()

	err = t.handleResponse(res, out)
	if err != nil {
		return err
	}

	return nil
}

// Head performs a HEAD request with the provided context and returns
// the response headers and status code.
func (t *HttpTransportClient) Head(ctx context.Context, path string, params ...HttpTransportClientParams) (http.Header, int, error) {
	ctx, span := rortracer.StartSpan(ctx, "httpclient.Head")
	defer span.End()
	if err := t.PreflightCheck(); err != nil {
		return nil, -1, err
	}
	req, err := http.NewRequestWithContext(ctx, "HEAD", t.Config.BaseURL+path, nil)
	if err != nil {
		return nil, -1, err
	}

	t.AddCommonHeaders(req)
	t.ParseParams(req, params...)

	res, err := t.Client.Do(req)
	if err != nil {
		return nil, -1, err
	}
	defer func() {
		err := res.Body.Close()
		if err != nil {
			rlog.Errorc(ctx, "failed to close body", err)
		}
	}()

	err = t.handleResponse(res, nil)
	if err != nil {
		return nil, -1, err
	}

	return res.Header, res.StatusCode, nil
}

// RawResponse is an undecoded HTTP response with a bounded body.
type RawResponse struct {
	StatusCode int
	Header     http.Header
	Body       []byte
}

// GetRaw performs a GET request and returns the response body without decoding it.
// Bodies larger than HttpTransportClientOptsMaxBytes (default DefaultRawMaxBytes)
// are rejected. 304 Not Modified is returned with an
// empty body. Compressed responses are transparently decoded by the HTTP transport.
// An Accept header supplied through params replaces the default JSON Accept header.
func (t *HttpTransportClient) GetRaw(ctx context.Context, path string, params ...HttpTransportClientParams) (*RawResponse, error) {
	ctx, span := rortracer.StartSpan(ctx, "httpclient.GetRaw")
	defer span.End()
	maxBytes, err := rawMaxBytes(params...)
	if err != nil {
		return nil, err
	}
	if !skipPreflight(params...) {
		if err := t.PreflightCheck(); err != nil {
			return nil, err
		}
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, t.Config.BaseURL+path, nil)
	if err != nil {
		return nil, err
	}

	t.AddCommonHeaders(req)
	req.Header.Del("Content-Type")
	req.Header.Del("Accept")
	t.ParseParams(req, params...)
	if req.Header.Get("Accept") == "" {
		req.Header.Set("Accept", "application/json")
	}

	res, err := t.Client.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() {
		err := res.Body.Close()
		if err != nil {
			rlog.Errorc(ctx, "failed to close body", err)
		}
	}()

	if err := t.postflightCheck(res); err != nil {
		return nil, err
	}
	body, err := io.ReadAll(io.LimitReader(res.Body, maxBytes+1))
	if err != nil {
		return nil, err
	}
	if int64(len(body)) > maxBytes {
		return nil, fmt.Errorf("response body from %s exceeds %d bytes", res.Request.URL.Path, maxBytes)
	}
	return &RawResponse{StatusCode: res.StatusCode, Header: res.Header, Body: body}, nil
}

func rawMaxBytes(params ...HttpTransportClientParams) (int64, error) {
	maxBytes := DefaultRawMaxBytes
	for _, param := range params {
		if param.Key != HttpTransportClientOptsMaxBytes {
			continue
		}
		value, ok := param.Value.(int64)
		if !ok || value <= 0 || value == 1<<63-1 {
			return 0, fmt.Errorf("%s must be an int64 between 1 and MaxInt64-1", HttpTransportClientOptsMaxBytes)
		}
		maxBytes = value
	}
	return maxBytes, nil
}

// skipPreflight reports whether the request params request bypassing the
// PreflightCheck RetryAfter gate. This is used by health probes so that a
// throttled resource path does not also block liveness reachability checks.
func skipPreflight(params ...HttpTransportClientParams) bool {
	for _, param := range params {
		if param.Key == HttpTransportClientOptsSkipPreflight {
			return true
		}
	}
	return false
}

// PreflightCheck verifies if the client is ready to make a request by checking
// if rate limiting is in effect via the RetryAfter timestamp.
func (t *HttpTransportClient) PreflightCheck() error {
	// if t.Status == nil {
	// 	t.Status = NewHttpTransportClientStatus()
	// }
	if !t.Status.RetryAfter.IsZero() {
		if t.Status.RetryAfter.After(time.Now()) {
			return fmt.Errorf("preflight failed, retry after is set and not expired: %s", t.Status.RetryAfter.Format(time.RFC3339))
		}
		t.Status.RetryAfter = time.Time{} // Reset retry after if it has expired
	}
	return nil
}

// getRetryAfterHeader retrieves the "Retry-After" header from the response.
// It returns a time.Time value indicating when the client should retry the request.
// The header can be in either RFC1123 format or as an integer representing seconds.
// If the header is not present, it defaults to the variable DefaultTimeout (60 seconds from now).
// This is useful for handling rate limiting or service unavailability scenarios.
func (t *HttpTransportClient) getRetryAfterHeader(res *http.Response) time.Time {
	retryAfter := res.Header.Get("Retry-After")

	if retryAfter == "" {
		// Return default offset of 60 seconds if no Retry-After header found
		return time.Now().Add(DefaultTimeout)
	}

	// Try to parse as RFC1123 time format first
	retryAfterTime, err := time.Parse(time.RFC1123, retryAfter)
	if err == nil {
		return retryAfterTime
	}

	// Try to parse as seconds (integer)
	seconds, err := strconv.Atoi(retryAfter)
	if err != nil {
		// If both parsing attempts fail, return default offset
		return time.Now().Add(DefaultTimeout)
	}

	// Convert seconds to time offset from now
	return time.Now().Add(time.Duration(seconds) * time.Second)
}

// HandleNonOk processes HTTP responses with non-successful status codes and returns appropriate errors.
// It handles different HTTP error status codes with specific behavior:
//
// - For 503 (Service Unavailable) and 429 (Too Many Requests): Sets retry-after time from response headers
// - For 401 (Unauthorized): Sets default retry timeout and returns authentication error message
// - For 403 (Forbidden): Sets default retry timeout and returns permission error message
// - For other 4xx/5xx errors: Returns generic HTTP error
//
// The function updates the client's Status.RetryAfter field for rate limiting and throttling scenarios.
// Returns nil if the response status code indicates success (200-399).
//
// Parameters:
//   - res: HTTP response to process
//
// Returns:
//   - error: *HTTPError for rejected responses, nil for accepted responses
func (t *HttpTransportClient) HandleNonOk(res *http.Response) error {
	if res.StatusCode >= 200 && res.StatusCode <= 399 {
		return nil
	}
	responseErr := &HTTPError{
		StatusCode: res.StatusCode,
		Method:     res.Request.Method,
		URL:        res.Request.URL.String(),
		Message:    fmt.Sprintf("http error: %s from %s", res.Status, res.Request.URL),
	}
	switch {
	case res.StatusCode == http.StatusServiceUnavailable || res.StatusCode == http.StatusTooManyRequests:
		responseErr.RetryAfter = t.getRetryAfterHeader(res)
		responseErr.Message += fmt.Sprintf(" (retry after: %s)", responseErr.RetryAfter.Format(time.RFC3339))
	case res.StatusCode == http.StatusUnauthorized && res.Request.Method != http.MethodHead:
		responseErr.RetryAfter = time.Now().Add(DefaultTimeout)
		responseErr.Message += " (unauthorized, check your authentication) Connection throttled"
	case res.StatusCode == http.StatusForbidden && res.Request.Method != http.MethodHead:
		responseErr.RetryAfter = time.Now().Add(DefaultTimeout)
		responseErr.Message += " (forbidden, check your permissions) Connection throttled"
	}
	if !responseErr.RetryAfter.IsZero() {
		t.Status.RetryAfter = responseErr.RetryAfter
	}
	return responseErr
}

// postflightCheck is a placeholder for any postflight checks that might be needed after a request.
func (t *HttpTransportClient) postflightCheck(res *http.Response) error {
	if err := t.HandleNonOk(res); err != nil {
		return err
	}
	//TODO: add constants for header names
	t.Status.ApiVersion = res.Header.Get("x-ror-version")
	t.Status.LibVersion = res.Header.Get("x-ror-libver")
	// If the response is successful, reset the retry after status
	t.Status.RetryAfter = time.Time{}
	t.Status.Established = true

	return nil
}

// handleResponse processes the HTTP response, checking for errors and unmarshalling the body into the provided output variable.
// It handles both JSON and plain text responses, ensuring the output variable is a pointer.
// If the response is successful (2xx status code), it reads the body and unmarshals it into the provided output variable.
// If the response is not successful, it checks for errors and returns an appropriate error message.
func (t *HttpTransportClient) handleResponse(res *http.Response, out any) error {

	if err := t.postflightCheck(res); err != nil {
		return err
	}

	// If no output is expected, return early
	if out == nil {
		return nil
	}

	// If no output is expected, return early
	if res.StatusCode == http.StatusNoContent {
		return nil
	}

	v := reflect.ValueOf(out)
	if v.Kind() != reflect.Pointer || v.IsNil() {
		return fmt.Errorf("out must be a pointer and not nil")
	}

	body, err := io.ReadAll(res.Body)
	if err != nil {
		return err
	}

	if res.Header.Get("Content-Type") == "text/plain" {
		if v.Elem().Kind() != reflect.String {
			rlog.Infof("something went wrong, server returned text/plain (%s) but we expected a %s", string(body), v.Elem().Kind().String())
			return fmt.Errorf("out must be a pointer to a string as the content type is text/plain")
		}
		v.Elem().Set(reflect.ValueOf(string(body)))
		return nil
	}

	err = json.Unmarshal(body, out)
	if err != nil {
		return err
	}

	return nil
}

func (t *HttpTransportClient) AddAuthHeaders(req *http.Request) {
	t.Config.AuthProvider.AddAuthHeaders(req)
}

// AddCommonHeaders adds common headers to the request
func (t *HttpTransportClient) AddCommonHeaders(req *http.Request) {
	req.Header.Set("User-Agent", fmt.Sprintf("%s - %s (%s)", t.Config.Role, t.Config.Version.GetVersion(), t.Config.Version.GetCommit()))
	req.Header.Add("Accept", `application/json`)
	req.Header.Add("Content-Type", `application/json`)
}

func (t *HttpTransportClient) ParseParams(req *http.Request, params ...HttpTransportClientParams) {
	var noAuth bool
	if len(params) != 0 {
		for _, param := range params {
			switch param.Key {
			case HttpTransportClientOptsNoAuth:
				noAuth = true
			case HttpTransportClientOptsHeaders:
				for key, value := range param.Value.(map[string]string) {
					req.Header.Add(key, value)
				}
			case HttpTransportClientOptsQuery:
				q := req.URL.Query()
				for key, value := range param.Value.(map[string]string) {
					q.Add(key, value)
				}
				req.URL.RawQuery = q.Encode()
			case HttpTransportClientTimeout:
				t.Client.Timeout = param.Value.(time.Duration)
			}

		}
	}
	if !noAuth {
		t.AddAuthHeaders(req)
	}
}

func (t *HttpTransportClientStatus) IsEstablished() bool {
	return t.Established
}
func (t *HttpTransportClientStatus) GetApiVersion() string {
	return t.ApiVersion
}
func (t *HttpTransportClientStatus) GetLibVersion() string {
	return t.LibVersion
}

func validateUrl(baseUrl string) error {
	_, err := url.ParseRequestURI(baseUrl)
	return err
}

// Example of creating and using the HTTP transport client:
//
// config := &httpclient.HttpTransportClientConfig{
//     BaseURL:      "https://api.example.com",
//     AuthProvider: myAuthProvider,
//     Role:         "api-client",
//     Version:      myRorVersion,
// }
//
// client := &httpclient.HttpTransportClient{
//     Client: &http.Client{Timeout: httpclient.DefaultTimeout},
//     Config: config,
//     Status: httpclient.NewHttpTransportClientStatus(),
// }
//
// var response MyResponseType
// err := client.GetJSON("/endpoint", &response, httpclient.HttpTransportClientParams{
//     Key:   httpclient.HttpTransportClientOptsHeaders,
//     Value: map[string]string{"X-Custom-Header": "value"},
//
