package health

import (
    "net"
    "net/http"
    "net/http/httptest"
    "testing"
    "time"

    "github.com/stretchr/testify/require"
)

func TestHealthChecker_HTTP(t *testing.T) {
    srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        w.WriteHeader(http.StatusOK)
    }))
    defer srv.Close()

    hc := NewHealthChecker(2 * time.Second)
    status := hc.CheckHTTP(srv.URL)
    require.Equal(t, HealthHealthy, status)
}

func TestHealthChecker_TCP(t *testing.T) {
    ln, err := net.Listen("tcp", "127.0.0.1:0")
    require.NoError(t, err)
    defer ln.Close()

    addr := ln.Addr().(*net.TCPAddr)
    hc := NewHealthChecker(2 * time.Second)
    status := hc.CheckTCP(addr.IP.String(), addr.Port)
    require.Equal(t, HealthHealthy, status)
}
