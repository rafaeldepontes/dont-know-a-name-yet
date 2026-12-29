package healthcheck

import (
	"net/http"

	"github.com/rafaeldepontes/back/internal/healthcheck/handler"
)

func RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /healthz", handler.Handle)
}
