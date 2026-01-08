package api

import (
    "encoding/json"
    "net/http"
    "sync"

    "edubox-service-manager/internal/models"
    "github.com/go-chi/chi/v5"
)

type Server struct {
    mu       sync.Mutex
    cfg      *models.Config
    profiles map[string]models.Profile
}

func NewServer(cfg *models.Config) *Server {
    profiles := make(map[string]models.Profile)
    for _, profile := range cfg.Profiles {
        profiles[profile.ID] = profile
    }

    return &Server{
        cfg:      cfg,
        profiles: profiles,
    }
}

func (s *Server) handleGetServices(w http.ResponseWriter, r *http.Request) {
    payload := map[string][]models.Service{
        "services": s.cfg.Services,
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
