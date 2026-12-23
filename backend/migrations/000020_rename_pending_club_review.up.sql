UPDATE coinvest_resales
SET status = 'pending_club_review'
WHERE status = 'coinvest_announced';

UPDATE coinvest_status_history
SET status = 'pending_club_review'
WHERE status = 'coinvest_announced';

UPDATE coinvest_status_history
SET note = 'Отправлено на проверку клуба'
WHERE note = 'Объявлен соинвест, на валидации клуба';

UPDATE coinvest_status_history
SET note = 'Исправлено и повторно отправлено на проверку клуба'
WHERE note = 'Исправлено и повторно отправлено на валидацию клуба';
