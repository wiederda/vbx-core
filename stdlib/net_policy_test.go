package stdlib

import (
	"bytes"
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	valpkg "vbx-core/value"
)

// unlimitedNetPolicy entspricht einer Richtlinie anderer VBX-Produkte, die
// nur die NetPolicy-Schnittstelle nutzt und keine Antwortgrenzen setzt.
type unlimitedNetPolicy struct{}

func (unlimitedNetPolicy) HTTPClient(timeout time.Duration) *http.Client {
	return &http.Client{Timeout: timeout}
}

func (unlimitedNetPolicy) DialContext(ctx context.Context, network, address string) (net.Conn, error) {
	var d net.Dialer
	return d.DialContext(ctx, network, address)
}

func (unlimitedNetPolicy) ValidateResolvedIPs([]net.IP) error { return nil }

func TestNetGetWithoutResponseLimitIsUnlimited(t *testing.T) {
	payload := bytes.Repeat([]byte("n"), 2*1024*1024)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(payload)
	}))
	defer server.Close()

	info, ok := Lookup("net.Get")
	if !ok {
		t.Fatal("net.Get ist nicht registriert")
	}
	for _, tc := range []struct {
		name string
		ctx  any
	}{
		{"ohne Kontext", nil},
		{"mit NetPolicy ohne Grenze", unlimitedNetPolicy{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			res := Invoke(info, tc.ctx, []valpkg.Value{valpkg.StrVal(server.URL)})
			if res.Kind == valpkg.KindError {
				t.Fatalf("net.Get: %s", res.Str)
			}
			if res.Kind != valpkg.KindStr || len(res.Str) != len(payload) {
				t.Fatalf("Antwort hat %d Bytes, erwartet %d", len(res.Str), len(payload))
			}
		})
	}
}
