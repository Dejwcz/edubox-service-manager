# EduBox Service Manager Implementation Plan

> **For Claude:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** Build the EduBox Service Manager v1 (Go backend + Svelte frontend) with local start/stop, health checks, logs, profiles (CRUD + start order), graceful shutdown, and future-ready infra controls.

**Architecture:** Go HTTP API + WebSocket hub with in-memory state and YAML config, managing child processes and Docker infra; Svelte SPA consumes REST/WS. Dev mode runs Go + Vite separately; prod mode embeds built frontend via `go:embed`.

**Tech Stack:** Go 1.22, Chi, gorilla/websocket, Docker SDK, gopkg.in/yaml.v3, Svelte 5 + Vite, TailwindCSS.

---

### Task 1: Initialize Go module + project skeleton

**Files:**
- Create: `go.mod`
- Create: `cmd/server/main.go`
- Create: `internal/models/types.go`
- Create: `internal/config/config.go`
- Create: `internal/api/router.go`

**Step 1: Write failing test for config parsing**

```go
// internal/config/config_test.go
func TestLoadConfig_Basic(t *testing.T) {
    cfg, err := LoadConfig("testdata/services.yaml")
    require.NoError(t, err)
    require.Equal(t, 5088, cfg.Settings.APIPort)
    require.Equal(t, "auth-server", cfg.Services[0].ID)
}
```

**Step 2: Run test to verify it fails**

Run: `go test ./internal/config -v`
Expected: FAIL with "no go.mod" or "undefined: LoadConfig"

**Step 3: Create go.mod + minimal types + stub LoadConfig**

```go
module edubox-service-manager

go 1.22

require (
    github.com/go-chi/chi/v5 v5.1.0
    github.com/gorilla/websocket v1.5.3
    gopkg.in/yaml.v3 v3.0.1
    github.com/stretchr/testify v1.9.0
)
```

```go
// internal/models/types.go
package models

type Settings struct {
    BasePath             string `yaml:"basePath"`
    APIPort              int    `yaml:"apiPort"`
    UIDevPort            int    `yaml:"uiDevPort"`
    HealthCheckInterval  int    `yaml:"healthCheckInterval"`
    HealthCheckTimeout   int    `yaml:"healthCheckTimeout"`
    LogBufferSize        int    `yaml:"logBufferSize"`
    LogTtlSeconds        int    `yaml:"logTtlSeconds"`
    ShutdownGraceSeconds int    `yaml:"shutdownGraceSeconds"`
}

type Service struct {
    ID             string   `yaml:"id"`
    Name           string   `yaml:"name"`
    Type           string   `yaml:"type"`
    Group          string   `yaml:"group"`
    ProjectPath    string   `yaml:"projectPath"`
    Command        string   `yaml:"command"`
    WorkingDir     string   `yaml:"workingDir"`
    ContainerName  string   `yaml:"containerName"`
    ComposePath    string   `yaml:"composePath"`
    ComposeService string   `yaml:"composeService"`
    Port           int      `yaml:"port"`
    HealthEndpoint string   `yaml:"healthEndpoint"`
    Tags           []string `yaml:"tags"`
    AutoRestart    bool     `yaml:"autoRestart"`
}

type Profile struct {
    ID          string   `yaml:"id"`
    Name        string   `yaml:"name"`
    Description string   `yaml:"description"`
    Services    []string `yaml:"services"`
    StartOrder  []string `yaml:"startOrder"`
    AutoStart   bool     `yaml:"autoStart"`
}

type InfraService struct {
    ID            string `yaml:"id"`
    Name          string `yaml:"name"`
    ContainerName string `yaml:"containerName"`
    Port          int    `yaml:"port"`
    HealthEndpoint string `yaml:"healthEndpoint"`
}

type Config struct {
    Settings      Settings `yaml:"settings"`
    Infrastructure struct {
        ComposePath string         `yaml:"composePath"`
        Services    []InfraService `yaml:"services"`
    } `yaml:"infrastructure"`
    Services []Service `yaml:"services"`
    Profiles []Profile `yaml:"profiles"`
}
```

```go
// internal/config/config.go
package config

import (
    "os"
    "gopkg.in/yaml.v3"
    "edubox-service-manager/internal/models"
)

func LoadConfig(path string) (*models.Config, error) {
    data, err := os.ReadFile(path)
    if err != nil {
        return nil, err
    }
    var cfg models.Config
    if err := yaml.Unmarshal(data, &cfg); err != nil {
        return nil, err
    }
    return &cfg, nil
}
```

**Step 4: Run test to verify it passes**

Run: `go test ./internal/config -v`
Expected: PASS

**Step 5: Commit**

```bash
git add go.mod internal/models/types.go internal/config/config.go internal/config/config_test.go cmd/server/main.go internal/api/router.go
git commit -m "chore: initialize go module and config loader"
```

---

### Task 2: Add config test data and validation helpers

**Files:**
- Create: `internal/config/testdata/services.yaml`
- Modify: `internal/config/config.go`
- Create: `internal/config/validate.go`
- Test: `internal/config/config_test.go`

**Step 1: Write failing tests for validation**

```go
func TestValidateConfig_MissingServiceID(t *testing.T) {
    cfg := &models.Config{Services: []models.Service{{Name: "Bad"}}}
    err := ValidateConfig(cfg)
    require.Error(t, err)
}
```

**Step 2: Run test to verify it fails**

Run: `go test ./internal/config -v`
Expected: FAIL with "undefined: ValidateConfig"

**Step 3: Implement minimal validation**

```go
func ValidateConfig(cfg *models.Config) error {
    for _, svc := range cfg.Services {
        if svc.ID == "" {
            return fmt.Errorf("service id required")
        }
    }
    return nil
}
```

**Step 4: Run test to verify it passes**

Run: `go test ./internal/config -v`
Expected: PASS

**Step 5: Commit**

```bash
git add internal/config/testdata/services.yaml internal/config/config.go internal/config/validate.go internal/config/config_test.go
git commit -m "test: add config validation helpers"
```

---

### Task 3: Implement ring buffer with TTL

**Files:**
- Create: `internal/logging/ring.go`
- Test: `internal/logging/ring_test.go`

**Step 1: Write failing test for TTL cleanup**

```go
func TestRingBuffer_TTL(t *testing.T) {
    rb := NewRingBuffer(3, time.Second)
    rb.Add("svc", "line1", time.Now().Add(-2*time.Second))
    rb.Add("svc", "line2", time.Now())
    entries := rb.List("svc")
    require.Len(t, entries, 1)
    require.Equal(t, "line2", entries[0].Message)
}
```

**Step 2: Run test to verify it fails**

Run: `go test ./internal/logging -v`
Expected: FAIL with "undefined: NewRingBuffer"

**Step 3: Implement ring buffer with size + TTL filtering**

```go
type LogEntry struct { ... Timestamp time.Time ... }

type RingBuffer struct { ... }

func (rb *RingBuffer) Add(serviceID, message string, ts time.Time)
func (rb *RingBuffer) List(serviceID string) []LogEntry
```

**Step 4: Run test to verify it passes**

Run: `go test ./internal/logging -v`
Expected: PASS

**Step 5: Commit**

```bash
git add internal/logging/ring.go internal/logging/ring_test.go
git commit -m "feat: ring buffer with TTL"
```

---

### Task 4: Process manager start/stop + graceful shutdown

**Files:**
- Create: `internal/process/manager.go`
- Test: `internal/process/manager_test.go`

**Step 1: Write failing tests for start/stop and StopAll**

```go
func TestProcessManager_StartStop(t *testing.T) {
    pm := NewProcessManager("/tmp", NewRingBuffer(10, time.Minute))
    svc := models.Service{ID: "sleep", Command: "sleep 2", WorkingDir: "."}
    require.NoError(t, pm.Start(svc))
    require.NoError(t, pm.Stop("sleep", 2))
}
```

**Step 2: Run test to verify it fails**

Run: `go test ./internal/process -v`
Expected: FAIL with "undefined: NewProcessManager"

**Step 3: Implement minimal process manager**

- Spawn `exec.Command` with `Cmd.Dir`, capture stdout/stderr.
- Track state + PID.
- `Stop(id, graceSeconds)` sends SIGTERM, waits, then SIGKILL.
- `StopAll(graceSeconds)` iterates running processes.

**Step 4: Run test to verify it passes**

Run: `go test ./internal/process -v`
Expected: PASS

**Step 5: Commit**

```bash
git add internal/process/manager.go internal/process/manager_test.go
git commit -m "feat: process manager with graceful shutdown"
```

---

### Task 5: Auto-restart and state transitions

**Files:**
- Modify: `internal/process/manager.go`
- Test: `internal/process/manager_test.go`

**Step 1: Write failing test for auto-restart**

```go
func TestProcessManager_AutoRestart(t *testing.T) {
    pm := NewProcessManager("/tmp", NewRingBuffer(10, time.Minute))
    svc := models.Service{ID: "exit", Command: "bash -c 'exit 1'", AutoRestart: true}
    require.NoError(t, pm.Start(svc))
    require.Eventually(t, func() bool { return pm.RestartCount("exit") >= 1 }, 3*time.Second, 200*time.Millisecond)
}
```

**Step 2: Run test to verify it fails**

Run: `go test ./internal/process -v`
Expected: FAIL with "RestartCount not implemented" or no restart

**Step 3: Implement auto-restart policy**

- Track manual stop vs crash.
- On unexpected exit and `AutoRestart`, schedule restart with backoff.

**Step 4: Run test to verify it passes**

Run: `go test ./internal/process -v`
Expected: PASS

**Step 5: Commit**

```bash
git add internal/process/manager.go internal/process/manager_test.go
git commit -m "feat: auto-restart for crashed services"
```

---

### Task 6: Health checker (HTTP/TCP)

**Files:**
- Create: `internal/health/checker.go`
- Test: `internal/health/checker_test.go`

**Step 1: Write failing tests for HTTP + TCP**

```go
func TestHealthChecker_HTTP(t *testing.T) { /* start httptest server */ }
func TestHealthChecker_TCP(t *testing.T) { /* listen on random port */ }
```

**Step 2: Run test to verify it fails**

Run: `go test ./internal/health -v`
Expected: FAIL with "undefined: NewHealthChecker"

**Step 3: Implement health checker**

- HTTP GET with timeout
- TCP dial for services without healthEndpoint

**Step 4: Run test to verify it passes**

Run: `go test ./internal/health -v`
Expected: PASS

**Step 5: Commit**

```bash
git add internal/health/checker.go internal/health/checker_test.go
git commit -m "feat: health checks via HTTP/TCP"
```

---

### Task 7: WebSocket hub + event models

**Files:**
- Create: `internal/api/websocket.go`
- Modify: `internal/models/types.go`
- Test: `internal/api/websocket_test.go`

**Step 1: Write failing test for subscribe/unsubscribe**

```go
func TestHub_SubscribeLogs(t *testing.T) { /* ensure per-service subs tracked */ }
```

**Step 2: Run test to verify it fails**

Run: `go test ./internal/api -v`
Expected: FAIL with "undefined: Hub"

**Step 3: Implement hub + event payloads**

- `Hub.Run()` loop
- `BroadcastStatus`, `SendLog`
- per-service subscription map

**Step 4: Run test to verify it passes**

Run: `go test ./internal/api -v`
Expected: PASS

**Step 5: Commit**

```bash
git add internal/api/websocket.go internal/models/types.go internal/api/websocket_test.go
git commit -m "feat: websocket hub and event models"
```

---

### Task 8: API handlers (services + profiles + config)

**Files:**
- Create: `internal/api/handlers.go`
- Modify: `internal/api/router.go`
- Test: `internal/api/handlers_test.go`

**Step 1: Write failing tests for REST endpoints**

```go
func TestGetServices(t *testing.T) { /* call /api/services */ }
func TestProfileCRUD(t *testing.T) { /* POST/PUT/DELETE */ }
```

**Step 2: Run test to verify it fails**

Run: `go test ./internal/api -v`
Expected: FAIL with "handlers not implemented"

**Step 3: Implement handlers**

- `/api/services` list/status
- `/api/services/:id/start|stop|restart`
- `/api/profiles` CRUD + start/stop using `startOrder`
- `/api/config` + reload

**Step 4: Run test to verify it passes**

Run: `go test ./internal/api -v`
Expected: PASS

**Step 5: Commit**

```bash
git add internal/api/handlers.go internal/api/router.go internal/api/handlers_test.go
git commit -m "feat: rest api for services and profiles"
```

---

### Task 9: Docker manager stubs + infra endpoints

**Files:**
- Create: `internal/docker/manager.go`
- Modify: `internal/api/handlers.go`
- Test: `internal/docker/manager_test.go`

**Step 1: Write failing test for infra status**

```go
func TestDockerManager_Status(t *testing.T) { /* mocked status */ }
```

**Step 2: Run test to verify it fails**

Run: `go test ./internal/docker -v`
Expected: FAIL with "undefined: DockerManager"

**Step 3: Implement minimal manager (no-op if docker not available)**

- Prepare status map
- Add methods `StartAll`, `StopAll`, `StartService`, `StopService`, `Status`

**Step 4: Run test to verify it passes**

Run: `go test ./internal/docker -v`
Expected: PASS

**Step 5: Commit**

```bash
git add internal/docker/manager.go internal/docker/manager_test.go internal/api/handlers.go
git commit -m "feat: docker infra manager skeleton"
```

---

### Task 10: Main server wiring + graceful shutdown endpoint

**Files:**
- Modify: `cmd/server/main.go`
- Test: `cmd/server/main_test.go`

**Step 1: Write failing test for /api/health**

```go
func TestServerHealth(t *testing.T) { /* start server, GET /api/health */ }
```

**Step 2: Run test to verify it fails**

Run: `go test ./cmd/server -v`
Expected: FAIL

**Step 3: Wire server**

- Load config, validate
- Initialize process manager, health checker, docker manager, hub
- Start HTTP server on 5088
- Implement `/api/shutdown` (StopAll + exit)

**Step 4: Run test to verify it passes**

Run: `go test ./cmd/server -v`
Expected: PASS

**Step 5: Commit**

```bash
git add cmd/server/main.go cmd/server/main_test.go
git commit -m "feat: server wiring and shutdown"
```

---

### Task 11: Frontend setup (Svelte + Tailwind + routing)

**Files:**
- Create: `web/package.json`
- Create: `web/vite.config.ts`
- Create: `web/src/app.html`
- Create: `web/src/routes/+page.svelte`
- Create: `web/src/routes/service/[id]/+page.svelte`
- Create: `web/src/routes/infrastructure/+page.svelte`
- Create: `web/src/routes/profiles/+page.svelte`
- Create: `web/src/lib/api.ts`
- Create: `web/src/lib/stores.ts`

**Step 1: Write failing test for api client (if using vitest)**

```ts
import { describe, it, expect } from "vitest";
```

**Step 2: Run test to verify it fails**

Run: `cd web && npm test`
Expected: FAIL (no test runner)

**Step 3: Implement minimal FE with routing + API client + WS**

- Use dev proxy to `http://localhost:5088`
- Render dashboard grid + status badges

**Step 4: Run FE tests (if added)**

Run: `cd web && npm test`
Expected: PASS

**Step 5: Commit**

```bash
git add web
git commit -m "feat: svelte app shell and api client"
```

---

### Task 12: Dashboard + Service Detail + Logs

**Files:**
- Modify: `web/src/routes/+page.svelte`
- Modify: `web/src/routes/service/[id]/+page.svelte`
- Modify: `web/src/lib/components/*`

**Step 1: Write failing test for UI state (if added)**

**Step 2: Implement dashboard cards + log stream**

- Service cards with start/stop buttons
- Detail page with logs + controls

**Step 3: Commit**

```bash
git add web/src/routes web/src/lib/components
git commit -m "feat: dashboard and service detail"
```

---

### Task 13: Profiles UI + CRUD

**Files:**
- Modify: `web/src/routes/profiles/+page.svelte`
- Modify: `web/src/lib/api.ts`

**Step 1: Implement profile list + editor**

- Create/edit modal
- Start/Stop profile buttons

**Step 2: Commit**

```bash
git add web/src/routes/profiles/+page.svelte web/src/lib/api.ts
git commit -m "feat: profiles ui and crud"
```

---

### Task 14: Infrastructure UI (future-ready)

**Files:**
- Modify: `web/src/routes/infrastructure/+page.svelte`

**Step 1: Implement infra cards**

- Status + start/stop

**Step 2: Commit**

```bash
git add web/src/routes/infrastructure/+page.svelte
git commit -m "feat: infrastructure ui"
```

---

### Task 15: Makefile + dev tooling

**Files:**
- Create: `Makefile`
- Create: `web/tailwind.config.ts`
- Create: `web/postcss.config.cjs`

**Step 1: Add `make dev` and `make build`**

- `make dev` runs Go (air) + Vite
- `make build` runs `yarn build` + `go build`

**Step 2: Commit**

```bash
git add Makefile web/tailwind.config.ts web/postcss.config.cjs
git commit -m "chore: add make targets and tailwind"
```

---

### Task 16: Embed frontend for production

**Files:**
- Modify: `cmd/server/main.go`
- Create: `web/dist/.keep` (if needed)

**Step 1: Write failing test for static serving**

**Step 2: Add `go:embed` and static file serving**

**Step 3: Commit**

```bash
git add cmd/server/main.go
git commit -m "feat: embed frontend in binary"
```

---

### Task 17: Final verification

**Files:**
- None

**Step 1: Run backend tests**

Run: `go test ./...`
Expected: PASS

**Step 2: Run frontend build**

Run: `cd web && yarn build`
Expected: PASS

**Step 3: Manual smoke**

- `make dev`
- Open `http://localhost:5188`
- Start/stop a test service (mock or real)

**Step 4: Commit final docs updates**

```bash
git add README.md
git commit -m "docs: update usage instructions"
```

---

## Notes
- Use profile `startOrder` to start services in explicit order; remaining services start after.
- Auto-restart should not override manual stop.
- Docker manager should be safe if Docker is not available (return useful error).
