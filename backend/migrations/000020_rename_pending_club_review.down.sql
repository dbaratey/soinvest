UPDATE coinvest_status_history
SET note = 'Исправлено и повторно отправлено на валидацию клуба'
WHERE note = 'Исправлено и повторно отправлено на проверку клуба';

UPDATE coinvest_status_history
SET note = 'Объявлен соинвест, на валидации клуба'
WHERE note = 'Отправлено на проверку клуба';

UPDATE coinvest_status_history
SET status = 'coinvest_announced'
WHERE status = 'pending_club_review';

UPDATE coinvest_resales
SET status = 'coinvest_announced'
WHERE status = 'pending_club_review';
