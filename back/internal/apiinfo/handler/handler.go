package handler

import (
	"net/http"

	"github.com/rafaeldepontes/back/internal/application"
)

type response struct {
	Message string `json:"message"`
	Status  string `json:"status"`
}

func Handle(app *application.Application) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		app.WriteJSON(w, http.StatusOK, response{
			Message: "financial platform API",
			Status:  "ready",
		})
	}
}
