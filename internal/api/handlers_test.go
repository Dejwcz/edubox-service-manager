package api

import (
    "bytes"
    "encoding/json"
    "net/http"
    "net/http/httptest"
    "testing"

    "edubox-service-manager/internal/models"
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
    srv := NewServer(cfg)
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
    srv := NewServer(cfg)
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
