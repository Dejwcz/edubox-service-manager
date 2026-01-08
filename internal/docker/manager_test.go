package docker

import (
    "testing"

    "edubox-service-manager/internal/models"
    "github.com/stretchr/testify/require"
)

func TestDockerManager_Status(t *testing.T) {
    services := []models.InfraService{{ID: "rabbitmq"}}
    dm := NewDockerManager(services)

    require.NoError(t, dm.StartService("rabbitmq"))
    status, ok := dm.Status("rabbitmq")
    require.True(t, ok)
    require.Equal(t, StateRunning, status.State)
}
