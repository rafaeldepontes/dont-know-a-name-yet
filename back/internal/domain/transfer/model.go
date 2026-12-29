package transfer

import (
	"time"

	"github.com/rafaeldepontes/back/internal/domain/money"
)

type Transfer struct {
	ID             string
	SourceWalletID string
	TargetWalletID string
	Amount         money.Amount
	Currency       money.Currency
	IdempotencyKey string
	Status         Status
	RequestedAt    time.Time
}
