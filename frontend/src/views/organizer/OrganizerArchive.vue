<template>
  <section>
    <h1>Реализованные / архив</h1>
    <p class="muted">Продано, проигранные торги и снятые после отклонения.</p>
    <p v-if="error" class="error">{{ error }}</p>
    <div v-if="loading" class="muted">Загрузка…</div>

    <div class="panel table-wrap" v-else-if="items.length">
      <table class="data-table">
        <thead>
          <tr>
            <th>Название</th>
            <th>Статус</th>
            <th>Возвраты</th>
            <th>Локация</th>
            <th></th>
          </tr>
        </thead>
        <tbody>
          <tr
            v-for="c in sortedItems"
            :key="c.id"
            :class="{ 'has-pending': refundCount(c) > 0 }"
          >
            <td>
              <RouterLink :to="`/organizer/coinvest/${c.id}`">
                <strong>{{ c.object_name || 'Без названия' }}</strong>
              </RouterLink>
              <div class="meta" v-if="c.lot_number">№ {{ c.lot_number }}</div>
              <p
                v-if="c.status === 'withdrawn' && c.rejection_note"
                class="meta"
                style="margin:0.35rem 0 0"
              >
                Отклонение: {{ c.rejection_note }}
              </p>
            </td>
            <td>
              <span class="badge" :class="c.status === 'object_sold' ? '' : 'warn'">
                {{ STATUS_LABELS[c.status] || c.status }}
              </span>
            </td>
            <td>
              <template v-if="refundCount(c) > 0">
                <span class="badge badge-pending">{{ refundCount(c) }} к возврату</span>
                <div class="meta" style="margin-top:0.35rem">
                  {{ formatMoney(c.refund_pending_amount) }}
                </div>
              </template>
              <span v-else class="muted">—</span>
            </td>
            <td class="meta">{{ c.location || '—' }}</td>
            <td>
              <RouterLink
                class="btn"
                :class="refundCount(c) > 0 ? '' : 'secondary'"
                :to="`/organizer/coinvest/${c.id}`"
              >
                {{ refundCount(c) > 0 ? 'Вернуть ДС' : 'Смотреть' }}
              </RouterLink>
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <p v-if="!loading && !items.length" class="muted">Архив пуст.</p>
  </section>
</template>

<script setup>
import { computed, onMounted, ref } from 'vue'
import { RouterLink } from 'vue-router'
import { useAuthStore } from '../../stores/auth'
import { STATUS_LABELS, formatMoney } from '../../api'

const auth = useAuthStore()
const items = ref([])
const loading = ref(true)
const error = ref('')

function refundCount(c) {
  return Number(c?.refund_pending_count) || 0
}

const sortedItems = computed(() => {
  return [...items.value].sort((a, b) => refundCount(b) - refundCount(a))
})

onMounted(async () => {
  try {
    items.value = await auth.authApi('/coinvests/mine?archived=1')
  } catch (e) {
    error.value = e.message
  } finally {
    loading.value = false
  }
})
</script>

<style scoped>
.data-table tbody tr.has-pending td {
  background: var(--accent-soft);
}
.data-table tbody tr.has-pending:hover td {
  background: #f3e4b8;
}
.badge-pending {
  background: var(--accent);
  color: var(--accent-ink);
}
</style>
