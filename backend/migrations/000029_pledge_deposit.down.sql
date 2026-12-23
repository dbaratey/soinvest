ALTER TABLE coinvest_resales DROP COLUMN IF EXISTS pledged_confirmed;

ALTER TABLE contributions DROP CONSTRAINT IF EXISTS contributions_deposit_amount_chk;
ALTER TABLE contributions DROP COLUMN IF EXISTS remainder_paid;
ALTER TABLE contributions DROP COLUMN IF EXISTS deposit_amount;
