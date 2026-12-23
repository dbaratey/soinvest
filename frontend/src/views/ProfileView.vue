<template>
  <section class="panel" style="max-width:720px" v-if="profile">
    <h1>Мой профиль</h1>
    <p class="meta"><span class="badge">{{ roleLabel }}</span> · {{ profile.approval_status }}</p>
    <div class="meta" style="line-height:1.7;margin-top:1rem">
      <div><strong>ФИО:</strong> {{ profile.name }}</div>
      <div><strong>Email:</strong> {{ profile.email }}</div>
      <div><strong>Телефон:</strong> {{ profile.phone || '—' }}</div>
      <div v-if="profile.telegram">
        <strong>Telegram:</strong>
        <a :href="telegramHref(profile.telegram)" target="_blank" rel="noopener">{{ telegramLabel(profile.telegram) }}</a>
      </div>
      <div v-else><strong>Telegram:</strong> —</div>
      <div><strong>Дата рождения:</strong> {{ profile.birth_date || '—' }}</div>
      <div v-if="profile.company_name"><strong>Компания:</strong> {{ profile.company_name }}</div>
      <div v-if="profile.about"><strong>Опыт:</strong> {{ profile.about }}</div>
    </div>

    <template v-if="profile.role === 'organizer'">
      <h2 style="margin:1.75rem 0 0.5rem;font-size:1.1rem">Счета для сбора</h2>
      <p class="muted">Эти счета можно выбирать при создании лотов. Банк подставляется через DaData.</p>
      <p v-if="accError" class="error">{{ accError }}</p>

      <div v-for="a in accounts" :key="a.id" style="padding:0.75rem 0;border-bottom:1px solid var(--line)">
        <template v-if="editingId === a.id">
          <BankAccountForm v-model="draft" />
          <div class="form-actions">
            <button class="btn" type="button" :disabled="accSaving" @click="saveEdit(a.id)">Сохранить</button>
            <button class="btn secondary" type="button" @click="cancelEdit">Отмена</button>
          </div>
        </template>
        <template v-else>
          <strong>{{ a.label || a.bank_name }}</strong>
          <div class="meta">{{ a.payee_name }} · ИНН {{ a.payee_inn }}</div>
          <div class="meta">{{ a.bank_name }} · БИК {{ a.bank_bic }} · р/с {{ a.bank_account }}</div>
          <div class="form-actions" style="margin-top:0.5rem">
            <button class="btn secondary" type="button" @click="startEdit(a)">Изменить</button>
            <button class="btn danger" type="button" @click="remove(a)">Удалить</button>
          </div>
        </template>
      </div>

      <div v-if="creating" style="margin-top:1rem">
        <h3 style="font-size:1rem;margin:0 0 0.5rem">Новый счёт</h3>
        <BankAccountForm v-model="draft" />
        <div class="form-actions">
          <button class="btn" type="button" :disabled="accSaving" @click="saveCreate">Добавить</button>
          <button class="btn secondary" type="button" @click="creating=false">Отмена</button>
        </div>
      </div>
      <button v-else class="btn" style="margin-top:1rem" type="button" @click="startCreate">Добавить счёт</button>
    </template>
  </section>
  <p v-else-if="error" class="error">{{ error }}</p>
</template>

<script setup>
import { computed, onMounted, ref } from 'vue'
import { useAuthStore } from '../stores/auth'
import { emptyPayment, validatePaymentFields } from '../paymentQr'
import { telegramHref, telegramLabel } from '../telegram'
import BankAccountForm from '../components/BankAccountForm.vue'

const auth = useAuthStore()
const profile = ref(null)
const error = ref('')
const accounts = ref([])
const accError = ref('')
const creating = ref(false)
const editingId = ref('')
const accSaving = ref(false)
const draft = ref({ ...emptyPayment(), label: '' })

const roleLabel = computed(() => {
  if (profile.value?.role === 'organizer') return 'Организатор'
  if (profile.value?.role === 'investor') return 'Инвестор'
  return profile.value?.role || ''
})

async function loadAccounts() {
  if (profile.value?.role !== 'organizer') return
  accounts.value = await auth.authApi('/organizer/bank-accounts')
}

function startCreate() {
  editingId.value = ''
  creating.value = true
  draft.value = { ...emptyPayment(), label: '' }
  accError.value = ''
}

function startEdit(a) {
  creating.value = false
  editingId.value = a.id
  draft.value = {
    label: a.label || '',
    payee_name: a.payee_name,
    payee_inn: a.payee_inn,
    payee_kpp: a.payee_kpp || '',
    bank_name: a.bank_name,
    bank_bic: a.bank_bic,
    bank_account: a.bank_account,
    bank_corr_account: a.bank_corr_account,
  }
  accError.value = ''
}

function cancelEdit() {
  editingId.value = ''
}

async function saveCreate() {
  accError.value = validatePaymentFields(draft.value)
  if (accError.value) return
  accSaving.value = true
  try {
    await auth.authApi('/organizer/bank-accounts', { method: 'POST', body: { ...draft.value } })
    creating.value = false
    await loadAccounts()
  } catch (e) {
    accError.value = e.message
  } finally {
    accSaving.value = false
  }
}

async function saveEdit(id) {
  accError.value = validatePaymentFields(draft.value)
  if (accError.value) return
  accSaving.value = true
  try {
    await auth.authApi(`/organizer/bank-accounts/${id}`, { method: 'PUT', body: { ...draft.value } })
    editingId.value = ''
    await loadAccounts()
  } catch (e) {
    accError.value = e.message
  } finally {
    accSaving.value = false
  }
}

async function remove(a) {
  if (!confirm(`Удалить счёт «${a.label || a.bank_name}»?`)) return
  accError.value = ''
  try {
    await auth.authApi(`/organizer/bank-accounts/${a.id}`, { method: 'DELETE' })
    await loadAccounts()
  } catch (e) {
    accError.value = e.message
  }
}

onMounted(async () => {
  try {
    profile.value = await auth.authApi('/me')
    await loadAccounts()
  } catch (e) {
    error.value = e.message
  }
})
</script>
