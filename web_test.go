package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealthAndDemo(t *testing.T) {
	h := handler()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/api/health", nil))
	if !strings.Contains(rec.Body.String(), `"agente":"ara1268"`) || !strings.Contains(rec.Body.String(), `"porta":12680`) {
		t.Fatalf("health = %s", rec.Body.String())
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/api/demo", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "Weekly report") {
		t.Fatalf("demo = %d %s", rec.Code, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	body := strings.NewReader(`{"tasks":[{"title":"X","team":"T","frequency_days":7,"last_done_days_ago":10,"minutes":30}]}`)
	h.ServeHTTP(rec, httptest.NewRequest("POST", "/api/planejar", body))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"overdue":1`) {
		t.Fatalf("post = %d %s", rec.Code, rec.Body.String())
	}
}
