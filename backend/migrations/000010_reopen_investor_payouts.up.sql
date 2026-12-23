-- Старые выплаты инвесторов были закрыты одним кликом организатора (paid).
-- Возвращаем в awaiting_receipt, чтобы инвестор подтвердил получение.
UPDATE payouts
SET status = 'awaiting_receipt',
    updated_at = NOW()
WHERE role = 'investor'
  AND status = 'paid';
