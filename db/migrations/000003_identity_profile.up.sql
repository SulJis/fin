CREATE SCHEMA identity;
CREATE SCHEMA profile;

CREATE TABLE identity.users (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    email text NOT NULL CHECK (email = lower(btrim(email)) AND email <> ''),
    password_hash text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (email)
);

CREATE TABLE identity.sessions (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id uuid NOT NULL REFERENCES identity.users(id) ON DELETE CASCADE,
    token_hash bytea NOT NULL UNIQUE,
    expires_at timestamptz NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    last_used_at timestamptz,
    revoked_at timestamptz,
    user_agent text NOT NULL,
    ip_address text NOT NULL
);

CREATE INDEX sessions_active_expiry_idx
    ON identity.sessions (expires_at)
    WHERE revoked_at IS NULL;

CREATE TABLE profile.profiles (
    user_id uuid PRIMARY KEY REFERENCES identity.users(id) ON DELETE CASCADE,
    first_name text,
    last_name text,
    display_name text,
    avatar_url text,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    CHECK (first_name IS NULL OR btrim(first_name) <> ''),
    CHECK (last_name IS NULL OR btrim(last_name) <> ''),
    CHECK (display_name IS NULL OR btrim(display_name) <> '')
);
