package api

import (
    "encoding/json"
    "net/http"
    "sync"

    dockermgr "edubox-service-manager/internal/docker"
    "edubox-service-manager/internal/health"
    "edubox-service-manager/internal/models"
    "edubox-service-manager/internal/process"
    "github.com/go-chi/chi/v5"
)

type Server struct {
    mu       sync.Mutex
    cfg      *models.Config
    profiles map[string]models.Profile
    docker   *dockermgr.Manager
    process  *process.ProcessManager
    health   *health.Checker
    services map[string]models.Service
}

func NewServer(cfg *models.Config, docker *dockermgr.Manager) *Server {
    profiles := make(map[string]models.Profile)
    for _, profile := range cfg.Profiles {
        profiles[profile.ID] = profile
    }
    services := make(map[string]models.Service)
    for _, svc := range cfg.Services {
        services[svc.ID] = svc
    }

    return &Server{
        cfg:      cfg,
        profiles: profiles,
        docker:   docker,
        services: services,
    }
}

func (s *Server) AttachProcessManager(pm *process.ProcessManager) {
    s.process = pm
}

func (s *Server) AttachHealthChecker(hc *health.Checker) {
    s.health = hc
}

func (s *Server) handleGetServices(w http.ResponseWriter, r *http.Request) {
    services := make([]map[string]interface{}, 0, len(s.cfg.Services))
    for _, svc := range s.cfg.Services {
        state := "stopped"
        pid := 0
        uptime := int64(0)
        if s.process != nil {
            if sState, sPid, sUptime, ok := s.process.Status(svc.ID); ok {
                state = string(sState)
                pid = sPid
                uptime = sUptime
            }
        }

        healthStatus := "unknown"
        if s.health != nil {
            healthStatus = string(s.health.CheckNow(svc))
        }

        services = append(services, map[string]interface{}{
            "id":             svc.ID,
            "name":           svc.Name,
            "type":           svc.Type,
            "group":          svc.Group,
            "projectPath":    svc.ProjectPath,
            "command":        svc.Command,
            "workingDir":     svc.WorkingDir,
            "containerName":  svc.ContainerName,
            "composePath":    svc.ComposePath,
            "composeService": svc.ComposeService,
            "port":           svc.Port,
            "healthEndpoint": svc.HealthEndpoint,
            "tags":           svc.Tags,
            "autoRestart":    svc.AutoRestart,
            "state":          state,
            "health":         healthStatus,
            "pid":            pid,
            "uptimeSeconds":  uptime,
        })
    }

    payload := map[string]interface{}{
        "services": services,
    }
    writeJSON(w, http.StatusOK, payload)
}

func (s *Server) handleGetProfiles(w http.ResponseWriter, r *http.Request) {
    s.mu.Lock()
    profiles := make([]models.Profile, 0, len(s.profiles))
    for _, profile := range s.profiles {
        profiles = append(profiles, profile)
    }
    s.mu.Unlock()

    payload := map[string][]models.Profile{
        "profiles": profiles,
    }
    writeJSON(w, http.StatusOK, payload)
}

func (s *Server) handleGetInfrastructure(w http.ResponseWriter, r *http.Request) {
    if s.docker == nil {
        writeJSON(w, http.StatusOK, map[string][]dockermgr.ServiceStatus{"infrastructure": {}})
        return
    }
    payload := map[string][]dockermgr.ServiceStatus{
        "infrastructure": s.docker.StatusAll(),
    }
    writeJSON(w, http.StatusOK, payload)
}

func (s *Server) handleInfrastructureStartAll(w http.ResponseWriter, r *http.Request) {
    if s.docker == nil {
        writeJSON(w, http.StatusNotImplemented, map[string]string{"error": "docker manager not configured"})
        return
    }
    if err := s.docker.StartAll(); err != nil {
        writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
        return
    }
    w.WriteHeader(http.StatusAccepted)
}

func (s *Server) handleInfrastructureStopAll(w http.ResponseWriter, r *http.Request) {
    if s.docker == nil {
        writeJSON(w, http.StatusNotImplemented, map[string]string{"error": "docker manager not configured"})
        return
    }
    if err := s.docker.StopAll(); err != nil {
        writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
        return
    }
    w.WriteHeader(http.StatusAccepted)
}

func (s *Server) handleInfrastructureStart(w http.ResponseWriter, r *http.Request) {
    if s.docker == nil {
        writeJSON(w, http.StatusNotImplemented, map[string]string{"error": "docker manager not configured"})
        return
    }
    id := chi.URLParam(r, "id")
    if id == "" {
        writeJSON(w, http.StatusBadRequest, map[string]string{"error": "id required"})
        return
    }
    if err := s.docker.StartService(id); err != nil {
        writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
        return
    }
    w.WriteHeader(http.StatusAccepted)
}

func (s *Server) handleInfrastructureStop(w http.ResponseWriter, r *http.Request) {
    if s.docker == nil {
        writeJSON(w, http.StatusNotImplemented, map[string]string{"error": "docker manager not configured"})
        return
    }
    id := chi.URLParam(r, "id")
    if id == "" {
        writeJSON(w, http.StatusBadRequest, map[string]string{"error": "id required"})
        return
    }
    if err := s.docker.StopService(id); err != nil {
        writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
        return
    }
    w.WriteHeader(http.StatusAccepted)
}

func (s *Server) handleServiceStart(w http.ResponseWriter, r *http.Request) {
    svc, ok := s.services[chi.URLParam(r, "id")]
    if !ok {
        writeJSON(w, http.StatusNotFound, map[string]string{"error": "service not found"})
        return
    }
    if s.process == nil {
        writeJSON(w, http.StatusNotImplemented, map[string]string{"error": "process manager not configured"})
        return
    }
    if err := s.process.Start(svc); err != nil {
        writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
        return
    }
    w.WriteHeader(http.StatusAccepted)
}

func (s *Server) handleServiceStop(w http.ResponseWriter, r *http.Request) {
    id := chi.URLParam(r, "id")
    if id == "" {
        writeJSON(w, http.StatusBadRequest, map[string]string{"error": "id required"})
        return
    }
    if s.process == nil {
        writeJSON(w, http.StatusNotImplemented, map[string]string{"error": "process manager not configured"})
        return
    }
    grace := s.cfg.Settings.ShutdownGraceSeconds
    if grace == 0 {
        grace = 10
    }
    if err := s.process.Stop(id, grace); err != nil {
        writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
        return
    }
    w.WriteHeader(http.StatusAccepted)
}

func (s *Server) handleServiceRestart(w http.ResponseWriter, r *http.Request) {
    id := chi.URLParam(r, "id")
    svc, ok := s.services[id]
    if !ok {
        writeJSON(w, http.StatusNotFound, map[string]string{"error": "service not found"})
        return
    }
    if s.process == nil {
        writeJSON(w, http.StatusNotImplemented, map[string]string{"error": "process manager not configured"})
        return
    }
    grace := s.cfg.Settings.ShutdownGraceSeconds
    if grace == 0 {
        grace = 10
    }
    _ = s.process.Stop(id, grace)
    if err := s.process.Start(svc); err != nil {
        writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
        return
    }
    w.WriteHeader(http.StatusAccepted)
}
func (s *Server) handleCreateProfile(w http.ResponseWriter, r *http.Request) {
    var profile models.Profile
    if err := json.NewDecoder(r.Body).Decode(&profile); err != nil {
        writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid payload"})
        return
    }

    if profile.ID == "" {
        writeJSON(w, http.StatusBadRequest, map[string]string{"error": "id required"})
        return
    }

    s.mu.Lock()
    s.profiles[profile.ID] = profile
    s.mu.Unlock()

    writeJSON(w, http.StatusCreated, profile)
}

func (s *Server) handleProfileStart(w http.ResponseWriter, r *http.Request) {
    id := chi.URLParam(r, "id")
    if id == "" {
        writeJSON(w, http.StatusBadRequest, map[string]string{"error": "id required"})
        return
    }
    if s.process == nil {
        writeJSON(w, http.StatusNotImplemented, map[string]string{"error": "process manager not configured"})
        return
    }

    s.mu.Lock()
    profile, ok := s.profiles[id]
    s.mu.Unlock()
    if !ok {
        writeJSON(w, http.StatusNotFound, map[string]string{"error": "profile not found"})
        return
    }

    order := append([]string{}, profile.StartOrder...)
    if len(order) == 0 {
        order = append(order, profile.Services...)
    } else {
        remaining := make(map[string]bool)
        for _, svcID := range profile.Services {
            remaining[svcID] = true
        }
        for _, svcID := range order {
            delete(remaining, svcID)
        }
        for svcID := range remaining {
            order = append(order, svcID)
        }
    }

    for _, svcID := range order {
        svc, exists := s.services[svcID]
        if !exists {
            continue
        }
        if err := s.process.Start(svc); err != nil {
            writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
            return
        }
    }

    w.WriteHeader(http.StatusAccepted)
}

func (s *Server) handleProfileStop(w http.ResponseWriter, r *http.Request) {
    id := chi.URLParam(r, "id")
    if id == "" {
        writeJSON(w, http.StatusBadRequest, map[string]string{"error": "id required"})
        return
    }
    if s.process == nil {
        writeJSON(w, http.StatusNotImplemented, map[string]string{"error": "process manager not configured"})
        return
    }

    s.mu.Lock()
    profile, ok := s.profiles[id]
    s.mu.Unlock()
    if !ok {
        writeJSON(w, http.StatusNotFound, map[string]string{"error": "profile not found"})
        return
    }

    grace := s.cfg.Settings.ShutdownGraceSeconds
    if grace == 0 {
        grace = 10
    }

    for _, svcID := range profile.Services {
        _ = s.process.Stop(svcID, grace)
    }

    w.WriteHeader(http.StatusAccepted)
}

func (s *Server) handleDeleteProfile(w http.ResponseWriter, r *http.Request) {
    id := chi.URLParam(r, "id")
    if id == "" {
        writeJSON(w, http.StatusBadRequest, map[string]string{"error": "id required"})
        return
    }

    s.mu.Lock()
    delete(s.profiles, id)
    s.mu.Unlock()

    w.WriteHeader(http.StatusNoContent)
}

func writeJSON(w http.ResponseWriter, status int, payload interface{}) {
    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(status)
    _ = json.NewEncoder(w).Encode(payload)
}
