<template>
  <section v-if="c">
    <p><RouterLink to="/investor">← Каталог</RouterLink></p>
    <div class="lot-hero">
      <h1>{{ c.object_name }}</h1>
      <p class="meta">
        № {{ c.lot_number }} · {{ c.location }} · <span class="badge">{{ STATUS_LABELS[c.status] }}</span>
      </p>
    </div>

    <div class="panel" style="margin:1rem 0" v-if="c.organizer">
      <div class="panel-head"><h2>Организатор</h2></div>
      <p><strong>{{ c.organizer.name }}</strong></p>
      <p class="meta" v-if="c.organizer.phone">Тел.: <a :href="`tel:${c.organizer.phone}`">{{ c.organizer.phone }}</a></p>
      <p class="meta" v-if="c.organizer.telegram">
        Telegram:
        <a :href="telegramHref(c.organizer.telegram)" target="_blank" rel="noopener">{{ telegramLabel(c.organizer.telegram) }}</a>
      </p>
      <p class="meta" v-if="c.organizer.company_name">Компания: {{ c.organizer.company_name }}</p>
      <p class="meta" v-if="c.organizer.about">{{ c.organizer.about }}</p>
    </div>

    <div class="panel" style="margin:1rem 0" v-if="c.analysis_note">
      <div class="panel-head"><h2>Анализ лота</h2></div>
      <p class="analysis-text">{{ c.analysis_note }}</p>
    </div>

    <div class="grid two" style="margin:1.25rem 0">
      <LotTermsCard :lot="c" title="Лот" :show-account="false" :yield-hint="yieldCalc(c)" />
      <div class="panel" v-if="isOpenForApplications(c)">
        <div class="panel-head"><h2>Заявка на вклад</h2></div>
        <p class="muted">
          Заявка — на полную сумму. Сейчас к переводу только задаток
          {{ formatPctBps(c.deposit_share_bps || 1000) }}, остаток — после победы на торгах.
        </p>
        <div class="kpi" style="margin-bottom:1rem">
          <span class="kpi-label">Осталось набрать заявками</span>
          <span class="kpi-value kpi-sm">{{ formatMoney(remaining) }}</span>
          <span class="kpi-hint" v-if="pendingReserved > 0">
            из них в ожидании подтверждения: {{ formatMoney(pendingReserved) }} ·
            доступно для новой заявки: {{ formatMoney(availableToApply) }}
          </span>
        </div>
        <p class="meta">Минимум: {{ formatMoney(c.min_contribution) }}</p>
        <label>Сумма заявки (₽)
          <input
            v-model.number="amount"
            type="number"
            :min="contribMin"
            :max="availableToApply"
            :disabled="availableToApply <= 0"
          />
        </label>
        <p class="meta" v-if="amount > 0">
          К переводу сейчас (задаток): <strong>{{ formatMoney(dueNowPreview) }}</strong>
          · после торгов: {{ formatMoney(Math.max(0, amount - dueNowPreview)) }}
        </p>
        <p v-if="availableToApply <= 0" class="error">
          На этот лот уже поданы заявки на всю оставшуюся сумму. Новую заявку подать нельзя.
        </p>
        <p v-if="error" class="error">{{ error }}</p>
        <button class="btn" @click="contribute" :disabled="availableToApply <= 0">Подать заявку</button>
        <p v-if="ok" class="meta" style="color:var(--ok)">Заявка создана, статус: ожидает подтверждения</p>
      </div>
      <div class="panel" v-else-if="c.status === 'remaining_funding'">
        <div class="panel-head"><h2>Сбор остатка</h2></div>
        <p class="muted">Новые заявки не принимаются. Переведите остаток по своей заявке — организатор подтвердит поступление.</p>
        <p class="meta" v-if="myRemainderDue > 0">
          К переводу сейчас: <strong>{{ formatMoney(myRemainderDue) }}</strong>
        </p>
      </div>
    </div>

    <div class="panel" style="margin-bottom:1rem" v-if="qrAmount > 0">
      <PaymentTransfer :lot="c" :amount-rub="qrAmount" />
    </div>

    <div class="panel" style="margin-bottom:1rem">
      <h2>Трек соинвестирования</h2>
      <ul class="timeline">
        <li v-for="(t, i) in timeline" :key="i">
          <strong>{{ STATUS_LABELS[t.status] || t.status }}</strong>
          <div class="meta">{{ t.note }} · {{ new Date(t.created_at).toLocaleString('ru-RU') }}</div>
        </li>
      </ul>
    </div>

    <div class="panel" v-if="myContribs.length">
      <h2>Мои заявки по этому лоту</h2>
      <div v-for="x in myContribs" :key="x.id" style="display:flex;justify-content:space-between;gap:1rem;align-items:center;padding:0.5rem 0;border-bottom:1px solid var(--line)">
        <div class="meta">
          Заявка {{ formatMoney(x.amount) }} — {{ CONTRIB_LABELS[x.status] }}
          <div class="muted">
            задаток {{ formatMoney(x.deposit_amount) }}
            <span v-if="x.remainder_due > 0 && !x.remainder_paid"> · остаток {{ formatMoney(x.remainder_due) }}</span>
            <span v-else-if="x.remainder_paid && x.remainder_due > 0"> · остаток оплачен</span>
          </div>
        </div>
        <button
          v-if="x.status==='awaiting_refund_receipt'"
          class="btn"
          @click="confirmRefund(x.id)"
        >Подтвердить получение возврата</button>
        <span v-if="x.status==='refund_pending'" class="muted">Организатор готовит возврат средств</span>
      </div>
      <p v-if="error" class="error">{{ error }}</p>
    </div>

    <div class="panel" v-if="myPayouts.length" style="margin-top:1rem">
      <h2>Мои выплаты по этому лоту</h2>
      <div v-for="p in myPayouts" :key="p.id" style="display:flex;justify-content:space-between;gap:1rem;align-items:center;padding:0.5rem 0;border-bottom:1px solid var(--line)">
        <div class="meta">
          {{ formatMoney(p.total) }} — {{ PAYOUT_LABELS[p.status] || p.status }}
          <span class="muted"> (тело {{ formatMoney(p.principal) }} + прибыль {{ formatMoney(p.profit_share) }})</span>
        </div>
        <button
          v-if="p.status==='awaiting_receipt'"
          class="btn"
          @click="confirmPayoutReceipt(p.id)"
        >Подтвердить получение</button>
      </div>
    </div>
  </section>
</template>

<script setup>
import { computed, onMounted, ref } from 'vue'
import { useRoute, RouterLink } from 'vue-router'
import { useAuthStore } from '../../stores/auth'
import { STATUS_LABELS, CONTRIB_LABELS, PAYOUT_LABELS, formatMoney, formatPctBps, isOpenForApplications, depositDue, profitAfterTax, remainingToFund, splitProfit } from '../../api'
import { telegramHref, telegramLabel } from '../../telegram'
import PaymentTransfer from '../../components/PaymentTransfer.vue'
import LotTermsCard from '../../components/LotTermsCard.vue'

const auth = useAuthStore()
const route = useRoute()
const c = ref(null)
const timeline = ref([])
const contributions = ref([])
const payouts = ref([])
const amount = ref(100000)
const error = ref('')
const ok = ref(false)

const myContribs = computed(() =>
  contributions.value.filter((x) => x.investor_id === auth.user?.id),
)

const myPendingContribs = computed(() =>
  myContribs.value.filter((x) => x.status === 'pending'),
)

const dueNowPreview = computed(() => depositDue(amount.value, c.value?.deposit_share_bps))

const myRemainderDue = computed(() =>
  myContribs.value
    .filter((x) => x.status === 'confirmed' && !x.remainder_paid)
    .reduce((sum, x) => sum + (Number(x.remainder_due) || 0), 0),
)

const qrAmount = computed(() => {
  if (myPendingContribs.value.length) {
    return Number(myPendingContribs.value[0].deposit_amount) || depositDue(myPendingContribs.value[0].amount, c.value?.deposit_share_bps)
  }
  if (c.value?.status === 'remaining_funding' && myRemainderDue.value > 0) {
    return myRemainderDue.value
  }
  if (isOpenForApplications(c.value)) {
    return dueNowPreview.value
  }
  return 0
})

const myPayouts = computed(() =>
  payouts.value.filter((x) => x.user_id === auth.user?.id),
)

const remaining = computed(() => remainingToFund(c.value))

// The server includes all reservations without exposing other investors' records.
const availableToApply = computed(() => Math.max(0, Number(c.value?.available_to_apply) || 0))

const contribMin = computed(() => {
  if (!c.value) return 1
  const min = Number(c.value.min_contribution) || 1
  const rem = availableToApply.value
  return rem > 0 && rem < min ? rem : min
})

function formatCompact(n) {
  const v = Number(n) || 0
  const abs = Math.abs(v)
  const sign = v < 0 ? '−' : ''
  if (abs >= 1_000_000) return `${sign}${(abs / 1_000_000).toFixed(abs >= 10_000_000 ? 0 : 1)} млн`
  if (abs >= 1_000) return `${sign}${Math.round(abs / 1_000)} тыс`
  return `${sign}${abs.toLocaleString('ru-RU')}`
}

function yieldCalc(c) {
  const days = Number(c.expected_days) || 0
  const target = Number(c.funding_target) || 0
  if (days <= 0 || target <= 0) return '—'
  const sale = Number(c.expected_sale_price) || 0
  const purchase = Number(c.purchase_price) || 0
  const prep = Number(c.preparation_cost) || 0
  const net = profitAfterTax(c.tax_mode, sale, purchase, prep)
  const { investorPool } = splitProfit(net, c.investor_share_bps)
  return `Расчёт: (${formatCompact(investorPool)} / ${formatCompact(target)}) × 365/${days}`
}

async function load() {
  const id = route.params.id
  c.value = await auth.authApi(`/coinvests/${id}`)
  timeline.value = await auth.authApi(`/coinvests/${id}/timeline`)
  contributions.value = await auth.authApi(`/coinvests/${id}/contributions`)
  try {
    payouts.value = await auth.authApi(`/coinvests/${id}/payouts`)
  } catch {
    payouts.value = []
  }
  amount.value = Math.min(
    Math.max(Number(c.value.min_contribution) || 100000, 1),
    Math.max(availableToApply.value || Number(c.value.min_contribution) || 1, 1),
  )
}

onMounted(async () => {
  try { await load() } catch (e) { error.value = e.message }
})

async function confirmPayoutReceipt(id) {
  error.value = ''
  try {
    await auth.authApi(`/payouts/${id}/receipt`, { method: 'POST' })
    await load()
  } catch (e) {
    error.value = e.message
  }
}

async function contribute() {
  error.value = ''
  ok.value = false
  if (!(amount.value > 0)) {
    error.value = 'Укажите сумму заявки'
    return
  }
  if (amount.value < contribMin.value) {
    error.value = `Минимальная сумма заявки: ${formatMoney(contribMin.value)}`
    return
  }
  if (amount.value > availableToApply.value) {
    error.value = `Сумма больше доступного остатка (${formatMoney(availableToApply.value)}), с учётом уже поданных заявок`
    return
  }
  try {
    await auth.authApi(`/coinvests/${c.value.id}/contributions`, {
      method: 'POST', body: { amount: amount.value },
    })
    ok.value = true
    await load()
  } catch (e) {
    error.value = e.offline
      ? 'Нет соединения с интернетом. Проверьте сеть и попробуйте снова.'
      : e.message
  }
}

async function confirmRefund(id) {
  error.value = ''
  try {
    await auth.authApi(`/contributions/${id}/refund`, { method: 'POST' })
    await load()
  } catch (e) {
    error.value = e.message
  }
}
</script>

<style scoped>
.analysis-text {
  white-space: pre-wrap;
  margin: 0;
  line-height: 1.45;
}
</style>
