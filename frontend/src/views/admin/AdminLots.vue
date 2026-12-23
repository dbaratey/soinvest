<template>
  <section>
    <div class="form-actions" style="justify-content:space-between;margin-bottom:1rem">
      <h1 style="margin:0">Лоты</h1>
      <button class="btn" @click="startCreate">Добавить</button>
    </div>
    <p v-if="error" class="error">{{ error }}</p>

    <div class="panel" v-if="editing" style="margin-bottom:1.25rem;max-width:720px">
      <h2>{{ form.id ? 'Редактирование лота' : 'Новый лот' }}</h2>
      <form @submit.prevent="save">
        <label>Организатор
          <select v-model="form.organizer_id" required>
            <option disabled value="">Выберите…</option>
            <option v-for="o in organizers" :key="o.id" :value="o.id">{{ o.name }} ({{ o.email }})</option>
          </select>
        </label>
        <label>Тип лота
          <select v-model="form.lot_type" required>
            <option v-for="t in LOT_TYPES" :key="t.value" :value="t.value">{{ t.label }}</option>
          </select>
        </label>
        <label>Название<input v-model="form.object_name" required placeholder="Адрес или краткое описание" /></label>
        <label>Локация<input v-model="form.location" required placeholder="Город, район" /></label>
        <label>Ссылка на торги<input v-model="form.auction_url" type="url" required /></label>
        <label>Анализ лота
          <textarea v-model="form.analysis_note" rows="5" required placeholder="Результат анализа по лоту…"></textarea>
        </label>
        <label>Покупка (₽)<input v-model.number="form.purchase_price" type="number" min="1" required /></label>
        <label>Продажа ожид. (₽)<input v-model.number="form.expected_sale_price" type="number" min="1" required /></label>
        <label>Подготовка (₽)<input v-model.number="form.preparation_cost" type="number" min="0" required /></label>
        <label>Мин. заявка (₽)<input v-model.number="form.min_contribution" type="number" min="1" required /></label>
        <label>Задаток (%)<input v-model.number="depositPercent" type="number" min="10" max="100" step="0.1" required /></label>
        <label>Окончание сбора задатка<input v-model="form.funding_ends_at" type="date" required /></label>
        <label>Дата торгов<input v-model="form.auction_at" type="date" required /></label>
        <label>Срок продажи<input v-model="form.expected_sale_at" type="date" required /></label>
        <label>Налог
          <select v-model="form.tax_mode" required>
            <option v-for="m in TAX_MODES" :key="m.value" :value="m.value">{{ m.label }}</option>
          </select>
        </label>
        <label>Доля инвесторов (%)<input v-model.number="investorPercent" type="number" min="0" max="100" step="0.1" required /></label>
        <label>Доля организатора (%)<input v-model.number="organizerPercent" type="number" min="0" max="100" step="0.1" required /></label>
        <p class="muted">Инвесторы + организатор + клуб 10% = 100% (например 70-20-10 или 60-30-10).</p>
        <h2 style="margin:1rem 0 0.5rem;font-size:1.05rem">Счёт для сбора</h2>
        <BankAccountPicker v-model="form.payment_account_id" :organizer-id="form.organizer_id" />
        <div class="form-actions">
          <button class="btn" type="submit" :disabled="saving">Сохранить</button>
          <button class="btn secondary" type="button" @click="editing=false">Отмена</button>
        </div>
      </form>
    </div>

    <div class="panel table-wrap" v-if="items.length">
      <table class="data-table">
        <thead>
          <tr>
            <th>№</th>
            <th>Объект</th>
            <th>Организатор</th>
            <th>Статус</th>
            <th>Сбор</th>
            <th></th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="c in items" :key="c.id">
            <td><strong>{{ c.lot_number }}</strong></td>
            <td>
              {{ c.object_name }}
              <div class="meta">{{ c.lot_type_label || lotTypeLabel(c.lot_type) }} · {{ c.location }}</div>
            </td>
            <td class="meta">{{ c.organizer?.name || c.organizer_id.slice(0,8) }}</td>
            <td><span class="badge">{{ STATUS_LABELS[c.status] || c.status }}</span></td>
            <td class="meta">{{ formatMoney(c.funded_confirmed) }} / {{ formatMoney(c.funding_target) }}</td>
            <td class="form-actions">
              <button class="btn secondary" @click="startEdit(c)">Изменить</button>
              <button class="btn danger" @click="remove(c)">Удалить</button>
            </td>
          </tr>
        </tbody>
      </table>
    </div>
  </section>
</template>

<script setup>
import { computed, onMounted, reactive, ref } from 'vue'
import { useAuthStore } from '../../stores/auth'
import { LOT_TYPES, TAX_MODES, STATUS_LABELS, formatMoney, lotTypeLabel } from '../../api'
import BankAccountPicker from '../../components/BankAccountPicker.vue'

const auth = useAuthStore()
const items = ref([])
const users = ref([])
const error = ref('')
const editing = ref(false)
const saving = ref(false)
const investorPercent = ref(70)
const organizerPercent = ref(20)
const depositPercent = ref(10)

const organizers = computed(() => users.value.filter((u) => (u.roles || [u.role]).includes('organizer')))

function addDays(n) {
  const d = new Date()
  d.setDate(d.getDate() + n)
  return d.toISOString().slice(0, 10)
}

const empty = () => ({
  id: '',
  organizer_id: '',
  lot_type: 'apartment',
  location: '',
  object_name: '',
  auction_url: 'https://',
  analysis_note: '',
  purchase_price: 5000000,
  expected_sale_price: 6500000,
  preparation_cost: 200000,
  min_contribution: 100000,
  funding_ends_at: addDays(30),
  auction_at: addDays(45),
  expected_sale_at: addDays(90),
  tax_mode: 'dr_13',
  payment_account_id: '',
})
const form = reactive(empty())

function toBps(p) { return Math.round(Number(p) * 100) }
function fromBps(b) { return Math.round((Number(b) || 0) / 10) / 10 }

async function load() {
  const [lots, allUsers] = await Promise.all([
    auth.authApi('/admin/coinvests'),
    auth.authApi('/admin/users'),
  ])
  items.value = lots
  users.value = allUsers
}

function startCreate() {
  Object.assign(form, empty())
  if (organizers.value[0]) form.organizer_id = organizers.value[0].id
  investorPercent.value = 70
  organizerPercent.value = 20
  depositPercent.value = 10
  editing.value = true
  error.value = ''
}

function startEdit(c) {
  Object.assign(form, {
    id: c.id,
    organizer_id: c.organizer_id,
    lot_type: c.lot_type || 'apartment',
    location: c.location,
    object_name: c.object_name,
    auction_url: c.auction_url,
    analysis_note: c.analysis_note || '',
    purchase_price: c.purchase_price,
    expected_sale_price: c.expected_sale_price,
    preparation_cost: c.preparation_cost,
    min_contribution: c.min_contribution,
    funding_ends_at: String(c.funding_ends_at || '').slice(0, 10),
    auction_at: String(c.auction_at || '').slice(0, 10),
    expected_sale_at: String(c.expected_sale_at || '').slice(0, 10),
    tax_mode: c.tax_mode || 'dr_13',
    payment_account_id: c.payment_account_id || '',
  })
  investorPercent.value = fromBps(c.investor_share_bps)
  organizerPercent.value = fromBps(c.organizer_share_bps)
  depositPercent.value = fromBps(c.deposit_share_bps || 1000)
  editing.value = true
  error.value = ''
}

async function save() {
  saving.value = true
  error.value = ''
  if (!form.payment_account_id) {
    error.value = 'Выберите или создайте счёт для сбора средств'
    saving.value = false
    return
  }
  try {
    const body = {
      organizer_id: form.organizer_id,
      lot_type: form.lot_type,
      location: form.location,
      object_name: form.object_name,
      auction_url: form.auction_url,
      analysis_note: form.analysis_note,
      purchase_price: form.purchase_price,
      expected_sale_price: form.expected_sale_price,
      preparation_cost: form.preparation_cost,
      min_contribution: form.min_contribution,
      expected_sale_at: form.expected_sale_at,
      funding_ends_at: form.funding_ends_at,
      auction_at: form.auction_at,
      payment_account_id: form.payment_account_id,
      tax_mode: form.tax_mode,
      investor_share_bps: toBps(investorPercent.value),
      organizer_share_bps: toBps(organizerPercent.value),
      deposit_share_bps: toBps(depositPercent.value),
    }
    if (form.id) {
      await auth.authApi(`/admin/coinvests/${form.id}`, { method: 'PUT', body })
    } else {
      await auth.authApi('/admin/coinvests', { method: 'POST', body })
    }
    editing.value = false
    await load()
  } catch (e) {
    error.value = e.message
  } finally {
    saving.value = false
  }
}

async function remove(c) {
  if (!confirm(`Удалить лот ${c.lot_number}?`)) return
  error.value = ''
  try {
    await auth.authApi(`/admin/coinvests/${c.id}`, { method: 'DELETE' })
    await load()
  } catch (e) {
    error.value = e.message
  }
}

onMounted(async () => {
  try { await load() } catch (e) { error.value = e.message }
})
</script>
