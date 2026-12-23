/** @param {string} value */
export function telegramHref(value) {
  const s = String(value || '').trim()
  if (!s) return ''
  if (/^https?:\/\//i.test(s)) return s
  if (/^(t\.me|telegram\.me)\//i.test(s)) return `https://${s}`
  const user = s.replace(/^@/, '').replace(/^(https?:\/\/)?(www\.)?(t\.me|telegram\.me)\//i, '')
  return user ? `https://t.me/${user}` : ''
}

/** @param {string} value */
export function telegramLabel(value) {
  const s = String(value || '').trim()
  if (!s) return ''
  if (s.startsWith('@')) return s
  const user = s
    .replace(/^https?:\/\//i, '')
    .replace(/^www\./i, '')
    .replace(/^(t\.me|telegram\.me)\//i, '')
    .replace(/^@/, '')
    .split(/[/?#]/)[0]
  return user ? `@${user}` : s
}
