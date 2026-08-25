package server

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealthRoute(t *testing.T) {
	rec := httptest.NewRecorder()
	New().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/health", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
}

func TestFreqsRoute(t *testing.T) {
	body := `{"shaft_speed_rpm":1800,"ball_count":9,"pitch_diameter":39.0,"ball_diameter":7.94,"contact_angle_deg":0,"fixed_ring":"outer"}`
	rec := httptest.NewRecorder()
	New().ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/freqs", strings.NewReader(body)))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	var out map[string]float64
	if err := json.NewDecoder(rec.Body).Decode(&out); err != nil {
		t.Fatal(err)
	}
	if out["bpfi"] <= out["bpfo"] {
		t.Fatalf("expected bpfi > bpfo, got %+v", out)
	}
}

func TestFreqsRouteRejectsBadInput(t *testing.T) {
	rec := httptest.NewRecorder()
	New().ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/freqs", bytes.NewBufferString(`{"shaft_speed_rpm":0}`)))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d", rec.Code)
	}
}

func TestRingsRoute(t *testing.T) {
	body := `{"shaft_speed_rpm":1800,"ball_count":9,"pitch_diameter":39.0,"ball_diameter":7.94}`
	rec := httptest.NewRecorder()
	New().ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/rings", strings.NewReader(body)))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
}
