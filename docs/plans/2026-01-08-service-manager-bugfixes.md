# Service Manager Bugfixes Implementation Plan

> **For Claude:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** Fix v1 critical bugs by aligning JSON casing, wiring service control APIs, adding WebSocket updates, and completing UI features per DESIGN.md.

**Architecture:** Extend Go API to expose runtime status/logs and WebSocket events; wire process manager + health checks into API. Update Svelte UI to consume REST/WS, show status/health, and add required dashboard controls and navigation.

**Tech Stack:** Go 1.22 (Chi, gorilla/websocket, yaml), SvelteKit 2 + Vite 6.

---

### Task 1: Align JSON tags and API response casing

**Files:**
- Modify: `internal/models/types.go`
- Test: `internal/api/handlers_test.go`

**Step 1: Write failing test (JSON keys lower-case)**

```go
func TestGetServices_JSONCasing(t *testing.T) {
    cfg := &models.Config{Services: []models.Service{{ID: "svc", Name: "Svc", Group: "backend", Port: 123}}}
    srv := NewServer(cfg, nil)
    router := NewRouter(srv)

    req := httptest.NewRequest(http.MethodGet, "/api/services", nil)
    res := httptest.NewRecorder()
    router.ServeHTTP(res, req)

    var payload map[string][]map[string]interface{}
    require.NoError(t, json.NewDecoder(res.Body).Decode(&payload))
    first := payload["services"][0]
    require.NotNil(t, first["id"])
    require.NotNil(t, first["name"])
    require.NotNil(t, first["group"])
    require.NotNil(t, first["port"])
}
```

**Step 2: Run test to verify it fails**

Run: `go test ./internal/api -v`
Expected: FAIL (missing json tags)

**Step 3: Add `json` tags to models**

```go
type Service struct {
    ID    string `yaml:"id" json:"id"`
    Name  string `yaml:"name" json:"name"`
    Group string `yaml:"group" json:"group"`
    Port  int    `yaml:"port" json:"port"`
    // ... add json tags to other exported fields
}
```

**Step 4: Run tests**

Run: `go test ./internal/api -v`
Expected: PASS

**Step 5: Commit**

```bash
git add internal/models/types.go internal/api/handlers_test.go
git commit -m "fix: add json tags for api casing"
```

---

### Task 2: Service runtime status in API (state/health/pid/uptime)

**Files:**
- Modify: `internal/models/types.go`
- Modify: `internal/process/manager.go`
- Modify: `internal/health/checker.go`
- Modify: `internal/api/handlers.go`
- Test: `internal/api/handlers_test.go`

**Step 1: Write failing test for status fields**

```go
func TestGetServices_StatusFields(t *testing.T) {
    cfg := &models.Config{Services: []models.Service{{ID: "svc"}}}
    srv := NewServer(cfg, nil)
    router := NewRouter(srv)

    req := httptest.NewRequest(http.MethodGet, "/api/services", nil)
    res := httptest.NewRecorder()
    router.ServeHTTP(res, req)

    var payload map[string][]map[string]interface{}
    require.NoError(t, json.NewDecoder(res.Body).Decode(&payload))
    first := payload["services"][0]
    require.NotNil(t, first["state"])
    require.NotNil(t, first["health"])
}
```

**Step 2: Run test to verify it fails**

Run: `go test ./internal/api -v`
Expected: FAIL (missing fields)

**Step 3: Implement status aggregation**

- Add `ServiceStatus` to models with `state`, `health`, `pid`, `uptimeSeconds`.
- Add `ProcessManager.Status(id)` returning state/pid/uptime.
- In handler, return `[]ServiceView` combining config + status + health.

**Step 4: Run tests**

Run: `go test ./internal/api -v`
Expected: PASS

**Step 5: Commit**

```bash
git add internal/models/types.go internal/process/manager.go internal/api/handlers.go internal/api/handlers_test.go
git commit -m "feat: include service runtime status in api"
```

---

### Task 3: Start/Stop/Restart endpoints

**Files:**
- Modify: `internal/api/handlers.go`
- Modify: `internal/api/router.go`
- Modify: `internal/process/manager.go`
- Test: `internal/api/handlers_test.go`

**Step 1: Write failing test for start/stop**

```go
func TestServiceStartStop(t *testing.T) {
    cfg := &models.Config{Services: []models.Service{{ID: "svc", Command: "sleep 1", WorkingDir: "/tmp"}}}
    pm := process.NewProcessManager("/tmp", logging.NewRingBuffer(10, time.Minute))
    srv := NewServer(cfg, nil)
    srv.AttachProcessManager(pm)
    router := NewRouter(srv)

    req := httptest.NewRequest(http.MethodPost, "/api/services/svc/start", nil)
    res := httptest.NewRecorder()
    router.ServeHTTP(res, req)
    require.Equal(t, http.StatusAccepted, res.Code)
}
```

**Step 2: Run test to verify it fails**

Run: `go test ./internal/api -v`
Expected: FAIL (handlers missing)

**Step 3: Implement handlers**

- `/api/services/:id/start`
- `/api/services/:id/stop`
- `/api/services/:id/restart`

**Step 4: Run tests**

Run: `go test ./internal/api -v`
Expected: PASS

**Step 5: Commit**

```bash
git add internal/api/handlers.go internal/api/router.go internal/process/manager.go internal/api/handlers_test.go
git commit -m "feat: service start stop restart"
```

---

### Task 4: WebSocket events + log streaming

**Files:**
- Modify: `internal/api/websocket.go`
- Modify: `internal/process/manager.go`
- Create: `internal/api/ws_handler.go`
- Test: `internal/api/websocket_test.go`

**Step 1: Write failing test for event JSON**

```go
func TestHub_BroadcastStatus(t *testing.T) { /* verify payload shape */ }
```

**Step 2: Run test to verify it fails**

Run: `go test ./internal/api -v`
Expected: FAIL

**Step 3: Implement WS events**

- `service:status`, `service:log`, `infrastructure:status`, `notification`
- WS handler at `/ws`
- ProcessManager calls hub when logs arrive

**Step 4: Run tests**

Run: `go test ./internal/api -v`
Expected: PASS

**Step 5: Commit**

```bash
git add internal/api/websocket.go internal/api/ws_handler.go internal/process/manager.go internal/api/websocket_test.go
git commit -m "feat: websocket events and log streaming"
```

---

### Task 5: Dashboard UI with filters, status badges, profile dropdown

**Files:**
- Modify: `web/src/routes/+page.svelte`
- Modify: `web/src/lib/api.ts`

**Step 1: Update dashboard layout**

- Add nav tabs (Dashboard/Profiles/Infrastructure)
- Add filter buttons by group
- Add profile dropdown + Start Profile button
- Render service status badge + health badge

**Step 2: Commit**

```bash
git add web/src/routes/+page.svelte web/src/lib/api.ts
git commit -m "feat: dashboard filters and status badges"
```

---

### Task 6: Service detail with live logs + status bar

**Files:**
- Modify: `web/src/routes/service/[id]/+page.svelte`
- Modify: `web/src/lib/api.ts`

**Step 1: Implement WS client + log controls**

- Connect to `/ws`
- Subscribe/unsubscribe logs
- Auto-scroll + pause
- Show PID, uptime, port

**Step 2: Commit**

```bash
git add web/src/routes/service/[id]/+page.svelte web/src/lib/api.ts
git commit -m "feat: service detail live logs and status"
```

---

### Task 7: Profiles CRUD + Start Profile

**Files:**
- Modify: `web/src/routes/profiles/+page.svelte`
- Modify: `web/src/lib/api.ts`

**Step 1: Add Start/Stop profile actions**

- Call `/api/profiles/:id/start`
- Call `/api/profiles/:id/stop`

**Step 2: Commit**

```bash
git add web/src/routes/profiles/+page.svelte web/src/lib/api.ts
git commit -m "feat: profile start stop"
```

---

### Task 8: Infrastructure UI wiring

**Files:**
- Modify: `web/src/routes/infrastructure/+page.svelte`
- Modify: `web/src/lib/api.ts`

**Step 1: Wire start/stop infra calls**

- `/api/infrastructure/start` and `/api/infrastructure/stop`
- `/api/infrastructure/:id/start` and `/api/infrastructure/:id/stop`

**Step 2: Commit**

```bash
git add web/src/routes/infrastructure/+page.svelte web/src/lib/api.ts
git commit -m "feat: infra controls"
```

---

### Task 9: Verification

**Step 1: Run backend tests**

Run: `go test ./...`
Expected: PASS

**Step 2: Run frontend build**

Run: `cd web && npm run build`
Expected: PASS

**Step 3: Commit final updates**

```bash
git add web/build/index.html web/build/_app
```
