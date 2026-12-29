package handler

import (
	"time"

	"github.com/rafaeldepontes/back/internal/domain/money"
	"github.com/rafaeldepontes/back/internal/domain/transfer"
)

type createRequest struct {
	ID             string         `json:"id"`
	SourceWalletID string         `json:"source_wallet_id"`
	TargetWalletID string         `json:"target_wallet_id"`
	AmountCents    int64          `json:"amount_cents"`
	Currency       money.Currency `json:"currency"`
	IdempotencyKey string         `json:"idempotency_key"`
}

type transferResponse struct {
	ID             string          `json:"id"`
	SourceWalletID string          `json:"source_wallet_id"`
	TargetWalletID string          `json:"target_wallet_id"`
	AmountCents    money.Amount    `json:"amount_cents"`
	Currency       money.Currency  `json:"currency"`
	IdempotencyKey string          `json:"idempotency_key"`
	Status         transfer.Status `json:"status"`
	RequestedAt    time.Time       `json:"requested_at"`
}
