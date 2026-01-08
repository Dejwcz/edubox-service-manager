package api

import "github.com/go-chi/chi/v5"

func NewRouter(srv *Server) *chi.Mux {
    r := chi.NewRouter()

    r.Get("/api/services", srv.handleGetServices)
    r.Post("/api/services/{id}/start", srv.handleServiceStart)
    r.Post("/api/services/{id}/stop", srv.handleServiceStop)
    r.Post("/api/services/{id}/restart", srv.handleServiceRestart)
    r.Get("/api/infrastructure", srv.handleGetInfrastructure)
    r.Post("/api/infrastructure/start", srv.handleInfrastructureStartAll)
    r.Post("/api/infrastructure/stop", srv.handleInfrastructureStopAll)
    r.Post("/api/infrastructure/{id}/start", srv.handleInfrastructureStart)
    r.Post("/api/infrastructure/{id}/stop", srv.handleInfrastructureStop)

    r.Get("/api/profiles", srv.handleGetProfiles)
    r.Post("/api/profiles", srv.handleCreateProfile)
    r.Post("/api/profiles/{id}/start", srv.handleProfileStart)
    r.Post("/api/profiles/{id}/stop", srv.handleProfileStop)
    r.Delete("/api/profiles/{id}", srv.handleDeleteProfile)

    return r
}
