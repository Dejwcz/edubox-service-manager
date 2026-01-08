# EduBox Service Manager - Design Document

## Přehled

Desktopový nástroj pro správu mikroservisní architektury EduBox. Umožňuje spouštět/zastavovat služby, Docker infrastrukturu a sledovat jejich stav.

## Architektura

```
┌─────────────────────────────────────────────────────────────┐
│                    Service Manager                           │
├─────────────────────────────────────────────────────────────┤
│  ┌─────────────────┐         ┌─────────────────────────┐   │
│  │  Svelte Frontend │◄──────►│  Go Backend (API)       │   │
│  │  localhost:5188  │  WS    │  localhost:5088         │   │
│  └─────────────────┘         └───────────┬─────────────┘   │
│                                          │                  │
│                    ┌─────────────────────┼──────────────┐  │
│                    │                     │              │  │
│                    ▼                     ▼              ▼  │
│           ┌──────────────┐    ┌──────────────┐  ┌─────────┐│
│           │Process Manager│    │Docker Client │  │ Health  ││
│           │(dotnet run)   │    │(compose)     │  │ Checker ││
│           └──────────────┘    └──────────────┘  └─────────┘│
└─────────────────────────────────────────────────────────────┘
                    │                     │
                    ▼                     ▼
        ┌─────────────────────┐  ┌─────────────────────┐
        │  .NET Services      │  │  Docker Containers  │
        │  (child processes)  │  │  (infrastructure)   │
        └─────────────────────┘  └─────────────────────┘
```

## Tech Stack

### Backend (Go)
- **Go 1.21+** - jednoduchý, rychlý, nativní binárka
- **Fiber** nebo **Chi** - HTTP router
- **gorilla/websocket** - real-time komunikace
- **docker/docker** - Docker SDK pro Go
- Žádná databáze - stav v paměti, konfigurace v YAML

### Frontend (Svelte)
- **Svelte 5** + **SvelteKit** (SPA mode)
- **TailwindCSS** - styling
- **Lucide icons** - ikonky
- Vanilla WebSocket pro real-time updates

---

## Datový Model

### Service (služba)

```typescript
interface Service {
  id: string;                    // "edubox", "identity", "admin-gateway"
  name: string;                  // "EduBox Service"
  type: "dotnet" | "node" | "docker";

  // Pro dotnet/node služby
  projectPath?: string;          // relativní cesta k .csproj nebo package.json
  command?: string;              // "dotnet run" | "yarn dev"
  workingDir?: string;           // working directory

  // Pro docker služby
  containerName?: string;        // název kontejneru
  composePath?: string;          // cesta k docker-compose.yml
  composeService?: string;       // název služby v compose

  // Společné
  port: number;                  // port na kterém běží
  healthEndpoint?: string;       // "/health" nebo custom
  group: string;                 // "backend" | "gateway" | "frontend" | "infrastructure"
  tags?: string[];               // pro filtrování
  autoRestart?: boolean;         // po pádu automaticky znovu spustit
}
```

### ServiceStatus (runtime stav)

```typescript
interface ServiceStatus {
  id: string;
  state: "stopped" | "starting" | "running" | "stopping" | "error";
  pid?: number;                  // PID procesu (pro dotnet/node)
  containerId?: string;          // Docker container ID
  health: "unknown" | "healthy" | "unhealthy";
  lastHealthCheck?: Date;
  uptime?: number;               // sekundy
  error?: string;                // chybová hláška
}
```

### Profile (preset skupina služeb)

```typescript
interface Profile {
  id: string;
  name: string;                  // "Core", "Full", "Backend Only"
  description?: string;
  services: string[];            // seznam service IDs
  startOrder?: string[];         // explicitní pořadí startu (v rámci profilu)
  autoStart?: boolean;           // spustit při startu manageru
}
```

### LogEntry

```typescript
interface LogEntry {
  serviceId: string;
  timestamp: Date;
  level: "stdout" | "stderr" | "system";
  message: string;
}
```

---

## Konfigurace (services.yaml)

```yaml
# Cesta: /home/dejw/repos/edubox-service-manager/services.yaml

settings:
  basePath: /home/dejw/repos/edubox/MTA.LMS
  apiPort: 5088
  uiDevPort: 5188
  healthCheckInterval: 5000      # ms
  healthCheckTimeout: 2000       # ms
  logBufferSize: 1000            # řádků na službu
  logTtlSeconds: 3600            # max stáří logů v bufferu
  shutdownGraceSeconds: 10       # SIGTERM wait před SIGKILL

infrastructure:
  composePath: etc/docker/docker-compose.infrastructure.yml
  services:
    - id: elasticsearch
      name: Elasticsearch
      containerName: lms-elasticsearch
      port: 9200
      healthEndpoint: /_cluster/health

    - id: rabbitmq
      name: RabbitMQ
      containerName: lms-rabbitmq
      port: 15672
      healthEndpoint: /api/health/checks/alarms

    - id: dragonfly
      name: Dragonfly (Redis)
      containerName: lms-dragonfly
      port: 6379
      # Redis nemá HTTP health endpoint

    - id: minio-files
      name: MinIO Files
      containerName: lms-minio-files
      port: 9001
      healthEndpoint: /minio/health/live

    - id: minio-versions
      name: MinIO Versions
      containerName: lms-minio-versions
      port: 9003
      healthEndpoint: /minio/health/live

    - id: kibana
      name: Kibana
      containerName: lms-kibana
      port: 5601
      healthEndpoint: /api/status

    - id: grafana
      name: Grafana
      containerName: lms-grafana
      port: 3001
      healthEndpoint: /api/health

    - id: prometheus
      name: Prometheus
      containerName: lms-prometheus
      port: 9090
      healthEndpoint: /-/healthy

    - id: mailhog
      name: MailHog
      containerName: lms-mailhog
      port: 8025

    - id: imgproxy
      name: ImgProxy
      containerName: lms-imgproxy
      port: 9088
      healthEndpoint: /health

services:
  # === Gateways ===
  - id: admin-gateway
    name: Admin Gateway
    type: dotnet
    group: gateway
    projectPath: gateways/web/MTA.LMS.AdminGateway/MTA.LMS.AdminGateway.csproj
    port: 44388
    healthEndpoint: /health

  - id: public-gateway
    name: Public Gateway
    type: dotnet
    group: gateway
    projectPath: gateways/web/MTA.LMS.PublicGateway/MTA.LMS.PublicGateway.csproj
    port: 44389
    healthEndpoint: /health

  - id: ue-gateway
    name: UE Gateway
    type: dotnet
    group: gateway
    projectPath: gateways/MTA.LMS.UEGateway/MTA.LMS.UEGateway.csproj
    port: 44400
    healthEndpoint: /health

  # === Auth ===
  - id: auth-server
    name: Auth Server
    type: dotnet
    group: auth
    projectPath: apps/auth-server/MTA.LMS.AuthServer/MTA.LMS.AuthServer.csproj
    port: 44353
    healthEndpoint: /health
    autoRestart: true

  # === Backend Services ===
  - id: identity
    name: Identity Service
    type: dotnet
    group: backend
    projectPath: services/identity/MTA.LMS.IdentityService/MTA.LMS.IdentityService.csproj
    port: 44351
    healthEndpoint: /health
    autoRestart: true

  - id: administration
    name: Administration Service
    type: dotnet
    group: backend
    projectPath: services/administration/MTA.LMS.AdministrationService/MTA.LMS.AdministrationService.csproj
    port: 44323
    healthEndpoint: /health

  - id: saas
    name: SaaS Service
    type: dotnet
    group: backend
    projectPath: services/saas/MTA.LMS.SaaSService/MTA.LMS.SaaSService.csproj
    port: 44390
    healthEndpoint: /health

  - id: edubox
    name: EduBox Service
    type: dotnet
    group: backend
    projectPath: services/edubox/MTA.LMS.EduBoxService/MTA.LMS.EduBoxService.csproj
    port: 44338
    healthEndpoint: /health

  - id: file-manager
    name: FileManager Service
    type: dotnet
    group: backend
    projectPath: services/filemanager/MTA.LMS.FileManagerService/MTA.LMS.FileManagerService.csproj
    port: 44380
    healthEndpoint: /health

  - id: cms
    name: CMS Service
    type: dotnet
    group: backend
    projectPath: services/cms/MTA.LMS.CmsService/MTA.LMS.CmsService.csproj
    port: 44392
    healthEndpoint: /health

  - id: crm
    name: CRM Service
    type: dotnet
    group: backend
    projectPath: services/crm/MTA.LMS.CrmService/MTA.LMS.CrmService.csproj
    port: 44360
    healthEndpoint: /health

  - id: audit-logging
    name: Audit Logging Service
    type: dotnet
    group: backend
    projectPath: services/audit-logging/MTA.LMS.AuditLoggingService/MTA.LMS.AuditLoggingService.csproj
    port: 44379
    healthEndpoint: /health

  - id: gdpr
    name: GDPR Service
    type: dotnet
    group: backend
    projectPath: services/gdpr/MTA.LMS.GdprService/MTA.LMS.GdprService.csproj
    port: 44363
    healthEndpoint: /health

  - id: certificates
    name: Certificates Service
    type: dotnet
    group: backend
    projectPath: services/certificates/MTA.LMS.CertificatesService/MTA.LMS.CertificatesService.csproj
    port: 44328
    healthEndpoint: /health

  - id: cv-hr
    name: CV-HR Service
    type: dotnet
    group: backend
    projectPath: services/cv-hr/MTA.LMS.CvHrService/MTA.LMS.CvHrService.csproj
    port: 44358
    healthEndpoint: /health

  - id: email
    name: Email Service
    type: dotnet
    group: backend
    projectPath: services/email/MTA.LMS.EmailService/MTA.LMS.EmailService.csproj
    port: 44370
    healthEndpoint: /health

  - id: event-calendar
    name: Event Calendar Service
    type: dotnet
    group: backend
    projectPath: services/event-calendar/MTA.LMS.EventCalendarService/MTA.LMS.EventCalendarService.csproj
    port: 44361
    healthEndpoint: /health

  - id: help-desk
    name: Help Desk Service
    type: dotnet
    group: backend
    projectPath: services/help-desk/MTA.LMS.HelpDeskService/MTA.LMS.HelpDeskService.csproj
    port: 44336
    healthEndpoint: /health

  - id: inventory
    name: Inventory Service
    type: dotnet
    group: backend
    projectPath: services/inventory/MTA.LMS.InventoryService/MTA.LMS.InventoryService.csproj
    port: 44378
    healthEndpoint: /health

  - id: learning-tests
    name: Learning Tests Service
    type: dotnet
    group: backend
    projectPath: services/learning-tests/MTA.LMS.LearningTestsService/MTA.LMS.LearningTestsService.csproj
    port: 44386
    healthEndpoint: /health

  - id: message-board
    name: Message Board Service
    type: dotnet
    group: backend
    projectPath: services/message-board/MTA.LMS.MessageBoardService/MTA.LMS.MessageBoardService.csproj
    port: 44317
    healthEndpoint: /health

  - id: monitoring
    name: Monitoring Service
    type: dotnet
    group: backend
    projectPath: services/monitoring/MTA.LMS.MonitoringService/MTA.LMS.MonitoringService.csproj
    port: 44300
    healthEndpoint: /health

  - id: reporting
    name: Reporting Service
    type: dotnet
    group: backend
    projectPath: services/reporting/MTA.LMS.ReportingService/MTA.LMS.ReportingService.csproj
    port: 44310
    healthEndpoint: /health

  - id: user-activity
    name: User Activity Service
    type: dotnet
    group: backend
    projectPath: services/user-activity/MTA.LMS.UserActivityService/MTA.LMS.UserActivityService.csproj
    port: 44322
    healthEndpoint: /health

  - id: ai-agents
    name: AI Agents Service
    type: dotnet
    group: backend
    projectPath: services/ai-agents/MTA.LMS.AiAgentsService/MTA.LMS.AiAgentsService.csproj
    port: 44369
    healthEndpoint: /health

  # === Frontend Apps ===
  - id: admin-web
    name: Admin Web (Vue)
    type: node
    group: frontend
    projectPath: apps/admin/MTA.LMS.Web.Admin
    command: yarn dev
    port: 5173
    # Vite dev server nemá /health, použijeme TCP check

  - id: public-web
    name: Public Web (Vue)
    type: node
    group: frontend
    projectPath: apps/public/MTA.LMS.Web.Public
    command: yarn dev
    port: 5174

profiles:
  - id: minimal
    name: Minimal (Auth only)
    description: Jen autentizace pro testování
    services:
      - auth-server
      - identity
      - administration
      - saas
    startOrder:
      - identity
      - administration
      - saas
      - auth-server

  - id: core
    name: Core
    description: Základní služby pro vývoj
    services:
      - auth-server
      - identity
      - administration
      - saas
      - admin-gateway
      - edubox
      - file-manager
      - admin-web
    startOrder:
      - identity
      - administration
      - saas
      - auth-server
      - admin-gateway

  - id: full-backend
    name: Full Backend
    description: Všechny backend služby bez frontendů
    services:
      - auth-server
      - identity
      - administration
      - saas
      - admin-gateway
      - public-gateway
      - edubox
      - file-manager
      - cms
      - crm
      - audit-logging
      - gdpr
      - certificates
      - cv-hr
      - email
      - event-calendar
      - help-desk
      - inventory
      - learning-tests
      - message-board
      - monitoring
      - reporting
      - user-activity
      - ai-agents

  - id: full
    name: Full Stack
    description: Všechno
    services:
      - auth-server
      - identity
      - administration
      - saas
      - admin-gateway
      - public-gateway
      - ue-gateway
      - edubox
      - file-manager
      - cms
      - crm
      - audit-logging
      - gdpr
      - certificates
      - cv-hr
      - email
      - event-calendar
      - help-desk
      - inventory
      - learning-tests
      - message-board
      - monitoring
      - reporting
      - user-activity
      - ai-agents
      - admin-web
      - public-web
    startOrder:
      - identity
      - administration
      - saas
      - auth-server
      - admin-gateway
      - public-gateway
      - ue-gateway
```

---

## REST API Endpointy

### Services

```
GET    /api/services                    # Seznam všech služeb s jejich statusem
GET    /api/services/:id                # Detail služby
POST   /api/services/:id/start          # Spustit službu
POST   /api/services/:id/stop           # Zastavit službu
POST   /api/services/:id/restart        # Restart služby
GET    /api/services/:id/logs           # Získat logy (query: ?lines=100&level=all)
DELETE /api/services/:id/logs           # Vymazat buffer logů
```

### Infrastructure (Docker)

```
GET    /api/infrastructure              # Seznam Docker služeb s jejich statusem
POST   /api/infrastructure/start        # Spustit všechnu infrastrukturu (docker-compose up -d)
POST   /api/infrastructure/stop         # Zastavit všechnu infrastrukturu
POST   /api/infrastructure/:id/start    # Spustit konkrétní kontejner
POST   /api/infrastructure/:id/stop     # Zastavit konkrétní kontejner
GET    /api/infrastructure/:id/logs     # Logy kontejneru (docker logs)
```

### Profiles

```
GET    /api/profiles                    # Seznam profilů
GET    /api/profiles/:id                # Detail profilu
POST   /api/profiles/:id/start          # Spustit všechny služby v profilu
POST   /api/profiles/:id/stop           # Zastavit všechny služby v profilu
POST   /api/profiles                    # Vytvořit nový profil
PUT    /api/profiles/:id                # Upravit profil
DELETE /api/profiles/:id                # Smazat profil (jen custom)
```

### System

```
GET    /api/health                      # Health check samotného manageru
GET    /api/config                      # Aktuální konfigurace
POST   /api/config/reload               # Znovu načíst services.yaml
POST   /api/shutdown                    # Graceful shutdown: SIGTERM -> wait -> SIGKILL
```

---

## WebSocket Events

Připojení: `ws://localhost:5000/ws`

### Server → Client

```typescript
// Změna stavu služby
{
  type: "service:status",
  payload: {
    id: "edubox",
    state: "running",
    health: "healthy",
    pid: 12345,
    uptime: 120
  }
}

// Nový log řádek
{
  type: "service:log",
  payload: {
    serviceId: "edubox",
    timestamp: "2024-01-15T10:30:00Z",
    level: "stdout",
    message: "Application started. Listening on https://localhost:44338"
  }
}

// Změna stavu Docker služby
{
  type: "infrastructure:status",
  payload: {
    id: "elasticsearch",
    state: "running",
    health: "healthy",
    containerId: "abc123..."
  }
}

// Globální notifikace
{
  type: "notification",
  payload: {
    level: "info" | "warning" | "error",
    message: "Profile 'Core' started successfully"
  }
}
```

### Client → Server

```typescript
// Přihlásit se k logům konkrétní služby (pro stránku s detailem)
{
  type: "subscribe:logs",
  payload: {
    serviceId: "edubox"
  }
}

// Odhlásit se od logů
{
  type: "unsubscribe:logs",
  payload: {
    serviceId: "edubox"
  }
}
```

---

## Frontend UI

### Stránky

1. **Dashboard** (`/`)
   - Přehled všech služeb v kartách/tabulce
   - Filtrování podle skupiny (backend, gateway, frontend, infrastructure)
   - Quick actions: Start/Stop tlačítka
   - Profily jako dropdown + "Start Profile" tlačítko

2. **Service Detail** (`/service/:id`)
   - Detailní informace o službě
   - Live streaming logů
   - Start/Stop/Restart tlačítka
   - Možnost vymazat logy

3. **Infrastructure** (`/infrastructure`)
   - Docker služby
   - Start All / Stop All
   - Individuální kontrola

4. **Profiles** (`/profiles`)
   - Správa profilů
   - Vytvoření nového profilu (výběr služeb)
   - Editace/mazání

### UI Komponenty

#### ServiceCard
```
┌─────────────────────────────────────────┐
│ ● EduBox Service                    [▶] │
│   Port: 44338 | Group: backend          │
│   Status: Running | Health: ✓ Healthy   │
└─────────────────────────────────────────┘

● = zelená (running), červená (stopped), žlutá (starting), šedá (unknown)
[▶] = Start button, [■] = Stop button
```

#### Dashboard Layout
```
┌──────────────────────────────────────────────────────────────────┐
│  EduBox Service Manager                          [Profiles ▼] [⚙]│
├──────────────────────────────────────────────────────────────────┤
│  Filter: [All] [Backend] [Gateway] [Frontend] [Infrastructure]   │
├──────────────────────────────────────────────────────────────────┤
│                                                                  │
│  ┌─────────────┐ ┌─────────────┐ ┌─────────────┐ ┌─────────────┐│
│  │ Auth Server │ │ Identity    │ │ Admin GW    │ │ EduBox      ││
│  │ ● Running   │ │ ● Running   │ │ ○ Stopped   │ │ ● Running   ││
│  │ [Stop]      │ │ [Stop]      │ │ [Start]     │ │ [Stop]      ││
│  └─────────────┘ └─────────────┘ └─────────────┘ └─────────────┘│
│                                                                  │
│  ┌─────────────┐ ┌─────────────┐ ┌─────────────┐ ┌─────────────┐│
│  │ FileManager │ │ CMS         │ │ Admin Web   │ │ ...         ││
│  │ ○ Stopped   │ │ ○ Stopped   │ │ ● Running   │ │             ││
│  │ [Start]     │ │ [Start]     │ │ [Stop]      │ │             ││
│  └─────────────┘ └─────────────┘ └─────────────┘ └─────────────┘│
│                                                                  │
├──────────────────────────────────────────────────────────────────┤
│  Infrastructure: [Start All] [Stop All]                          │
│  ┌────────┐ ┌────────┐ ┌────────┐ ┌────────┐ ┌────────┐        │
│  │ES ●    │ │RMQ ●   │ │Redis ● │ │MinIO ● │ │Kibana ○│        │
│  └────────┘ └────────┘ └────────┘ └────────┘ └────────┘        │
└──────────────────────────────────────────────────────────────────┘
```

#### Log View (Service Detail)
```
┌──────────────────────────────────────────────────────────────────┐
│  ← Back    EduBox Service                    [Restart] [Stop]    │
├──────────────────────────────────────────────────────────────────┤
│  Status: ● Running | PID: 12345 | Uptime: 5m 23s | Port: 44338  │
├──────────────────────────────────────────────────────────────────┤
│  Logs                                              [Clear] [⬇︎]  │
├──────────────────────────────────────────────────────────────────┤
│  10:30:01 [INF] Application starting...                          │
│  10:30:02 [INF] Loading configuration...                         │
│  10:30:03 [INF] Connecting to database...                        │
│  10:30:04 [INF] Database connected successfully                  │
│  10:30:05 [INF] Starting HTTP server on https://localhost:44338  │
│  10:30:05 [INF] Application started successfully                 │
│  10:30:10 [INF] Health check: OK                                 │
│  ...                                                             │
│  ▼ (auto-scroll)                                                 │
└──────────────────────────────────────────────────────────────────┘
```

---

## Backend Implementace (Go)

### Struktura projektu

```
service-manager/
├── cmd/
│   └── server/
│       └── main.go              # Entry point
├── internal/
│   ├── config/
│   │   └── config.go            # YAML parsing, konfigurace
│   ├── process/
│   │   └── manager.go           # Správa dotnet/node procesů
│   ├── docker/
│   │   └── client.go            # Docker API wrapper
│   ├── health/
│   │   └── checker.go           # Health check goroutiny
│   ├── api/
│   │   ├── router.go            # HTTP routes
│   │   ├── handlers.go          # Request handlers
│   │   └── websocket.go         # WebSocket hub
│   └── models/
│       └── types.go             # Datové struktury
├── web/                         # Svelte frontend (embedded)
│   ├── src/
│   │   ├── routes/
│   │   │   ├── +page.svelte     # Dashboard
│   │   │   ├── service/
│   │   │   │   └── [id]/+page.svelte  # Service detail
│   │   │   ├── infrastructure/+page.svelte
│   │   │   └── profiles/+page.svelte
│   │   ├── lib/
│   │   │   ├── components/      # UI komponenty
│   │   │   ├── stores/          # Svelte stores
│   │   │   └── api.ts           # API client
│   │   └── app.html
│   ├── package.json
│   └── vite.config.ts
├── services.yaml                # Konfigurace služeb
├── go.mod
├── go.sum
└── Makefile
```

### Klíčové Go komponenty

#### Process Manager
```go
type ProcessManager struct {
    processes map[string]*ManagedProcess
    mu        sync.RWMutex
    basePath  string
    events    chan ServiceEvent
}

type ManagedProcess struct {
    ID        string
    Config    ServiceConfig
    Cmd       *exec.Cmd
    State     ServiceState
    StartedAt time.Time
    Logs      *RingBuffer  // circular buffer pro logy (s TTL)
}

func (pm *ProcessManager) Start(id string) error
func (pm *ProcessManager) Stop(id string) error
func (pm *ProcessManager) StopAll(graceSeconds int) error
func (pm *ProcessManager) GetStatus(id string) ServiceStatus
func (pm *ProcessManager) StreamLogs(id string, ch chan<- LogEntry)
```

#### Docker Client
```go
type DockerManager struct {
    client      *docker.Client
    composePath string
    services    map[string]InfraService
    events      chan ServiceEvent
}

func (dm *DockerManager) StartAll() error
func (dm *DockerManager) StopAll() error
func (dm *DockerManager) StartService(id string) error
func (dm *DockerManager) StopService(id string) error
func (dm *DockerManager) GetStatus(id string) ServiceStatus
func (dm *DockerManager) StreamLogs(id string, ch chan<- LogEntry)
```

#### Health Checker
```go
type HealthChecker struct {
    services  []ServiceConfig
    infra     []InfraService
    interval  time.Duration
    timeout   time.Duration
    events    chan HealthEvent
}

func (hc *HealthChecker) Start(ctx context.Context)
func (hc *HealthChecker) CheckNow(id string) HealthStatus
```

#### WebSocket Hub
```go
type Hub struct {
    clients    map[*Client]bool
    broadcast  chan []byte
    register   chan *Client
    unregister chan *Client

    // Per-service log subscriptions
    logSubs    map[string]map[*Client]bool
}

func (h *Hub) Run()
func (h *Hub) BroadcastStatus(status ServiceStatus)
func (h *Hub) SendLog(serviceId string, entry LogEntry)
```

---

## Spuštění

### Development

```bash
# Backend
cd service-manager
go run cmd/server/main.go

# Frontend (separate terminal)
cd service-manager/web
yarn dev
```

### Production Build

```bash
# Build frontend
cd web && yarn build

# Build Go binary (s embedded frontend)
go build -o service-manager cmd/server/main.go

# Spuštění
./service-manager --config ./services.yaml
```

### Makefile targets

```makefile
dev:        # Spustí backend i frontend v dev módu (5088 + 5188)
build:      # Vytvoří produkční binárku
install:    # Nainstaluje do systému
clean:      # Vyčistí build artifacts
```

---

## Rozšíření do budoucna

1. **Dependency graph** - zobrazení závislostí mezi službami
2. **Auto-start dependencies** - při startu služby automaticky spustit závislosti
3. **Resource monitoring** - CPU/RAM využití jednotlivých služeb
4. **Notifications** - desktop notifikace při pádu služby
5. **Remote mode** - správa služeb na vzdáleném serveru přes SSH
6. **Multi-project** - podpora více projektů/solutions

---

## Příkazy pro Codex

Pro implementaci použij tyto příkazy:

```
Implementuj Go backend pro Service Manager podle tohoto design dokumentu.
Použij:
- Go 1.21+
- Chi router pro HTTP
- gorilla/websocket pro WebSocket
- Docker SDK pro Go
- gopkg.in/yaml.v3 pro YAML parsing

Struktura projektu je v sekci "Backend Implementace".
API endpointy jsou v sekci "REST API Endpointy".
WebSocket eventy jsou v sekci "WebSocket Events".
```

```
Implementuj Svelte frontend pro Service Manager podle tohoto design dokumentu.
Použij:
- Svelte 5 + SvelteKit
- TailwindCSS
- Lucide icons

Stránky a komponenty jsou popsány v sekci "Frontend UI".
```
