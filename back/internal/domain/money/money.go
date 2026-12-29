package money

import "github.com/rafaeldepontes/back/internal/utils"

const (
	CurrencyBRLSim Currency = "BRL-SIM"
	ZeroAmount     Amount   = 0
)

type Amount int64

type Currency string

func NewAmount(cents int64) (Amount, error) {
	amount := Amount(cents)
	if err := amount.validate(); err != nil {
		return ZeroAmount, err
	}
	return amount, nil
}

func (amount Amount) validate() error {
	if !amount.IsPositive() {
		return utils.ErrAmountMustBePositive
	}
	return nil
}

func (amount Amount) IsPositive() bool {
	return amount > ZeroAmount
}
