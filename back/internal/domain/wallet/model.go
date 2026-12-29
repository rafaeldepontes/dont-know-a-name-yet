package wallet

import "github.com/rafaeldepontes/back/internal/domain/money"

type Wallet struct {
	ID        string
	AccountID string
	Currency  money.Currency
	Status    Status
}
