<template>
  <section v-if="c">
    <p><RouterLink to="/organizer">← К лотам</RouterLink></p>
    <div class="lot-hero">
      <h1>{{ c.object_name }}</h1>
      <p class="meta">
        № {{ c.lot_number }} · {{ c.lot_type_label || lotTypeLabel(c.lot_type) }} · {{ c.location }} ·
        <span class="badge" :class="c.status === 'rejected' ? 'warn' : ''">{{ STATUS_LABELS[c.status] }}</span>
      </p>
      <p class="meta" v-if="!editing"><a :href="c.auction_url" target="_blank" rel="noopener">Ссылка на торги</a></p>
    </div>

    <div class="panel" style="margin:1rem 0;border-color:#e8b4ae;background:#fdecea" v-if="c.status === 'rejected' && !editing">
      <h2 style="margin:0 0 0.35rem">Отклонено клубом</h2>
      <p style="margin:0">{{ c.rejection_note || 'Причина не указана' }}</p>
      <p class="muted" style="margin:0.5rem 0 0">Исправьте условия и снова отправьте на валидацию — или уберите лот в архив, если править нечего.</p>
    </div>

    <div class="panel" style="margin:1rem 0;border-color:#e1c56a;background:var(--accent-soft)" v-if="c.status === 'auction_lost' && !editing">
      <h2 style="margin:0 0 0.35rem">Торги проиграны — верните вложенные ДС</h2>
      <p style="margin:0">
        Подтверждённые вклады нужно вернуть инвесторам. Отметьте возврат после перевода — инвестор затем подтвердит получение.
      </p>
      <p class="meta" style="margin:0.5rem 0 0" v-if="refundPendingCount > 0">
        Осталось вернуть: <strong>{{ refundPendingCount }}</strong>
        на сумму <strong>{{ formatMoney(refundPendingAmount) }}</strong>
      </p>
      <p class="meta" style="margin:0.5rem 0 0;color:var(--ok)" v-else-if="hasRefunds">
        Все возвраты отмечены как отправленные или завершены.
      </p>
    </div>

    <div class="panel" style="margin:1rem 0" v-if="c.status === 'withdrawn' && !editing">
      <h2 style="margin:0 0 0.35rem">Лот в архиве</h2>
      <p class="muted" style="margin:0" v-if="c.rejection_note">Причина отклонения клубом: {{ c.rejection_note }}</p>
      <p class="muted" style="margin:0.35rem 0 0">Организатор снял лот без повторной подачи.</p>
    </div>

    <div class="panel" style="margin:1.25rem 0" v-if="editing">
      <h2>Редактирование лота</h2>
      <p class="muted">{{ c.status === 'rejected' ? 'Учтите замечания клуба, затем отправьте лот снова.' : 'Можно менять условия до отправки на валидацию клуба.' }}</p>
      <p v-if="c.status === 'rejected' && c.rejection_note" class="error" style="margin:0.5rem 0 1rem">{{ c.rejection_note }}</p>
      <form @submit.prevent="saveEdit">
        <label>Тип лота
          <select v-model="edit.lot_type" required>
            <option v-for="t in LOT_TYPES" :key="t.value" :value="t.value">{{ t.label }}</option>
          </select>
        </label>
        <label>Название
          <input v-model="edit.object_name" required :placeholder="editObjectNamePlaceholder" />
        </label>
        <label>Локация<input v-model="edit.location" required placeholder="Город, район" /></label>
        <label>Ссылка на торги<input v-model="edit.auction_url" type="url" required /></label>
        <label>Анализ лота
          <textarea
            v-model="edit.analysis_note"
            rows="6"
            required
            placeholder="Свободное описание: ликвидность, риски, потенциал, выводы по объекту…"
          ></textarea>
        </label>
        <label>Цена покупки (₽)<input v-model.number="edit.purchase_price" type="number" min="1" required /></label>
        <label>Ожидаемая цена продажи (₽)<input v-model.number="edit.expected_sale_price" type="number" min="1" required /></label>
        <label>Цена подготовки (₽)<input v-model.number="edit.preparation_cost" type="number" min="0" required /></label>
        <label>Минимальная сумма заявки (₽)
          <input v-model.number="edit.min_contribution" type="number" min="1" :max="editFundingTarget || undefined" required />
        </label>
        <label>Задаток (%)
          <input v-model.number="editDepositPercent" type="number" min="10" max="100" step="0.1" required />
        </label>
        <p class="muted">Инвестор заявляет полную сумму, на этапе задатка переводит только эту долю.</p>
        <label>Окончание сбора задатка
          <input v-model="edit.funding_ends_at" type="date" required :min="minSaleDate" :max="edit.auction_at || edit.expected_sale_at || undefined" />
        </label>
        <label>Дата торгов
          <input v-model="edit.auction_at" type="date" required :min="edit.funding_ends_at || minSaleDate" :max="edit.expected_sale_at || undefined" />
        </label>
        <label>Предполагаемый срок продажи
          <input v-model="edit.expected_sale_at" type="date" required :min="edit.auction_at || minSaleDate" />
        </label>
        <p class="muted" v-if="editExpectedDays > 0">
          Ожидаемый срок: {{ editExpectedDays }} дн.
        </p>
        <label>Налог
          <select v-model="edit.tax_mode" required>
            <option v-for="m in TAX_MODES" :key="m.value" :value="m.value">
              {{ m.label }} — {{ m.hint }}
            </option>
          </select>
        </label>
        <p class="muted">{{ TAX_MODES.find(m => m.value === edit.tax_mode)?.hint }}</p>
        <label>Доля инвесторов (%)<input v-model.number="editInvestorPercent" type="number" min="0" max="100" step="0.1" required /></label>
        <label>Доля организатора (%)<input v-model.number="editOrganizerPercent" type="number" min="0" max="100" step="0.1" required /></label>
        <p class="muted">
          Цель сбора → {{ editFundingTarget.toLocaleString('ru-RU') }} ₽.
          Split: инвесторы + организатор + клуб 10% = 100% (например 70-20-10 или 60-30-10).
        </p>
        <p v-if="editShareHint" class="meta" :class="editShareOk ? '' : 'error'">{{ editShareHint }}</p>

        <h2 style="margin:1.25rem 0 0.5rem;font-size:1.05rem">Счёт для сбора средств</h2>
        <BankAccountPicker v-model="edit.payment_account_id" />

        <p v-if="error" class="error">{{ error }}</p>
        <div class="form-actions">
          <button class="btn" type="submit" :disabled="saving">Сохранить</button>
          <button class="btn secondary" type="button" @click="cancelEdit">Отмена</button>
        </div>
      </form>
    </div>

    <div class="grid two" style="margin:1.25rem 0" v-else>
      <LotTermsCard :lot="c" />
      <div class="panel">
        <div class="panel-head"><h2>Действия</h2></div>
        <p v-if="error" class="error">{{ error }}</p>
        <div class="form-actions" style="flex-direction:column;align-items:stretch">
          <template v-if="c.status==='object_found' || c.status==='rejected'">
            <button class="btn secondary" @click="startEdit">{{ c.status === 'rejected' ? 'Исправить' : 'Редактировать' }}</button>
            <button class="btn" @click="submitReview" :disabled="!docsReady">
              {{ c.status === 'rejected' ? 'Отправить снова на проверку' : 'Отправить на проверку клуба' }}
            </button>
            <p v-if="!docsReady" class="muted">Сначала загрузите все обязательные документы ниже.</p>
            <button
              v-if="c.status === 'rejected'"
              class="btn danger"
              type="button"
              @click="withdrawLot"
            >Убрать в архив</button>
          </template>
          <template v-if="c.status==='funding'">
            <p class="muted" style="margin:0">Идёт сбор задатка. Подтверждайте поступления инвесторов ниже.</p>
          </template>
          <template v-if="c.status==='deposit_collected'">
            <label>Фактическая цена покупки (₽)
              <input v-model.number="actualPurchase" type="number" min="1" required />
            </label>
            <p class="muted">После победы откроется сбор остатка. Цена покупки нужна для налога и прибыли.</p>
            <button class="btn" @click="auctionWon">Торги выиграны</button>
            <button class="btn danger" @click="auctionLost">Торги проиграны</button>
          </template>
          <template v-if="c.status==='remaining_funding'">
            <p class="muted" style="margin:0">Идёт сбор остатка. Подтверждайте поступления инвесторов ниже.</p>
          </template>
          <template v-if="c.status==='money_collected' || c.status==='object_purchased'">
            <label>Фактическая сумма подготовки / ремонта (₽)
              <input v-model.number="actualPrep" type="number" min="0" required />
            </label>
            <p class="muted">Фактические расходы нужны для расчёта налога и прибыли.</p>
            <button class="btn" @click="markPrepared">Завершить подготовку</button>
          </template>
          <template v-if="c.status==='object_prepared'">
            <label>Фактическая сумма продажи (₽)
              <input v-model.number="actualSale" type="number" min="1" required />
            </label>
            <p class="muted">Сумма используется для расчёта налога и прибыли.</p>
            <button class="btn" @click="markSold">Зафиксировать продажу</button>
          </template>
          <p
            v-if="!['object_found','rejected','funding','deposit_collected','remaining_funding','money_collected','object_purchased','object_prepared'].includes(c.status)"
            class="muted"
            style="margin:0"
          >На этом этапе действий нет — лот в статусе «{{ STATUS_LABELS[c.status] }}».</p>
        </div>
      </div>
    </div>

    <div class="panel" style="margin:0 0 1rem" v-if="!editing && c.analysis_note">
      <div class="panel-head"><h2>Анализ лота</h2></div>
      <p class="analysis-text">{{ c.analysis_note }}</p>
    </div>

    <template v-if="!editing">
      <div class="panel" style="margin-bottom:1rem" v-if="canEditDocs || c">
        <h2>Документы для проверки клубом</h2>
        <LotDocumentsPanel
          v-if="c"
          :key="`${c.id}-${c.lot_type}`"
          :coinvest-id="c.id"
          :editable="canEditDocs"
          @update:ready="docsReady = $event"
        />
      </div>

      <div class="panel" style="margin-bottom:1rem">
        <h2>Заявки на вклад</h2>
        <div v-for="x in contributions" :key="x.id" style="display:flex;justify-content:space-between;gap:1rem;padding:0.75rem 0;border-bottom:1px solid var(--line);flex-wrap:wrap">
          <div>
            <div v-if="x.investor">
              <strong>{{ x.investor.name }}</strong>
              <span class="badge" style="margin-left:0.5rem">{{ CONTRIB_LABELS[x.status] }}</span>
              <div class="meta">
                {{ x.investor.email }}
                <span v-if="x.investor.phone"> · {{ x.investor.phone }}</span>
                <span v-if="x.investor.telegram">
                  · <a :href="telegramHref(x.investor.telegram)" target="_blank" rel="noopener">{{ telegramLabel(x.investor.telegram) }}</a>
                </span>
              </div>
            </div>
            <div v-else>
              <span class="badge">{{ CONTRIB_LABELS[x.status] }}</span>
              <div class="meta">Инвестор {{ x.investor_id.slice(0, 8) }}…</div>
            </div>
            <p class="meta" style="margin:0.35rem 0 0">
              <strong>Заявка {{ formatMoney(x.amount) }}</strong>
              <span class="muted">
                · задаток {{ formatMoney(x.deposit_amount) }}
                <template v-if="x.remainder_due > 0 && !x.remainder_paid"> · остаток {{ formatMoney(x.remainder_due) }}</template>
                <template v-else-if="x.remainder_paid && x.remainder_due > 0"> · остаток оплачен</template>
              </span>
            </p>
          </div>
          <div class="form-actions">
            <button v-if="x.status==='pending'" class="btn" @click="confirmContrib(x.id)">Подтвердить задаток</button>
            <button v-if="x.status==='pending'" class="btn secondary" @click="rejectContrib(x.id)">Отклонить</button>
            <button
              v-if="c.status==='remaining_funding' && x.status==='confirmed' && !x.remainder_paid && x.remainder_due > 0"
              class="btn"
              @click="confirmRemainder(x.id)"
            >Подтвердить остаток</button>
            <button v-if="x.status==='refund_pending'" class="btn" @click="markRefundSent(x.id)">
              Отметить возврат отправленным
            </button>
            <span v-if="x.status==='awaiting_refund_receipt'" class="muted">Ожидает подтверждения получения инвестором</span>
            <span v-if="x.status==='refunded'" class="muted" style="color:var(--ok)">Возврат завершён</span>
          </div>
        </div>
        <p v-if="!contributions.length" class="muted">Заявок пока нет.</p>
      </div>

      <div class="panel" style="margin-bottom:1rem" v-if="payouts.length">
        <h2>Выплаты</h2>
        <div v-for="p in payouts" :key="p.id" style="display:flex;justify-content:space-between;gap:1rem;padding:0.75rem 0;border-bottom:1px solid var(--line);flex-wrap:wrap">
          <div>
            <div v-if="p.user">
              <strong>{{ p.user.name }}</strong>
              <span class="badge" style="margin-left:0.5rem">{{ PAYOUT_ROLE_LABELS[p.role] || p.role }}</span>
              <span class="badge" style="margin-left:0.35rem">{{ PAYOUT_LABELS[p.status] || p.status }}</span>
              <div class="meta">
                {{ p.user.email }}
                <span v-if="p.user.phone"> · {{ p.user.phone }}</span>
                <span v-if="p.user.telegram">
                  · <a :href="telegramHref(p.user.telegram)" target="_blank" rel="noopener">{{ telegramLabel(p.user.telegram) }}</a>
                </span>
              </div>
            </div>
            <div v-else>
              <span class="badge">{{ PAYOUT_ROLE_LABELS[p.role] || p.role }}</span>
              <span class="badge" style="margin-left:0.35rem">{{ PAYOUT_LABELS[p.status] || p.status }}</span>
              <div class="meta">Получатель {{ p.user_id.slice(0, 8) }}…</div>
            </div>
            <p class="meta" style="margin:0.35rem 0 0">
              <strong>{{ formatMoney(p.total) }}</strong>
              <span class="muted"> (тело {{ formatMoney(p.principal) }} + прибыль {{ formatMoney(p.profit_share) }})</span>
            </p>
          </div>
          <div class="form-actions">
            <button v-if="p.status==='pending'" class="btn" @click="confirmPayout(p.id)">
              {{ p.role === 'organizer' ? 'Подтвердить свою выплату' : 'Отметить перевод отправленным' }}
            </button>
            <span v-if="p.status==='awaiting_receipt'" class="muted">
              {{ p.role === 'club' ? 'Ожидает подтверждения получения клубом' : 'Ожидает подтверждения получения инвестором' }}
            </span>
          </div>
        </div>
      </div>

      <div class="panel">
        <h2>Трек</h2>
        <ul class="timeline">
          <li v-for="(t, i) in timeline" :key="i">
            <strong>{{ STATUS_LABELS[t.status] || t.status }}</strong>
            <div class="meta">{{ t.note }} · {{ new Date(t.created_at).toLocaleString('ru-RU') }}</div>
          </li>
        </ul>
      </div>
    </template>
  </section>
</template>

<script setup>
import { computed, onMounted, reactive, ref } from 'vue'
import { useRoute, RouterLink } from 'vue-router'
import { useAuthStore } from '../../stores/auth'
import { STATUS_LABELS, CONTRIB_LABELS, PAYOUT_LABELS, PAYOUT_ROLE_LABELS, formatMoney, TAX_MODES, LOT_TYPES, taxModeLabel, lotTypeLabel, CLUB_SHARE_BPS } from '../../api'
import { telegramHref, telegramLabel } from '../../telegram'
import BankAccountPicker from '../../components/BankAccountPicker.vue'
import LotDocumentsPanel from '../../components/LotDocumentsPanel.vue'
import LotTermsCard from '../../components/LotTermsCard.vue'

const auth = useAuthStore()
const route = useRoute()
const c = ref(null)
const contributions = ref([])
const payouts = ref([])
const timeline = ref([])
const error = ref('')
const actualPurchase = ref(0)
const actualPrep = ref(0)
const actualSale = ref(0)

const editing = ref(false)
const saving = ref(false)
const editInvestorPercent = ref(70)
const editOrganizerPercent = ref(20)
const editDepositPercent = ref(10)
const docsReady = ref(true)

const canEditDocs = computed(() => c.value && (c.value.status === 'object_found' || c.value.status === 'rejected'))

const refundPendingCount = computed(() =>
  contributions.value.filter((x) => x.status === 'refund_pending').length,
)
const refundPendingAmount = computed(() =>
  contributions.value
    .filter((x) => x.status === 'refund_pending')
    .reduce((sum, x) => sum + (Number(x.amount) || 0), 0),
)
const hasRefunds = computed(() =>
  contributions.value.some((x) =>
    ['refund_pending', 'awaiting_refund_receipt', 'refunded'].includes(x.status),
  ),
)

const edit = reactive({
  lot_type: 'apartment',
  location: '',
  object_name: '',
  auction_url: '',
  analysis_note: '',
  purchase_price: 0,
  expected_sale_price: 0,
  preparation_cost: 0,
  min_contribution: 100000,
  funding_ends_at: '',
  auction_at: '',
  expected_sale_at: '',
  tax_mode: 'dr_13',
  payment_account_id: '',
})

function addDays(d, n) {
  const x = new Date(d)
  x.setDate(x.getDate() + n)
  return x.toISOString().slice(0, 10)
}

const minSaleDate = addDays(new Date(), 1)

const editFundingTarget = computed(() =>
  Number(edit.purchase_price || 0) + Number(edit.preparation_cost || 0),
)

const editObjectNamePlaceholder = computed(() => {
  switch (edit.lot_type) {
    case 'car': return 'Toyota Camry, 2018, белый'
    case 'premises': return 'Торговое, 85 м², пр. Мира, 3'
    case 'garage': return 'ГСК Рассвет, бокс 17'
    default: return '2-комн., ул. Ленина, 12'
  }
})

const editExpectedDays = computed(() => {
  if (!edit.expected_sale_at) return 0
  const start = new Date()
  start.setHours(0, 0, 0, 0)
  const sale = new Date(edit.expected_sale_at + 'T00:00:00')
  const days = Math.round((sale - start) / 86400000)
  return days > 0 ? days : 0
})

function toBps(percent) {
  return Math.round(Number(percent) * 100)
}

function fromBps(bps) {
  return Math.round((Number(bps) || 0) / 10) / 10
}

const editShareOk = computed(() => toBps(editInvestorPercent.value) + toBps(editOrganizerPercent.value) + CLUB_SHARE_BPS === 10000)
const editShareHint = computed(() => {
  const sum = (Number(editInvestorPercent.value) || 0) + (Number(editOrganizerPercent.value) || 0) + 10
  if (Math.abs(sum - 100) < 0.05) return 'Инв. + орг. + клуб 10% = 100%'
  return `Инв. + орг. + клуб 10% = ${sum.toFixed(1)}% (нужно ровно 100%)`
})

function saleDateInput(iso) {
  if (!iso) return ''
  return iso.length >= 10 ? iso.slice(0, 10) : iso
}

function startEdit() {
  error.value = ''
  edit.lot_type = c.value.lot_type || 'apartment'
  edit.location = c.value.location
  edit.object_name = c.value.object_name
  edit.auction_url = c.value.auction_url
  edit.analysis_note = c.value.analysis_note || ''
  edit.purchase_price = c.value.purchase_price
  edit.expected_sale_price = c.value.expected_sale_price
  edit.preparation_cost = c.value.preparation_cost
  edit.min_contribution = c.value.min_contribution || 100000
  edit.funding_ends_at = saleDateInput(c.value.funding_ends_at)
  edit.auction_at = saleDateInput(c.value.auction_at)
  edit.expected_sale_at = saleDateInput(c.value.expected_sale_at)
  edit.tax_mode = c.value.tax_mode || 'dr_13'
  edit.payment_account_id = c.value.payment_account_id || ''
  editInvestorPercent.value = fromBps(c.value.investor_share_bps)
  editOrganizerPercent.value = fromBps(c.value.organizer_share_bps)
  editDepositPercent.value = fromBps(c.value.deposit_share_bps || 1000)
  editing.value = true
}

function cancelEdit() {
  editing.value = false
  error.value = ''
}

function validateEdit() {
  if (!edit.location.trim()) return 'Укажите локацию объекта'
  if (!edit.object_name.trim()) return 'Укажите название'
  if (!edit.auction_url.trim()) return 'Укажите ссылку на лот на торгах'
  if (!edit.analysis_note.trim()) return 'Укажите результат анализа по лоту'
  if (!(edit.purchase_price > 0)) return 'Цена покупки должна быть больше 0'
  if (!(edit.expected_sale_price > 0)) return 'Ожидаемая цена продажи должна быть больше 0'
  if (edit.preparation_cost < 0 || Number.isNaN(edit.preparation_cost)) {
    return 'Стоимость подготовки не может быть отрицательной'
  }
  if (!(edit.min_contribution > 0)) return 'Минимальная сумма заявки должна быть больше 0'
  if (edit.min_contribution > editFundingTarget.value) {
    return 'Минимальная сумма заявки не может быть больше цели сбора'
  }
  if (!(editDepositPercent.value >= 10 && editDepositPercent.value <= 100)) {
    return 'Задаток должен быть от 10% до 100%'
  }
  if (!edit.funding_ends_at) return 'Укажите дату окончания сбора средств'
  if (!edit.auction_at) return 'Укажите дату торгов'
  if (!edit.expected_sale_at || editExpectedDays.value <= 0) {
    return 'Предполагаемый срок продажи должен быть позже сегодняшней даты'
  }
  if (edit.funding_ends_at > edit.auction_at) {
    return 'Дата окончания сбора не может быть позже даты торгов'
  }
  if (edit.auction_at > edit.expected_sale_at) {
    return 'Дата торгов не может быть позже срока продажи'
  }
  if (!TAX_MODES.some((m) => m.value === edit.tax_mode)) return 'Выберите режим налога'
  if (!editShareOk.value) return 'Сумма долей инвесторов, организатора и клуба (10%) должна быть ровно 100%'
  if (!edit.payment_account_id) return 'Выберите или создайте счёт для сбора средств'
  return ''
}

async function saveEdit() {
  error.value = validateEdit()
  if (error.value) return
  saving.value = true
  try {
    c.value = await auth.authApi(`/coinvests/${c.value.id}`, {
      method: 'PUT',
      body: {
        lot_type: edit.lot_type,
        location: edit.location.trim(),
        object_name: edit.object_name.trim(),
        auction_url: edit.auction_url.trim(),
        analysis_note: edit.analysis_note.trim(),
        purchase_price: edit.purchase_price,
        expected_sale_price: edit.expected_sale_price,
        preparation_cost: edit.preparation_cost,
        min_contribution: edit.min_contribution,
        expected_sale_at: edit.expected_sale_at,
        funding_ends_at: edit.funding_ends_at,
        auction_at: edit.auction_at,
        payment_account_id: edit.payment_account_id,
        tax_mode: edit.tax_mode,
        investor_share_bps: toBps(editInvestorPercent.value),
        organizer_share_bps: toBps(editOrganizerPercent.value),
        deposit_share_bps: toBps(editDepositPercent.value),
      },
    })
    editing.value = false
    await load()
  } catch (e) {
    error.value = e.message || 'Не удалось сохранить'
  } finally {
    saving.value = false
  }
}

async function load() {
  const id = route.params.id
  c.value = await auth.authApi(`/coinvests/${id}`)
  contributions.value = await auth.authApi(`/coinvests/${id}/contributions`)
  timeline.value = await auth.authApi(`/coinvests/${id}/timeline`)
  try {
    payouts.value = await auth.authApi(`/coinvests/${id}/payouts`)
  } catch {
    payouts.value = []
  }
  actualPurchase.value = c.value.purchase_price
  actualPrep.value = c.value.preparation_cost
  actualSale.value = c.value.expected_sale_price
}

onMounted(async () => {
  try { await load() } catch (e) { error.value = e.message }
})

async function submitReview() {
  try { c.value = await auth.authApi(`/coinvests/${c.value.id}/submit`, { method: 'POST' }); await load() }
  catch (e) { error.value = e.message }
}
async function withdrawLot() {
  if (!confirm('Убрать лот в архив? Повторно отправить его на валидацию будет нельзя.')) return
  error.value = ''
  try {
    c.value = await auth.authApi(`/coinvests/${c.value.id}/withdraw`, { method: 'POST' })
    await load()
  } catch (e) {
    error.value = e.message
  }
}
async function auctionWon() {
  if (!(actualPurchase.value > 0)) {
    error.value = 'Укажите фактическую цену покупки'
    return
  }
  try {
    c.value = await auth.authApi(`/coinvests/${c.value.id}/auction-won`, {
      method: 'POST', body: { actual_purchase_price: actualPurchase.value },
    })
    await load()
  } catch (e) { error.value = e.message }
}
async function auctionLost() {
  try { c.value = await auth.authApi(`/coinvests/${c.value.id}/auction-lost`, { method: 'POST' }); await load() }
  catch (e) { error.value = e.message }
}
async function markPrepared() {
  if (actualPrep.value == null || actualPrep.value < 0 || Number.isNaN(actualPrep.value)) {
    error.value = 'Укажите фактическую сумму подготовки'
    return
  }
  try {
    c.value = await auth.authApi(`/coinvests/${c.value.id}/prepared`, {
      method: 'POST', body: { actual_preparation_cost: actualPrep.value },
    })
    await load()
  } catch (e) { error.value = e.message }
}
async function markSold() {
  if (!(actualSale.value > 0)) {
    error.value = 'Укажите фактическую сумму продажи'
    return
  }
  try {
    c.value = await auth.authApi(`/coinvests/${c.value.id}/sold`, {
      method: 'POST', body: { actual_sale_price: actualSale.value },
    })
    await load()
  } catch (e) { error.value = e.message }
}
async function confirmContrib(id) {
  try { await auth.authApi(`/contributions/${id}/confirm`, { method: 'POST' }); await load() }
  catch (e) { error.value = e.message }
}
async function confirmRemainder(id) {
  try { await auth.authApi(`/contributions/${id}/remainder`, { method: 'POST' }); await load() }
  catch (e) { error.value = e.message }
}
async function rejectContrib(id) {
  try { await auth.authApi(`/contributions/${id}/reject`, { method: 'POST' }); await load() }
  catch (e) { error.value = e.message }
}
async function markRefundSent(id) {
  try { await auth.authApi(`/contributions/${id}/refund-sent`, { method: 'POST' }); await load() }
  catch (e) { error.value = e.message }
}
async function confirmPayout(id) {
  try { await auth.authApi(`/payouts/${id}/confirm`, { method: 'POST' }); await load() }
  catch (e) { error.value = e.message }
}
</script>
