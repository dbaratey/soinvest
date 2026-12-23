<template>
  <div class="panel lot-terms">
    <div class="panel-head">
      <h2>{{ title }}</h2>
      <span v-if="lot.lot_type_label || lotTypeLabel(lot.lot_type)" class="badge">
        {{ lot.lot_type_label || lotTypeLabel(lot.lot_type) }}
      </span>
    </div>

    <div class="kpi-strip">
      <div class="kpi kpi-accent">
        <span class="kpi-label">Доходность</span>
        <span class="kpi-value" :class="yieldClass">{{ yieldPct }}%</span>
        <span class="kpi-hint">годовых, ожид.</span>
      </div>
      <div class="kpi">
        <span class="kpi-label">Покупка</span>
        <span class="kpi-value kpi-sm">{{ formatMoney(lot.purchase_price) }}</span>
        <span class="kpi-hint" v-if="lot.actual_purchase_price != null">
          факт {{ formatMoney(lot.actual_purchase_price) }}
        </span>
      </div>
      <div class="kpi">
        <span class="kpi-label">Продажа</span>
        <span class="kpi-value kpi-sm">{{ formatMoney(lot.expected_sale_price) }}</span>
        <span class="kpi-hint" v-if="lot.actual_sale_price != null">
          факт {{ formatMoney(lot.actual_sale_price) }}
        </span>
        <span class="kpi-hint" v-else>ожидаемая</span>
      </div>
      <div class="kpi">
        <span class="kpi-label">Подготовка</span>
        <span class="kpi-value kpi-sm">{{ formatMoney(lot.preparation_cost) }}</span>
        <span class="kpi-hint" v-if="lot.actual_preparation_cost != null">
          факт {{ formatMoney(lot.actual_preparation_cost) }}
        </span>
      </div>
    </div>

    <div class="fund-block">
      <div class="fund-block-top">
        <div>
          <span class="kpi-label">{{ fundLabel }}</span>
          <div class="fund-amounts-row">
            <strong>{{ formatMoney(progressAmount) }}</strong>
            <span class="muted">из {{ formatMoney(fundCap) }}</span>
          </div>
        </div>
        <strong class="fund-pct">{{ fundPct }}%</strong>
      </div>
      <div
        class="fund-bar fund-bar-lg"
        role="progressbar"
        :aria-valuenow="fundPct"
        aria-valuemin="0"
        aria-valuemax="100"
      >
        <span class="fund-bar-fill" :style="{ width: fundPct + '%' }" :class="fundBarClass" />
      </div>
      <div class="fund-meta" style="margin-top:0.45rem">
        <span>Задаток {{ formatPctBps(lot.deposit_share_bps || 1000) }} от заявки</span>
        <span v-if="lot.status === 'funding'">
          Получено задатка {{ formatMoney(lot.funded_confirmed) }} из {{ formatMoney(lot.deposit_target) }}
        </span>
        <span v-else>Полная цель {{ formatMoney(lot.funding_target) }}</span>
      </div>
      <div class="fund-meta" style="margin-top:0.25rem">
        <span>Мин. заявка {{ formatMoney(lot.min_contribution) }}</span>
        <span>Осталось <strong>{{ formatMoney(remaining) }}</strong></span>
      </div>
    </div>

    <div class="facts">
      <div class="fact">
        <span class="fact-label">Сбор задатка до</span>
        <span class="fact-value">{{ formatDate(lot.funding_ends_at) }}</span>
      </div>
      <div class="fact">
        <span class="fact-label">Дата торгов</span>
        <span class="fact-value">{{ formatDate(lot.auction_at) }}</span>
      </div>
      <div class="fact">
        <span class="fact-label">Срок продажи</span>
        <span class="fact-value">
          {{ formatDate(lot.expected_sale_at) }}
          <span class="muted" v-if="lot.expected_days"> · {{ lot.expected_days }} дн.</span>
        </span>
      </div>
      <div class="fact">
        <span class="fact-label">Налог</span>
        <span class="fact-value">{{ lot.tax_mode_label || taxModeLabel(lot.tax_mode) }}</span>
      </div>
      <div class="fact">
        <span class="fact-label">Split</span>
        <span class="fact-value">
          {{ formatPctBps(lot.investor_share_bps) }} / {{ formatPctBps(lot.organizer_share_bps) }} / {{ formatPctBps(lot.club_share_bps || CLUB_SHARE_BPS) }}
          <span class="muted"> · инв. / орг. / клуб</span>
        </span>
      </div>
    </div>

    <p v-if="yieldHint" class="meta yield-calc" style="margin:0.85rem 0 0">{{ yieldHint }}</p>

    <div v-if="showAccount" class="account-card">
      <div class="account-card-head">Счёт сбора</div>
      <template v-if="lot.has_payment_details">
        <div class="account-row">
          <span class="fact-label">Получатель</span>
          <span class="fact-value">{{ lot.payee_name }}</span>
        </div>
        <div class="account-row" v-if="lot.payee_inn">
          <span class="fact-label">ИНН</span>
          <span class="fact-value mono">{{ lot.payee_inn }}</span>
        </div>
        <div class="account-row">
          <span class="fact-label">Банк</span>
          <span class="fact-value">{{ lot.bank_name }} · БИК {{ lot.bank_bic }}</span>
        </div>
        <div class="account-row">
          <span class="fact-label">Р/с</span>
          <span class="fact-value mono">{{ lot.bank_account }}</span>
        </div>
      </template>
      <p v-else class="error" style="margin:0">Реквизиты счёта не заполнены</p>
    </div>
  </div>
</template>

<script setup>
import { computed } from 'vue'
import { formatMoney, formatPctBps, lotTypeLabel, taxModeLabel, remainingToFund, fundProgressAmount, fundProgressTarget, CLUB_SHARE_BPS } from '../api'

const props = defineProps({
  lot: { type: Object, required: true },
  title: { type: String, default: 'Условия' },
  showAccount: { type: Boolean, default: true },
  yieldHint: { type: String, default: '' },
})

const yieldPct = computed(() => Number(props.lot.expected_annual_yield_pct || 0).toFixed(1))
const yieldClass = computed(() => {
  const n = Number(props.lot.expected_annual_yield_pct) || 0
  if (n > 0) return 'dev-pos'
  if (n < 0) return 'dev-neg'
  return ''
})

const fundCap = computed(() => fundProgressTarget(props.lot))
const progressAmount = computed(() => fundProgressAmount(props.lot))

const fundLabel = computed(() => {
  if (props.lot.status === 'funding') return 'Сбор заявок'
  if (props.lot.status === 'remaining_funding') return 'Сбор остатка'
  if (props.lot.status === 'deposit_collected') return 'Задаток собран'
  return 'Сбор средств'
})

const fundPct = computed(() => {
  const target = fundCap.value
  if (target <= 0) return 0
  return Math.max(0, Math.min(100, Math.round((100 * progressAmount.value) / target)))
})

const remaining = computed(() => remainingToFund(props.lot))

const fundBarClass = computed(() => {
  const pct = fundPct.value
  if (pct >= 100) return 'is-full'
  if (pct >= 70) return 'is-high'
  if (pct >= 35) return 'is-mid'
  return 'is-low'
})

function formatDate(v) {
  if (!v) return '—'
  if (/^\d{4}-\d{2}-\d{2}/.test(v)) {
    const [y, m, d] = v.slice(0, 10).split('-')
    return `${d}.${m}.${y}`
  }
  return new Date(v).toLocaleDateString('ru-RU')
}
</script>
