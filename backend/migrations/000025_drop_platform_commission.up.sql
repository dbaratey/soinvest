DROP INDEX IF EXISTS idx_platform_commissions_status;
DROP INDEX IF EXISTS idx_platform_commissions_organizer;
DROP TABLE IF EXISTS platform_commissions;

ALTER TABLE coinvest_resales
    DROP COLUMN IF EXISTS platform_fee;
