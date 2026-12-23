-- Preferential Д-Р 7%: tax on (sale − purchase − prep) at 7%.
ALTER TABLE coinvest_resales DROP CONSTRAINT IF EXISTS coinvest_resales_tax_mode_check;
ALTER TABLE coinvest_resales
    ADD CONSTRAINT coinvest_resales_tax_mode_check
    CHECK (tax_mode IN ('dr_13', 'dr_7', 'd_7', 'fiz_13'));
