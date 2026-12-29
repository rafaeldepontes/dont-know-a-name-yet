package apiinfo

import (
	"net/http"

	"github.com/rafaeldepontes/back/internal/apiinfo/handler"
)

func RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/v1", handler.Handle)
}
