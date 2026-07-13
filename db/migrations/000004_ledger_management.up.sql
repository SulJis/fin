CREATE TYPE transaction_type AS ENUM ('income', 'expense');

CREATE TABLE categories (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id uuid NOT NULL REFERENCES identity.users(id) ON DELETE CASCADE,
    name text NOT NULL CHECK (btrim(name) <> ''),
    type transaction_type NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    deleted_at timestamptz,
    UNIQUE (user_id, id, type)
);

CREATE UNIQUE INDEX categories_active_user_type_name_idx
    ON categories (user_id, type, lower(btrim(name)))
    WHERE deleted_at IS NULL;

CREATE TABLE transactions (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id uuid NOT NULL REFERENCES identity.users(id) ON DELETE CASCADE,
    account_id uuid NOT NULL REFERENCES accounts(id),
    category_id uuid NOT NULL,
    type transaction_type NOT NULL,
    amount_cents bigint NOT NULL CHECK (amount_cents > 0),
    occurred_at timestamptz NOT NULL,
    description text,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    deleted_at timestamptz,
    FOREIGN KEY (user_id, category_id, type)
        REFERENCES categories(user_id, id, type)
);

CREATE INDEX transactions_active_user_occurred_idx
    ON transactions (user_id, occurred_at DESC, id DESC)
    WHERE deleted_at IS NULL;
CREATE INDEX transactions_active_user_account_idx
    ON transactions (user_id, account_id)
    WHERE deleted_at IS NULL;
CREATE INDEX transactions_active_user_category_idx
    ON transactions (user_id, category_id)
    WHERE deleted_at IS NULL;
