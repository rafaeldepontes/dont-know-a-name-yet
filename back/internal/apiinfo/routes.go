package apiinfo

import (
	"net/http"

	"github.com/rafaeldepontes/back/internal/apiinfo/handler"
	"github.com/rafaeldepontes/back/internal/application"
)

func RegisterRoutes(mux *http.ServeMux, app *application.Application) {
	mux.HandleFunc("GET /api/v1", handler.Handle(app))
}
