package account

import "github.com/rafaeldepontes/back/internal/utils"

type Status string

const StatusActive Status = "active"

type Account struct {
	ID      string
	OwnerID string
	Status  Status
}

func New(id, ownerID string) (Account, error) {
	account := Account{ID: id, OwnerID: ownerID, Status: StatusActive}
	if err := account.validate(); err != nil {
		return Account{}, err
	}
	return account, nil
}

func (account Account) validate() error {
	if account.ID == "" {
		return utils.ErrAccountIDRequired
	}
	if account.OwnerID == "" {
		return utils.ErrAccountOwnerIDRequired
	}
	return nil
}
