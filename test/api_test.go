package test

import (
	"bytes"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"testing"

	"github.com/gofiber/fiber/v2"

	"github.com/example/fiber-go-monolithic-boilerplate/internal/app"
	"github.com/example/fiber-go-monolithic-boilerplate/internal/config"
)

func newTestApp(t *testing.T) *fiber.App {
	t.Helper()

	cfg := config.Default()
	cfg.AppEnv = "test"
	cfg.Port = "0"

	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	return app.NewRouter(cfg, logger)
}

func TestRoot(t *testing.T) {
	app := newTestApp(t)
	req, _ := http.NewRequest(http.MethodGet, "/", nil)

	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, resp.StatusCode)
	}
	body, _ := io.ReadAll(resp.Body)
	assertOK(t, body)
}

func TestHealth(t *testing.T) {
	app := newTestApp(t)
	req, _ := http.NewRequest(http.MethodGet, "/health", nil)

	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, resp.StatusCode)
	}
	body, _ := io.ReadAll(resp.Body)
	assertOK(t, body)
}

func TestCreateAndGetUser(t *testing.T) {
	app := newTestApp(t)

	payload := []byte(`{"name":"Ada Lovelace","email":"ada@example.com"}`)
	createReq, _ := http.NewRequest(http.MethodPost, "/api/v1/users", bytes.NewReader(payload))
	createReq.Header.Set("Content-Type", "application/json")

	createResp, err := app.Test(createReq)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}

	if createResp.StatusCode != http.StatusCreated {
		body, _ := io.ReadAll(createResp.Body)
		t.Fatalf("expected status %d, got %d: %s", http.StatusCreated, createResp.StatusCode, string(body))
	}

	var created struct {
		OK   bool `json:"ok"`
		Data struct {
			ID    string `json:"id"`
			Name  string `json:"name"`
			Email string `json:"email"`
		} `json:"data"`
	}
	body, _ := io.ReadAll(createResp.Body)
	if err := json.Unmarshal(body, &created); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if !created.OK || created.Data.ID == "" || created.Data.Email != "ada@example.com" {
		t.Fatalf("unexpected create response: %+v", created)
	}

	getReq, _ := http.NewRequest(http.MethodGet, "/api/v1/users/"+created.Data.ID, nil)
	getResp, err := app.Test(getReq)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}

	if getResp.StatusCode != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, getResp.StatusCode)
	}
	getBody, _ := io.ReadAll(getResp.Body)
	assertOK(t, getBody)
}

func TestDuplicateEmailReturns409(t *testing.T) {
	app := newTestApp(t)
	payload := []byte(`{"name":"Grace Hopper","email":"grace@example.com"}`)

	firstReq, _ := http.NewRequest(http.MethodPost, "/api/v1/users", bytes.NewReader(payload))
	firstReq.Header.Set("Content-Type", "application/json")
	app.Test(firstReq)

	secondReq, _ := http.NewRequest(http.MethodPost, "/api/v1/users", bytes.NewReader(payload))
	secondReq.Header.Set("Content-Type", "application/json")
	secondResp, _ := app.Test(secondReq)

	if secondResp.StatusCode != http.StatusConflict {
		body, _ := io.ReadAll(secondResp.Body)
		t.Fatalf("expected status %d, got %d: %s", http.StatusConflict, secondResp.StatusCode, string(body))
	}
}

func TestInvalidJSONReturns400(t *testing.T) {
	app := newTestApp(t)
	req, _ := http.NewRequest(http.MethodPost, "/api/v1/users", bytes.NewReader([]byte(`{"name":`)))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}

	if resp.StatusCode != http.StatusBadRequest {
		body, _ := io.ReadAll(resp.Body)
		t.Fatalf("expected status %d, got %d: %s", http.StatusBadRequest, resp.StatusCode, string(body))
	}
	body, _ := io.ReadAll(resp.Body)
	assertNotOK(t, body)
}

func TestUnknownRouteReturns404(t *testing.T) {
	app := newTestApp(t)
	req, _ := http.NewRequest(http.MethodGet, "/missing", nil)

	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}

	if resp.StatusCode != http.StatusNotFound {
		body, _ := io.ReadAll(resp.Body)
		t.Fatalf("expected status %d, got %d: %s", http.StatusNotFound, resp.StatusCode, string(body))
	}
	body, _ := io.ReadAll(resp.Body)
	assertNotOK(t, body)
}

func assertOK(t *testing.T, body []byte) {
	t.Helper()
	var envelope struct {
		OK bool `json:"ok"`
	}
	if err := json.Unmarshal(body, &envelope); err != nil {
		t.Fatalf("failed to decode body: %v", err)
	}
	if !envelope.OK {
		t.Fatalf("expected ok=true, body=%s", string(body))
	}
}

func assertNotOK(t *testing.T, body []byte) {
	t.Helper()
	var envelope struct {
		OK bool `json:"ok"`
	}
	if err := json.Unmarshal(body, &envelope); err != nil {
		t.Fatalf("failed to decode body: %v", err)
	}
	if envelope.OK {
		t.Fatalf("expected ok=false, body=%s", string(body))
	}
}
