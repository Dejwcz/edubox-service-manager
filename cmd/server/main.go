package main

import (
    "bytes"
    "flag"
    "io/fs"
    "log"
    "net/http"
    "strconv"
    "strings"
    "time"

    "edubox-service-manager/internal/api"
    "edubox-service-manager/internal/config"
    dockermgr "edubox-service-manager/internal/docker"
    "edubox-service-manager/internal/health"
    "edubox-service-manager/internal/logging"
    "edubox-service-manager/internal/models"
    "edubox-service-manager/internal/process"
    webui "edubox-service-manager/web"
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

    dm := dockermgr.NewDockerManager(cfg.Infrastructure.Services, cfg.Settings.BasePath, cfg.Infrastructure.ComposePath)
    logBuffer := logging.NewRingBuffer(cfg.Settings.LogBufferSize, time.Duration(cfg.Settings.LogTtlSeconds)*time.Second)
    pm := process.NewProcessManager(cfg.Settings.BasePath, logBuffer)
    hc := health.NewHealthChecker(time.Duration(cfg.Settings.HealthCheckTimeout) * time.Millisecond)
    hub := api.NewHub()
    pm.SetHooks(hub.SendLog, func(id string, state process.ServiceState, pid int, uptime int64) {
        hub.BroadcastStatus(id, models.ServiceStatus{
            State:         string(state),
            Health:        "unknown",
            PID:           pid,
            UptimeSeconds: uptime,
        })
    })
    go hub.Run()

    router := newRouter(cfg, dm, pm, hc, hub)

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

func newRouter(cfg *models.Config, docker *dockermgr.Manager, pm *process.ProcessManager, hc *health.Checker, hub *api.Hub) *chi.Mux {
    srv := api.NewServer(cfg, docker)
    if pm != nil {
        srv.AttachProcessManager(pm)
    }
    if hc != nil {
        srv.AttachHealthChecker(hc)
    }
    router := api.NewRouter(srv)

    router.Get("/api/health", func(w http.ResponseWriter, r *http.Request) {
        w.WriteHeader(http.StatusOK)
        _, _ = w.Write([]byte("ok"))
    })

    if hub != nil {
        router.Get("/ws", hub.ServeWS)
    }

    staticFS, err := fs.Sub(webui.FS, "build")
    if err == nil {
        router.NotFound(spaHandler(staticFS))
        router.Handle("/*", spaHandler(staticFS))
    }

    return router
}

func itoa(value int) string {
    return strconv.Itoa(value)
}

func spaHandler(static fs.FS) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        path := strings.TrimPrefix(r.URL.Path, "/")
        if path == "" {
            path = "index.html"
        }

        data, err := fs.ReadFile(static, path)
        if err != nil {
            indexData, indexErr := fs.ReadFile(static, "index.html")
            if indexErr != nil {
                http.NotFound(w, r)
                return
            }
            http.ServeContent(w, r, "index.html", time.Time{}, bytes.NewReader(indexData))
            return
        }

        http.ServeContent(w, r, path, time.Time{}, bytes.NewReader(data))
    }
}
