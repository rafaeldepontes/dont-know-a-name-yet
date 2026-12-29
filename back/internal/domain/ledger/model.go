package ledger

import "github.com/rafaeldepontes/back/internal/domain/money"

type Posting struct {
	WalletID string
	Amount   money.Amount
}

type Transaction struct {
	ID         string
	TransferID string
	Postings   []Posting
}
