package api

import "github.com/go-chi/chi/v5"

func NewRouter(srv *Server) *chi.Mux {
    r := chi.NewRouter()

    r.Get("/api/services", srv.handleGetServices)
    r.Post("/api/services/{id}/start", srv.handleServiceStart)
    r.Post("/api/services/{id}/stop", srv.handleServiceStop)
    r.Post("/api/services/{id}/restart", srv.handleServiceRestart)
    r.Get("/api/infrastructure", srv.handleGetInfrastructure)

    r.Get("/api/profiles", srv.handleGetProfiles)
    r.Post("/api/profiles", srv.handleCreateProfile)
    r.Delete("/api/profiles/{id}", srv.handleDeleteProfile)

    return r
}
