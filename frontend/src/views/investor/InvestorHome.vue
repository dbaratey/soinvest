<template>
  <section>
    <h1>Доступные соинвестирования</h1>
    <p class="muted">Лоты со сбором задатка и сбором остатка после торгов.</p>
    <p v-if="error" class="error">{{ error }}</p>

    <div class="panel table-wrap" v-if="items.length">
      <table class="data-table">
        <thead>
          <tr>
            <th>№ лота</th>
            <th>Организатор</th>
            <th>Доходность</th>
            <th>Покупка</th>
            <th>Собрано</th>
            <th>Сбор задатка до</th>
            <th>Торги</th>
            <th>Продажа</th>
            <th></th>
          </tr>
        </thead>
        <tbody>
          <tr
            v-for="c in items"
            :key="c.id"
            class="catalog-row"
            :class="deadlineRowClass(c.status === 'remaining_funding' ? c.expected_sale_at : c.funding_ends_at)"
          >
            <td>
              <RouterLink :to="`/investor/coinvest/${c.id}`"><strong>{{ c.lot_number || shortId(c.id) }}</strong></RouterLink>
              <div class="meta">{{ c.object_name }}</div>
              <div class="meta"><span class="badge">{{ STATUS_LABELS[c.status] || c.status }}</span></div>
            </td>
            <td>
              <div>{{ c.organizer?.name || '—' }}</div>
            </td>
            <td>
              <strong :class="yieldClass(c.expected_annual_yield_pct)">
                {{ formatYield(c.expected_annual_yield_pct) }} год.
              </strong>
              <div class="meta yield-calc">{{ yieldCalc(c) }}</div>
            </td>
            <td>{{ formatMoney(c.purchase_price) }}</td>
            <td class="fund-cell">
              <div class="fund-amounts">
                <strong>{{ formatMoney(fundProgressAmount(c)) }}</strong>
                <span class="meta">из {{ formatMoney(fundProgressTarget(c)) }}</span>
              </div>
              <div
                class="fund-bar"
                role="progressbar"
                :aria-valuenow="fundPct(c)"
                aria-valuemin="0"
                aria-valuemax="100"
                :aria-label="`Собрано ${fundPct(c)}%`"
              >
                <span class="fund-bar-fill" :style="{ width: fundPct(c) + '%' }" :class="fundBarClass(c)" />
              </div>
              <div class="fund-meta">
                <span>{{ fundPct(c) }}%</span>
                <span class="meta">мин. {{ formatMoney(c.min_contribution) }}</span>
              </div>
              <div class="meta" style="margin-top:0.35rem">
                Осталось <strong>{{ formatMoney(remainingToFund(c)) }}</strong>
              </div>
              <div class="meta" v-if="c.status === 'funding'">
                Задаток {{ formatPctBps(c.deposit_share_bps || 1000) }}
              </div>
            </td>
            <td>
              <div>{{ formatDate(c.funding_ends_at) }}</div>
              <span
                v-if="c.status === 'funding' && deadlineLabel(c.funding_ends_at)"
                class="badge"
                :class="deadlineBadgeClass(c.funding_ends_at)"
              >{{ deadlineLabel(c.funding_ends_at) }}</span>
            </td>
            <td>{{ formatDate(c.auction_at) }}</td>
            <td>
              {{ formatDate(c.expected_sale_at) }}
              <div class="meta">{{ c.expected_days }} дн.</div>
            </td>
            <td>
              <RouterLink class="btn secondary" :to="`/investor/coinvest/${c.id}`">Открыть</RouterLink>
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <p v-if="!loading && !items.length" class="muted">Пока нет доступных лотов.</p>
  </section>
</template>

<script setup>
import { onMounted, ref } from 'vue'
import { RouterLink } from 'vue-router'
import { useAuthStore } from '../../stores/auth'
import { STATUS_LABELS, formatMoney, formatPctBps, fundProgressAmount, fundProgressTarget, profitAfterTax, remainingToFund, splitProfit } from '../../api'

const auth = useAuthStore()
const items = ref([])
const loading = ref(true)
const error = ref('')

function shortId(id) {
  return id ? id.slice(0, 8).toUpperCase() : '—'
}

function formatDate(iso) {
  if (!iso) return '—'
  const d = new Date(iso.length === 10 ? iso + 'T00:00:00' : iso)
  return d.toLocaleDateString('ru-RU')
}

function formatYield(v) {
  const n = Number(v)
  if (!Number.isFinite(n)) return '—'
  const sign = n > 0 ? '+' : ''
  return `${sign}${n.toFixed(1)}%`
}

function formatCompact(n) {
  const v = Number(n) || 0
  const abs = Math.abs(v)
  const sign = v < 0 ? '−' : ''
  if (abs >= 1_000_000) return `${sign}${(abs / 1_000_000).toFixed(abs >= 10_000_000 ? 0 : 1)} млн`
  if (abs >= 1_000) return `${sign}${Math.round(abs / 1_000)} тыс`
  return `${sign}${abs.toLocaleString('ru-RU')}`
}

/** Краткий расчёт: (доля прибыли инв. / цель) × 365 / дни */
function yieldCalc(c) {
  const days = Number(c.expected_days) || 0
  const target = Number(c.funding_target) || 0
  if (days <= 0 || target <= 0) return '—'
  const sale = Number(c.expected_sale_price) || 0
  const purchase = Number(c.purchase_price) || 0
  const prep = Number(c.preparation_cost) || 0
  const net = profitAfterTax(c.tax_mode, sale, purchase, prep)
  const { investorPool } = splitProfit(net, c.investor_share_bps)
  return `(${formatCompact(investorPool)} / ${formatCompact(target)}) × 365/${days}`
}

function yieldClass(v) {
  const n = Number(v) || 0
  if (n > 0) return 'dev-pos'
  if (n < 0) return 'dev-neg'
  return ''
}

function fundPct(c) {
  const target = fundProgressTarget(c)
  if (target <= 0) return 0
  const pct = Math.round((100 * fundProgressAmount(c)) / target)
  return Math.max(0, Math.min(100, pct))
}

function fundBarClass(c) {
  const pct = fundPct(c)
  if (pct >= 100) return 'is-full'
  if (pct >= 70) return 'is-high'
  if (pct >= 35) return 'is-mid'
  return 'is-low'
}

function daysUntil(iso) {
  if (!iso) return null
  const end = new Date(iso.length === 10 ? iso + 'T00:00:00' : iso)
  end.setHours(0, 0, 0, 0)
  const today = new Date()
  today.setHours(0, 0, 0, 0)
  return Math.round((end - today) / 86400000)
}

function deadlineRowClass(iso) {
  const d = daysUntil(iso)
  if (d == null) return ''
  if (d <= 3) return 'deadline-urgent'
  if (d <= 7) return 'deadline-soon'
  return ''
}

function deadlineBadgeClass(iso) {
  const d = daysUntil(iso)
  if (d == null) return ''
  if (d <= 3) return 'danger'
  if (d <= 7) return 'warn'
  return ''
}

function deadlineLabel(iso) {
  const d = daysUntil(iso)
  if (d == null || d > 7) return ''
  if (d < 0) return 'сбор закрыт'
  if (d === 0) return 'последний день'
  if (d === 1) return 'остался 1 день'
  if (d >= 2 && d <= 4) return `осталось ${d} дня`
  return `осталось ${d} дней`
}

onMounted(async () => {
  try {
    items.value = await auth.authApi('/coinvests')
  } catch (e) {
    error.value = e.message
  } finally {
    loading.value = false
  }
})
</script>
