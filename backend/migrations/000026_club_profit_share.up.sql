ALTER TABLE coinvest_resales
    ADD COLUMN IF NOT EXISTS club_fee BIGINT NOT NULL DEFAULT 0;

DO $$
DECLARE
    conname text;
BEGIN
    SELECT con.conname INTO conname
    FROM pg_constraint con
    JOIN pg_class rel ON rel.oid = con.conrelid
    WHERE rel.relname = 'payouts'
      AND con.contype = 'c'
      AND pg_get_constraintdef(con.oid) ILIKE '%role%'
    LIMIT 1;
    IF conname IS NOT NULL THEN
        EXECUTE format('ALTER TABLE payouts DROP CONSTRAINT %I', conname);
    END IF;
END $$;

ALTER TABLE payouts ADD CONSTRAINT payouts_role_check
    CHECK (role IN ('investor', 'organizer', 'club'));
