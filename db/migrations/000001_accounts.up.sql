CREATE EXTENSION IF NOT EXISTS pgcrypto;

CREATE TABLE currencies (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    code text NOT NULL UNIQUE CHECK (code = upper(btrim(code)) AND code <> ''),
    name text NOT NULL CHECK (btrim(name) <> ''),
    symbol text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    deleted_at timestamptz
);

CREATE TABLE accounts (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    name text NOT NULL CHECK (btrim(name) <> ''),
    currency_id uuid NOT NULL REFERENCES currencies(id),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    archived_at timestamptz,
    deleted_at timestamptz
);

CREATE INDEX accounts_active_created_id_idx ON accounts (created_at, id) WHERE deleted_at IS NULL;
CREATE INDEX currencies_active_code_idx ON currencies (code) WHERE deleted_at IS NULL;

INSERT INTO currencies (id, code, name, symbol) VALUES
    ('00000000-0000-0000-0000-000000000001', 'EUR', 'Euro', '€'),
    ('00000000-0000-0000-0000-000000000002', 'UAH', 'Ukrainian Hryvnia', '₴'),
    ('00000000-0000-0000-0000-000000000003', 'USD', 'US Dollar', '$');
