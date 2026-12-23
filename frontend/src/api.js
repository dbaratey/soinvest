const API_BASE = import.meta.env.VITE_API_BASE || '/api'

export class ApiError extends Error {
  constructor(message, { status, data, offline = false } = {}) {
    super(message)
    this.name = 'ApiError'
    this.status = status
    this.data = data
    this.offline = offline
  }
}

function isNetworkFailure(err) {
  if (!err) return false
  if (typeof navigator !== 'undefined' && navigator.onLine === false) return true
  const msg = String(err.message || err)
  return (
    err.name === 'TypeError' ||
    /failed to fetch|networkerror|load failed|network request failed/i.test(msg)
  )
}

export async function api(path, { method = 'GET', body, token, formData, raw } = {}) {
  const headers = { Accept: 'application/json' }
  if (token) headers.Authorization = `Bearer ${token}`
  let payload
  if (formData !== undefined) {
    payload = formData
  } else if (body !== undefined) {
    headers['Content-Type'] = 'application/json'
    payload = JSON.stringify(body)
  }
  let res
  try {
    res = await fetch(`${API_BASE}${path}`, {
      method,
      headers,
      body: payload,
    })
  } catch (e) {
    if (isNetworkFailure(e)) {
      throw new ApiError('Нет соединения с интернетом. Проверьте сеть и попробуйте снова.', {
        offline: true,
        status: 0,
      })
    }
    throw e
  }
  if (raw) {
    if (!res.ok) {
      const text = await res.text()
      let data = null
      try { data = text ? JSON.parse(text) : null } catch { data = { error: text } }
      throw new ApiError(data?.error || res.statusText, { status: res.status, data })
    }
    return res
  }
  const text = await res.text()
  let data = null
  try {
    data = text ? JSON.parse(text) : null
  } catch {
    data = { error: text }
  }
  if (!res.ok) {
    throw new ApiError(data?.error || res.statusText, { status: res.status, data })
  }
  return data
}

export const LOT_TYPES = [
  { value: 'apartment', label: 'Квартира' },
  { value: 'car', label: 'Автомобиль' },
  { value: 'premises', label: 'Помещение' },
  { value: 'garage', label: 'Гараж' },
]

export function lotTypeLabel(value) {
  return LOT_TYPES.find((x) => x.value === value)?.label || value || '—'
}

export const ROLE_LABELS = {
  organizer: 'Организатор',
  investor: 'Инвестор',
  club: 'Клуб',
  admin: 'Админ',
}

export function roleHome(role) {
  if (role === 'organizer') return '/organizer'
  if (role === 'investor') return '/investor'
  if (role === 'club') return '/club'
  if (role === 'admin') return '/admin'
  return '/login'
}

export function roleLabel(value) {
  return ROLE_LABELS[value] || value || '—'
}

export function formatMoney(kopecksOrRubles) {
  // amounts stored as whole currency units (rubles)
  const n = Number(kopecksOrRubles)
  return new Intl.NumberFormat('ru-RU', {
    style: 'currency',
    currency: 'RUB',
    maximumFractionDigits: 0,
  }).format(Number.isFinite(n) ? n : 0)
}

export function formatPctBps(bps) {
  return `${(bps / 100).toFixed(1)}%`
}

export const TAX_MODES = [
  {
    value: 'dr_13',
    label: '13% Д-Р',
    hint: 'Налог из разницы (продажа − покупка − подготовка)',
  },
  {
    value: 'dr_7',
    label: '7% Д-Р',
    hint: 'Льготный налог из разницы (продажа − покупка − подготовка)',
  },
  {
    value: 'd_7',
    label: '7% Д',
    hint: 'Налог из цены продажи',
  },
  {
    value: 'fiz_13',
    label: '13% ФИЗ',
    hint: 'Налог из (продажа − покупка), без расходов на подготовку',
  },
]

export function taxModeLabel(mode) {
  return TAX_MODES.find((x) => x.value === mode)?.label || mode || '—'
}

/** Налог по режиму лота (как в backend CalcTax). */
export function calcTax(mode, sale, purchase, prep) {
  const s = Number(sale) || 0
  const p = Number(purchase) || 0
  const pr = Number(prep) || 0
  switch (mode) {
    case 'dr_13': {
      const base = s - p - pr
      return base > 0 ? Math.floor((base * 1300) / 10000) : 0
    }
    case 'dr_7': {
      const base = s - p - pr
      return base > 0 ? Math.floor((base * 700) / 10000) : 0
    }
    case 'd_7':
      return Math.floor((s * 700) / 10000)
    case 'fiz_13': {
      const base = s - p
      return base > 0 ? Math.floor((base * 1300) / 10000) : 0
    }
    default:
      return 0
  }
}

export function fundingCap(lot) {
  const cap = Number(lot?.funding_cap)
  if (cap > 0) return cap
  return Number(lot?.funding_target) || 0
}

export function remainingToFund(lot) {
  if (!lot) return 0
  if (lot.remaining_to_fund != null) return Math.max(0, Number(lot.remaining_to_fund) || 0)
  return Math.max(0, fundingCap(lot) - (Number(lot.funded_confirmed) || 0))
}

export function depositDue(amount, bps) {
  const a = Number(amount) || 0
  if (a <= 0) return 0
  let p = Number(bps)
  if (!(p >= 1000)) p = 1000
  if (p > 10000) p = 10000
  let d = Math.floor((a * p) / 10000)
  if (d < 1) d = 1
  if (d > a) return a
  return d
}

export function fundProgressAmount(lot) {
  if (!lot) return 0
  if (lot.status === 'funding') return Number(lot.pledged_confirmed) || 0
  return Number(lot.funded_confirmed) || 0
}

export function fundProgressTarget(lot) {
  return Number(lot?.funding_target) || 0
}

export function isOpenForApplications(lot) {
  return lot?.status === 'funding'
}

/** Прибыль после налога. */
export function profitAfterTax(mode, sale, purchase, prep) {
  const s = Number(sale) || 0
  const p = Number(purchase) || 0
  const pr = Number(prep) || 0
  const tax = calcTax(mode, s, p, pr)
  return s - tax - p - pr
}

/** Доля клуба: 10% от прибыли после налога. */
export const CLUB_SHARE_BPS = 1000

/** Деление прибыли по пропорции лота: инв. / орг. / клуб, в сумме 100%. */
export function splitProfit(profit, investorShareBps) {
  const p = Number(profit) || 0
  if (p <= 0) {
    return { investorPool: 0, organizerAmount: p, clubAmount: 0 }
  }
  const clubAmount = Math.floor((p * CLUB_SHARE_BPS) / 10000)
  const investorPool = Math.floor((p * (Number(investorShareBps) || 0)) / 10000)
  return { investorPool, organizerAmount: p - clubAmount - investorPool, clubAmount }
}

export const STATUS_LABELS = {
  object_found: 'Найден объект',
  pending_club_review: 'На проверке клуба',
  funding: 'Сбор задатка',
  rejected: 'Отклонено клубом',
  withdrawn: 'В архиве',
  deposit_collected: 'Задаток собран',
  remaining_funding: 'Сбор остатка',
  money_collected: 'Собраны деньги',
  object_purchased: 'Объект выкуплен',
  auction_lost: 'Торги проиграны',
  object_prepared: 'Объект подготовлен',
  object_sold: 'Объект продан',
}

export function isCollecting(lot) {
  const s = lot?.status
  return s === 'funding' || s === 'remaining_funding'
}

export const CONTRIB_LABELS = {
  pending: 'Ожидает подтверждения',
  confirmed: 'Подтверждён',
  rejected: 'Отклонён',
  refund_pending: 'Нужен возврат',
  awaiting_refund_receipt: 'Возврат отправлен',
  refunded: 'Возвращён',
}

export const PAYOUT_LABELS = {
  pending: 'Ожидает перевода',
  awaiting_receipt: 'Ожидает подтверждения получения',
  paid: 'Получено',
}

export const PAYOUT_ROLE_LABELS = {
  investor: 'Инвестор',
  organizer: 'Организатор',
  club: 'Клуб',
}
