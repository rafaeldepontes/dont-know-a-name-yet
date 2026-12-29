package postgres

import (
	"context"
	"fmt"
	"io/fs"
	"sort"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rafaeldepontes/back/internal/utils"
	appmigrations "github.com/rafaeldepontes/back/migrations"
)

const migrationTable = "schema_migrations"

func RunMigrations(ctx context.Context, pool *pgxpool.Pool) error {
	const query = `
		CREATE TABLE IF NOT EXISTS schema_migrations (
			name TEXT PRIMARY KEY,
			applied_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
		)
	`

	if _, err := pool.Exec(ctx, query); err != nil {
		return fmt.Errorf(utils.MessageCreateMigrationsTable, migrationTable, err)
	}

	applied, err := appliedMigrations(ctx, pool)
	if err != nil {
		return err
	}

	entries, err := fs.ReadDir(appmigrations.Files, ".")
	if err != nil {
		return fmt.Errorf(utils.MessageReadEmbeddedMigrations, err)
	}
	sort.Slice(entries, func(left, right int) bool {
		return entries[left].Name() < entries[right].Name()
	})

	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".up.sql") {
			continue
		}
		if applied[entry.Name()] {
			continue
		}
		if err := applyMigration(ctx, pool, entry.Name()); err != nil {
			return err
		}
	}
	return nil
}

func appliedMigrations(ctx context.Context, pool *pgxpool.Pool) (map[string]bool, error) {
	const query = "SELECT name FROM schema_migrations"

	rows, err := pool.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf(utils.MessageReadAppliedMigrations, err)
	}
	defer rows.Close()

	applied := make(map[string]bool)
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, fmt.Errorf(utils.MessageScanAppliedMigration, err)
		}
		applied[name] = true
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf(utils.MessageIterateAppliedMigrations, err)
	}
	return applied, nil
}

func applyMigration(ctx context.Context, pool *pgxpool.Pool, name string) error {
	const recordMigrationQuery = "INSERT INTO schema_migrations (name) VALUES ($1)"

	sql, err := appmigrations.Files.ReadFile(name)
	if err != nil {
		return fmt.Errorf(utils.MessageReadMigration, name, err)
	}

	tx, err := pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf(utils.MessageBeginMigration, name, err)
	}
	defer tx.Rollback(ctx)

	if _, err := tx.Exec(ctx, string(sql)); err != nil {
		return fmt.Errorf(utils.MessageApplyMigration, name, err)
	}
	if _, err := tx.Exec(ctx, recordMigrationQuery, name); err != nil {
		return fmt.Errorf(utils.MessageRecordMigration, name, err)
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf(utils.MessageCommitMigration, name, err)
	}
	return nil
}
