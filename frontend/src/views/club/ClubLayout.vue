<template>
  <div class="shell">
    <header class="topbar">
      <div>
        <div class="brand">SoInvest</div>
        <div class="muted">Клуб · {{ auth.user?.name }}</div>
      </div>
      <nav class="nav">
        <RoleSwitcher />
        <RouterLink to="/club">Очередь</RouterLink>
        <RouterLink to="/club/active">В работе</RouterLink>
        <RouterLink to="/club/done">Проведённые</RouterLink>
        <RouterLink to="/club/payouts">Выплаты клуба</RouterLink>
        <RouterLink to="/club/members">Участники</RouterLink>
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
