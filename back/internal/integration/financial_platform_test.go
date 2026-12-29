//go:build integration

package integration

import (
	"bytes"
	"context"
	json "encoding/json/v2"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rafaeldepontes/back/internal/application"
	"github.com/rafaeldepontes/back/internal/domain/account"
	"github.com/rafaeldepontes/back/internal/domain/money"
	"github.com/rafaeldepontes/back/internal/domain/transfer"
	"github.com/rafaeldepontes/back/internal/domain/wallet"
	postgresPersistence "github.com/rafaeldepontes/back/internal/persistence/postgres"
	"github.com/rafaeldepontes/back/internal/routes"
	"github.com/rafaeldepontes/back/internal/utils"
)

const (
	testDatabaseURLEnvironmentKey = "TEST_DATABASE_URL"
	testDatabaseTimeout           = 10 * time.Second
	testTransferAmountCents       = int64(1500)
	expectedMigrationCount        = 1
)

var testSequence uint64

func TestMigrationsAreIdempotent(t *testing.T) {
	pool := newTestPool(t)
	ctx := testContext(t)

	if err := postgresPersistence.RunMigrations(ctx, pool); err != nil {
		t.Fatalf("expected repeated migrations to succeed: %v", err)
	}

	const query = "SELECT COUNT(*) FROM schema_migrations"

	var migrationCount int
	if err := pool.QueryRow(ctx, query).Scan(&migrationCount); err != nil {
		t.Fatalf("expected migration count to be readable: %v", err)
	}
	if migrationCount != expectedMigrationCount {
		t.Fatalf("expected %d migration, got %d", expectedMigrationCount, migrationCount)
	}
}

func TestTransferRepositoryPersistsTransferAndEnforcesIdempotency(t *testing.T) {
	pool := newTestPool(t)
	ctx := testContext(t)
	sourceWallet, targetWallet := createWalletPair(t, ctx, pool)
	repository := postgresPersistence.NewTransferRepository(pool)
	amount, err := money.NewAmount(testTransferAmountCents)
	if err != nil {
		t.Fatalf("expected test amount to be valid: %v", err)
	}

	idempotencyKey := uniqueID(t) + "-key"
	firstTransfer, err := transfer.New(
		uniqueID(t)+"-first",
		sourceWallet.ID,
		targetWallet.ID,
		amount,
		money.CurrencyBRLSim,
		idempotencyKey,
		time.Now().UTC(),
	)
	if err != nil {
		t.Fatalf("expected first transfer to be valid: %v", err)
	}
	if err := repository.Create(ctx, firstTransfer); err != nil {
		t.Fatalf("expected transfer to be persisted: %v", err)
	}

	const query = `
		SELECT source_wallet_id, target_wallet_id, amount_cents, currency, status
		FROM transfers
		WHERE id = $1
	`

	var (
		storedSourceWalletID string
		storedTargetWalletID string
		storedAmount         int64
		storedCurrency       string
		storedStatus         string
	)
	if err := pool.QueryRow(ctx, query, firstTransfer.ID).Scan(
		&storedSourceWalletID,
		&storedTargetWalletID,
		&storedAmount,
		&storedCurrency,
		&storedStatus,
	); err != nil {
		t.Fatalf("expected persisted transfer to be readable: %v", err)
	}
	if storedSourceWalletID != sourceWallet.ID || storedTargetWalletID != targetWallet.ID {
		t.Fatalf("expected persisted wallet pair, got %q -> %q", storedSourceWalletID, storedTargetWalletID)
	}
	if storedAmount != testTransferAmountCents || storedCurrency != string(money.CurrencyBRLSim) {
		t.Fatalf("expected persisted amount and currency, got %d %q", storedAmount, storedCurrency)
	}
	if storedStatus != string(transfer.StatusRequested) {
		t.Fatalf("expected requested status, got %q", storedStatus)
	}

	duplicateTransfer, err := transfer.New(
		uniqueID(t)+"-duplicate",
		sourceWallet.ID,
		targetWallet.ID,
		amount,
		money.CurrencyBRLSim,
		idempotencyKey,
		time.Now().UTC(),
	)
	if err != nil {
		t.Fatalf("expected duplicate transfer payload to be valid: %v", err)
	}
	if err := repository.Create(ctx, duplicateTransfer); !errors.Is(err, utils.ErrTransferIdempotencyConflict) {
		t.Fatalf("expected idempotency conflict, got %v", err)
	}
}

func TestTransferEndpointPersistsTransfer(t *testing.T) {
	pool := newTestPool(t)
	ctx := testContext(t)
	sourceWallet, targetWallet := createWalletPair(t, ctx, pool)

	app := application.New(nil)
	app.TransferService = postgresPersistence.NewTransferRepository(pool)
	mux := http.NewServeMux()
	routes.Register(mux, app)

	transferID := uniqueID(t) + "-http"
	body, err := json.Marshal(map[string]any{
		"id":               transferID,
		"source_wallet_id": sourceWallet.ID,
		"target_wallet_id": targetWallet.ID,
		"amount_cents":     testTransferAmountCents,
		"currency":         money.CurrencyBRLSim,
		"idempotency_key":  uniqueID(t) + "-http-key",
	})
	if err != nil {
		t.Fatalf("expected request payload to be encoded: %v", err)
	}

	request := httptest.NewRequest(http.MethodPost, "/api/v1/transfers", bytes.NewReader(body))
	request.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()
	mux.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusCreated {
		t.Fatalf("expected status %d, got %d: %s", http.StatusCreated, recorder.Code, recorder.Body.String())
	}

	var response struct {
		ID     string          `json:"id"`
		Status transfer.Status `json:"status"`
	}
	if err := json.UnmarshalRead(recorder.Body, &response); err != nil {
		t.Fatalf("expected response payload to be decoded: %v", err)
	}
	if response.ID != transferID || response.Status != transfer.StatusRequested {
		t.Fatalf("expected created transfer response, got %+v", response)
	}

	const query = "SELECT COUNT(*) FROM transfers WHERE id = $1"

	var transferCount int
	if err := pool.QueryRow(ctx, query, transferID).Scan(&transferCount); err != nil {
		t.Fatalf("expected created transfer to be queryable: %v", err)
	}
	if transferCount != 1 {
		t.Fatalf("expected one persisted transfer, got %d", transferCount)
	}
}

func newTestPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	databaseURL := os.Getenv(testDatabaseURLEnvironmentKey)
	if databaseURL == "" {
		t.Skipf("%s is not configured", testDatabaseURLEnvironmentKey)
	}

	ctx := testContext(t)
	pool, err := postgresPersistence.NewPool(ctx, databaseURL)
	if err != nil {
		t.Fatalf("expected PostgreSQL to be available: %v", err)
	}
	t.Cleanup(pool.Close)

	if err := postgresPersistence.RunMigrations(ctx, pool); err != nil {
		t.Fatalf("expected migrations to succeed: %v", err)
	}
	return pool
}

func createWalletPair(t *testing.T, ctx context.Context, pool *pgxpool.Pool) (wallet.Wallet, wallet.Wallet) {
	t.Helper()
	accountRepository := postgresPersistence.NewAccountRepository(pool)
	walletRepository := postgresPersistence.NewWalletRepository(pool)

	sourceAccount := newAccount(t, "source")
	targetAccount := newAccount(t, "target")
	for _, value := range []account.Account{sourceAccount, targetAccount} {
		if err := accountRepository.Create(ctx, value); err != nil {
			t.Fatalf("expected account to be persisted: %v", err)
		}
	}

	sourceWallet := newWallet(t, sourceAccount.ID)
	targetWallet := newWallet(t, targetAccount.ID)
	for _, value := range []wallet.Wallet{sourceWallet, targetWallet} {
		if err := walletRepository.Create(ctx, value); err != nil {
			t.Fatalf("expected wallet to be persisted: %v", err)
		}
	}
	return sourceWallet, targetWallet
}

func newAccount(t *testing.T, role string) account.Account {
	t.Helper()
	value, err := account.New(uniqueID(t)+"-"+role, uniqueID(t)+"-owner")
	if err != nil {
		t.Fatalf("expected account to be valid: %v", err)
	}
	return value
}

func newWallet(t *testing.T, accountID string) wallet.Wallet {
	t.Helper()
	value, err := wallet.New(uniqueID(t)+"-wallet", accountID, money.CurrencyBRLSim)
	if err != nil {
		t.Fatalf("expected wallet to be valid: %v", err)
	}
	return value
}

func testContext(t *testing.T) context.Context {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), testDatabaseTimeout)
	t.Cleanup(cancel)
	return ctx
}

func uniqueID(t *testing.T) string {
	t.Helper()
	sequence := atomic.AddUint64(&testSequence, 1)
	return strings.ReplaceAll(fmt.Sprintf("%s-%d-%d", t.Name(), time.Now().UnixNano(), sequence), "/", "-")
}
