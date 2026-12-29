package transfer

import (
	"net/http"

	"github.com/rafaeldepontes/back/internal/application"
	"github.com/rafaeldepontes/back/internal/transfer/handler"
)

func RegisterRoutes(mux *http.ServeMux, app *application.Application) {
	mux.HandleFunc("POST /api/v1/transfers", handler.Create(app))
}
