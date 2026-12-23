<template>
  <div class="shell">
    <header class="topbar">
      <div>
        <div class="brand">SoInvest</div>
        <div class="muted">Кабинет инвестора · {{ auth.user?.name }}</div>
      </div>
      <nav class="nav">
        <RoleSwitcher />
        <RouterLink to="/investor">Каталог</RouterLink>
        <RouterLink to="/investor/mine">Мои вклады</RouterLink>
        <RouterLink to="/investor/payouts">Мои выплаты</RouterLink>
        <RouterLink to="/investor/profile">Профиль</RouterLink>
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
