CREATE TYPE account_type AS ENUM (
    'checking', 'savings', 'cash', 'credit_card', 'investment', 'other'
);

CREATE TABLE account_ownership_quarantine (
    id uuid PRIMARY KEY,
    name text NOT NULL,
    currency_id uuid NOT NULL,
    account_type account_type NOT NULL,
    opening_balance_cents bigint NOT NULL,
    opening_balance_at timestamptz NOT NULL,
    include_in_position boolean NOT NULL,
    created_at timestamptz NOT NULL,
    updated_at timestamptz NOT NULL,
    archived_at timestamptz,
    deleted_at timestamptz,
    version bigint NOT NULL,
    quarantine_reason text NOT NULL,
    quarantined_at timestamptz NOT NULL DEFAULT now()
);

ALTER TABLE accounts
    ADD COLUMN user_id uuid REFERENCES identity.users(id) ON DELETE CASCADE,
    ADD COLUMN account_type account_type NOT NULL DEFAULT 'other',
    ADD COLUMN opening_balance_cents bigint NOT NULL DEFAULT 0,
    ADD COLUMN opening_balance_at timestamptz,
    ADD COLUMN include_in_position boolean NOT NULL DEFAULT true;

-- An account historically used by several users becomes one owned account per user.
-- The lexicographically first owner keeps the original UUID so single-user installs retain IDs.
CREATE TEMP TABLE account_owner_map AS
SELECT account_id, user_id,
       row_number() OVER (PARTITION BY account_id ORDER BY user_id) AS owner_number
FROM (SELECT DISTINCT account_id, user_id FROM transactions) owners;

UPDATE accounts a
SET user_id = owners.user_id
FROM account_owner_map owners
WHERE owners.account_id = a.id AND owners.owner_number = 1;

CREATE TEMP TABLE cloned_accounts (
    original_id uuid NOT NULL,
    user_id uuid NOT NULL,
    cloned_id uuid NOT NULL,
    PRIMARY KEY (original_id, user_id)
);

INSERT INTO cloned_accounts (original_id, user_id, cloned_id)
SELECT account_id, user_id, gen_random_uuid()
FROM account_owner_map
WHERE owner_number > 1;

INSERT INTO accounts (
    id, user_id, name, currency_id, account_type, opening_balance_cents,
    opening_balance_at, include_in_position, created_at, updated_at,
    archived_at, deleted_at, version
)
SELECT clones.cloned_id, clones.user_id, a.name, a.currency_id, 'other', 0,
       COALESCE((
           SELECT LEAST(a.created_at, min(t.occurred_at))
           FROM transactions t
           WHERE t.account_id = a.id AND t.user_id = clones.user_id
       ), a.created_at), true, a.created_at, a.updated_at, a.archived_at, a.deleted_at, a.version
FROM cloned_accounts clones
JOIN accounts a ON a.id = clones.original_id;

UPDATE transactions t
SET account_id = clones.cloned_id
FROM cloned_accounts clones
WHERE t.account_id = clones.original_id AND t.user_id = clones.user_id;

UPDATE accounts a
SET opening_balance_at = COALESCE((
        SELECT LEAST(a.created_at, min(t.occurred_at))
        FROM transactions t
        WHERE t.account_id = a.id AND t.user_id = a.user_id
    ), a.created_at)
WHERE a.user_id IS NOT NULL;

-- Transaction-free accounts can be assigned automatically only in a single-user install.
UPDATE accounts
SET user_id = (SELECT id FROM identity.users ORDER BY id LIMIT 1),
    opening_balance_at = created_at
WHERE user_id IS NULL AND (SELECT count(*) FROM identity.users) = 1;

-- Preserve ambiguous rows outside the live account table instead of guessing an owner.
INSERT INTO account_ownership_quarantine (
    id, name, currency_id, account_type, opening_balance_cents,
    opening_balance_at, include_in_position, created_at, updated_at,
    archived_at, deleted_at, version, quarantine_reason
)
SELECT id, name, currency_id, account_type, opening_balance_cents,
       COALESCE(opening_balance_at, created_at), include_in_position,
       created_at, updated_at, archived_at, deleted_at, version,
       'No unambiguous owner could be inferred during migration 000005.'
FROM accounts
WHERE user_id IS NULL;

DELETE FROM accounts WHERE user_id IS NULL;

ALTER TABLE accounts
    ALTER COLUMN user_id SET NOT NULL,
    ALTER COLUMN opening_balance_at SET NOT NULL;

ALTER TABLE accounts ADD CONSTRAINT accounts_user_id_id_unique UNIQUE (user_id, id);

ALTER TABLE transactions
    ADD CONSTRAINT transactions_owned_account_fk
    FOREIGN KEY (user_id, account_id) REFERENCES accounts(user_id, id);

DROP INDEX accounts_active_created_id_idx;
CREATE INDEX accounts_active_user_created_id_idx
    ON accounts (user_id, created_at, id) WHERE deleted_at IS NULL;

CREATE INDEX accounts_active_user_currency_idx
    ON accounts (user_id, currency_id) WHERE deleted_at IS NULL;
