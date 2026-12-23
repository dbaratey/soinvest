<template>
  <section>
    <h1>Проведённые лоты</h1>
    <p class="muted">Продано, проигранные торги и снятые организатором после отклонения.</p>
    <p v-if="error" class="error">{{ error }}</p>

    <div class="panel table-wrap" v-if="items.length">
      <table class="data-table">
        <thead>
          <tr>
            <th>№ лота</th>
            <th>Организатор</th>
            <th>Итог</th>
            <th>План продажи</th>
            <th>Факт</th>
            <th></th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="c in items" :key="c.id">
            <td>
              <RouterLink :to="`/club/coinvest/${c.id}`"><strong>{{ c.lot_number }}</strong></RouterLink>
              <div class="meta">{{ c.object_name }}</div>
            </td>
            <td>
              <div>{{ c.organizer?.name || '—' }}</div>
              <div class="meta" v-if="c.organizer?.phone">{{ c.organizer.phone }}</div>
              <div class="meta" v-if="c.organizer?.telegram">
                <a :href="telegramHref(c.organizer.telegram)" target="_blank" rel="noopener">{{ telegramLabel(c.organizer.telegram) }}</a>
              </div>
            </td>
            <td>
              <span class="badge" :class="c.status === 'object_sold' ? '' : 'warn'">
                {{ STATUS_LABELS[c.status] || c.status }}
              </span>
            </td>
            <td>
              <div>{{ formatDate(c.expected_sale_at) }}</div>
              <span
                v-if="c.status === 'object_sold' && saleDelayLabel(c)"
                class="badge"
                :class="saleDelayTone(c) === 'late' ? 'danger' : 'warn'"
              >{{ saleDelayLabel(c) }}</span>
            </td>
            <td class="meta">
              <template v-if="c.status === 'object_sold'">
                {{ c.sold_at ? new Date(c.sold_at).toLocaleDateString('ru-RU') : '—' }}
                <div v-if="c.actual_sale_price != null">{{ formatMoney(c.actual_sale_price) }}</div>
              </template>
              <template v-else>—</template>
            </td>
            <td>
              <RouterLink class="btn secondary" :to="`/club/coinvest/${c.id}`">Трек</RouterLink>
            </td>
          </tr>
        </tbody>
      </table>
    </div>
    <p v-if="!loading && !items.length" class="muted">Пока нет проведённых лотов.</p>
  </section>
</template>

<script setup>
import { onMounted, ref } from 'vue'
import { RouterLink } from 'vue-router'
import { useAuthStore } from '../../stores/auth'
import { STATUS_LABELS, formatMoney } from '../../api'
import { telegramHref, telegramLabel } from '../../telegram'
import { formatDate } from '../../deadline'

const auth = useAuthStore()
const items = ref([])
const loading = ref(true)
const error = ref('')

function saleDelayDays(c) {
  if (!c.sold_at || !c.expected_sale_at) return null
  const plan = new Date(c.expected_sale_at.length === 10 ? c.expected_sale_at + 'T00:00:00' : c.expected_sale_at)
  plan.setHours(0, 0, 0, 0)
  const sold = new Date(c.sold_at)
  sold.setHours(0, 0, 0, 0)
  return Math.round((sold - plan) / 86400000)
}

function saleDelayTone(c) {
  const d = saleDelayDays(c)
  if (d == null) return ''
  if (d > 0) return 'late'
  return ''
}

function saleDelayLabel(c) {
  const d = saleDelayDays(c)
  if (d == null || d === 0) return ''
  if (d > 0) {
    if (d === 1) return 'продажа позже на 1 день'
    if (d >= 2 && d <= 4) return `продажа позже на ${d} дня`
    return `продажа позже на ${d} дней`
  }
  const n = Math.abs(d)
  if (n === 1) return 'раньше на 1 день'
  if (n >= 2 && n <= 4) return `раньше на ${n} дня`
  return `раньше на ${n} дней`
}

onMounted(async () => {
  try {
    items.value = await auth.authApi('/club/coinvests?archived=1')
  } catch (e) {
    error.value = e.message
  } finally {
    loading.value = false
  }
})
</script>
