package healthcheck

import (
	"net/http"

	"github.com/rafaeldepontes/back/internal/application"
	"github.com/rafaeldepontes/back/internal/healthcheck/handler"
)

func RegisterRoutes(mux *http.ServeMux, app *application.Application) {
	mux.HandleFunc("GET /healthz", handler.Handle(app))
}
