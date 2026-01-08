package main

import (
    "flag"
    "log"
    "net/http"
    "strconv"

    "edubox-service-manager/internal/api"
    "edubox-service-manager/internal/config"
    dockermgr "edubox-service-manager/internal/docker"
    "edubox-service-manager/internal/models"
    "github.com/go-chi/chi/v5"
)

func main() {
    configPath := flag.String("config", "services.yaml", "path to services.yaml")
    flag.Parse()

    cfg, err := config.LoadConfig(*configPath)
    if err != nil {
        log.Fatalf("load config: %v", err)
    }

    if err := config.ValidateConfig(cfg); err != nil {
        log.Fatalf("invalid config: %v", err)
    }

    dm := dockermgr.NewDockerManager(cfg.Infrastructure.Services)
    router := newRouter(cfg, dm)

    port := cfg.Settings.APIPort
    if port == 0 {
        port = 5088
    }

    addr := ":" + itoa(port)
    log.Printf("service-manager listening on %s", addr)
    if err := http.ListenAndServe(addr, router); err != nil {
        log.Fatalf("server error: %v", err)
    }
}

func newRouter(cfg *models.Config, docker *dockermgr.Manager) *chi.Mux {
    srv := api.NewServer(cfg, docker)
    router := api.NewRouter(srv)

    router.Get("/api/health", func(w http.ResponseWriter, r *http.Request) {
        w.WriteHeader(http.StatusOK)
        _, _ = w.Write([]byte("ok"))
    })

    return router
}

func itoa(value int) string {
    return strconv.Itoa(value)
}
