<template>
  <section>
    <div class="form-actions" style="justify-content:space-between;margin-bottom:1rem;flex-wrap:wrap;gap:0.75rem">
      <h1 style="margin:0">Аудит</h1>
      <div class="form-actions" style="margin:0">
        <select v-model="entityType" @change="load">
          <option value="">Все сущности</option>
          <option value="user">user</option>
          <option value="coinvest">coinvest</option>
          <option value="contribution">contribution</option>
          <option value="payout">payout</option>
        </select>
        <select v-model="action" @change="load">
          <option value="">Все действия</option>
          <option v-for="a in actionOptions" :key="a" :value="a">{{ a }}</option>
        </select>
        <button class="btn secondary" type="button" @click="load">Обновить</button>
      </div>
    </div>
    <p v-if="error" class="error">{{ error }}</p>

    <div class="panel table-wrap" v-if="items.length">
      <table class="data-table">
        <thead>
          <tr>
            <th>Время</th>
            <th>Действие</th>
            <th>Сущность</th>
            <th>Актор</th>
            <th>OK</th>
            <th>Детали</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="e in items" :key="e.id">
            <td class="meta">{{ formatTs(e.occurred_at) }}</td>
            <td><span class="badge">{{ e.action }}</span></td>
            <td class="meta">
              {{ e.entity_type }}
              <div v-if="e.entity_id">{{ shortId(e.entity_id) }}</div>
            </td>
            <td class="meta">
              <span v-if="e.actor_role">{{ e.actor_role }}</span>
              <div v-if="e.actor_id">{{ shortId(e.actor_id) }}</div>
              <span v-else class="muted">—</span>
            </td>
            <td>{{ e.success ? 'да' : 'нет' }}</td>
            <td class="meta" style="max-width:280px;white-space:pre-wrap;word-break:break-word">{{ formatMeta(e.meta) }}</td>
          </tr>
        </tbody>
      </table>
    </div>
    <p v-else-if="!loading" class="muted">Записей пока нет.</p>
  </section>
</template>

<script setup>
import { onMounted, ref } from 'vue'
import { useAuthStore } from '../../stores/auth'

const auth = useAuthStore()
const items = ref([])
const loading = ref(true)
const error = ref('')
const action = ref('')
const entityType = ref('')

const actionOptions = [
  'user.login.success',
  'user.login.failure',
  'user.login.denied',
  'user.register',
  'user.approve',
  'user.reject',
  'user.create',
  'user.update',
  'user.delete',
  'coinvest.status',
  'coinvest.delete',
  'contribution.status',
  'payout.status',
]

function shortId(id) {
  return id ? `${String(id).slice(0, 8)}…` : ''
}

function formatTs(v) {
  if (!v) return '—'
  return new Date(v).toLocaleString('ru-RU')
}

function formatMeta(meta) {
  if (!meta || typeof meta !== 'object') return '—'
  const keys = Object.keys(meta)
  if (!keys.length) return '—'
  try {
    return JSON.stringify(meta)
  } catch {
    return '—'
  }
}

async function load() {
  loading.value = true
  error.value = ''
  try {
    const q = new URLSearchParams()
    q.set('limit', '150')
    if (action.value) q.set('action', action.value)
    if (entityType.value) q.set('entity_type', entityType.value)
    items.value = await auth.authApi(`/admin/audit-logs?${q}`)
  } catch (e) {
    error.value = e.message
  } finally {
    loading.value = false
  }
}

onMounted(load)
</script>
