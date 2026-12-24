package stdlib

import (
	"context"
	"errors"
	"fmt"
	"io"
	"math"
	"net"
	"net/http"
	"time"
)

// NetPolicy ist eine optionale Sicherheitsrichtlinie für ausgehende
// Netzwerkzugriffe. Sie wird ausschließlich über den Ausführungskontext der VM
// bereitgestellt; ohne Kontext bleibt das bisherige Verhalten unverändert.
type NetPolicy interface {
	// HTTPClient liefert einen Client, der geprüfte Verbindungen herstellt
	// und Weiterleitungen erneut prüft.
	HTTPClient(timeout time.Duration) *http.Client
	// DialContext verbindet ausschließlich zu einer zuvor geprüften Adresse.
	DialContext(ctx context.Context, network, address string) (net.Conn, error)
	// ValidateResolvedIPs prüft die von DNS-Funktionen gelieferten Adressen.
	ValidateResolvedIPs(ips []net.IP) error
}

// networkPolicyProvider ist der Ausführungskontext (z. B. *web.Context in
// VBXW), der eine NetPolicy bereitstellt.
type networkPolicyProvider interface {
	NetworkPolicy() any
}

func networkPolicy(execCtx any) NetPolicy {
	if execCtx == nil {
		return nil
	}
	if provider, ok := execCtx.(networkPolicyProvider); ok {
		if policy, ok := provider.NetworkPolicy().(NetPolicy); ok {
			return policy
		}
	}
	if policy, ok := execCtx.(NetPolicy); ok {
		return policy
	}
	return nil
}

func newHTTPClient(execCtx any, timeout time.Duration) *http.Client {
	if policy := networkPolicy(execCtx); policy != nil {
		return policy.HTTPClient(timeout)
	}
	return &http.Client{Timeout: timeout}
}

// retryableNetworkError nutzt eine optionale Klassifizierung der Richtlinie.
// Ohne Richtlinie werden Fehler wie bisher wiederholt.
func retryableNetworkError(execCtx any, err error) bool {
	if err == nil {
		return true
	}
	if classifier, ok := networkPolicy(execCtx).(interface{ Retryable(error) bool }); ok {
		return classifier.Retryable(err)
	}
	return true
}

// classifyNetworkError überlässt einer optionalen Richtlinie die Einordnung
// eines Netzwerkfehlers (z. B. Timeout, DNS-/Verbindungsfehler). Ohne
// Richtlinie bleibt der Fehler unverändert.
func classifyNetworkError(execCtx any, err error) error {
	if err == nil {
		return nil
	}
	if classifier, ok := networkPolicy(execCtx).(interface{ ClassifyError(error) error }); ok {
		return classifier.ClassifyError(err)
	}
	return err
}

// responseLimitPolicy ist eine optionale Erweiterung der NetPolicy für
// VBXW. Ohne Umsetzung bleiben Antwortgrößen unbegrenzt (bisheriges Verhalten).
type responseLimitPolicy interface {
	MaxResponseSize() int64
	MaxDownloadSize() int64
}

func responseLimits(execCtx any) (response, download int64) {
	if limiter, ok := networkPolicy(execCtx).(responseLimitPolicy); ok {
		return limiter.MaxResponseSize(), limiter.MaxDownloadSize()
	}
	return 0, 0
}

type responseTooLargeError struct {
	limit    int64
	download bool
}

func (e *responseTooLargeError) Error() string {
	if e.download {
		return fmt.Sprintf("Datei überschreitet die maximale Größe von %d Bytes (security.net.max_download_size)", e.limit)
	}
	return fmt.Sprintf("HTTP-Antwort überschreitet die maximale Größe von %d Bytes (security.net.max_response_size)", e.limit)
}

func isResponseTooLargeError(err error) bool {
	var target *responseTooLargeError
	return errors.As(err, &target)
}

// readResponseBody liest eine HTTP-Antwort in den Speicher und bricht beim
// Überschreiten von security.net.max_response_size ab. Gezählt werden die
// tatsächlich gelieferten Bytes (bei gzip automatisch dekomprimiert).
func readResponseBody(execCtx any, resp *http.Response) ([]byte, error) {
	limit, _ := responseLimits(execCtx)
	if limit <= 0 || limit == math.MaxInt64 {
		return io.ReadAll(resp.Body)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil {
		return data, err
	}
	if int64(len(data)) > limit {
		return nil, &responseTooLargeError{limit: limit}
	}
	return data, nil
}

// copyDownloadBody kopiert eine Download-Antwort direkt in die Zieldatei und
// bricht beim Überschreiten von security.net.max_download_size ab.
func copyDownloadBody(execCtx any, dst io.Writer, src io.Reader) (int64, error) {
	_, limit := responseLimits(execCtx)
	if limit <= 0 || limit == math.MaxInt64 {
		return io.Copy(dst, src)
	}
	written, err := io.Copy(dst, io.LimitReader(src, limit+1))
	if err != nil {
		return written, err
	}
	if written > limit {
		return written, &responseTooLargeError{limit: limit, download: true}
	}
	return written, nil
}
