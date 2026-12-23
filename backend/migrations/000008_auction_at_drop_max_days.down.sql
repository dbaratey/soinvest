ALTER TABLE coinvest_resales
    ADD COLUMN IF NOT EXISTS max_days INT NOT NULL DEFAULT 120;

UPDATE coinvest_resales
SET max_days = GREATEST(expected_days, 1)
WHERE max_days < expected_days;

ALTER TABLE coinvest_resales
    DROP CONSTRAINT IF EXISTS max_gte_expected;

ALTER TABLE coinvest_resales
    ADD CONSTRAINT max_gte_expected CHECK (max_days >= expected_days);

ALTER TABLE coinvest_resales
    DROP COLUMN IF EXISTS auction_at;
