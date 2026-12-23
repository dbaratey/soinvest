<template>
  <section v-if="c">
    <p>
      <RouterLink :to="backTo">← Назад</RouterLink>
    </p>
    <div class="lot-hero">
      <h1>{{ c.object_name }}</h1>
      <p class="meta">
        № {{ c.lot_number }} · {{ c.lot_type_label || lotTypeLabel(c.lot_type) }} · {{ c.location }} ·
        <span class="badge">{{ STATUS_LABELS[c.status] || c.status }}</span>
      </p>
      <p class="meta" v-if="c.auction_url">
        <a :href="c.auction_url" target="_blank" rel="noopener">Ссылка на торги</a>
      </p>
    </div>

    <div class="panel" style="margin:1rem 0" v-if="c.analysis_note">
      <div class="panel-head"><h2>Анализ организатора</h2></div>
      <p class="analysis-text">{{ c.analysis_note }}</p>
    </div>

    <div class="panel" style="margin:1rem 0" v-if="c">
      <div class="panel-head"><h2>Документы организатора</h2></div>
      <LotDocumentsPanel :coinvest-id="c.id" :editable="false" />
    </div>

    <div class="panel" style="margin:1rem 0" v-if="c.organizer">
      <div class="panel-head"><h2>Организатор</h2></div>
      <p><strong>{{ c.organizer.name }}</strong></p>
      <p class="meta" v-if="c.organizer.phone">Тел.: <a :href="`tel:${c.organizer.phone}`">{{ c.organizer.phone }}</a></p>
      <p class="meta" v-if="c.organizer.telegram">
        Telegram:
        <a :href="telegramHref(c.organizer.telegram)" target="_blank" rel="noopener">{{ telegramLabel(c.organizer.telegram) }}</a>
      </p>
      <p class="meta" v-if="c.organizer.email">Email: <a :href="`mailto:${c.organizer.email}`">{{ c.organizer.email }}</a></p>
      <p class="meta" v-if="c.organizer.company_name">Компания: {{ c.organizer.company_name }}</p>
      <p class="muted" style="margin-top:0.5rem">Свяжитесь с организатором, если сроки уезжают.</p>
    </div>

    <div class="grid two" style="margin:1.25rem 0">
      <div>
        <LotTermsCard :lot="c" title="Условия и сроки" />
        <div class="panel" style="margin-top:1rem">
          <div class="panel-head"><h2>Дедлайны</h2></div>
          <div class="deadline-list">
            <div class="deadline-item" :class="deadlineRowClass(c.funding_ends_at)">
              <strong>Окончание сбора задатка</strong>
              <div>{{ formatDate(c.funding_ends_at) }}</div>
              <span v-if="deadlineLabel(c.funding_ends_at)" class="badge" :class="deadlineBadgeClass(c.funding_ends_at)">
                {{ deadlineLabel(c.funding_ends_at) }}
              </span>
            </div>
            <div class="deadline-item" :class="deadlineRowClass(c.auction_at)">
              <strong>Дата торгов</strong>
              <div>{{ formatDate(c.auction_at) }}</div>
              <span v-if="deadlineLabel(c.auction_at)" class="badge" :class="deadlineBadgeClass(c.auction_at)">
                {{ deadlineLabel(c.auction_at) }}
              </span>
            </div>
            <div class="deadline-item" :class="deadlineRowClass(c.expected_sale_at)">
              <strong>Срок продажи</strong>
              <div>{{ formatDate(c.expected_sale_at) }} ({{ c.expected_days }} дн.)</div>
              <span v-if="deadlineLabel(c.expected_sale_at)" class="badge" :class="deadlineBadgeClass(c.expected_sale_at)">
                {{ deadlineLabel(c.expected_sale_at) }}
              </span>
            </div>
          </div>
        </div>
      </div>

      <div class="panel">
        <div class="panel-head"><h2>Трек</h2></div>
        <ul class="timeline" v-if="timeline.length">
          <li v-for="(t, i) in timeline" :key="i">
            <strong>{{ STATUS_LABELS[t.status] || t.status }}</strong>
            <div class="meta">{{ t.note }} · {{ new Date(t.created_at).toLocaleString('ru-RU') }}</div>
          </li>
        </ul>
        <p v-else class="muted">История пока пуста.</p>
      </div>
    </div>
  </section>
  <p v-else-if="error" class="error">{{ error }}</p>
  <p v-else class="muted">Загрузка…</p>
</template>

<script setup>
import { computed, onMounted, ref } from 'vue'
import { useRoute, RouterLink } from 'vue-router'
import { useAuthStore } from '../../stores/auth'
import { STATUS_LABELS, lotTypeLabel } from '../../api'
import { telegramHref, telegramLabel } from '../../telegram'
import LotDocumentsPanel from '../../components/LotDocumentsPanel.vue'
import LotTermsCard from '../../components/LotTermsCard.vue'
import {
  deadlineBadgeClass,
  deadlineLabel,
  deadlineRowClass,
  formatDate,
} from '../../deadline'

const auth = useAuthStore()
const route = useRoute()
const c = ref(null)
const timeline = ref([])
const error = ref('')

const backTo = computed(() => {
  const s = c.value?.status
  if (s === 'object_sold' || s === 'auction_lost') return '/club/done'
  return '/club/active'
})

onMounted(async () => {
  try {
    const id = route.params.id
    c.value = await auth.authApi(`/coinvests/${id}`)
    timeline.value = await auth.authApi(`/coinvests/${id}/timeline`)
  } catch (e) {
    error.value = e.message
  }
})
</script>

<style scoped>
.deadline-list {
  display: flex;
  flex-direction: column;
  gap: 0.65rem;
  margin-top: 0;
}
.deadline-item {
  padding: 0.65rem 0.75rem;
  border-radius: 10px;
  border: 1px solid var(--line);
  background: var(--surface);
}
.deadline-item.deadline-soon {
  background: var(--accent-soft);
  border-color: #e1c56a;
}
.deadline-item.deadline-urgent,
.deadline-item.deadline-late {
  background: #fdecea;
  border-color: #e8b4ae;
}
.deadline-item .badge {
  margin-top: 0.35rem;
}
.analysis-text {
  white-space: pre-wrap;
  margin: 0;
  line-height: 1.45;
}
</style>
