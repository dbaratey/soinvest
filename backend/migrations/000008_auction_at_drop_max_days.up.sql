ALTER TABLE coinvest_resales
    ADD COLUMN auction_at DATE;

UPDATE coinvest_resales
SET auction_at = LEAST(
    expected_sale_at,
    GREATEST(funding_ends_at, ((created_at AT TIME ZONE 'UTC')::date + 14))
)
WHERE auction_at IS NULL;

ALTER TABLE coinvest_resales
    ALTER COLUMN auction_at SET NOT NULL;

ALTER TABLE coinvest_resales
    DROP CONSTRAINT IF EXISTS max_gte_expected;

ALTER TABLE coinvest_resales
    DROP COLUMN IF EXISTS max_days;
