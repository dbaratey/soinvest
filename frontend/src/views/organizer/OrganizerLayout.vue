<template>
  <div class="shell">
    <header class="topbar">
      <div>
        <div class="brand">SoInvest</div>
        <div class="muted">Кабинет организатора · {{ auth.user?.name }}</div>
      </div>
      <nav class="nav">
        <RoleSwitcher />
        <RouterLink to="/organizer">Лоты</RouterLink>
        <RouterLink to="/organizer/create">Создать</RouterLink>
        <RouterLink to="/organizer/archive">Реализованные</RouterLink>
        <RouterLink to="/organizer/profile">Профиль</RouterLink>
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
