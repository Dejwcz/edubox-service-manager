package api

import (
    "encoding/json"
    "sync"

    "edubox-service-manager/internal/logging"
    "edubox-service-manager/internal/models"
    "github.com/gorilla/websocket"
)

type Client struct {
    hub  *Hub
    conn *websocket.Conn
    send chan []byte
}

type Hub struct {
    mu         sync.Mutex
    clients    map[*Client]bool
    broadcast  chan []byte
    register   chan *Client
    unregister chan *Client
    logSubs    map[string]map[*Client]bool
}

func NewHub() *Hub {
    return &Hub{
        clients:    make(map[*Client]bool),
        broadcast:  make(chan []byte, 64),
        register:   make(chan *Client, 16),
        unregister: make(chan *Client, 16),
        logSubs:    make(map[string]map[*Client]bool),
    }
}

func (h *Hub) Run() {
    for {
        select {
        case client := <-h.register:
            h.mu.Lock()
            h.clients[client] = true
            h.mu.Unlock()
        case client := <-h.unregister:
            h.mu.Lock()
            if _, ok := h.clients[client]; ok {
                delete(h.clients, client)
                close(client.send)
            }
            h.mu.Unlock()
        case msg := <-h.broadcast:
            h.mu.Lock()
            for client := range h.clients {
                select {
                case client.send <- msg:
                default:
                    close(client.send)
                    delete(h.clients, client)
                }
            }
            h.mu.Unlock()
        }
    }
}

func (h *Hub) SubscribeLogs(serviceID string, client *Client) {
    h.mu.Lock()
    defer h.mu.Unlock()

    if h.logSubs[serviceID] == nil {
        h.logSubs[serviceID] = make(map[*Client]bool)
    }
    h.logSubs[serviceID][client] = true
}

func (h *Hub) UnsubscribeLogs(serviceID string, client *Client) {
    h.mu.Lock()
    defer h.mu.Unlock()

    if subs, ok := h.logSubs[serviceID]; ok {
        delete(subs, client)
        if len(subs) == 0 {
            delete(h.logSubs, serviceID)
        }
    }
}

func (h *Hub) BroadcastStatus(serviceID string, status models.ServiceStatus) {
    payload := map[string]interface{}{
        "id":            serviceID,
        "state":         status.State,
        "health":        status.Health,
        "pid":           status.PID,
        "uptimeSeconds": status.UptimeSeconds,
    }
    h.broadcast <- encodeEvent("service:status", payload)
}

func (h *Hub) SendLog(entry logging.LogEntry) {
    payload := map[string]interface{}{
        "serviceId": entry.ServiceID,
        "timestamp": entry.Timestamp,
        "level":     "stdout",
        "message":   entry.Message,
    }
    data := encodeEvent("service:log", payload)
    h.mu.Lock()
    subs := h.logSubs[entry.ServiceID]
    for client := range subs {
        select {
        case client.send <- data:
        default:
            close(client.send)
            delete(subs, client)
        }
    }
    h.mu.Unlock()
}

func encodeEvent(eventType string, payload interface{}) []byte {
    data, _ := json.Marshal(map[string]interface{}{
        "type":    eventType,
        "payload": payload,
    })
    return data
}
