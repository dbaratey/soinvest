ALTER TABLE coinvest_resales DROP CONSTRAINT IF EXISTS coinvest_resales_tax_mode_check;
ALTER TABLE coinvest_resales
    ADD CONSTRAINT coinvest_resales_tax_mode_check
    CHECK (tax_mode IN ('dr_13', 'd_7', 'fiz_13'));

-- Existing rows with dr_7 fall back to d_7 so the restored constraint applies.
UPDATE coinvest_resales SET tax_mode = 'd_7' WHERE tax_mode = 'dr_7';
