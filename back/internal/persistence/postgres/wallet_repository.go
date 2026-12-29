package postgres

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rafaeldepontes/back/internal/domain/wallet"
)

type WalletRepository struct {
	pool *pgxpool.Pool
}

func NewWalletRepository(pool *pgxpool.Pool) *WalletRepository {
	return &WalletRepository{pool: pool}
}

func (repository *WalletRepository) Create(ctx context.Context, value wallet.Wallet) error {
	const query = `
		INSERT INTO wallets (id, account_id, currency, status)
		VALUES ($1, $2, $3, $4)
	`

	_, err := repository.pool.Exec(ctx, query, value.ID, value.AccountID, value.Currency, value.Status)
	return err
}
