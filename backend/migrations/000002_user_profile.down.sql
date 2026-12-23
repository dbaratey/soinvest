DROP INDEX IF EXISTS idx_users_role;
DROP INDEX IF EXISTS idx_users_approval_status;

ALTER TABLE users
    DROP COLUMN IF EXISTS reviewed_at,
    DROP COLUMN IF EXISTS rejection_note,
    DROP COLUMN IF EXISTS approval_status,
    DROP COLUMN IF EXISTS about,
    DROP COLUMN IF EXISTS company_name,
    DROP COLUMN IF EXISTS inn,
    DROP COLUMN IF EXISTS passport,
    DROP COLUMN IF EXISTS city,
    DROP COLUMN IF EXISTS birth_date,
    DROP COLUMN IF EXISTS phone;
