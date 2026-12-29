CREATE TABLE accounts (
    id TEXT PRIMARY KEY,
    owner_id TEXT NOT NULL,
    status TEXT NOT NULL DEFAULT 'active',
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT accounts_status_check CHECK (status IN ('active', 'suspended', 'closed'))
);

CREATE TABLE wallets (
    id TEXT PRIMARY KEY,
    account_id TEXT NOT NULL REFERENCES accounts (id) ON DELETE RESTRICT,
    currency TEXT NOT NULL,
    status TEXT NOT NULL DEFAULT 'active',
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT wallets_currency_check CHECK (currency = 'BRL-SIM'),
    CONSTRAINT wallets_status_check CHECK (status IN ('active', 'suspended', 'closed')),
    CONSTRAINT wallets_account_currency_unique UNIQUE (account_id, currency)
);

CREATE TABLE transfers (
    id TEXT PRIMARY KEY,
    source_wallet_id TEXT NOT NULL REFERENCES wallets (id) ON DELETE RESTRICT,
    target_wallet_id TEXT NOT NULL REFERENCES wallets (id) ON DELETE RESTRICT,
    amount_cents BIGINT NOT NULL,
    currency TEXT NOT NULL,
    idempotency_key TEXT NOT NULL,
    status TEXT NOT NULL DEFAULT 'requested',
    requested_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT transfers_wallets_differ_check CHECK (source_wallet_id <> target_wallet_id),
    CONSTRAINT transfers_amount_check CHECK (amount_cents > 0),
    CONSTRAINT transfers_currency_check CHECK (currency = 'BRL-SIM'),
    CONSTRAINT transfers_status_check CHECK (
        status IN ('requested', 'under_review', 'approved', 'rejected', 'settled', 'failed', 'reconciled')
    ),
    CONSTRAINT transfers_source_idempotency_unique UNIQUE (source_wallet_id, idempotency_key)
);

CREATE TABLE ledger_transactions (
    id TEXT PRIMARY KEY,
    transfer_id TEXT NOT NULL UNIQUE REFERENCES transfers (id) ON DELETE RESTRICT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE ledger_postings (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    ledger_transaction_id TEXT NOT NULL REFERENCES ledger_transactions (id) ON DELETE RESTRICT,
    wallet_id TEXT NOT NULL REFERENCES wallets (id) ON DELETE RESTRICT,
    amount_cents BIGINT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT ledger_postings_amount_check CHECK (amount_cents <> 0),
    CONSTRAINT ledger_transaction_wallet_unique UNIQUE (ledger_transaction_id, wallet_id)
);

CREATE INDEX transfers_status_requested_at_idx ON transfers (status, requested_at);
CREATE INDEX transfers_target_wallet_idx ON transfers (target_wallet_id);
CREATE INDEX ledger_postings_wallet_idx ON ledger_postings (wallet_id, created_at);

CREATE OR REPLACE FUNCTION validate_ledger_transaction_balance()
RETURNS TRIGGER
LANGUAGE plpgsql
AS $$
DECLARE
    minimum_postings CONSTANT BIGINT := 2;
    transaction_id TEXT;
    posting_count BIGINT;
    posting_total BIGINT;
BEGIN
    IF TG_OP = 'DELETE' THEN
        transaction_id := OLD.ledger_transaction_id;
    ELSE
        transaction_id := NEW.ledger_transaction_id;
    END IF;

    SELECT COUNT(*), COALESCE(SUM(amount_cents), 0)
    INTO posting_count, posting_total
    FROM ledger_postings
    WHERE ledger_transaction_id = transaction_id;

    IF posting_count < minimum_postings OR posting_total <> 0 THEN
        RAISE EXCEPTION 'ledger transaction must have at least two balanced postings';
    END IF;

    RETURN NULL;
END;
$$;

CREATE CONSTRAINT TRIGGER ledger_postings_balance_trigger
AFTER INSERT OR UPDATE OR DELETE ON ledger_postings
DEFERRABLE INITIALLY DEFERRED
FOR EACH ROW
EXECUTE FUNCTION validate_ledger_transaction_balance();
