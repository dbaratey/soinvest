ALTER TABLE users
    ADD COLUMN phone TEXT NOT NULL DEFAULT '',
    ADD COLUMN birth_date DATE,
    ADD COLUMN city TEXT NOT NULL DEFAULT '',
    ADD COLUMN passport TEXT NOT NULL DEFAULT '',
    ADD COLUMN inn TEXT NOT NULL DEFAULT '',
    ADD COLUMN company_name TEXT NOT NULL DEFAULT '',
    ADD COLUMN about TEXT NOT NULL DEFAULT '',
    ADD COLUMN approval_status TEXT NOT NULL DEFAULT 'approved'
        CHECK (approval_status IN ('pending', 'approved', 'rejected')),
    ADD COLUMN rejection_note TEXT NOT NULL DEFAULT '',
    ADD COLUMN reviewed_at TIMESTAMPTZ;

CREATE INDEX idx_users_approval_status ON users(approval_status);
CREATE INDEX idx_users_role ON users(role);
