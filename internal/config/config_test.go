package config

import (
    "testing"

    "github.com/stretchr/testify/require"
)

func TestLoadConfig_Basic(t *testing.T) {
    cfg, err := LoadConfig("testdata/services.yaml")
    require.NoError(t, err)
    require.Equal(t, 5088, cfg.Settings.APIPort)
    require.Equal(t, "auth-server", cfg.Services[0].ID)
}
