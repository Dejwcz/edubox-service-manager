package process

import (
    "testing"
    "time"

    "edubox-service-manager/internal/logging"
    "edubox-service-manager/internal/models"
    "github.com/stretchr/testify/require"
)

func TestProcessManager_StartStop(t *testing.T) {
    rb := logging.NewRingBuffer(10, time.Minute)
    pm := NewProcessManager("/tmp", rb)
    svc := models.Service{ID: "sleep", Command: "sleep 2", WorkingDir: "/tmp"}

    require.NoError(t, pm.Start(svc))
    require.NoError(t, pm.Stop("sleep", 2))
}

func TestProcessManager_StopAll(t *testing.T) {
    rb := logging.NewRingBuffer(10, time.Minute)
    pm := NewProcessManager("/tmp", rb)
    svc := models.Service{ID: "sleep", Command: "sleep 2", WorkingDir: "/tmp"}

    require.NoError(t, pm.Start(svc))
    require.NoError(t, pm.StopAll(2))
}
