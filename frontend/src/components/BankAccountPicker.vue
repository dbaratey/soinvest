<template>
  <div class="bank-account-picker">
    <label>Счёт для сбора средств
      <select v-model="selected" required :disabled="loading">
        <option disabled value="">Выберите счёт…</option>
        <option v-for="a in accounts" :key="a.id" :value="a.id">
          {{ a.label || a.bank_name }} · {{ a.bank_account.slice(-4) }}
        </option>
        <option value="__new__">+ Новый счёт</option>
      </select>
    </label>

    <div v-if="creating" class="panel" style="margin-top:0.75rem;padding:0.75rem">
      <h3 style="margin:0 0 0.5rem;font-size:1rem">Новый счёт</h3>
      <BankAccountForm v-model="draft" />
      <p v-if="error" class="error">{{ error }}</p>
      <div class="form-actions">
        <button class="btn" type="button" :disabled="saving" @click="saveNew">Сохранить счёт</button>
        <button class="btn secondary" type="button" @click="cancelNew">Отмена</button>
      </div>
    </div>
    <p v-else-if="!accounts.length && !loading" class="muted">
      Счетов пока нет — выберите «+ Новый счёт».
    </p>
    <p v-if="error && !creating" class="error">{{ error }}</p>
  </div>
</template>

<script setup>
import { computed, onMounted, ref, watch } from 'vue'
import { useAuthStore } from '../stores/auth'
import { emptyPayment, validatePaymentFields } from '../paymentQr'
import BankAccountForm from './BankAccountForm.vue'

const props = defineProps({
  modelValue: { type: String, default: '' },
  /** If omitted — текущий организатор. Если передана пустая строка — ждём выбора. UUID — счета этого организатора (admin). */
  organizerId: { type: String, default: undefined },
})
const emit = defineEmits(['update:modelValue'])

const auth = useAuthStore()
const accounts = ref([])
const loading = ref(false)
const saving = ref(false)
const error = ref('')
const creating = ref(false)
const draft = ref({ ...emptyPayment(), label: '' })

const selected = computed({
  get() {
    return creating.value ? '__new__' : (props.modelValue || '')
  },
  set(v) {
    error.value = ''
    if (v === '__new__') {
      creating.value = true
      draft.value = { ...emptyPayment(), label: '' }
      emit('update:modelValue', '')
      return
    }
    creating.value = false
    emit('update:modelValue', v)
  },
})

function listUrl() {
  if (props.organizerId) return `/admin/organizers/${props.organizerId}/bank-accounts`
  return '/organizer/bank-accounts'
}

function createUrl() {
  if (props.organizerId) return `/admin/organizers/${props.organizerId}/bank-accounts`
  return '/organizer/bank-accounts'
}

async function load() {
  if (props.organizerId !== undefined && !props.organizerId) {
    accounts.value = []
    return
  }
  loading.value = true
  error.value = ''
  try {
    accounts.value = await auth.authApi(listUrl())
    if (props.modelValue && !accounts.value.some((a) => a.id === props.modelValue)) {
      emit('update:modelValue', '')
    }
  } catch (e) {
    error.value = e.message
    accounts.value = []
  } finally {
    loading.value = false
  }
}

function cancelNew() {
  creating.value = false
  if (accounts.value[0]) emit('update:modelValue', accounts.value[0].id)
}

async function saveNew() {
  error.value = validatePaymentFields(draft.value)
  if (error.value) return
  saving.value = true
  try {
    const a = await auth.authApi(createUrl(), {
      method: 'POST',
      body: {
        label: draft.value.label,
        payee_name: draft.value.payee_name,
        payee_inn: draft.value.payee_inn,
        payee_kpp: draft.value.payee_kpp,
        bank_name: draft.value.bank_name,
        bank_bic: draft.value.bank_bic,
        bank_account: draft.value.bank_account,
        bank_corr_account: draft.value.bank_corr_account,
      },
    })
    await load()
    creating.value = false
    emit('update:modelValue', a.id)
  } catch (e) {
    error.value = e.message
  } finally {
    saving.value = false
  }
}

onMounted(load)
watch(() => props.organizerId, load)
</script>
