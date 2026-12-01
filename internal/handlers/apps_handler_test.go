package handlers

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHandleAppsListMethod(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/api/apps/list", nil)
	rr := httptest.NewRecorder()
	HandleAppsList(rr, req)
	if rr.Code != http.StatusMethodNotAllowed {
		t.Errorf("expected 405 for POST on /api/apps/list, got %d", rr.Code)
	}
}

func TestHandleAppsUninstallValidation(t *testing.T) {
	// GET must be 405.
	reqGet := httptest.NewRequest(http.MethodGet, "/api/apps/uninstall", nil)
	rrGet := httptest.NewRecorder()
	HandleAppsUninstall(rrGet, reqGet)
	if rrGet.Code != http.StatusMethodNotAllowed {
		t.Errorf("expected 405 for GET on /api/apps/uninstall, got %d", rrGet.Code)
	}
	// Invalid JSON must be 400.
	reqBad := httptest.NewRequest(http.MethodPost, "/api/apps/uninstall", bytes.NewBufferString("{bad-json"))
	rrBad := httptest.NewRecorder()
	HandleAppsUninstall(rrBad, reqBad)
	if rrBad.Code != http.StatusBadRequest {
		t.Errorf("expected 400 for bad JSON, got %d", rrBad.Code)
	}
	// Injection-style package name must be 400, never reach pm.
	reqInj := httptest.NewRequest(http.MethodPost, "/api/apps/uninstall", bytes.NewBufferString(`{"package": "com.example.app; rm -rf /"}`))
	rrInj := httptest.NewRecorder()
	HandleAppsUninstall(rrInj, reqInj)
	if rrInj.Code != http.StatusBadRequest {
		t.Errorf("expected 400 for invalid package name, got %d", rrInj.Code)
	}
}

func TestHandleAppsClearDataRequiresConfirm(t *testing.T) {
	// confirm != package must be 400.
	req := httptest.NewRequest(http.MethodPost, "/api/apps/clear-data", bytes.NewBufferString(`{"package": "com.example.app", "confirm": "something-else"}`))
	rr := httptest.NewRecorder()
	HandleAppsClearData(rr, req)
	if rr.Code != http.StatusBadRequest {
		t.Errorf("expected 400 when confirm != package, got %d", rr.Code)
	}
}

func TestHandleAppsJobNotFound(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/api/apps/jobs?job=does-not-exist", nil)
	rr := httptest.NewRecorder()
	HandleAppsJob(rr, req)
	if rr.Code != http.StatusNotFound {
		t.Errorf("expected 404 for unknown job, got %d", rr.Code)
	}
}

func TestHandleAppsInstallMethod(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/api/apps/install", nil)
	rr := httptest.NewRecorder()
	HandleAppsInstall(rr, req)
	if rr.Code != http.StatusMethodNotAllowed {
		t.Errorf("expected 405 for GET on /api/apps/install, got %d", rr.Code)
	}
}
