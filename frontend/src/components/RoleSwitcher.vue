<template>
  <label v-if="roles.length > 1" class="role-switch">
    <span class="muted">Интерфейс</span>
    <select :value="auth.role" @change="onChange">
      <option v-for="r in roles" :key="r" :value="r">{{ roleLabel(r) }}</option>
    </select>
  </label>
</template>

<script setup>
import { computed } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from '../stores/auth'
import { ROLE_LABELS, roleHome } from '../api'

const auth = useAuthStore()
const router = useRouter()

const roles = computed(() => {
  const list = auth.user?.roles?.length ? auth.user.roles : (auth.role ? [auth.role] : [])
  return [...list]
})

function roleLabel(r) {
  return ROLE_LABELS[r] || r
}

async function onChange(ev) {
  const next = ev.target.value
  if (!next || next === auth.role) return
  try {
    await auth.switchRole(next)
    router.push(roleHome(next))
  } catch (e) {
    ev.target.value = auth.role
    alert(e.message || 'Не удалось переключить роль')
  }
}
</script>

<style scoped>
.role-switch {
  display: flex;
  flex-direction: row !important;
  align-items: center;
  gap: 0.5rem;
  margin: 0 !important;
  font-size: 0.85rem;
  flex-shrink: 0;
  white-space: nowrap;
}
.role-switch select {
  padding: 0.35rem 0.55rem;
  min-width: 9rem;
  margin: 0;
}
</style>
