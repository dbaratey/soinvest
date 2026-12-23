-- откат: вернуть investor awaiting_receipt обратно в paid
UPDATE payouts
SET status = 'paid',
    updated_at = NOW()
WHERE role = 'investor'
  AND status = 'awaiting_receipt';
