ALTER TABLE coinvest_resales DROP CONSTRAINT IF EXISTS shares_sum_100;

-- Клуб 10% входит в те же 100%. Старые лоты хранили инв.+орг.=100%.
-- Если у организатора ≥ 10%, клуб берётся из его доли (70/30 → 70/20).
UPDATE coinvest_resales
SET organizer_share_bps = organizer_share_bps - 1000
WHERE investor_share_bps + organizer_share_bps = 10000
  AND organizer_share_bps >= 1000;

-- Если организатору не хватало 10%, масштабируем инв.+орг. до 90%.
UPDATE coinvest_resales
SET
    investor_share_bps = (investor_share_bps * 9000) / 10000,
    organizer_share_bps = 9000 - (investor_share_bps * 9000) / 10000
WHERE investor_share_bps + organizer_share_bps = 10000;

ALTER TABLE coinvest_resales ADD CONSTRAINT shares_sum_with_club
    CHECK (investor_share_bps + organizer_share_bps = 9000);
