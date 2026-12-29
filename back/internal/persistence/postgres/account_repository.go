package postgres

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rafaeldepontes/back/internal/domain/account"
)

type AccountRepository struct {
	pool *pgxpool.Pool
}

func NewAccountRepository(pool *pgxpool.Pool) *AccountRepository {
	return &AccountRepository{pool: pool}
}

func (repository *AccountRepository) Create(ctx context.Context, value account.Account) error {
	const query = `
		INSERT INTO accounts (id, owner_id, status)
		VALUES ($1, $2, $3)
	`

	_, err := repository.pool.Exec(ctx, query, value.ID, value.OwnerID, value.Status)
	return err
}
