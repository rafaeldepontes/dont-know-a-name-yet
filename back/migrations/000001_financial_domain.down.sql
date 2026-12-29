DROP TRIGGER IF EXISTS ledger_postings_balance_trigger ON ledger_postings;
DROP FUNCTION IF EXISTS validate_ledger_transaction_balance();

DROP TABLE IF EXISTS ledger_postings;
DROP TABLE IF EXISTS ledger_transactions;
DROP TABLE IF EXISTS transfers;
DROP TABLE IF EXISTS wallets;
DROP TABLE IF EXISTS accounts;
