ALTER TABLE transactions
    DROP CONSTRAINT transactions_activity_shape_check,
    DROP CONSTRAINT transactions_owned_investment_payment_fk,
    DROP CONSTRAINT transactions_owned_investment_fk,
    DROP COLUMN investment_role,
    DROP COLUMN investment_payment_id,
    DROP COLUMN investment_position_id,
    ADD CONSTRAINT transactions_transfer_shape_check CHECK (
        (transfer_id IS NULL AND transfer_role IS NULL AND category_id IS NOT NULL)
        OR (transfer_id IS NOT NULL AND transfer_role = 'source' AND category_id IS NULL AND type = 'expense')
        OR (transfer_id IS NOT NULL AND transfer_role = 'destination' AND category_id IS NULL AND type = 'income')
        OR (transfer_id IS NOT NULL AND transfer_role = 'commission' AND category_id IS NOT NULL AND type = 'expense')
    );

DROP TABLE investment_quotes;
DROP TABLE investment_payments;
DROP TABLE investment_positions;
DROP TYPE investment_movement_role;
DROP TYPE investment_payment_source;
DROP TYPE investment_payment_kind;
DROP TYPE investment_status;
DROP TYPE investment_type;
