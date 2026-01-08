package config

import (
    "testing"

    "edubox-service-manager/internal/models"
    "github.com/stretchr/testify/require"
)

func TestLoadConfig_Basic(t *testing.T) {
    cfg, err := LoadConfig("testdata/services.yaml")
    require.NoError(t, err)
    require.Equal(t, 5088, cfg.Settings.APIPort)
    require.Equal(t, "auth-server", cfg.Services[0].ID)
}

func TestValidateConfig_MissingServiceID(t *testing.T) {
    cfg := &models.Config{
        Services: []models.Service{
            {Name: "Bad"},
        },
    }

    err := ValidateConfig(cfg)
    require.Error(t, err)
}
