package config

import (
    "fmt"

    "edubox-service-manager/internal/models"
)

func ValidateConfig(cfg *models.Config) error {
    for _, svc := range cfg.Services {
        if svc.ID == "" {
            return fmt.Errorf("service id required")
        }
    }
    return nil
}
