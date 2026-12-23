ALTER TABLE coinvest_resales
    ADD COLUMN IF NOT EXISTS platform_fee BIGINT NOT NULL DEFAULT 0;

CREATE TABLE IF NOT EXISTS platform_commissions (
    id UUID PRIMARY KEY,
    coinvest_id UUID NOT NULL REFERENCES coinvest_resales(id) ON DELETE CASCADE,
    organizer_id UUID NOT NULL REFERENCES users(id),
    amount BIGINT NOT NULL CHECK (amount >= 0),
    status TEXT NOT NULL CHECK (status IN ('accrued', 'paid')),
    lot_number TEXT NOT NULL DEFAULT '',
    object_name TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL,
    paid_at TIMESTAMPTZ,
    UNIQUE (coinvest_id)
);

CREATE INDEX IF NOT EXISTS idx_platform_commissions_organizer
    ON platform_commissions (organizer_id, status, created_at DESC);

CREATE INDEX IF NOT EXISTS idx_platform_commissions_status
    ON platform_commissions (status, created_at DESC);
