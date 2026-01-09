package docker

import (
    "errors"
    "os/exec"
    "path/filepath"
    "strings"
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
    mu          sync.Mutex
    services    map[string]models.InfraService
    basePath    string
    composePath string
}

func NewDockerManager(services []models.InfraService, basePath, composePath string) *Manager {
    svcMap := make(map[string]models.InfraService)
    for _, svc := range services {
        svcMap[svc.ID] = svc
    }

    return &Manager{
        services:    svcMap,
        basePath:    basePath,
        composePath: composePath,
    }
}

func (m *Manager) composeFile() string {
    if filepath.IsAbs(m.composePath) {
        return m.composePath
    }
    return filepath.Join(m.basePath, m.composePath)
}

func (m *Manager) StartAll() error {
    m.mu.Lock()
    defer m.mu.Unlock()

    cmd := exec.Command("docker", "compose", "-f", m.composeFile(), "up", "-d")
    cmd.Dir = m.basePath
    return cmd.Run()
}

func (m *Manager) StopAll() error {
    m.mu.Lock()
    defer m.mu.Unlock()

    cmd := exec.Command("docker", "compose", "-f", m.composeFile(), "down")
    cmd.Dir = m.basePath
    return cmd.Run()
}

func (m *Manager) StartService(id string) error {
    m.mu.Lock()
    defer m.mu.Unlock()

    svc, ok := m.services[id]
    if !ok {
        return errors.New("unknown service")
    }

    cmd := exec.Command("docker", "start", svc.ContainerName)
    return cmd.Run()
}

func (m *Manager) StopService(id string) error {
    m.mu.Lock()
    defer m.mu.Unlock()

    svc, ok := m.services[id]
    if !ok {
        return errors.New("unknown service")
    }

    cmd := exec.Command("docker", "stop", svc.ContainerName)
    return cmd.Run()
}

func (m *Manager) Status(id string) (ServiceStatus, bool) {
    svc, ok := m.services[id]
    if !ok {
        return ServiceStatus{}, false
    }

    state := StateStopped
    cmd := exec.Command("docker", "inspect", "-f", "{{.State.Running}}", svc.ContainerName)
    out, err := cmd.Output()
    if err == nil && strings.TrimSpace(string(out)) == "true" {
        state = StateRunning
    }

    return ServiceStatus{ID: id, State: state}, true
}

func (m *Manager) StatusAll() []ServiceStatus {
    out := make([]ServiceStatus, 0, len(m.services))
    for id := range m.services {
        status, _ := m.Status(id)
        out = append(out, status)
    }
    return out
}
