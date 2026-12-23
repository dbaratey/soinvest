ALTER TABLE coinvest_resales
    ADD COLUMN lot_number TEXT NOT NULL DEFAULT '',
    ADD COLUMN expected_sale_at DATE;

UPDATE coinvest_resales SET
    lot_number = 'L-' || to_char(created_at AT TIME ZONE 'UTC', 'YYYYMMDD') || '-' || upper(substr(replace(id::text, '-', ''), 1, 4)),
    expected_sale_at = ((created_at AT TIME ZONE 'UTC')::date + expected_days);

ALTER TABLE coinvest_resales
    ALTER COLUMN lot_number DROP DEFAULT,
    ALTER COLUMN expected_sale_at SET NOT NULL;

CREATE UNIQUE INDEX idx_coinvest_lot_number ON coinvest_resales(lot_number);
