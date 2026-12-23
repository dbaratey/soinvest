ALTER TABLE coinvest_resales
    ADD COLUMN tax_mode TEXT NOT NULL DEFAULT 'dr_13'
        CHECK (tax_mode IN ('dr_13', 'd_7', 'fiz_13'));

UPDATE coinvest_resales
SET tax_mode = CASE
    WHEN tax_rate_bps = 700 THEN 'd_7'
    ELSE 'dr_13'
END;
