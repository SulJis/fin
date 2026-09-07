DROP INDEX IF EXISTS transfers_active_user_occurred_idx;
DROP INDEX IF EXISTS transactions_active_transfer_role_idx;

DELETE FROM transactions WHERE transfer_id IS NOT NULL;

ALTER TABLE transactions
    DROP CONSTRAINT IF EXISTS transactions_transfer_shape_check,
    DROP CONSTRAINT IF EXISTS transactions_owned_transfer_fk,
    DROP COLUMN IF EXISTS transfer_role,
    DROP COLUMN IF EXISTS transfer_id,
    ALTER COLUMN category_id SET NOT NULL;

DROP TABLE IF EXISTS transfers;
DROP TYPE IF EXISTS transfer_commission_side;
DROP TYPE IF EXISTS transfer_entry_role;
