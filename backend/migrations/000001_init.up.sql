CREATE EXTENSION IF NOT EXISTS "pgcrypto";

CREATE TABLE users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    email TEXT NOT NULL UNIQUE,
    password_hash TEXT NOT NULL,
    name TEXT NOT NULL,
    role TEXT NOT NULL CHECK (role IN ('organizer', 'investor', 'club')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE coinvest_resales (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    organizer_id UUID NOT NULL REFERENCES users(id),
    location TEXT NOT NULL,
    object_name TEXT NOT NULL,
    auction_url TEXT NOT NULL,
    purchase_price BIGINT NOT NULL CHECK (purchase_price > 0),
    expected_sale_price BIGINT NOT NULL CHECK (expected_sale_price > 0),
    preparation_cost BIGINT NOT NULL CHECK (preparation_cost >= 0),
    expected_days INT NOT NULL CHECK (expected_days > 0),
    max_days INT NOT NULL CHECK (max_days > 0),
    tax_rate_bps INT NOT NULL CHECK (tax_rate_bps >= 0 AND tax_rate_bps <= 10000),
    investor_share_bps INT NOT NULL CHECK (investor_share_bps >= 0 AND investor_share_bps <= 10000),
    organizer_share_bps INT NOT NULL CHECK (organizer_share_bps >= 0 AND organizer_share_bps <= 10000),
    status TEXT NOT NULL,
    funding_target BIGINT NOT NULL,
    funded_confirmed BIGINT NOT NULL DEFAULT 0,
    actual_purchase_price BIGINT,
    actual_sale_price BIGINT,
    actual_preparation_cost BIGINT,
    purchased_at TIMESTAMPTZ,
    prepared_at TIMESTAMPTZ,
    sold_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT shares_sum_100 CHECK (investor_share_bps + organizer_share_bps = 10000),
    CONSTRAINT max_gte_expected CHECK (max_days >= expected_days)
);

CREATE INDEX idx_coinvest_status ON coinvest_resales(status);
CREATE INDEX idx_coinvest_organizer ON coinvest_resales(organizer_id);

CREATE TABLE coinvest_status_history (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    coinvest_id UUID NOT NULL REFERENCES coinvest_resales(id) ON DELETE CASCADE,
    status TEXT NOT NULL,
    note TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_status_history_coinvest ON coinvest_status_history(coinvest_id, created_at);

CREATE TABLE contributions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    coinvest_id UUID NOT NULL REFERENCES coinvest_resales(id) ON DELETE CASCADE,
    investor_id UUID NOT NULL REFERENCES users(id),
    amount BIGINT NOT NULL CHECK (amount > 0),
    status TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_contributions_coinvest ON contributions(coinvest_id);
CREATE INDEX idx_contributions_investor ON contributions(investor_id);
CREATE INDEX idx_contributions_status ON contributions(status);

CREATE TABLE payouts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    coinvest_id UUID NOT NULL REFERENCES coinvest_resales(id) ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES users(id),
    role TEXT NOT NULL CHECK (role IN ('investor', 'organizer')),
    principal BIGINT NOT NULL DEFAULT 0,
    profit_share BIGINT NOT NULL DEFAULT 0,
    total BIGINT NOT NULL,
    status TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_payouts_coinvest ON payouts(coinvest_id);
CREATE INDEX idx_payouts_user ON payouts(user_id);
