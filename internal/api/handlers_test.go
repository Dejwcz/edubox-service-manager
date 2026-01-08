package api

import (
    "bytes"
    "encoding/json"
    "net/http"
    "net/http/httptest"
    "testing"
    "time"

    dockermgr "edubox-service-manager/internal/docker"
    "edubox-service-manager/internal/logging"
    "edubox-service-manager/internal/models"
    "edubox-service-manager/internal/process"
    "github.com/stretchr/testify/require"
)

type servicesResponse struct {
    Services []models.Service `json:"services"`
}

type profilesResponse struct {
    Profiles []models.Profile `json:"profiles"`
}

func TestGetServices(t *testing.T) {
    cfg := &models.Config{Services: []models.Service{{ID: "svc"}}}
    srv := NewServer(cfg, nil)
    router := NewRouter(srv)

    req := httptest.NewRequest(http.MethodGet, "/api/services", nil)
    res := httptest.NewRecorder()

    router.ServeHTTP(res, req)
    require.Equal(t, http.StatusOK, res.Code)

    var payload servicesResponse
    require.NoError(t, json.NewDecoder(res.Body).Decode(&payload))
    require.Len(t, payload.Services, 1)
    require.Equal(t, "svc", payload.Services[0].ID)
}

func TestProfileCRUD(t *testing.T) {
    cfg := &models.Config{}
    srv := NewServer(cfg, nil)
    router := NewRouter(srv)

    profile := models.Profile{ID: "core", Name: "Core", Services: []string{"svc"}}
    body, err := json.Marshal(profile)
    require.NoError(t, err)

    createReq := httptest.NewRequest(http.MethodPost, "/api/profiles", bytes.NewBuffer(body))
    createRes := httptest.NewRecorder()
    router.ServeHTTP(createRes, createReq)
    require.Equal(t, http.StatusCreated, createRes.Code)

    listReq := httptest.NewRequest(http.MethodGet, "/api/profiles", nil)
    listRes := httptest.NewRecorder()
    router.ServeHTTP(listRes, listReq)
    require.Equal(t, http.StatusOK, listRes.Code)

    var listPayload profilesResponse
    require.NoError(t, json.NewDecoder(listRes.Body).Decode(&listPayload))
    require.Len(t, listPayload.Profiles, 1)

    deleteReq := httptest.NewRequest(http.MethodDelete, "/api/profiles/core", nil)
    deleteRes := httptest.NewRecorder()
    router.ServeHTTP(deleteRes, deleteReq)
    require.Equal(t, http.StatusNoContent, deleteRes.Code)
}

type infraResponse struct {
    Infrastructure []dockermgr.ServiceStatus `json:"infrastructure"`
}

func TestGetInfrastructure(t *testing.T) {
    services := []models.InfraService{{ID: "rabbitmq"}}
    dm := dockermgr.NewDockerManager(services)
    cfg := &models.Config{}
    srv := NewServer(cfg, dm)
    router := NewRouter(srv)

    req := httptest.NewRequest(http.MethodGet, "/api/infrastructure", nil)
    res := httptest.NewRecorder()
    router.ServeHTTP(res, req)
    require.Equal(t, http.StatusOK, res.Code)

    var payload infraResponse
    require.NoError(t, json.NewDecoder(res.Body).Decode(&payload))
    require.Len(t, payload.Infrastructure, 1)
    require.Equal(t, "rabbitmq", payload.Infrastructure[0].ID)
}

func TestGetServices_JSONCasing(t *testing.T) {
    cfg := &models.Config{Services: []models.Service{{ID: "svc", Name: "Svc", Group: "backend", Port: 123}}}
    srv := NewServer(cfg, nil)
    router := NewRouter(srv)

    req := httptest.NewRequest(http.MethodGet, "/api/services", nil)
    res := httptest.NewRecorder()
    router.ServeHTTP(res, req)

    var payload map[string][]map[string]interface{}
    require.NoError(t, json.NewDecoder(res.Body).Decode(&payload))
    first := payload["services"][0]
    require.NotNil(t, first["id"])
    require.NotNil(t, first["name"])
    require.NotNil(t, first["group"])
    require.NotNil(t, first["port"])
}

func TestGetServices_StatusFields(t *testing.T) {
    cfg := &models.Config{Services: []models.Service{{ID: "svc"}}}
    srv := NewServer(cfg, nil)
    router := NewRouter(srv)

    req := httptest.NewRequest(http.MethodGet, "/api/services", nil)
    res := httptest.NewRecorder()
    router.ServeHTTP(res, req)

    var payload map[string][]map[string]interface{}
    require.NoError(t, json.NewDecoder(res.Body).Decode(&payload))
    first := payload["services"][0]
    require.NotNil(t, first["state"])
    require.NotNil(t, first["health"])
}

func TestServiceStartStop(t *testing.T) {
    cfg := &models.Config{
        Services: []models.Service{{ID: "svc", Command: "sleep 1", WorkingDir: "/tmp"}},
    }
    pm := process.NewProcessManager("/tmp", logging.NewRingBuffer(10, time.Minute))
    srv := NewServer(cfg, nil)
    srv.AttachProcessManager(pm)
    router := NewRouter(srv)

    startReq := httptest.NewRequest(http.MethodPost, "/api/services/svc/start", nil)
    startRes := httptest.NewRecorder()
    router.ServeHTTP(startRes, startReq)
    require.Equal(t, http.StatusAccepted, startRes.Code)

    stopReq := httptest.NewRequest(http.MethodPost, "/api/services/svc/stop", nil)
    stopRes := httptest.NewRecorder()
    router.ServeHTTP(stopRes, stopReq)
    require.Equal(t, http.StatusAccepted, stopRes.Code)
}

func TestProfileStartStop(t *testing.T) {
    cfg := &models.Config{
        Services: []models.Service{{ID: "svc", Command: "sleep 1", WorkingDir: "/tmp"}},
        Profiles: []models.Profile{{ID: "core", Name: "Core", Services: []string{"svc"}}},
    }
    pm := process.NewProcessManager("/tmp", logging.NewRingBuffer(10, time.Minute))
    srv := NewServer(cfg, nil)
    srv.AttachProcessManager(pm)
    router := NewRouter(srv)

    startReq := httptest.NewRequest(http.MethodPost, "/api/profiles/core/start", nil)
    startRes := httptest.NewRecorder()
    router.ServeHTTP(startRes, startReq)
    require.Equal(t, http.StatusAccepted, startRes.Code)

    stopReq := httptest.NewRequest(http.MethodPost, "/api/profiles/core/stop", nil)
    stopRes := httptest.NewRecorder()
    router.ServeHTTP(stopRes, stopReq)
    require.Equal(t, http.StatusAccepted, stopRes.Code)
}

func TestInfrastructureStartStop(t *testing.T) {
    services := []models.InfraService{{ID: "rabbitmq"}}
    dm := dockermgr.NewDockerManager(services)
    cfg := &models.Config{}
    srv := NewServer(cfg, dm)
    router := NewRouter(srv)

    startReq := httptest.NewRequest(http.MethodPost, "/api/infrastructure/start", nil)
    startRes := httptest.NewRecorder()
    router.ServeHTTP(startRes, startReq)
    require.Equal(t, http.StatusAccepted, startRes.Code)

    stopReq := httptest.NewRequest(http.MethodPost, "/api/infrastructure/stop", nil)
    stopRes := httptest.NewRecorder()
    router.ServeHTTP(stopRes, stopReq)
    require.Equal(t, http.StatusAccepted, stopRes.Code)
}
