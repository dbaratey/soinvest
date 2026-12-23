UPDATE coinvest_resales SET status = 'object_purchased' WHERE status = 'money_collected';
UPDATE coinvest_resales SET status = 'money_collected' WHERE status = 'deposit_collected';
UPDATE coinvest_resales SET status = 'funding' WHERE status = 'remaining_funding';

ALTER TABLE coinvest_resales DROP CONSTRAINT IF EXISTS deposit_share_bps_check;
ALTER TABLE coinvest_resales DROP COLUMN IF EXISTS deposit_share_bps;
