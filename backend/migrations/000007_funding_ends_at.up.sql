ALTER TABLE coinvest_resales
    ADD COLUMN funding_ends_at DATE;

UPDATE coinvest_resales
SET funding_ends_at = LEAST(
    expected_sale_at,
    ((created_at AT TIME ZONE 'UTC')::date + 30)
)
WHERE funding_ends_at IS NULL;

ALTER TABLE coinvest_resales
    ALTER COLUMN funding_ends_at SET NOT NULL;
