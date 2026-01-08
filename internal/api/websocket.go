package api

import "sync"

type Client struct {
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
