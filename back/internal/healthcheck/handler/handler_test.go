package handler

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/rafaeldepontes/back/internal/application"
)

func TestHandle(t *testing.T) {
	app := application.New(nil)
	recorder := httptest.NewRecorder()
	Handle(app)(recorder, httptest.NewRequest(http.MethodGet, "/healthz", nil))

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, recorder.Code)
	}
	if contentType := recorder.Header().Get("Content-Type"); contentType != "application/json" {
		t.Fatalf("expected JSON content type, got %q", contentType)
	}
}
