CREATE TABLE projects (
    id uuid PRIMARY KEY,
    user_id uuid NOT NULL REFERENCES identity.users(id) ON DELETE CASCADE,
    name text NOT NULL CHECK (btrim(name) <> ''),
    currency_code text NOT NULL REFERENCES currencies(code),
    budget_cents bigint NOT NULL CHECK (budget_cents > 0),
    margin_below_cents bigint NOT NULL CHECK (margin_below_cents >= 0 AND margin_below_cents <= budget_cents),
    margin_above_cents bigint NOT NULL CHECK (margin_above_cents >= 0 AND margin_above_cents <= 9223372036854775807 - budget_cents),
    created_at timestamptz NOT NULL,
    updated_at timestamptz NOT NULL,
    UNIQUE (user_id, id)
);
CREATE INDEX projects_user_created_idx ON projects(user_id, created_at DESC, id);

CREATE TABLE project_items (
    id uuid PRIMARY KEY,
    user_id uuid NOT NULL,
    project_id uuid NOT NULL,
    name text NOT NULL CHECK (btrim(name) <> ''),
    price_cents bigint NOT NULL CHECK (price_cents >= 0),
    created_at timestamptz NOT NULL,
    FOREIGN KEY (user_id, project_id) REFERENCES projects(user_id, id) ON DELETE CASCADE
);
CREATE INDEX project_items_project_idx ON project_items(user_id, project_id, created_at, id);

ALTER TABLE transactions ADD CONSTRAINT transactions_user_id_id_unique UNIQUE (user_id, id);
CREATE TABLE project_transactions (
    user_id uuid NOT NULL,
    project_id uuid NOT NULL,
    transaction_id uuid NOT NULL UNIQUE,
    role text NOT NULL CHECK (role IN ('contribution', 'purchase', 'withdrawal')),
    linked_at timestamptz NOT NULL,
    PRIMARY KEY (project_id, transaction_id),
    FOREIGN KEY (user_id, project_id) REFERENCES projects(user_id, id) ON DELETE CASCADE,
    FOREIGN KEY (user_id, transaction_id) REFERENCES transactions(user_id, id) ON DELETE CASCADE
);

-- Derive totals from the current ledger: edits and soft deletions are reflected immediately.
CREATE VIEW project_summaries AS
SELECT p.*,
    COALESCE(i.planned_cents, 0)::bigint AS planned_cents,
    COALESCE(i.item_count, 0)::bigint AS item_count,
    COALESCE(a.funded_cents, 0)::bigint AS funded_cents,
    COALESCE(a.spent_cents, 0)::bigint AS spent_cents,
    COALESCE(a.withdrawn_cents, 0)::bigint AS withdrawn_cents,
    COALESCE(a.excluded_count, 0)::bigint AS excluded_count
FROM projects p
LEFT JOIN LATERAL (
    SELECT sum(price_cents) AS planned_cents, count(*) AS item_count
    FROM project_items WHERE project_id = p.id AND user_id = p.user_id
) i ON true
LEFT JOIN LATERAL (
    SELECT sum(t.amount_cents) FILTER (WHERE l.role = 'contribution' AND c.code = p.currency_code) AS funded_cents,
           sum(t.amount_cents) FILTER (WHERE l.role = 'purchase' AND c.code = p.currency_code) AS spent_cents,
           sum(t.amount_cents) FILTER (WHERE l.role = 'withdrawal' AND c.code = p.currency_code) AS withdrawn_cents,
           count(*) FILTER (WHERE c.code <> p.currency_code) AS excluded_count
    FROM project_transactions l
    JOIN transactions t ON t.id = l.transaction_id AND t.user_id = l.user_id AND t.deleted_at IS NULL
    JOIN accounts a ON a.id = t.account_id AND a.user_id = t.user_id
    JOIN currencies c ON c.id = a.currency_id
    WHERE l.project_id = p.id AND l.user_id = p.user_id
) a ON true;
