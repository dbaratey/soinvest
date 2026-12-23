<template>
  <div class="auth-wrap">
    <div class="panel auth-panel">
      <p class="brand">SoInvest</p>
      <p class="muted">Платформа клубного соинвестирования</p>
      <form @submit.prevent="onSubmit" style="margin-top:1.25rem">
        <label>Email<input v-model="email" type="email" required placeholder="you@example.com" autocomplete="username" /></label>
        <label>Пароль<input v-model="password" type="password" required autocomplete="current-password" /></label>
        <p v-if="error" class="error">{{ error }}</p>
        <div class="form-actions">
          <button class="btn" type="submit" :disabled="loading">Войти</button>
          <RouterLink class="btn secondary" to="/register">Регистрация</RouterLink>
        </div>
      </form>
    </div>
  </div>
</template>

<script setup>
import { ref } from 'vue'
import { useRouter, RouterLink } from 'vue-router'
import { useAuthStore } from '../stores/auth'
import { roleHome } from '../api'

const auth = useAuthStore()
const router = useRouter()
const email = ref('')
const password = ref('')
const error = ref('')
const loading = ref(false)

async function onSubmit() {
  error.value = ''
  loading.value = true
  try {
    await auth.login(email.value, password.value)
    router.push(roleHome(auth.role))
  } catch (e) {
    error.value = e.message
  } finally {
    loading.value = false
  }
}
</script>
