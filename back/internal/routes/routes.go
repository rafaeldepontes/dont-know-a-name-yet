package routes

import (
	"net/http"

	"github.com/rafaeldepontes/back/internal/apiinfo"
	"github.com/rafaeldepontes/back/internal/application"
	"github.com/rafaeldepontes/back/internal/healthcheck"
)

func Register(mux *http.ServeMux, app *application.Application) {
	healthcheck.RegisterRoutes(mux, app)
	apiinfo.RegisterRoutes(mux, app)
}
