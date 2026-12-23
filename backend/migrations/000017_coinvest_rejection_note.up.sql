ALTER TABLE coinvest_resales
    ADD COLUMN IF NOT EXISTS rejection_note TEXT NOT NULL DEFAULT '';

UPDATE coinvest_resales c
SET rejection_note = COALESCE((
    SELECT h.note
    FROM coinvest_status_history h
    WHERE h.coinvest_id = c.id AND h.status = 'rejected'
    ORDER BY h.created_at DESC
    LIMIT 1
), '')
WHERE c.status = 'rejected' AND c.rejection_note = '';
