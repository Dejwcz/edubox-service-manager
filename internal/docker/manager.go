package docker

import (
    "errors"
    "sync"

    "edubox-service-manager/internal/models"
)

type ServiceState string

const (
    StateStopped ServiceState = "stopped"
    StateRunning ServiceState = "running"
)

type ServiceStatus struct {
    ID    string       `json:"id"`
    State ServiceState `json:"state"`
}

type Manager struct {
    mu       sync.Mutex
    services map[string]models.InfraService
    status   map[string]ServiceStatus
}

func NewDockerManager(services []models.InfraService) *Manager {
    status := make(map[string]ServiceStatus)
    svcMap := make(map[string]models.InfraService)
    for _, svc := range services {
        svcMap[svc.ID] = svc
        status[svc.ID] = ServiceStatus{ID: svc.ID, State: StateStopped}
    }

    return &Manager{
        services: svcMap,
        status:   status,
    }
}

func (m *Manager) StartAll() error {
    m.mu.Lock()
    defer m.mu.Unlock()

    for id := range m.status {
        m.status[id] = ServiceStatus{ID: id, State: StateRunning}
    }
    return nil
}

func (m *Manager) StopAll() error {
    m.mu.Lock()
    defer m.mu.Unlock()

    for id := range m.status {
        m.status[id] = ServiceStatus{ID: id, State: StateStopped}
    }
    return nil
}

func (m *Manager) StartService(id string) error {
    m.mu.Lock()
    defer m.mu.Unlock()

    if _, ok := m.status[id]; !ok {
        return errors.New("unknown service")
    }
    m.status[id] = ServiceStatus{ID: id, State: StateRunning}
    return nil
}

func (m *Manager) StopService(id string) error {
    m.mu.Lock()
    defer m.mu.Unlock()

    if _, ok := m.status[id]; !ok {
        return errors.New("unknown service")
    }
    m.status[id] = ServiceStatus{ID: id, State: StateStopped}
    return nil
}

func (m *Manager) Status(id string) (ServiceStatus, bool) {
    m.mu.Lock()
    defer m.mu.Unlock()

    status, ok := m.status[id]
    return status, ok
}

func (m *Manager) StatusAll() []ServiceStatus {
    m.mu.Lock()
    defer m.mu.Unlock()

    out := make([]ServiceStatus, 0, len(m.status))
    for _, status := range m.status {
        out = append(out, status)
    }
    return out
}
