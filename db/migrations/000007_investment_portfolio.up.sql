CREATE TYPE investment_type AS ENUM ('ovdp', 'deposit', 'etf');
CREATE TYPE investment_status AS ENUM ('active', 'closed');
CREATE TYPE investment_payment_kind AS ENUM ('interest', 'coupon', 'capitalization', 'redemption');
CREATE TYPE investment_payment_source AS ENUM ('generated', 'manual');
CREATE TYPE investment_movement_role AS ENUM ('funding', 'payout', 'redemption');

CREATE TABLE investment_positions (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id uuid NOT NULL REFERENCES identity.users(id) ON DELETE CASCADE,
    currency_id uuid NOT NULL REFERENCES currencies(id),
    type investment_type NOT NULL,
    status investment_status NOT NULL DEFAULT 'active',
    name text NOT NULL CHECK (btrim(name) <> ''),
    opened_on date NOT NULL,
    maturity_on date,
    principal_cents bigint CHECK (principal_cents > 0),
    face_value_cents bigint CHECK (face_value_cents > 0),
    quantity numeric(38, 12) CHECK (quantity > 0),
    annual_rate numeric(18, 12) CHECK (annual_rate >= 0),
    payment_frequency_months integer CHECK (payment_frequency_months > 0),
    capitalizes_interest boolean NOT NULL DEFAULT false,
    ticker text,
    mic_code text,
    acquisition_value_cents bigint CHECK (acquisition_value_cents > 0),
    funding_account_id uuid,
    archived_at timestamptz,
    created_at timestamptz NOT NULL,
    updated_at timestamptz NOT NULL,
    UNIQUE (user_id, id),
    FOREIGN KEY (user_id, funding_account_id) REFERENCES accounts(user_id, id),
    CHECK (
        (type = 'deposit' AND principal_cents IS NOT NULL AND maturity_on IS NOT NULL
            AND annual_rate IS NOT NULL AND ticker IS NULL AND quantity IS NULL)
        OR
        (type = 'ovdp' AND face_value_cents IS NOT NULL AND quantity IS NOT NULL
            AND maturity_on IS NOT NULL AND annual_rate IS NOT NULL AND ticker IS NULL)
        OR
        (type = 'etf' AND ticker IS NOT NULL AND quantity IS NOT NULL
            AND principal_cents IS NULL AND face_value_cents IS NULL AND annual_rate IS NULL)
    )
);

CREATE TABLE investment_payments (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id uuid NOT NULL,
    position_id uuid NOT NULL,
    kind investment_payment_kind NOT NULL,
    due_on date NOT NULL,
    expected_cents bigint NOT NULL CHECK (expected_cents > 0),
    source investment_payment_source NOT NULL DEFAULT 'generated',
    edited boolean NOT NULL DEFAULT false,
    received_at timestamptz,
    received_cents bigint CHECK (received_cents > 0),
    receiving_account_id uuid,
    ledger_transaction_id uuid,
    created_at timestamptz NOT NULL,
    updated_at timestamptz NOT NULL,
    UNIQUE (user_id, id),
    FOREIGN KEY (user_id, position_id) REFERENCES investment_positions(user_id, id) ON DELETE CASCADE,
    FOREIGN KEY (user_id, receiving_account_id) REFERENCES accounts(user_id, id),
    CHECK ((received_at IS NULL AND received_cents IS NULL AND ledger_transaction_id IS NULL)
        OR (received_at IS NOT NULL AND received_cents IS NOT NULL))
);

CREATE TABLE investment_quotes (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id uuid NOT NULL,
    position_id uuid NOT NULL,
    price_cents bigint NOT NULL CHECK (price_cents > 0),
    valued_on date NOT NULL,
    source text NOT NULL CHECK (btrim(source) <> ''),
    manual boolean NOT NULL,
    created_at timestamptz NOT NULL,
    UNIQUE (user_id, id),
    FOREIGN KEY (user_id, position_id) REFERENCES investment_positions(user_id, id) ON DELETE CASCADE
);

ALTER TABLE transactions
    DROP CONSTRAINT transactions_transfer_shape_check,
    ADD COLUMN investment_position_id uuid,
    ADD COLUMN investment_payment_id uuid,
    ADD COLUMN investment_role investment_movement_role,
    ADD CONSTRAINT transactions_owned_investment_fk
        FOREIGN KEY (user_id, investment_position_id)
        REFERENCES investment_positions(user_id, id) ON DELETE CASCADE,
    ADD CONSTRAINT transactions_owned_investment_payment_fk
        FOREIGN KEY (user_id, investment_payment_id)
        REFERENCES investment_payments(user_id, id) ON DELETE CASCADE,
    ADD CONSTRAINT transactions_activity_shape_check CHECK (
        (transfer_id IS NULL AND transfer_role IS NULL AND investment_position_id IS NULL
            AND investment_payment_id IS NULL AND investment_role IS NULL AND category_id IS NOT NULL)
        OR
        (investment_position_id IS NULL AND investment_payment_id IS NULL AND investment_role IS NULL
            AND transfer_id IS NOT NULL AND (
                (transfer_role = 'source' AND category_id IS NULL AND type = 'expense')
                OR (transfer_role = 'destination' AND category_id IS NULL AND type = 'income')
                OR (transfer_role = 'commission' AND category_id IS NOT NULL AND type = 'expense')
            ))
        OR
        (transfer_id IS NULL AND transfer_role IS NULL AND investment_position_id IS NOT NULL
            AND category_id IS NULL AND (
                (investment_role = 'funding' AND investment_payment_id IS NULL AND type = 'expense')
                OR (investment_role IN ('payout', 'redemption')
                    AND investment_payment_id IS NOT NULL AND type = 'income')
            ))
    );

CREATE INDEX investment_positions_active_user_idx
    ON investment_positions (user_id, currency_id, type, created_at)
    WHERE archived_at IS NULL;
CREATE INDEX investment_payments_position_due_idx
    ON investment_payments (position_id, due_on, id);
CREATE INDEX investment_payments_user_upcoming_idx
    ON investment_payments (user_id, due_on, id) WHERE received_at IS NULL;
CREATE INDEX investment_quotes_latest_idx
    ON investment_quotes (position_id, valued_on DESC, manual DESC, created_at DESC);
CREATE UNIQUE INDEX transactions_active_investment_payment_idx
    ON transactions (investment_payment_id)
    WHERE investment_payment_id IS NOT NULL AND deleted_at IS NULL;
