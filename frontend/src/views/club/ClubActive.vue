<template>
  <section>
    <h1>Согласованные лоты</h1>
    <p class="muted">В работе до реализации. Подсветка — приближение и просрочка контрольных сроков.</p>
    <p v-if="error" class="error">{{ error }}</p>

    <div class="panel table-wrap" v-if="items.length">
      <table class="data-table">
        <thead>
          <tr>
            <th>№ лота</th>
            <th>Организатор</th>
            <th>Статус</th>
            <th>Сбор задатка до</th>
            <th>Торги</th>
            <th>Продажа</th>
            <th>Сбор</th>
            <th></th>
          </tr>
        </thead>
        <tbody>
          <tr
            v-for="c in items"
            :key="c.id"
            class="catalog-row"
            :class="rowClass(c)"
          >
            <td>
              <RouterLink :to="`/club/coinvest/${c.id}`"><strong>{{ c.lot_number }}</strong></RouterLink>
              <div class="meta">{{ c.lot_type_label || lotTypeLabel(c.lot_type) }} · {{ c.object_name }}</div>
              <div class="meta">{{ c.location }}</div>
            </td>
            <td>
              <div>{{ c.organizer?.name || '—' }}</div>
              <div class="meta" v-if="c.organizer?.phone">{{ c.organizer.phone }}</div>
              <div class="meta" v-if="c.organizer?.telegram">
                <a :href="telegramHref(c.organizer.telegram)" target="_blank" rel="noopener">{{ telegramLabel(c.organizer.telegram) }}</a>
              </div>
              <div class="meta" v-if="c.organizer?.email">{{ c.organizer.email }}</div>
            </td>
            <td><span class="badge">{{ STATUS_LABELS[c.status] || c.status }}</span></td>
            <td>
              <div>{{ formatDate(c.funding_ends_at) }}</div>
              <span
                v-if="c.status === 'funding' && deadlineLabel(c.funding_ends_at)"
                class="badge"
                :class="deadlineBadgeClass(c.funding_ends_at)"
              >{{ deadlineLabel(c.funding_ends_at) }}</span>
            </td>
            <td>
              <div>{{ formatDate(c.auction_at) }}</div>
              <span
                v-if="showAuctionHint(c) && deadlineLabel(c.auction_at)"
                class="badge"
                :class="deadlineBadgeClass(c.auction_at)"
              >{{ deadlineLabel(c.auction_at) }}</span>
            </td>
            <td>
              <div>{{ formatDate(c.expected_sale_at) }}</div>
              <span
                v-if="showSaleHint(c) && deadlineLabel(c.expected_sale_at)"
                class="badge"
                :class="deadlineBadgeClass(c.expected_sale_at)"
              >{{ deadlineLabel(c.expected_sale_at) }}</span>
            </td>
            <td class="meta">
              {{ formatMoney(c.status === 'funding' ? (c.pledged_confirmed || 0) : c.funded_confirmed) }}
              <div>из {{ formatMoney(c.funding_target) }}</div>
            </td>
            <td>
              <RouterLink class="btn secondary" :to="`/club/coinvest/${c.id}`">Трек</RouterLink>
            </td>
          </tr>
        </tbody>
      </table>
    </div>
    <p v-if="!loading && !items.length" class="muted">Нет согласованных лотов в работе.</p>
  </section>
</template>

<script setup>
import { onMounted, ref } from 'vue'
import { RouterLink } from 'vue-router'
import { useAuthStore } from '../../stores/auth'
import { STATUS_LABELS, formatMoney, lotTypeLabel } from '../../api'
import { telegramHref, telegramLabel } from '../../telegram'
import {
  deadlineBadgeClass,
  deadlineLabel,
  deadlineRowClass,
  formatDate,
  primaryDeadline,
  worstRowClass,
} from '../../deadline'

const auth = useAuthStore()
const items = ref([])
const loading = ref(true)
const error = ref('')

function rowClass(c) {
  const primary = primaryDeadline(c)
  if (c.status === 'funding') {
    return worstRowClass(c.funding_ends_at, c.auction_at, c.expected_sale_at) || deadlineRowClass(primary)
  }
  if (c.status === 'deposit_collected') {
    return worstRowClass(c.auction_at, c.expected_sale_at) || deadlineRowClass(primary)
  }
  return worstRowClass(c.expected_sale_at) || deadlineRowClass(primary)
}

function showAuctionHint(c) {
  return ['funding', 'deposit_collected'].includes(c.status)
}

function showSaleHint(c) {
  return ['funding', 'deposit_collected', 'remaining_funding', 'money_collected', 'object_purchased', 'object_prepared'].includes(c.status)
}

onMounted(async () => {
  try {
    items.value = await auth.authApi('/club/coinvests')
  } catch (e) {
    error.value = e.message
  } finally {
    loading.value = false
  }
})
</script>
