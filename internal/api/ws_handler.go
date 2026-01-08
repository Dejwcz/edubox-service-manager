package api

import (
    "encoding/json"
    "net/http"

    "github.com/gorilla/websocket"
)

type wsMessage struct {
    Type    string `json:"type"`
    Payload struct {
        ServiceID string `json:"serviceId"`
    } `json:"payload"`
}

var upgrader = websocket.Upgrader{
    CheckOrigin: func(r *http.Request) bool {
        return true
    },
}

func (h *Hub) ServeWS(w http.ResponseWriter, r *http.Request) {
    conn, err := upgrader.Upgrade(w, r, nil)
    if err != nil {
        return
    }

    client := &Client{hub: h, conn: conn, send: make(chan []byte, 64)}
    h.register <- client

    go client.writePump()
    client.readPump()
}

func (c *Client) readPump() {
    defer func() {
        c.hub.unregister <- c
        _ = c.conn.Close()
    }()

    for {
        _, message, err := c.conn.ReadMessage()
        if err != nil {
            break
        }
        var msg wsMessage
        if err := json.Unmarshal(message, &msg); err != nil {
            continue
        }
        switch msg.Type {
        case "subscribe:logs":
            if msg.Payload.ServiceID != "" {
                c.hub.SubscribeLogs(msg.Payload.ServiceID, c)
            }
        case "unsubscribe:logs":
            if msg.Payload.ServiceID != "" {
                c.hub.UnsubscribeLogs(msg.Payload.ServiceID, c)
            }
        }
    }
}

func (c *Client) writePump() {
    defer func() {
        _ = c.conn.Close()
    }()

    for msg := range c.send {
        if err := c.conn.WriteMessage(websocket.TextMessage, msg); err != nil {
            break
        }
    }
}
