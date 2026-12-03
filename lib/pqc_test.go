package lib

import (
	"crypto/tls"
	"crypto/x509"
	"net/http"
	"net/http/httptest"
	"testing"
)

func isMLKEM(c tls.CurveID) bool {
	switch c {
	case tls.X25519MLKEM768, tls.SecP256r1MLKEM768, tls.SecP384r1MLKEM1024, tls.MLKEM1024:
		return true
	default:
		return false
	}
}

// TestPQCDefaultTLSConfig keeps the client on Go's TLS defaults, which offer
// the post-quantum hybrid key exchanges X25519MLKEM768, SecP256r1MLKEM768 and
// SecP384r1MLKEM1024. Go's transport may carry an ALPN-only TLSClientConfig
// (NextProtos h2/http1.1); that is fine. A non-empty CurvePreferences without
// an ML-KEM group silently drops the hybrid, so fail on it.
func TestPQCDefaultTLSConfig(t *testing.T) {
	c, err := NewClientWithURL(testTokenValue, DefaultQuayURL)
	if err != nil {
		t.Fatalf("NewClientWithURL returned error: %v", err)
	}

	tr, ok := c.HTTPClient.Transport.(*http.Transport)
	if !ok {
		t.Fatalf("HTTP client transport is %T, want *http.Transport", c.HTTPClient.Transport)
	}

	if tr.TLSClientConfig == nil {
		return // Go defaults apply, which include ML-KEM.
	}

	if tr.TLSClientConfig.InsecureSkipVerify {
		t.Fatal("HTTP client disables certificate verification")
	}

	if curves := tr.TLSClientConfig.CurvePreferences; len(curves) > 0 {
		for _, c := range curves {
			if isMLKEM(c) {
				return
			}
		}
		t.Fatalf("CurvePreferences %v has no ML-KEM group; include tls.X25519MLKEM768 or update this test", curves)
	}
}

// TestPQCDefaultTLSNegotiatesMLKEM catches a downgrade from the go.mod go
// directive or GODEBUG=tlsmlkem=0. It dials directly because NewClientWithURL
// would not trust the test server's certificate.
func TestPQCDefaultTLSNegotiatesMLKEM(t *testing.T) {
	srv := httptest.NewTLSServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	defer srv.Close()

	pool := x509.NewCertPool()
	pool.AddCert(srv.Certificate())

	dialer := &tls.Dialer{Config: &tls.Config{RootCAs: pool, ServerName: "example.com"}}
	conn, err := dialer.DialContext(t.Context(), "tcp", srv.Listener.Addr().String())
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	defer func() { _ = conn.Close() }()

	tlsConn, ok := conn.(*tls.Conn)
	if !ok {
		t.Fatalf("connection is %T, want *tls.Conn", conn)
	}

	if got := tlsConn.ConnectionState().CurveID; got != tls.X25519MLKEM768 {
		t.Fatalf("negotiated key exchange %v, want X25519MLKEM768", got)
	}
}
