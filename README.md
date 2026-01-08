# EduBox Service Manager

Nástroj pro správu mikroservisní architektury EduBox na Linuxu.

## Funkce

- Start/Stop jednotlivých služeb (.NET, Node.js)
- Správa Docker infrastruktury
- Health check monitoring
- Live log streaming
- Profily pro spuštění skupin služeb

## Tech Stack

- **Backend:** Go + Chi + gorilla/websocket
- **Frontend:** Svelte 5 + TailwindCSS
- **Config:** YAML

## Instalace

```bash
# TODO: po implementaci
make build
./service-manager
```

## Dokumentace

Viz [DESIGN.md](./DESIGN.md) pro detailní specifikaci.
