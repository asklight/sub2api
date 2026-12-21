-- Emergency relief is independent from check-in and slot balances.
CREATE TABLE IF NOT EXISTS relief_settings (
    id SMALLINT PRIMARY KEY CHECK (id = 1),
    enabled BOOLEAN NOT NULL DEFAULT FALSE,
    threshold_cents BIGINT NOT NULL DEFAULT 500,
    principal_cents BIGINT NOT NULL DEFAULT 1000,
    interest_bps BIGINT NOT NULL DEFAULT 500,
    term_days BIGINT NOT NULL DEFAULT 7,
    cooldown_days BIGINT NOT NULL DEFAULT 7,
    min_account_days BIGINT NOT NULL DEFAULT 7,
    daily_cap_cents BIGINT NOT NULL DEFAULT 10000,
    reserve_cents BIGINT NOT NULL DEFAULT 100,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CHECK (threshold_cents BETWEEN 1 AND 100000),
    CHECK (principal_cents BETWEEN 1 AND 100000),
    CHECK (interest_bps BETWEEN 0 AND 1000),
    CHECK (term_days BETWEEN 1 AND 90),
    CHECK (cooldown_days BETWEEN 0 AND 365),
    CHECK (min_account_days BETWEEN 0 AND 365),
    CHECK (daily_cap_cents >= principal_cents AND daily_cap_cents <= 10000000),
    CHECK (reserve_cents BETWEEN 0 AND 100000)
);

INSERT INTO relief_settings (id) VALUES (1) ON CONFLICT DO NOTHING;

CREATE TABLE IF NOT EXISTS relief_loans (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    request_id UUID NOT NULL,
    principal_cents BIGINT NOT NULL CHECK (principal_cents BETWEEN 1 AND 100000),
    interest_bps BIGINT NOT NULL CHECK (interest_bps BETWEEN 0 AND 1000),
    interest_cents BIGINT NOT NULL CHECK (interest_cents >= 0),
    paid_cents BIGINT NOT NULL DEFAULT 0 CHECK (paid_cents >= 0),
    total_cents BIGINT GENERATED ALWAYS AS (principal_cents + interest_cents) STORED,
    remaining_cents BIGINT GENERATED ALWAYS AS (principal_cents + interest_cents - paid_cents) STORED,
    reserve_cents BIGINT NOT NULL CHECK (reserve_cents BETWEEN 0 AND 100000),
    term_days BIGINT NOT NULL CHECK (term_days BETWEEN 1 AND 90),
    created_at TIMESTAMPTZ NOT NULL,
    due_at TIMESTAMPTZ NOT NULL,
    closed_at TIMESTAMPTZ,
    CHECK (paid_cents <= principal_cents + interest_cents),
    CHECK (request_id <> '00000000-0000-0000-0000-000000000000'::uuid),
    CHECK (due_at > created_at),
    CHECK (closed_at IS NULL OR closed_at >= created_at),
    CHECK ((closed_at IS NULL AND paid_cents < principal_cents + interest_cents) OR (closed_at IS NOT NULL AND paid_cents = principal_cents + interest_cents))
);

CREATE UNIQUE INDEX IF NOT EXISTS relief_loans_user_request_unique
    ON relief_loans (user_id, request_id);
CREATE UNIQUE INDEX IF NOT EXISTS relief_loans_one_open_per_user
    ON relief_loans (user_id) WHERE closed_at IS NULL;
CREATE INDEX IF NOT EXISTS relief_loans_user_history
    ON relief_loans (user_id, id DESC);
CREATE INDEX IF NOT EXISTS relief_loans_user_closed_at
    ON relief_loans (user_id, closed_at DESC) WHERE closed_at IS NOT NULL;
CREATE INDEX IF NOT EXISTS relief_loans_due
    ON relief_loans (due_at, id) WHERE closed_at IS NULL;
CREATE INDEX IF NOT EXISTS relief_loans_created_at
    ON relief_loans (created_at DESC);
CREATE INDEX IF NOT EXISTS relief_loans_closed_admin
    ON relief_loans (id DESC) WHERE closed_at IS NOT NULL;

CREATE TABLE IF NOT EXISTS relief_transactions (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    request_id UUID NOT NULL,
    loan_id BIGINT NOT NULL REFERENCES relief_loans(id) ON DELETE CASCADE,
    kind VARCHAR(10) NOT NULL CHECK (kind IN ('borrow','repay','auto')),
    amount_cents BIGINT NOT NULL CHECK (amount_cents > 0),
    balance_after NUMERIC(20,8) NOT NULL CHECK (balance_after >= 0),
    payload_hash BYTEA NOT NULL,
    created_at TIMESTAMPTZ NOT NULL,
    CHECK (request_id <> '00000000-0000-0000-0000-000000000000'::uuid),
    UNIQUE (user_id, request_id)
);

CREATE INDEX IF NOT EXISTS relief_transactions_user_history
    ON relief_transactions (user_id, id DESC);
CREATE INDEX IF NOT EXISTS relief_transactions_loan_history
    ON relief_transactions (loan_id, id DESC);
CREATE INDEX IF NOT EXISTS relief_transactions_created
    ON relief_transactions (created_at DESC);
CREATE INDEX IF NOT EXISTS relief_transactions_borrow_created
    ON relief_transactions (created_at) WHERE kind = 'borrow';
