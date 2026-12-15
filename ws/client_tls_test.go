package ws

import (
	"crypto/tls"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"
	"time"
)

func TestConnectOffersPreGo126Groups(t *testing.T) {
	groups := make(chan []tls.CurveID, 1)
	server := httptest.NewUnstartedServer(http.NotFoundHandler())
	server.TLS = &tls.Config{GetConfigForClient: func(hello *tls.ClientHelloInfo) (*tls.Config, error) {
		select {
		case groups <- hello.SupportedCurves:
		default:
		}
		return nil, nil
	}}
	server.Config.ErrorLog = log.New(io.Discard, "", 0)
	server.StartTLS()
	defer server.Close()

	_, _ = Connect(t.Context(), "wss://"+server.Listener.Addr().String())

	want := []tls.CurveID{tls.X25519MLKEM768, tls.X25519, tls.CurveP256, tls.CurveP384, tls.CurveP521}
	select {
	case got := <-groups:
		if !slices.Equal(got, want) {
			t.Fatalf("ClientHello groups = %v, want %v", got, want)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("no ClientHello recorded")
	}
}
