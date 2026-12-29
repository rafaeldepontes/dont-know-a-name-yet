package ledger

import (
	"github.com/rafaeldepontes/back/internal/domain/money"
	"github.com/rafaeldepontes/back/internal/utils"
)

const minimumPostings = 2

type Posting struct {
	WalletID string
	Amount   money.Amount
}

type Transaction struct {
	ID         string
	TransferID string
	Postings   []Posting
}

func NewTransaction(id, transferID string, postings []Posting) (Transaction, error) {
	transaction := Transaction{ID: id, TransferID: transferID, Postings: postings}
	if err := transaction.validate(); err != nil {
		return Transaction{}, err
	}
	return transaction, nil
}

func (transaction Transaction) validate() error {
	if transaction.ID == "" {
		return utils.ErrLedgerTransactionIDRequired
	}
	if transaction.TransferID == "" {
		return utils.ErrLedgerTransferIDRequired
	}
	if len(transaction.Postings) < minimumPostings {
		return utils.ErrLedgerMinimumPostings
	}

	var total money.Amount
	for _, posting := range transaction.Postings {
		if posting.WalletID == "" {
			return utils.ErrLedgerPostingWalletIDRequired
		}
		total += posting.Amount
	}
	if total != money.ZeroAmount {
		return utils.ErrLedgerPostingsMustBalance
	}
	return nil
}
