package health

import (
    "fmt"
    "net"
    "net/http"
    "time"

    "edubox-service-manager/internal/models"
)

type HealthStatus string

const (
    HealthHealthy   HealthStatus = "healthy"
    HealthUnhealthy HealthStatus = "unhealthy"
)

type Checker struct {
    timeout time.Duration
}

func NewHealthChecker(timeout time.Duration) *Checker {
    return &Checker{timeout: timeout}
}

func (hc *Checker) CheckHTTP(url string) HealthStatus {
    client := http.Client{Timeout: hc.timeout}
    resp, err := client.Get(url)
    if err != nil {
        return HealthUnhealthy
    }
    defer resp.Body.Close()

    if resp.StatusCode >= 200 && resp.StatusCode < 400 {
        return HealthHealthy
    }
    return HealthUnhealthy
}

func (hc *Checker) CheckTCP(host string, port int) HealthStatus {
    addr := fmt.Sprintf("%s:%d", host, port)
    conn, err := net.DialTimeout("tcp", addr, hc.timeout)
    if err != nil {
        return HealthUnhealthy
    }
    _ = conn.Close()
    return HealthHealthy
}

func (hc *Checker) CheckNow(service models.Service) HealthStatus {
    if service.HealthEndpoint != "" {
        url := fmt.Sprintf("http://127.0.0.1:%d%s", service.Port, service.HealthEndpoint)
        return hc.CheckHTTP(url)
    }
    if service.Port > 0 {
        return hc.CheckTCP("127.0.0.1", service.Port)
    }
    return HealthUnhealthy
}
