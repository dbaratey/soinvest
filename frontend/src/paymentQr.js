/** ГОСТ Р 56042-2014 / ЦБ РФ: QR-код для перевода (ST00012, UTF-8). */

function qrVal(s) {
  let v = String(s || '').replaceAll('|', '/').replaceAll('=', '-').trim()
  if ([...v].length > 210) v = [...v].slice(0, 210).join('')
  return v
}

export const PAYMENT_PURPOSE = 'Предоставление беспроцентного займа. БЕЗ НДС'

export function hasPaymentDetails(c) {
  if (!c) return false
  if (c.has_payment_details) return true
  return Boolean(
    c.payee_name && c.payee_inn && c.bank_name && c.bank_bic && c.bank_account && c.bank_corr_account,
  )
}

/**
 * @param {object} c — лот с реквизитами
 * @param {number} amountRub — сумма в рублях (в QR уходит в копейках)
 */
export function buildPaymentQRPayload(c, amountRub) {
  if (!hasPaymentDetails(c)) {
    throw new Error('Реквизиты счёта для лота не заполнены')
  }
  const rub = Number(amountRub)
  if (!(rub > 0)) throw new Error('Сумма для QR должна быть больше 0')
  const parts = [
    'ST00012',
    `Name=${qrVal(c.payee_name)}`,
    `PersonalAcc=${String(c.bank_account).trim()}`,
    `BankName=${qrVal(c.bank_name)}`,
    `BIC=${String(c.bank_bic).trim()}`,
    `CorrespAcc=${String(c.bank_corr_account).trim()}`,
    `PayeeINN=${String(c.payee_inn).trim()}`,
  ]
  const kpp = String(c.payee_kpp || '').trim()
  if (kpp) parts.push(`KPP=${kpp}`)
  parts.push(`Sum=${Math.round(rub * 100)}`, `Purpose=${qrVal(PAYMENT_PURPOSE)}`)
  return parts.join('|')
}

export function validatePaymentFields(f) {
  const name = String(f.payee_name || '').trim()
  const inn = String(f.payee_inn || '').trim()
  const kpp = String(f.payee_kpp || '').trim()
  const bank = String(f.bank_name || '').trim()
  const bic = String(f.bank_bic || '').trim()
  const acc = String(f.bank_account || '').trim()
  const corr = String(f.bank_corr_account || '').trim()
  if (!name) return 'Укажите получателя платежа'
  if (!/^\d{10}(\d{2})?$/.test(inn)) return 'ИНН получателя: 10 или 12 цифр'
  if (kpp && !/^\d{9}$/.test(kpp)) return 'КПП: 9 цифр или пусто'
  if (!bank) return 'Укажите банк получателя'
  if (!/^\d{9}$/.test(bic)) return 'БИК: 9 цифр'
  if (!/^\d{20}$/.test(acc)) return 'Расчётный счёт: 20 цифр'
  if (!/^\d{20}$/.test(corr)) return 'Корр. счёт: 20 цифр'
  return ''
}

export function paymentBodyFrom(f) {
  return {
    payee_name: String(f.payee_name || '').trim(),
    payee_inn: String(f.payee_inn || '').trim(),
    payee_kpp: String(f.payee_kpp || '').trim(),
    bank_name: String(f.bank_name || '').trim(),
    bank_bic: String(f.bank_bic || '').trim(),
    bank_account: String(f.bank_account || '').trim(),
    bank_corr_account: String(f.bank_corr_account || '').trim(),
  }
}

export const emptyPayment = () => ({
  payee_name: '',
  payee_inn: '',
  payee_kpp: '',
  bank_name: '',
  bank_bic: '',
  bank_account: '',
  bank_corr_account: '',
})
