ALTER TABLE coinvest_resales
    ADD COLUMN IF NOT EXISTS deposit_share_bps INT NOT NULL DEFAULT 10000;

ALTER TABLE coinvest_resales DROP CONSTRAINT IF EXISTS deposit_share_bps_check;
ALTER TABLE coinvest_resales ADD CONSTRAINT deposit_share_bps_check
    CHECK (deposit_share_bps >= 1000 AND deposit_share_bps <= 10000);

-- Старые лоты собирали 100% до торгов.
UPDATE coinvest_resales SET deposit_share_bps = 10000 WHERE deposit_share_bps IS NULL OR deposit_share_bps < 1000;

-- money_collected ждал торгов → задаток (полная сумма) собран.
UPDATE coinvest_resales SET status = 'deposit_collected' WHERE status = 'money_collected';
-- object_purchased уже выкуплен при полной сумме → можно готовить.
UPDATE coinvest_resales SET status = 'money_collected' WHERE status = 'object_purchased';
