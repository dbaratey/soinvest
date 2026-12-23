/** Хелперы сроков: приближение и просрочка. */

export function daysUntil(iso) {
  if (!iso) return null
  const end = new Date(iso.length === 10 ? iso + 'T00:00:00' : iso)
  end.setHours(0, 0, 0, 0)
  const today = new Date()
  today.setHours(0, 0, 0, 0)
  return Math.round((end - today) / 86400000)
}

/** Класс строки/бейджа: late | urgent | soon | '' */
export function deadlineTone(iso) {
  const d = daysUntil(iso)
  if (d == null) return ''
  if (d < 0) return 'late'
  if (d <= 3) return 'urgent'
  if (d <= 7) return 'soon'
  return ''
}

export function deadlineRowClass(iso) {
  const t = deadlineTone(iso)
  if (t === 'late') return 'deadline-late'
  if (t === 'urgent') return 'deadline-urgent'
  if (t === 'soon') return 'deadline-soon'
  return ''
}

export function deadlineBadgeClass(iso) {
  const t = deadlineTone(iso)
  if (t === 'late' || t === 'urgent') return 'danger'
  if (t === 'soon') return 'warn'
  return ''
}

export function deadlineLabel(iso, { overduePrefix = 'просрочено' } = {}) {
  const d = daysUntil(iso)
  if (d == null) return ''
  if (d < 0) {
    const n = Math.abs(d)
    if (n === 1) return `${overduePrefix} на 1 день`
    if (n >= 2 && n <= 4) return `${overduePrefix} на ${n} дня`
    return `${overduePrefix} на ${n} дней`
  }
  if (d > 7) return ''
  if (d === 0) return 'сегодня'
  if (d === 1) return 'остался 1 день'
  if (d >= 2 && d <= 4) return `осталось ${d} дня`
  return `осталось ${d} дней`
}

/** Главный контрольный срок для статуса лота (для подсветки строки). */
export function primaryDeadline(c) {
  if (!c) return null
  switch (c.status) {
    case 'funding':
      return c.funding_ends_at
    case 'deposit_collected':
      return c.auction_at
    case 'remaining_funding':
    case 'money_collected':
    case 'object_purchased':
    case 'object_prepared':
      return c.expected_sale_at
    default:
      return c.expected_sale_at || c.auction_at || c.funding_ends_at
  }
}

export function formatDate(iso) {
  if (!iso) return '—'
  const d = new Date(iso.length === 10 ? iso + 'T00:00:00' : iso)
  return d.toLocaleDateString('ru-RU')
}

export function worstRowClass(...isos) {
  const rank = { late: 3, urgent: 2, soon: 1, '': 0 }
  let best = ''
  for (const iso of isos) {
    const t = deadlineTone(iso)
    if ((rank[t] || 0) > (rank[best] || 0)) best = t
  }
  if (best === 'late') return 'deadline-late'
  if (best === 'urgent') return 'deadline-urgent'
  if (best === 'soon') return 'deadline-soon'
  return ''
}
