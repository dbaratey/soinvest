<template>
  <div class="bank-account-form">
    <label>Название счёта
      <input v-model="local.label" placeholder="Напр. Сбер основной" />
    </label>
    <label>Получатель (Name)
      <input v-model="local.payee_name" required placeholder="ООО «…» / ФИО" />
    </label>
    <label>ИНН
      <input v-model="local.payee_inn" required pattern="\d{10}|\d{12}" placeholder="10 или 12 цифр" />
    </label>
    <label>КПП (для юрлиц)
      <input v-model="local.payee_kpp" pattern="\d{9}" placeholder="9 цифр или пусто" />
    </label>

    <label>Банк / БИК
      <input
        v-model="bankQuery"
        type="search"
        autocomplete="off"
        placeholder="Начните вводить БИК или название банка"
        @input="onBankQuery"
      />
    </label>
    <ul v-if="suggestions.length" class="bank-suggest">
      <li v-for="(s, i) in suggestions" :key="`${s.bic}-${i}`">
        <button type="button" class="bank-suggest__btn" @mousedown.prevent="pickBank(s)">
          <strong>{{ s.name }}</strong>
          <span class="meta">БИК {{ s.bic }}</span>
        </button>
      </li>
    </ul>
    <p v-if="suggestHint" class="muted">{{ suggestHint }}</p>

    <label>Банк
      <input v-model="local.bank_name" required />
    </label>
    <label>БИК
      <input v-model="local.bank_bic" required pattern="\d{9}" maxlength="9" />
    </label>
    <label>Расчётный счёт
      <input v-model="local.bank_account" required pattern="\d{20}" maxlength="20" />
    </label>
    <label>Корр. счёт
      <input v-model="local.bank_corr_account" required pattern="\d{20}" maxlength="20" />
    </label>
  </div>
</template>

<script setup>
import { nextTick, reactive, ref, watch } from 'vue'
import { useAuthStore } from '../stores/auth'
import { emptyPayment } from '../paymentQr'

const FIELDS = [
  'label',
  'payee_name',
  'payee_inn',
  'payee_kpp',
  'bank_name',
  'bank_bic',
  'bank_account',
  'bank_corr_account',
]

const props = defineProps({
  modelValue: { type: Object, required: true },
})
const emit = defineEmits(['update:modelValue'])

const auth = useAuthStore()
const local = reactive(snapshot(props.modelValue))
const bankQuery = ref('')
const suggestions = ref([])
const suggestHint = ref('')
let timer = null
let applying = false

function snapshot(v) {
  const base = { ...emptyPayment(), label: '' }
  const src = v || {}
  for (const k of FIELDS) base[k] = src[k] ?? base[k] ?? ''
  return base
}

function same(a, b) {
  return FIELDS.every((k) => String(a?.[k] ?? '') === String(b?.[k] ?? ''))
}

function applyFromParent(v) {
  applying = true
  const src = snapshot(v)
  for (const k of FIELDS) {
    if (local[k] !== src[k]) local[k] = src[k]
  }
  nextTick(() => {
    applying = false
  })
}

watch(
  () => props.modelValue,
  (v) => {
    if (same(v, local)) return
    applyFromParent(v)
  },
  { deep: true },
)

watch(
  local,
  () => {
    if (applying) return
    if (same(props.modelValue, local)) return
    emit('update:modelValue', snapshot(local))
  },
  { deep: true },
)

async function onBankQuery() {
  clearTimeout(timer)
  const q = bankQuery.value.trim()
  if (q.length < 2) {
    suggestions.value = []
    suggestHint.value = ''
    return
  }
  timer = setTimeout(async () => {
    try {
      suggestHint.value = ''
      const rows = await auth.authApi(`/banks/suggest?q=${encodeURIComponent(q)}`)
      suggestions.value = Array.isArray(rows) ? rows : []
      if (!suggestions.value.length) {
        suggestHint.value = 'Подсказок нет — заполните банк вручную'
      }
    } catch (e) {
      suggestions.value = []
      suggestHint.value = e.message || 'Не удалось загрузить подсказки'
    }
  }, 280)
}

function pickBank(s) {
  local.bank_name = s.name || ''
  local.bank_bic = s.bic || ''
  if (s.correspondent_account) local.bank_corr_account = s.correspondent_account
  bankQuery.value = s.name || s.bic || ''
  suggestions.value = []
  suggestHint.value = ''
}
</script>

<style scoped>
.bank-suggest {
  list-style: none;
  margin: 0 0 0.75rem;
  padding: 0;
  border: 1px solid var(--line);
  max-height: 220px;
  overflow: auto;
}
.bank-suggest__btn {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: 0.15rem;
  width: 100%;
  padding: 0.55rem 0.75rem;
  border: 0;
  border-bottom: 1px solid var(--line);
  background: transparent;
  text-align: left;
  cursor: pointer;
  font: inherit;
  color: inherit;
}
.bank-suggest__btn:hover {
  background: color-mix(in srgb, var(--fg) 6%, transparent);
}
</style>
