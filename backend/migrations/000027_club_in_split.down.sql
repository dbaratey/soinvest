ALTER TABLE coinvest_resales DROP CONSTRAINT IF EXISTS shares_sum_with_club;

UPDATE coinvest_resales
SET organizer_share_bps = organizer_share_bps + 1000
WHERE investor_share_bps + organizer_share_bps = 9000;

ALTER TABLE coinvest_resales ADD CONSTRAINT shares_sum_100
    CHECK (investor_share_bps + organizer_share_bps = 10000);
