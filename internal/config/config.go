package config

import (
    "os"

    "edubox-service-manager/internal/models"
    "gopkg.in/yaml.v3"
)

func LoadConfig(path string) (*models.Config, error) {
    data, err := os.ReadFile(path)
    if err != nil {
        return nil, err
    }
    var cfg models.Config
    if err := yaml.Unmarshal(data, &cfg); err != nil {
        return nil, err
    }
    return &cfg, nil
}
