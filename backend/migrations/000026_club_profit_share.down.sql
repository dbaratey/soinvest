DELETE FROM payouts WHERE role = 'club';

ALTER TABLE payouts DROP CONSTRAINT IF EXISTS payouts_role_check;
ALTER TABLE payouts ADD CONSTRAINT payouts_role_check
    CHECK (role IN ('investor', 'organizer'));

ALTER TABLE coinvest_resales
    DROP COLUMN IF EXISTS club_fee;
