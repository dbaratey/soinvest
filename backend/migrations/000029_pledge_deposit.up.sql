ALTER TABLE contributions
    ADD COLUMN deposit_amount BIGINT NOT NULL DEFAULT 0,
    ADD COLUMN remainder_paid BOOLEAN NOT NULL DEFAULT false;

UPDATE contributions c
SET deposit_amount = CASE
        WHEN c.amount <= 0 THEN 0
        ELSE GREATEST(1, LEAST(c.amount, (c.amount * r.deposit_share_bps) / 10000))
    END,
    remainder_paid = CASE
        WHEN c.amount <= 0 THEN true
        ELSE ((c.amount * r.deposit_share_bps) / 10000) >= c.amount
    END
FROM coinvest_resales r
WHERE r.id = c.coinvest_id;

ALTER TABLE contributions
    ADD CONSTRAINT contributions_deposit_amount_chk CHECK (deposit_amount >= 0 AND deposit_amount <= amount);

ALTER TABLE coinvest_resales
    ADD COLUMN pledged_confirmed BIGINT NOT NULL DEFAULT 0;

UPDATE coinvest_resales r
SET pledged_confirmed = COALESCE((
    SELECT SUM(c.amount)
    FROM contributions c
    WHERE c.coinvest_id = r.id
      AND c.status IN ('confirmed', 'refund_pending', 'awaiting_refund_receipt', 'refunded')
), 0);
