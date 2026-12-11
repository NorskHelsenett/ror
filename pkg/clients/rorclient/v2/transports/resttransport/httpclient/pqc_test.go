package httpclient_test

import (
	"context"
	"crypto/tls"
	"net"
	"net/http"
	"net/http/httptest"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/NorskHelsenett/ror/pkg/clients/rorclient/v2/transports/resttransport/httpauthprovider"
	"github.com/NorskHelsenett/ror/pkg/clients/rorclient/v2/transports/resttransport/httpclient"
)

func TestNewHttpTransportClientPQCKeyExchange(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		enforce   bool
		serverTLS *tls.Config
		wantErr   bool
		wantCurve tls.CurveID
	}{
		{
			name:      "enforced and server supports ML-KEM",
			enforce:   true,
			serverTLS: &tls.Config{},
			wantCurve: tls.X25519MLKEM768,
		},
		{
			name:      "enforced and server only supports P-384 hybrid",
			enforce:   true,
			serverTLS: &tls.Config{CurvePreferences: []tls.CurveID{tls.SecP384r1MLKEM1024}},
			wantCurve: tls.SecP384r1MLKEM1024,
		},
		{
			name:      "enforced and server only supports TLS 1.2",
			enforce:   true,
			serverTLS: &tls.Config{MaxVersion: tls.VersionTLS12},
			wantErr:   true,
		},
		{
			name:      "enforced and server only supports classical curves",
			enforce:   true,
			serverTLS: &tls.Config{CurvePreferences: []tls.CurveID{tls.X25519}},
			wantErr:   true,
		},
		{
			name:      "not enforced and server only supports TLS 1.2",
			serverTLS: &tls.Config{MaxVersion: tls.VersionTLS12},
		},
		{
			name:      "not enforced and server only supports classical curves",
			serverTLS: &tls.Config{CurvePreferences: []tls.CurveID{tls.X25519}},
			wantCurve: tls.X25519,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			var gotCurve tls.CurveID
			server := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				gotCurve = r.TLS.CurveID
			}))
			server.TLS = tt.serverTLS
			server.StartTLS()
			t.Cleanup(server.Close)

			// server.Client trusts the test certificate, so a handshake failure
			// can only come from the enforced version and curve settings.
			client := httpclient.NewHttpTransportClient(server.Client(), &httpclient.HttpTransportClientConfig{
				BaseURL:               server.URL,
				AuthProvider:          httpauthprovider.NewNoAuthprovider(),
				EnforcePQCKeyExchange: tt.enforce,
			}, httpclient.NewHttpTransportClientStatus())

			err := client.GetJSON(t.Context(), "/", nil)

			if (err != nil) != tt.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantCurve != 0 && gotCurve != tt.wantCurve {
				t.Errorf("negotiated curve = %v, want %v", gotCurve, tt.wantCurve)
			}
		})
	}
}

// TestNewHttpTransportClientPQCOffersOnlyHybridGroups checks the documented
// hybrid-only policy: pure ML-KEM groups must never be offered. It lists the
// allowed groups rather than naming forbidden ones, so it compiles on runtimes
// that lack pure ML-KEM constants.
func TestNewHttpTransportClientPQCOffersOnlyHybridGroups(t *testing.T) {
	t.Parallel()

	hybrid := []tls.CurveID{tls.X25519MLKEM768, tls.SecP256r1MLKEM768, tls.SecP384r1MLKEM1024}
	offered := make(chan []tls.CurveID, 1)
	server := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	server.TLS = &tls.Config{GetConfigForClient: func(hello *tls.ClientHelloInfo) (*tls.Config, error) {
		offered <- hello.SupportedCurves
		return nil, nil
	}}
	server.StartTLS()
	t.Cleanup(server.Close)

	client := httpclient.NewHttpTransportClient(server.Client(), &httpclient.HttpTransportClientConfig{
		BaseURL:               server.URL,
		AuthProvider:          httpauthprovider.NewNoAuthprovider(),
		EnforcePQCKeyExchange: true,
	}, httpclient.NewHttpTransportClientStatus())
	if err := client.GetJSON(t.Context(), "/", nil); err != nil {
		t.Fatalf("request failed: %v", err)
	}

	for _, curve := range <-offered {
		if !slices.Contains(hybrid, curve) {
			t.Errorf("client offered non-hybrid group %v", curve)
		}
	}
}

type countingTransport struct {
	delegate http.RoundTripper
	calls    atomic.Int32
}

func (t *countingTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	t.calls.Add(1)
	return t.delegate.RoundTrip(req)
}

func TestNewHttpTransportClientPQCRejectsUnenforceableTransports(t *testing.T) {
	t.Parallel()

	for _, kind := range []string{"wrapped", "DialTLS", "DialTLSContext", "both dialers"} {
		for _, enforce := range []bool{false, true} {
			t.Run(kind+"/enforced="+strconv.FormatBool(enforce), func(t *testing.T) {
				t.Parallel()
				var requests, calls atomic.Int32
				server := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					requests.Add(1)
				}))
				server.TLS = &tls.Config{MaxVersion: tls.VersionTLS12}
				server.StartTLS()
				t.Cleanup(server.Close)

				httpClient := server.Client()
				transport := httpClient.Transport.(*http.Transport).Clone()
				var wrapped *countingTransport
				switch kind {
				case "wrapped":
					wrapped = &countingTransport{delegate: transport}
					httpClient.Transport = wrapped
				default:
					if kind == "DialTLS" || kind == "both dialers" {
						transport.DialTLS = func(network, addr string) (net.Conn, error) {
							calls.Add(1)
							return tls.Dial(network, addr, transport.TLSClientConfig)
						}
					}
					if kind == "DialTLSContext" || kind == "both dialers" {
						transport.DialTLSContext = func(ctx context.Context, network, addr string) (net.Conn, error) {
							calls.Add(1)
							return (&tls.Dialer{Config: transport.TLSClientConfig}).DialContext(ctx, network, addr)
						}
					}
					httpClient.Transport = transport
				}

				client := httpclient.NewHttpTransportClient(httpClient, &httpclient.HttpTransportClientConfig{
					BaseURL:               server.URL,
					AuthProvider:          httpauthprovider.NewNoAuthprovider(),
					EnforcePQCKeyExchange: enforce,
				}, httpclient.NewHttpTransportClientStatus())
				err := client.GetJSON(t.Context(), "/", nil)
				if wrapped != nil && (wrapped.calls.Load() == 0) != enforce {
					t.Errorf("wrapped transport calls = %d, enforced = %t", wrapped.calls.Load(), enforce)
				}
				if enforce {
					if err == nil || !strings.Contains(err.Error(), "cannot enforce PQC") {
						t.Fatalf("expected PQC enforcement error, got %v", err)
					}
					if got := requests.Load(); got != 0 {
						t.Errorf("server received %d requests", got)
					}
					if got := calls.Load(); got != 0 {
						t.Errorf("custom TLS dialer called %d times", got)
					}
				} else {
					if err != nil {
						t.Fatalf("request without enforcement failed: %v", err)
					}
					if got := requests.Load(); got != 1 {
						t.Errorf("server received %d requests, want 1", got)
					}
					if kind != "wrapped" && calls.Load() == 0 {
						t.Error("custom TLS dialer was not called")
					}
				}
			})
		}
	}
}

func TestNewHttpTransportClientPQCRejectsNilTransport(t *testing.T) {
	t.Parallel()

	var transport *http.Transport
	client := httpclient.NewHttpTransportClient(&http.Client{Transport: transport}, &httpclient.HttpTransportClientConfig{
		BaseURL:               "https://example.test",
		AuthProvider:          httpauthprovider.NewNoAuthprovider(),
		EnforcePQCKeyExchange: true,
	}, httpclient.NewHttpTransportClientStatus())
	err := client.GetJSON(t.Context(), "/", nil)
	if err == nil || !strings.Contains(err.Error(), "cannot enforce PQC") {
		t.Fatalf("expected PQC enforcement error, got %v", err)
	}
}

func TestNewHttpTransportClientPQCKeyExchangeLeavesSharedTransportsUntouched(t *testing.T) {
	t.Parallel()

	callerTLS := &tls.Config{ServerName: "example.test"}
	callerTransport := &http.Transport{TLSClientConfig: callerTLS}
	config := &httpclient.HttpTransportClientConfig{EnforcePQCKeyExchange: true}

	httpclient.NewHttpTransportClient(&http.Client{Transport: callerTransport}, config, httpclient.NewHttpTransportClientStatus())
	httpclient.NewHttpTransportClient(&http.Client{}, config, httpclient.NewHttpTransportClientStatus())

	if callerTransport.TLSClientConfig != callerTLS || callerTLS.MinVersion != 0 || callerTLS.CurvePreferences != nil {
		t.Errorf("caller transport was modified: MinVersion=%v CurvePreferences=%v", callerTLS.MinVersion, callerTLS.CurvePreferences)
	}
	// net/http may populate DefaultTransport's TLS config for HTTP/2 itself, so
	// only the fields this package sets are checked.
	if defaultTLS := http.DefaultTransport.(*http.Transport).TLSClientConfig; defaultTLS != nil && (defaultTLS.MinVersion != 0 || defaultTLS.CurvePreferences != nil) {
		t.Errorf("http.DefaultTransport was modified: MinVersion=%v CurvePreferences=%v", defaultTLS.MinVersion, defaultTLS.CurvePreferences)
	}
}
