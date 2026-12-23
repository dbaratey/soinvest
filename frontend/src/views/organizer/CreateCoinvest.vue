<template>
  <section class="panel" style="max-width:640px">
    <h1>Новое соинвестирование-перепродажа</h1>
    <form @submit.prevent="submit">
      <label>Тип лота
        <select v-model="form.lot_type" required>
          <option v-for="t in LOT_TYPES" :key="t.value" :value="t.value">{{ t.label }}</option>
        </select>
      </label>
      <label>Название
        <input v-model="form.object_name" required :placeholder="objectNamePlaceholder" />
      </label>
      <label>Локация<input v-model="form.location" required placeholder="Город, район" /></label>
      <label>Ссылка на торги<input v-model="form.auction_url" type="url" required placeholder="https://…" /></label>
      <label>Анализ лота
        <textarea
          v-model="form.analysis_note"
          rows="6"
          required
          placeholder="Свободное описание: ликвидность, риски, потенциал, выводы по объекту…"
        ></textarea>
      </label>
      <p class="muted">Этот текст увидит клуб при проверке лота.</p>
      <label>Цена покупки (₽)<input v-model.number="form.purchase_price" type="number" min="1" required /></label>
      <label>Ожидаемая цена продажи (₽)<input v-model.number="form.expected_sale_price" type="number" min="1" required /></label>
      <label>Цена подготовки (₽)<input v-model.number="form.preparation_cost" type="number" min="0" required /></label>
      <label>Минимальная сумма заявки (₽)
        <input v-model.number="form.min_contribution" type="number" min="1" :max="fundingTarget || undefined" required />
      </label>
      <label>Задаток (%)
        <input v-model.number="depositPercent" type="number" min="10" max="100" step="0.1" required />
      </label>
      <p class="muted">
        Инвестор заявляет полную сумму, на этапе задатка переводит только эту долю
        (например 150&nbsp;000 → 15&nbsp;000 при 10%).
        С собранным задатком идёте на торги, после победы — остаток по заявкам
        <span v-if="depositAmount > 0"> · всего задатка ≈ {{ depositAmount.toLocaleString('ru-RU') }} ₽</span>.
      </p>
      <label>Окончание сбора задатка
        <input v-model="form.funding_ends_at" type="date" required :min="minSaleDate" :max="form.auction_at || form.expected_sale_at || undefined" />
      </label>
      <label>Дата торгов
        <input v-model="form.auction_at" type="date" required :min="form.funding_ends_at || minSaleDate" :max="form.expected_sale_at || undefined" />
      </label>
      <label>Предполагаемый срок продажи
        <input v-model="form.expected_sale_at" type="date" required :min="form.auction_at || minSaleDate" />
      </label>
      <p class="muted" v-if="computedExpectedDays > 0">
        Ожидаемый срок: {{ computedExpectedDays }} дн. (от сегодня до даты продажи)
      </p>
      <label>Налог
        <select v-model="taxMode" required>
          <option v-for="m in TAX_MODES" :key="m.value" :value="m.value">
            {{ m.label }} — {{ m.hint }}
          </option>
        </select>
      </label>
      <p class="muted">{{ TAX_MODES.find(m => m.value === taxMode)?.hint }}</p>
      <label>Доля инвесторов (%)
        <input v-model.number="investorPercent" type="number" min="0" max="100" step="0.1" required />
      </label>
      <label>Доля организатора (%)
        <input v-model.number="organizerPercent" type="number" min="0" max="100" step="0.1" required />
      </label>
      <p class="muted">
        Цель сбора = покупка + подготовка
        <span v-if="Number.isFinite(form.purchase_price) && Number.isFinite(form.preparation_cost)">
          → {{ fundingTarget.toLocaleString('ru-RU') }} ₽
        </span>
        . Split: инвесторы + организатор + клуб 10% = 100% (например 70-20-10 или 60-30-10).
      </p>
      <p v-if="shareSumHint" class="meta" :class="shareSumOk ? '' : 'error'">{{ shareSumHint }}</p>

      <h2 style="margin:1.25rem 0 0.5rem;font-size:1.05rem">Счёт для сбора средств</h2>
      <p class="muted">Выберите сохранённый счёт или создайте новый. QR для инвесторов строится по стандарту ЦБ РФ.</p>
      <BankAccountPicker v-model="paymentAccountId" />

      <p v-if="error" class="error">{{ error }}</p>
      <div class="form-actions">
        <button class="btn" type="submit" :disabled="loading">Создать</button>
        <RouterLink class="btn secondary" to="/organizer">Отмена</RouterLink>
      </div>
    </form>
  </section>
</template>

<script setup>
import { computed, reactive, ref } from 'vue'
import { useRouter, RouterLink } from 'vue-router'
import { useAuthStore } from '../../stores/auth'
import { LOT_TYPES, TAX_MODES, CLUB_SHARE_BPS } from '../../api'
import BankAccountPicker from '../../components/BankAccountPicker.vue'

const auth = useAuthStore()
const router = useRouter()
const error = ref('')
const loading = ref(false)

const taxMode = ref('dr_13')
const investorPercent = ref(70)
const organizerPercent = ref(20)
const depositPercent = ref(10)
const paymentAccountId = ref('')

function addDays(d, n) {
  const x = new Date(d)
  x.setDate(x.getDate() + n)
  return x.toISOString().slice(0, 10)
}

const today = new Date()
const minSaleDate = addDays(today, 1)

const form = reactive({
  lot_type: 'apartment',
  location: '',
  object_name: '',
  auction_url: '',
  analysis_note: '',
  purchase_price: 5000000,
  expected_sale_price: 6500000,
  preparation_cost: 200000,
  min_contribution: 100000,
  funding_ends_at: addDays(today, 30),
  auction_at: addDays(today, 45),
  expected_sale_at: addDays(today, 90),
})

const fundingTarget = computed(() =>
  Number(form.purchase_price || 0) + Number(form.preparation_cost || 0),
)

const depositAmount = computed(() =>
  Math.floor((fundingTarget.value * toBps(depositPercent.value)) / 10000),
)

const objectNamePlaceholder = computed(() => {
  switch (form.lot_type) {
    case 'car': return 'Toyota Camry, 2018, белый'
    case 'premises': return 'Торговое, 85 м², пр. Мира, 3'
    case 'garage': return 'ГСК Рассвет, бокс 17'
    default: return '2-комн., ул. Ленина, 12'
  }
})

const computedExpectedDays = computed(() => {
  if (!form.expected_sale_at) return 0
  const start = new Date()
  start.setHours(0, 0, 0, 0)
  const sale = new Date(form.expected_sale_at + 'T00:00:00')
  const days = Math.round((sale - start) / 86400000)
  return days > 0 ? days : 0
})

function toBps(percent) {
  return Math.round(Number(percent) * 100)
}

const shareSumBps = computed(() => toBps(investorPercent.value) + toBps(organizerPercent.value) + CLUB_SHARE_BPS)
const shareSumOk = computed(() => shareSumBps.value === 10000)
const shareSumHint = computed(() => {
  const sum = (Number(investorPercent.value) || 0) + (Number(organizerPercent.value) || 0) + 10
  if (Math.abs(sum - 100) < 0.05) return 'Инв. + орг. + клуб 10% = 100%'
  return `Инв. + орг. + клуб 10% = ${sum.toFixed(1)}% (нужно ровно 100%)`
})

function validateLocal() {
  if (!form.location.trim()) return 'Укажите локацию объекта'
  if (!form.object_name.trim()) return 'Укажите название'
  if (!form.auction_url.trim()) return 'Укажите ссылку на лот на торгах'
  if (!form.analysis_note.trim()) return 'Укажите результат анализа по лоту'
  if (!(form.purchase_price > 0)) return 'Цена покупки должна быть больше 0'
  if (!(form.expected_sale_price > 0)) return 'Ожидаемая цена продажи должна быть больше 0'
  if (form.preparation_cost < 0 || Number.isNaN(form.preparation_cost)) {
    return 'Стоимость подготовки не может быть отрицательной'
  }
  if (!(form.min_contribution > 0)) return 'Минимальная сумма заявки должна быть больше 0'
  if (form.min_contribution > fundingTarget.value) {
    return 'Минимальная сумма заявки не может быть больше цели сбора'
  }
  if (!(depositPercent.value >= 10 && depositPercent.value <= 100)) {
    return 'Задаток должен быть от 10% до 100%'
  }
  if (!form.funding_ends_at) return 'Укажите дату окончания сбора задатка'
  if (!form.auction_at) return 'Укажите дату торгов'
  if (!form.expected_sale_at || computedExpectedDays.value <= 0) {
    return 'Предполагаемый срок продажи должен быть позже сегодняшней даты'
  }
  if (form.funding_ends_at > form.auction_at) {
    return 'Дата окончания сбора не может быть позже даты торгов'
  }
  if (form.auction_at > form.expected_sale_at) {
    return 'Дата торгов не может быть позже срока продажи'
  }
  if (!TAX_MODES.some((m) => m.value === taxMode.value)) return 'Выберите режим налога'
  if (!shareSumOk.value) return 'Сумма долей инвесторов, организатора и клуба (10%) должна быть ровно 100%'
  if (!paymentAccountId.value) return 'Выберите или создайте счёт для сбора средств'
  return ''
}

async function submit() {
  error.value = validateLocal()
  if (error.value) return
  loading.value = true
  try {
    const c = await auth.authApi('/coinvests', {
      method: 'POST',
      body: {
        lot_type: form.lot_type,
        location: form.location.trim(),
        object_name: form.object_name.trim(),
        auction_url: form.auction_url.trim(),
        analysis_note: form.analysis_note.trim(),
        purchase_price: form.purchase_price,
        expected_sale_price: form.expected_sale_price,
        preparation_cost: form.preparation_cost,
        min_contribution: form.min_contribution,
        expected_sale_at: form.expected_sale_at,
        funding_ends_at: form.funding_ends_at,
        auction_at: form.auction_at,
        payment_account_id: paymentAccountId.value,
        tax_mode: taxMode.value,
        investor_share_bps: toBps(investorPercent.value),
        organizer_share_bps: toBps(organizerPercent.value),
        deposit_share_bps: toBps(depositPercent.value),
      },
    })
    router.push(`/organizer/coinvest/${c.id}`)
  } catch (e) {
    error.value = e.message || 'Не удалось создать соинвестирование'
  } finally {
    loading.value = false
  }
}
</script>
