<template>
  <section>
    <h1>Очередь валидации</h1>
    <p class="muted">Новые лоты до согласования. После одобрения — в разделе «В работе».</p>
    <p class="muted">Проверьте ссылку на торги и условия лота перед одобрением для инвесторов.</p>
    <p v-if="error" class="error">{{ error }}</p>
    <div class="grid">
      <article v-for="c in items" :key="c.id" class="panel" style="margin-bottom:1rem">
        <h2>{{ c.object_name }}</h2>
        <p class="meta">{{ c.lot_type_label || lotTypeLabel(c.lot_type) }} · {{ c.location }}</p>
        <p class="meta">
          <a :href="c.auction_url" target="_blank" rel="noopener">Открыть лот на торгах</a>
        </p>
        <div v-if="c.analysis_note" class="panel" style="margin:0.75rem 0;padding:0.75rem;background:var(--accent-soft)">
          <strong>Анализ</strong>
          <p class="analysis-text" style="margin:0.35rem 0 0">{{ c.analysis_note }}</p>
        </div>
        <p class="meta">
          Покупка {{ formatMoney(c.purchase_price) }} · продажа {{ formatMoney(c.expected_sale_price) }} ·
          подготовка {{ formatMoney(c.preparation_cost) }}
        </p>
        <p class="meta">Мин. заявка {{ formatMoney(c.min_contribution) }}</p>
        <p class="meta">
          Задаток {{ formatPctBps(c.deposit_share_bps || 1000) }}
          <span v-if="c.deposit_target"> · {{ formatMoney(c.deposit_target) }}</span>
        </p>
        <p class="meta">Сбор задатка до {{ c.funding_ends_at }}</p>
        <p class="meta">Торги {{ c.auction_at }}</p>
        <p class="meta">
          Срок продажи {{ c.expected_sale_at }} ({{ c.expected_days }} дн.) · налог {{ c.tax_mode_label || taxModeLabel(c.tax_mode) }} ·
          split {{ formatPctBps(c.investor_share_bps) }}/{{ formatPctBps(c.organizer_share_bps) }}/{{ formatPctBps(c.club_share_bps || CLUB_SHARE_BPS) }}
        </p>
        <p class="meta">Цель сбора {{ formatMoney(c.funding_target) }}</p>
        <div class="form-actions">
          <RouterLink class="btn secondary" :to="`/club/coinvest/${c.id}`">Документы и детали</RouterLink>
          <button class="btn" @click="approve(c.id)">Одобрить</button>
          <button class="btn danger" @click="reject(c.id)">Отклонить</button>
        </div>
      </article>
    </div>
    <p v-if="!loading && !items.length" class="muted">Очередь пуста.</p>
  </section>
</template>

<script setup>
import { onMounted, ref } from 'vue'
import { RouterLink } from 'vue-router'
import { useAuthStore } from '../../stores/auth'
import { formatMoney, formatPctBps, taxModeLabel, lotTypeLabel, CLUB_SHARE_BPS } from '../../api'

const auth = useAuthStore()
const items = ref([])
const loading = ref(true)
const error = ref('')

async function load() {
  items.value = await auth.authApi('/club/queue')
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

async function approve(id) {
  try {
    await auth.authApi(`/coinvests/${id}/approve`, { method: 'POST' })
    await load()
  } catch (e) {
    error.value = e.message
  }
}

async function reject(id) {
  const note = window.prompt('Причина отклонения', 'Не прошла валидация') || 'Отклонено клубом'
  try {
    await auth.authApi(`/coinvests/${id}/reject`, { method: 'POST', body: { note } })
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
