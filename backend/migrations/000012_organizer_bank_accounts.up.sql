CREATE TABLE IF NOT EXISTS organizer_bank_accounts (
    id UUID PRIMARY KEY,
    organizer_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    label TEXT NOT NULL DEFAULT '',
    payee_name TEXT NOT NULL DEFAULT '',
    payee_inn TEXT NOT NULL DEFAULT '',
    payee_kpp TEXT NOT NULL DEFAULT '',
    bank_name TEXT NOT NULL DEFAULT '',
    bank_bic TEXT NOT NULL DEFAULT '',
    bank_account TEXT NOT NULL DEFAULT '',
    bank_corr_account TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_organizer_bank_accounts_organizer
    ON organizer_bank_accounts (organizer_id, updated_at DESC);

ALTER TABLE coinvest_resales
    ADD COLUMN IF NOT EXISTS payment_account_id UUID NULL
        REFERENCES organizer_bank_accounts(id) ON DELETE SET NULL;
