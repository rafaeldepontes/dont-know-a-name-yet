package routes

import (
	"net/http"

	"github.com/rafaeldepontes/back/internal/apiinfo"
	"github.com/rafaeldepontes/back/internal/healthcheck"
)

func Register(mux *http.ServeMux) {
	healthcheck.RegisterRoutes(mux)
	apiinfo.RegisterRoutes(mux)
}
