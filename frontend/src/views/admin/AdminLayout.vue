<template>
  <div class="shell">
    <header class="topbar">
      <div>
        <div class="brand">SoInvest</div>
        <div class="muted">Админ · {{ auth.user?.name }}</div>
      </div>
      <nav class="nav">
        <RoleSwitcher />
        <RouterLink to="/admin/users">Пользователи</RouterLink>
        <RouterLink to="/admin/lots">Лоты</RouterLink>
        <RouterLink to="/admin/documents">Документы лотов</RouterLink>
        <RouterLink to="/admin/audit">Аудит</RouterLink>
        <button class="btn ghost" @click="logout">Выйти</button>
      </nav>
    </header>
    <RouterView />
  </div>
</template>

<script setup>
import { RouterLink, RouterView, useRouter } from 'vue-router'
import { useAuthStore } from '../../stores/auth'
import RoleSwitcher from '../../components/RoleSwitcher.vue'

const auth = useAuthStore()
const router = useRouter()
function logout() {
  auth.logout()
  router.push('/login')
}
</script>
