ALTER TABLE coinvest_resales
    DROP COLUMN IF EXISTS payee_name,
    DROP COLUMN IF EXISTS payee_inn,
    DROP COLUMN IF EXISTS payee_kpp,
    DROP COLUMN IF EXISTS bank_name,
    DROP COLUMN IF EXISTS bank_bic,
    DROP COLUMN IF EXISTS bank_account,
    DROP COLUMN IF EXISTS bank_corr_account;
