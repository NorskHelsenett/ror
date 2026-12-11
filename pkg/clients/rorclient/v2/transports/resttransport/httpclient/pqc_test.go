package httpclient_test

import (
	"crypto/tls"
	"net/http"
	"net/http/httptest"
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
