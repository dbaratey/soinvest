<template>
  <section>
    <h1>Текущие лоты</h1>
    <p v-if="error" class="error">{{ error }}</p>
    <div v-if="loading" class="muted">Загрузка…</div>

    <div class="panel table-wrap" v-else-if="items.length">
      <table class="data-table">
        <thead>
          <tr>
            <th>Название</th>
            <th>Статус</th>
            <th>Заявки</th>
            <th>Тип</th>
            <th>Сбор</th>
            <th>Сбор до</th>
            <th>Продажа</th>
            <th></th>
          </tr>
        </thead>
        <tbody>
          <tr
            v-for="c in sortedItems"
            :key="c.id"
            :class="{ 'has-pending': pendingCount(c) > 0 }"
          >
            <td>
              <RouterLink :to="`/organizer/coinvest/${c.id}`">
                <strong>{{ c.object_name || 'Без названия' }}</strong>
              </RouterLink>
              <div class="meta">
                <span v-if="c.lot_number">№ {{ c.lot_number }} · </span>{{ c.location }}
              </div>
              <p
                v-if="c.status === 'rejected'"
                class="meta"
                style="color:var(--danger);margin:0.35rem 0 0"
              >
                Причина: {{ c.rejection_note || 'не указана' }}
              </p>
            </td>
            <td>
              <span class="badge" :class="c.status === 'rejected' ? 'warn' : ''">
                {{ STATUS_LABELS[c.status] || c.status }}
              </span>
            </td>
            <td>
              <template v-if="pendingCount(c) > 0">
                <span class="badge badge-pending">{{ pendingCount(c) }} на проверке</span>
                <div class="meta" style="margin-top:0.35rem">
                  {{ formatMoney(c.pending_contributions_amount) }}
                </div>
              </template>
              <span v-else class="muted">—</span>
            </td>
            <td class="meta">{{ c.lot_type_label || lotTypeLabel(c.lot_type) }}</td>
            <td>
              <strong>{{ formatMoney(c.status === 'funding' ? (c.pledged_confirmed || 0) : c.funded_confirmed) }}</strong>
              <div class="meta">из {{ formatMoney(c.funding_target) }}</div>
            </td>
            <td class="meta">{{ c.funding_ends_at || '—' }}</td>
            <td class="meta">
              {{ c.expected_sale_at || '—' }}
              <div v-if="c.expected_days">{{ c.expected_days }} дн.</div>
            </td>
            <td>
              <RouterLink
                class="btn"
                :class="pendingCount(c) > 0 ? '' : 'secondary'"
                :to="`/organizer/coinvest/${c.id}`"
              >
                {{ c.status === 'rejected' ? 'Исправить' : (pendingCount(c) > 0 ? 'Проверить' : 'Открыть') }}
              </RouterLink>
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <p v-if="!loading && !items.length" class="muted">
      Пока нет активных лотов. <RouterLink to="/organizer/create">Создать</RouterLink>
    </p>
  </section>
</template>

<script setup>
import { computed, onMounted, ref } from 'vue'
import { RouterLink } from 'vue-router'
import { useAuthStore } from '../../stores/auth'
import { STATUS_LABELS, formatMoney, lotTypeLabel } from '../../api'

const auth = useAuthStore()
const items = ref([])
const loading = ref(true)
const error = ref('')

function pendingCount(c) {
  return Number(c?.pending_contributions_count) || 0
}

const sortedItems = computed(() => {
  return [...items.value].sort((a, b) => pendingCount(b) - pendingCount(a))
})

onMounted(async () => {
  try {
    items.value = await auth.authApi('/coinvests/mine')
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
