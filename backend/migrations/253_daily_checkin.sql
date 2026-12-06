-- Daily claims use one server-controlled Shanghai date for every client.
CREATE TABLE IF NOT EXISTS checkin_settings (
    id SMALLINT PRIMARY KEY CHECK (id = 1),
    enabled BOOLEAN NOT NULL DEFAULT TRUE,
    luck_enabled BOOLEAN NOT NULL DEFAULT TRUE,
    min_reward NUMERIC(12,2) NOT NULL DEFAULT 0.01,
    max_reward NUMERIC(12,2) NOT NULL DEFAULT 0.50,
    min_multiplier NUMERIC(6,2) NOT NULL DEFAULT 0.10,
    max_multiplier NUMERIC(6,2) NOT NULL DEFAULT 1.70,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CHECK (min_reward >= 0 AND max_reward >= min_reward AND max_reward <= 100),
    CHECK (min_multiplier >= 0 AND max_multiplier >= min_multiplier AND max_multiplier <= 10)
);
INSERT INTO checkin_settings (id) VALUES (1) ON CONFLICT DO NOTHING;

CREATE TABLE IF NOT EXISTS user_checkins (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    checkin_date DATE NOT NULL,
    checkin_type VARCHAR(10) NOT NULL CHECK (checkin_type IN ('normal','luck')),
    reward_amount NUMERIC(20,8) NOT NULL,
    bet_amount NUMERIC(20,8) NOT NULL DEFAULT 0 CHECK (bet_amount >= 0),
    multiplier NUMERIC(6,2) NOT NULL DEFAULT 1 CHECK (multiplier >= 0),
    balance_after NUMERIC(20,8) NOT NULL,
    streak_days INTEGER NOT NULL CHECK (streak_days > 0),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (user_id, checkin_date)
);
