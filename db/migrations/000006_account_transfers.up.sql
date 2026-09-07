CREATE TYPE transfer_entry_role AS ENUM ('source', 'destination', 'commission');
CREATE TYPE transfer_commission_side AS ENUM ('source', 'destination');

CREATE TABLE transfers (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id uuid NOT NULL REFERENCES identity.users(id) ON DELETE CASCADE,
    exchange_rate numeric(38, 18) CHECK (exchange_rate > 0),
    commission_side transfer_commission_side,
    occurred_at timestamptz NOT NULL,
    description text,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    deleted_at timestamptz,
    UNIQUE (user_id, id)
);

ALTER TABLE transactions
    ALTER COLUMN category_id DROP NOT NULL,
    ADD COLUMN transfer_id uuid,
    ADD COLUMN transfer_role transfer_entry_role,
    ADD CONSTRAINT transactions_owned_transfer_fk
        FOREIGN KEY (user_id, transfer_id) REFERENCES transfers(user_id, id) ON DELETE CASCADE,
    ADD CONSTRAINT transactions_transfer_shape_check CHECK (
        (transfer_id IS NULL AND transfer_role IS NULL AND category_id IS NOT NULL)
        OR
        (transfer_id IS NOT NULL AND transfer_role = 'source' AND category_id IS NULL AND type = 'expense')
        OR
        (transfer_id IS NOT NULL AND transfer_role = 'destination' AND category_id IS NULL AND type = 'income')
        OR
        (transfer_id IS NOT NULL AND transfer_role = 'commission' AND category_id IS NOT NULL AND type = 'expense')
    );

CREATE UNIQUE INDEX transactions_active_transfer_role_idx
    ON transactions (transfer_id, transfer_role)
    WHERE transfer_id IS NOT NULL AND deleted_at IS NULL;
CREATE INDEX transfers_active_user_occurred_idx
    ON transfers (user_id, occurred_at DESC, id DESC)
    WHERE deleted_at IS NULL;
