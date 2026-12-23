import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import { api } from '../api'

const STORAGE_KEY = 'soinvest_auth'

function normalizeUser(u) {
  if (!u) return null
  const roles = Array.isArray(u.roles) && u.roles.length
    ? u.roles
    : (u.role ? [u.role] : [])
  return { ...u, roles }
}

export const useAuthStore = defineStore('auth', () => {
  const saved = JSON.parse(localStorage.getItem(STORAGE_KEY) || 'null')
  const token = ref(saved?.token || '')
  const user = ref(normalizeUser(saved?.user))

  const isAuthenticated = computed(() => !!token.value)
  const role = computed(() => user.value?.role || '')
  const roles = computed(() => user.value?.roles || [])

  function persist() {
    localStorage.setItem(STORAGE_KEY, JSON.stringify({ token: token.value, user: user.value }))
  }

  async function login(email, password) {
    const res = await api('/auth/login', { method: 'POST', body: { email, password } })
    token.value = res.token
    user.value = normalizeUser(res.user)
    persist()
    return res
  }

  async function switchRole(nextRole) {
    const res = await api('/auth/switch-role', {
      method: 'POST',
      token: token.value,
      body: { role: nextRole },
    })
    token.value = res.token
    user.value = normalizeUser(res.user)
    persist()
    return res
  }

  async function register(payload) {
    // no token until club approves
    return api('/auth/register', { method: 'POST', body: payload })
  }

  function logout() {
    token.value = ''
    user.value = null
    localStorage.removeItem(STORAGE_KEY)
  }

  function authApi(path, opts = {}) {
    return api(path, { ...opts, token: token.value })
  }

  function hasRole(r) {
    return (user.value?.roles || []).includes(r) || user.value?.role === r
  }

  return {
    token, user, isAuthenticated, role, roles,
    login, switchRole, register, logout, authApi, hasRole,
  }
})
