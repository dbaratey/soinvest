ALTER TABLE coinvest_resales
    ADD COLUMN IF NOT EXISTS analysis_note TEXT NOT NULL DEFAULT '';
