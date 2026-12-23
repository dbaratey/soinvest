<template>
  <section>
    <h1>Выплаты клуба</h1>
    <p class="muted">10% прибыли каждой проданной сделки. После перевода организатора подтвердите получение.</p>
    <p v-if="error" class="error">{{ error }}</p>
    <div class="panel">
      <div
        v-for="p in items"
        :key="p.id"
        style="display:flex;justify-content:space-between;gap:1rem;padding:0.75rem 0;border-bottom:1px solid var(--line);align-items:center;flex-wrap:wrap"
      >
        <div>
          <strong>{{ formatMoney(p.total) }}</strong>
          <span class="badge" style="margin-left:0.5rem">{{ PAYOUT_LABELS[p.status] || p.status }}</span>
          <div class="meta">
            доля клуба {{ formatMoney(p.profit_share) }}
            · лот {{ p.coinvest_id.slice(0, 8) }}…
          </div>
        </div>
        <div class="form-actions">
          <button
            v-if="p.status==='awaiting_receipt'"
            class="btn"
            @click="confirmReceipt(p.id)"
          >Подтвердить получение</button>
          <RouterLink class="btn secondary" :to="`/club/coinvest/${p.coinvest_id}`">Лот</RouterLink>
        </div>
      </div>
      <p v-if="!loading && !error && !items.length" class="muted">Выплат пока нет.</p>
    </div>
  </section>
</template>

<script setup>
import { onMounted, ref } from 'vue'
import { RouterLink } from 'vue-router'
import { useAuthStore } from '../../stores/auth'
import { PAYOUT_LABELS, formatMoney } from '../../api'

const auth = useAuthStore()
const items = ref([])
const loading = ref(true)
const error = ref('')

async function load() {
  items.value = await auth.authApi('/payouts/club')
}

onMounted(async () => {
  items.value = []
  error.value = ''
  try {
    await load()
  } catch (e) {
    error.value = e.message
    items.value = []
  } finally {
    loading.value = false
  }
})

async function confirmReceipt(id) {
  error.value = ''
  try {
    await auth.authApi(`/payouts/${id}/receipt`, { method: 'POST' })
    await load()
  } catch (e) {
    error.value = e.message
  }
}
</script>
