ALTER TABLE coinvest_resales
    ADD COLUMN min_contribution BIGINT NOT NULL DEFAULT 100000
        CHECK (min_contribution > 0);

UPDATE coinvest_resales
SET min_contribution = LEAST(100000, funding_target)
WHERE min_contribution > funding_target;
