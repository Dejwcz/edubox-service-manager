# EduBox Service Manager - Design (2026-01-08)

## Context
EduBox ma mikroservisni architekturu (FE apps -> GW -> BE servisky) a potrebuje lokalni, vizualne citelny nastroj pro start/stop, health check a logy. Reseni bude lokalni tool bez auth, pristupny jen na localhost. V dev modu bezi Go API + Vite server, v produkci jedna binarka s embedovanym frontendem.

## Decisions
- **Ports**: Go API `5088`, Vite dev `5188`.
- **Runtime**: Dev mode = Go API + Vite (hot reload), prod mode = jedna Go binarka s `go:embed`.
- **Config**: YAML (`services.yaml`) jako zdroj pravdy, bez DB.
- **Health**: HTTP endpoint nebo TCP check pro frontendy bez /health.
- **Graceful shutdown**: manager pri ukonceni posle SIGTERM vsem child procesum, pocka `shutdownGraceSeconds`, pak SIGKILL.
- **Auto-restart**: per-service `autoRestart: true` spousti sluzbu po padu.
- **Startup order**: per-profile `startOrder: [...]` urcuje poradi startu v profilech.
- **Log retention**: ring buffer + TTL (`logTtlSeconds`, default 3600s).

## V1 Scope
- Start/Stop/Restart sluzeb (dotnet/node) + infrastrukturni kontejnery.
- Health monitoring + WS broadcast.
- Live log streaming per-service (subscribe/unsubscribe).
- Profily v UI + CRUD (create/edit/delete) a start/stop profilu respektujici `startOrder`.
- Infra sekce v UI pripraveno na docker-compose, i kdyz se bude pouzivat pozdeji.

## Config Additions
```
settings:
  apiPort: 5088
  uiDevPort: 5188
  logTtlSeconds: 3600
  shutdownGraceSeconds: 10

services:
  - id: auth-server
    autoRestart: true

profiles:
  - id: core
    startOrder:
      - identity
      - administration
      - saas
      - auth-server
```

## UI/UX
- Dashboard s filtrem podle group, rychle Start/Stop, viditelny status/health.
- Detail sluzby s logy (auto-scroll, pause, clear) a akcemi Start/Stop/Restart.
- Infrastructure stranka se stavem kontejneru a start/stop akci.
- Profiles stranka s CRUD a spustenim profilu.

## Risks / Notes
- Auto-restart musi respektovat manualni stop (neprehazovat rucne vypnute sluzby).
- Startup order je explicitni; sluzby mimo `startOrder` se spusti po nem.
- Docker ovladani aktivni pozdeji, ale API/UI pripraveny uz v1.
