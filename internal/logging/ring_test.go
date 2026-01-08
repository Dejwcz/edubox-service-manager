package logging

import (
    "testing"
    "time"

    "github.com/stretchr/testify/require"
)

func TestRingBuffer_TTL(t *testing.T) {
    rb := NewRingBuffer(3, time.Second)

    rb.Add("svc", "line1", time.Now().Add(-2*time.Second))
    rb.Add("svc", "line2", time.Now())

    entries := rb.List("svc")
    require.Len(t, entries, 1)
    require.Equal(t, "line2", entries[0].Message)
}
