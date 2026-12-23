<template>
  <section>
    <h1>Заявки участников</h1>
    <p class="muted">Проверьте данные организаторов и инвесторов перед допуском.</p>
    <p v-if="error" class="error">{{ error }}</p>
    <div class="grid">
      <article v-for="u in items" :key="u.id" class="panel" style="margin-bottom:1rem">
        <div style="display:flex;justify-content:space-between;gap:1rem;flex-wrap:wrap">
          <div>
            <span class="badge">{{ u.role === 'organizer' ? 'Организатор' : 'Инвестор' }}</span>
            <h2 style="margin:0.35rem 0">{{ u.name }}</h2>
            <p class="meta">{{ u.email }} · {{ u.phone }}</p>
            <p class="meta" v-if="u.telegram">
              Telegram:
              <a :href="telegramHref(u.telegram)" target="_blank" rel="noopener">{{ telegramLabel(u.telegram) }}</a>
            </p>
          </div>
          <p class="meta">Подано: {{ new Date(u.created_at).toLocaleString('ru-RU') }}</p>
        </div>
        <div class="meta" style="margin-top:0.75rem;line-height:1.55">
          <div>Дата рождения: {{ u.birth_date || '—' }}</div>
          <div v-if="u.company_name">Компания: {{ u.company_name }}</div>
          <div v-if="u.about">Опыт: {{ u.about }}</div>
        </div>
        <div class="form-actions" style="margin-top:1rem">
          <button class="btn" @click="approve(u.id)">Одобрить</button>
          <button class="btn danger" @click="reject(u.id)">Отклонить</button>
        </div>
      </article>
    </div>
    <p v-if="!loading && !items.length" class="muted">Очередь заявок пуста.</p>
  </section>
</template>

<script setup>
import { onMounted, ref } from 'vue'
import { useAuthStore } from '../../stores/auth'
import { telegramHref, telegramLabel } from '../../telegram'

const auth = useAuthStore()
const items = ref([])
const loading = ref(true)
const error = ref('')

async function load() {
  items.value = await auth.authApi('/club/members/pending')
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
    await auth.authApi(`/club/members/${id}/approve`, { method: 'POST' })
    await load()
  } catch (e) {
    error.value = e.message
  }
}

async function reject(id) {
  const note = window.prompt('Причина отклонения', 'Данные не прошли проверку') || 'Отклонено клубом'
  try {
    await auth.authApi(`/club/members/${id}/reject`, { method: 'POST', body: { note } })
    await load()
  } catch (e) {
    error.value = e.message
  }
}
</script>
