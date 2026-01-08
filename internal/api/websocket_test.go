package api

import (
    "testing"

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
