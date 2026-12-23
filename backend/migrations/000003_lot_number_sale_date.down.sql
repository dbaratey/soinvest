DROP INDEX IF EXISTS idx_coinvest_lot_number;
ALTER TABLE coinvest_resales
    DROP COLUMN IF EXISTS expected_sale_at,
    DROP COLUMN IF EXISTS lot_number;
