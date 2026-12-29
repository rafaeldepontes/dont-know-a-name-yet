package postgres

import (
	"context"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rafaeldepontes/back/internal/domain/transfer"
	"github.com/rafaeldepontes/back/internal/utils"
)

const (
	UniqueViolationCode = "23505"
)

type TransferRepository struct {
	pool *pgxpool.Pool
}

func NewTransferRepository(pool *pgxpool.Pool) *TransferRepository {
	return &TransferRepository{pool: pool}
}

func (repository *TransferRepository) Create(ctx context.Context, value transfer.Transfer) error {
	const query = `
		INSERT INTO transfers (
			id,
			source_wallet_id,
			target_wallet_id,
			amount_cents,
			currency,
			idempotency_key,
			status,
			requested_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`

	_, err := repository.pool.Exec(ctx, query, value.ID, value.SourceWalletID, value.TargetWalletID, value.Amount, value.Currency, value.IdempotencyKey, value.Status, value.RequestedAt)
	if isUniqueViolation(err) {
		return utils.ErrTransferIdempotencyConflict
	}
	return err
}

func isUniqueViolation(err error) bool {
	postgresError, ok := err.(*pgconn.PgError)
	return ok && postgresError.Code == UniqueViolationCode
}
