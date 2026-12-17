package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealth(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/health", nil))
	body := rec.Body.String()
	if rec.Code != 200 || !strings.Contains(body, `"ok":true`) ||
		!strings.Contains(body, `"agente":"ara1392"`) || !strings.Contains(body, `"porta":13920`) {
		t.Fatal(body)
	}
}

func TestDemoAndArchive(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/demo", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "FUT-2040-02") {
		t.Fatal(rec.Body.String())
	}
	rec = httptest.NewRecorder()
	body := `{"records":[{"id":"X","title":"Scenario","year":2026,"type":"tape","tags":[],"checksum":"","size_kb":10,"retention_years":0,"source":""}]}`
	handler().ServeHTTP(rec, httptest.NewRequest("POST", "/api/archive", strings.NewReader(body)))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"critical"`) {
		t.Fatal(rec.Body.String())
	}
	for _, bad := range []string{"{bad", `{"records":[]}`, `{"records":[{"id":"X","year":2026}]}`} {
		rec = httptest.NewRecorder()
		handler().ServeHTTP(rec, httptest.NewRequest("POST", "/api/archive", strings.NewReader(bad)))
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("bad %q should 400, got %d", bad, rec.Code)
		}
	}
	rec = httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/archive", nil))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatal("GET archive should 405")
	}
}
