package api

import (
    "encoding/json"
    "testing"

    "edubox-service-manager/internal/models"
    "github.com/stretchr/testify/require"
)

func TestHub_SubscribeLogs(t *testing.T) {
    hub := NewHub()
    client := &Client{send: make(chan []byte, 1)}

    hub.SubscribeLogs("svc", client)
    require.Contains(t, hub.logSubs, "svc")
    require.Contains(t, hub.logSubs["svc"], client)

    hub.UnsubscribeLogs("svc", client)
    require.NotContains(t, hub.logSubs["svc"], client)
}

func TestEncodeEvent(t *testing.T) {
    payload := models.ServiceStatus{State: "running", Health: "healthy"}
    data := encodeEvent("service:status", payload)

    var decoded map[string]interface{}
    require.NoError(t, json.Unmarshal(data, &decoded))
    require.Equal(t, "service:status", decoded["type"])
    require.NotNil(t, decoded["payload"])
}
