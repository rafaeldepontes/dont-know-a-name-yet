package application

import (
	json "encoding/json/v2"
	"log/slog"
	"net/http"

	"github.com/rafaeldepontes/back/internal/service"
	"github.com/rafaeldepontes/back/internal/utils"
)

type Application struct {
	Logger          *slog.Logger
	TransferService service.TransferService
}

func New(logger *slog.Logger) *Application {
	return &Application{Logger: logger}
}

func (app *Application) WriteJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	if err := json.MarshalWrite(w, payload); err != nil && app.Logger != nil {
		app.Logger.Error(utils.MessageJSONEncodeFailed, "error", err)
	}
}
