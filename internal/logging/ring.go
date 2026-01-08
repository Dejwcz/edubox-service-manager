package logging

import (
    "sync"
    "time"
)

type LogEntry struct {
    ServiceID string
    Timestamp time.Time
    Message   string
}

type RingBuffer struct {
    mu       sync.Mutex
    capacity int
    ttl      time.Duration
    entries  map[string][]LogEntry
}

func NewRingBuffer(capacity int, ttl time.Duration) *RingBuffer {
    if capacity < 1 {
        capacity = 1
    }
    return &RingBuffer{
        capacity: capacity,
        ttl:      ttl,
        entries:  make(map[string][]LogEntry),
    }
}

func (rb *RingBuffer) Add(serviceID, message string, ts time.Time) {
    rb.mu.Lock()
    defer rb.mu.Unlock()

    entry := LogEntry{
        ServiceID: serviceID,
        Timestamp: ts,
        Message:   message,
    }

    buf := append(rb.entries[serviceID], entry)
    buf = rb.trim(buf, time.Now())
    rb.entries[serviceID] = buf
}

func (rb *RingBuffer) List(serviceID string) []LogEntry {
    rb.mu.Lock()
    defer rb.mu.Unlock()

    buf := rb.entries[serviceID]
    buf = rb.trim(buf, time.Now())
    rb.entries[serviceID] = buf

    out := make([]LogEntry, len(buf))
    copy(out, buf)
    return out
}

func (rb *RingBuffer) trim(buf []LogEntry, now time.Time) []LogEntry {
    if rb.ttl > 0 {
        cutoff := now.Add(-rb.ttl)
        filtered := buf[:0]
        for _, entry := range buf {
            if entry.Timestamp.After(cutoff) || entry.Timestamp.Equal(cutoff) {
                filtered = append(filtered, entry)
            }
        }
        buf = filtered
    }

    if len(buf) > rb.capacity {
        buf = buf[len(buf)-rb.capacity:]
    }

    return buf
}
