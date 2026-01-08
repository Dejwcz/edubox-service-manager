package main

import (
    "net/http"
    "net/http/httptest"
    "testing"

    dockermgr "edubox-service-manager/internal/docker"
    "edubox-service-manager/internal/models"
    "github.com/stretchr/testify/require"
)

func TestServerHealth(t *testing.T) {
    cfg := &models.Config{}
    dm := dockermgr.NewDockerManager(nil)
    router := newRouter(cfg, dm, nil, nil, nil)

    req := httptest.NewRequest(http.MethodGet, "/api/health", nil)
    res := httptest.NewRecorder()

    router.ServeHTTP(res, req)
    require.Equal(t, http.StatusOK, res.Code)
}

func TestServerStatic(t *testing.T) {
    cfg := &models.Config{}
    dm := dockermgr.NewDockerManager(nil)
    router := newRouter(cfg, dm, nil, nil, nil)

    req := httptest.NewRequest(http.MethodGet, "/", nil)
    res := httptest.NewRecorder()

    router.ServeHTTP(res, req)
    require.Equal(t, http.StatusOK, res.Code)
}
