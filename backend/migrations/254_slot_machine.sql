-- Each spin and settlement is serialized on the existing users row.
CREATE TABLE slot_settings (
    id SMALLINT PRIMARY KEY CHECK (id=1),
    config JSONB NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
-- The application seeds its validated defaults on first read.
CREATE TABLE user_slot_state (
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    tier VARCHAR(10) NOT NULL CHECK (tier IN ('free','normal','premium')),
    play_date DATE NOT NULL,
    plays INTEGER NOT NULL DEFAULT 0 CHECK (plays>=0),
    streak INTEGER NOT NULL DEFAULT 0 CHECK (streak BETWEEN 0 AND 6),
    bomb_used NUMERIC(20,8) NOT NULL DEFAULT 0 CHECK (bomb_used>=0),
    PRIMARY KEY(user_id,tier)
);
CREATE TABLE user_slot_rounds (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    request_id UUID NOT NULL,
    play_date DATE NOT NULL,
    tier VARCHAR(10) NOT NULL CHECK (tier IN ('free','normal','premium')),
    outcome VARCHAR(20) NOT NULL,
    cost NUMERIC(20,8) NOT NULL CHECK (cost>=0),
    principal NUMERIC(20,8) NOT NULL CHECK (principal>=0),
    reward NUMERIC(20,8) NOT NULL CHECK (reward>=0),
    streak_bonus NUMERIC(20,8) NOT NULL CHECK (streak_bonus>=0),
    bomb NUMERIC(20,8) NOT NULL CHECK (bomb>=0),
    streak INTEGER NOT NULL CHECK (streak BETWEEN 0 AND 6),
    status VARCHAR(20) NOT NULL CHECK (status IN ('pending','settled','collected','doubled','double_lost','expired')),
    awarded NUMERIC(20,8) NOT NULL DEFAULT 0 CHECK (awarded>=0),
    balance_after NUMERIC(20,8) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL,
    expires_at TIMESTAMPTZ NOT NULL,
    settled_at TIMESTAMPTZ,
    UNIQUE(user_id,request_id)
);
CREATE UNIQUE INDEX user_slot_pending_unique ON user_slot_rounds(user_id) WHERE status='pending';
CREATE INDEX user_slot_expiry ON user_slot_rounds(expires_at,user_id) WHERE status='pending';
CREATE INDEX user_slot_history ON user_slot_rounds(user_id,id DESC);
CREATE INDEX user_slot_date ON user_slot_rounds(play_date);
