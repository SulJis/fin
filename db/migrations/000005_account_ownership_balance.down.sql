ALTER TABLE transactions DROP CONSTRAINT transactions_owned_account_fk;
ALTER TABLE accounts DROP CONSTRAINT accounts_user_id_id_unique;

DROP INDEX accounts_active_user_currency_idx;
DROP INDEX accounts_active_user_created_id_idx;
CREATE INDEX accounts_active_created_id_idx ON accounts (created_at, id) WHERE deleted_at IS NULL;

ALTER TABLE accounts
    DROP COLUMN include_in_position,
    DROP COLUMN opening_balance_at,
    DROP COLUMN opening_balance_cents,
    DROP COLUMN account_type,
    DROP COLUMN user_id;

DROP TABLE account_ownership_quarantine;
DROP TYPE account_type;
