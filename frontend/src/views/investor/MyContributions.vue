<template>
  <section>
    <h1>Мои вклады</h1>
    <p v-if="error" class="error">{{ error }}</p>
    <div class="panel">
      <div v-for="x in items" :key="x.id" style="display:flex;justify-content:space-between;gap:1rem;padding:0.75rem 0;border-bottom:1px solid var(--line);align-items:center;flex-wrap:wrap">
        <div>
          <strong>{{ formatMoney(x.amount) }}</strong>
          <span class="badge" style="margin-left:0.5rem">{{ CONTRIB_LABELS[x.status] }}</span>
          <div class="meta">
            задаток {{ formatMoney(x.deposit_amount) }}
            <span v-if="x.remainder_due > 0 && !x.remainder_paid"> · остаток {{ formatMoney(x.remainder_due) }}</span>
          </div>
          <div class="meta">Лот {{ x.coinvest_id.slice(0, 8) }}… · {{ new Date(x.created_at).toLocaleString('ru-RU') }}</div>
        </div>
        <div class="form-actions">
          <button
            v-if="x.status==='awaiting_refund_receipt'"
            class="btn"
            @click="confirmRefund(x.id)"
          >Подтвердить получение возврата</button>
          <span v-if="x.status==='refund_pending'" class="muted">Организатор готовит возврат</span>
          <RouterLink class="btn secondary" :to="`/investor/coinvest/${x.coinvest_id}`">Трек</RouterLink>
        </div>
      </div>
      <p v-if="!loading && !items.length" class="muted">Вкладов пока нет.</p>
    </div>
  </section>
</template>

<script setup>
import { onMounted, ref } from 'vue'
import { RouterLink } from 'vue-router'
import { useAuthStore } from '../../stores/auth'
import { CONTRIB_LABELS, formatMoney } from '../../api'

const auth = useAuthStore()
const items = ref([])
const loading = ref(true)
const error = ref('')

async function load() {
  items.value = await auth.authApi('/contributions/mine')
}

onMounted(async () => {
  try {
    await load()
  } catch (e) {
    error.value = e.message
  } finally {
    loading.value = false
  }
})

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
