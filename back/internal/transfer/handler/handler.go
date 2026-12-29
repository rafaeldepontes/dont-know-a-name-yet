package handler

import (
	"net/http"
	"time"

	json "encoding/json/v2"

	"github.com/rafaeldepontes/back/internal/application"
	"github.com/rafaeldepontes/back/internal/domain/money"
	"github.com/rafaeldepontes/back/internal/domain/transfer"
	"github.com/rafaeldepontes/back/internal/utils"
)

func Create(app *application.Application) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if app.TransferService == nil {
			app.WriteJSON(w, http.StatusServiceUnavailable, map[string]string{
				"error": utils.ErrTransferRepositoryUnavailable.Error(),
			})
			return
		}

		var request createRequest
		if err := json.UnmarshalRead(r.Body, &request); err != nil {
			app.WriteJSON(w, http.StatusBadRequest, map[string]string{
				"error": utils.ErrInvalidRequestPayload.Error(),
			})
			return
		}

		amount, err := money.NewAmount(request.AmountCents)
		if err != nil {
			app.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}

		value, err := transfer.New(
			request.ID,
			request.SourceWalletID,
			request.TargetWalletID,
			amount,
			request.Currency,
			request.IdempotencyKey,
			time.Now().UTC(),
		)
		if err != nil {
			app.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}

		if err := app.TransferService.Create(r.Context(), value); err != nil {
			if err == utils.ErrTransferIdempotencyConflict {
				app.WriteJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
				return
			}
			app.WriteJSON(w, http.StatusInternalServerError, map[string]string{
				"error": utils.ErrTransferPersistence.Error(),
			})
			return
		}

		app.WriteJSON(w, http.StatusCreated, transferResponse{
			ID:             value.ID,
			SourceWalletID: value.SourceWalletID,
			TargetWalletID: value.TargetWalletID,
			AmountCents:    value.Amount,
			Currency:       value.Currency,
			IdempotencyKey: value.IdempotencyKey,
			Status:         value.Status,
			RequestedAt:    value.RequestedAt,
		})
	}
}
