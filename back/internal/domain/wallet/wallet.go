package wallet

import (
	"github.com/rafaeldepontes/back/internal/domain/money"
	"github.com/rafaeldepontes/back/internal/utils"
)

type Status string

const StatusActive Status = "active"

type Wallet struct {
	ID        string
	AccountID string
	Currency  money.Currency
	Status    Status
}

func New(id, accountID string, currency money.Currency) (Wallet, error) {
	wallet := Wallet{ID: id, AccountID: accountID, Currency: currency, Status: StatusActive}
	if err := wallet.validate(); err != nil {
		return Wallet{}, err
	}
	return wallet, nil
}

func (wallet Wallet) validate() error {
	if wallet.ID == "" {
		return utils.ErrWalletIDRequired
	}
	if wallet.AccountID == "" {
		return utils.ErrWalletAccountIDRequired
	}
	if wallet.Currency == "" {
		return utils.ErrWalletCurrencyRequired
	}
	return nil
}
