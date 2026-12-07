package hvm

import (
	"encoding/json"
	"net/http/httptest"
	"testing"
)

func TestVersionIsCanonicalV2(t *testing.T) {
	if Version != "2.0.0" {
		t.Fatalf("Version=%q, want %q", Version, "2.0.0")
	}
}

func TestHealthReportsCanonicalVersion(t *testing.T) {
	h := New(8181)
	req := httptest.NewRequest("GET", "/health", nil)
	rec := httptest.NewRecorder()

	h.handleHealth(rec, req)

	if rec.Code != 200 {
		t.Fatalf("status=%d, want 200", rec.Code)
	}
	var body struct {
		Status    string `json:"status"`
		Contracts int    `json:"contracts"`
		Version   string `json:"version"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode health response: %v", err)
	}
	if body.Status != "ok" {
		t.Fatalf("status=%q, want ok", body.Status)
	}
	if body.Version != Version {
		t.Fatalf("health version=%q, canonical=%q", body.Version, Version)
	}
	if body.Version != "2.0.0" {
		t.Fatalf("health version=%q, want 2.0.0", body.Version)
	}
}
