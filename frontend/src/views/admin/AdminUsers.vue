<template>
  <section>
    <div class="form-actions" style="justify-content:space-between;margin-bottom:1rem">
      <h1 style="margin:0">Пользователи</h1>
      <button class="btn" @click="startCreate">Добавить</button>
    </div>
    <p class="muted">Одному человеку можно назначить несколько ролей — он переключит интерфейс в шапке.</p>
    <p v-if="error" class="error">{{ error }}</p>

    <div class="panel" v-if="editing" style="margin-bottom:1.25rem">
      <h2>{{ form.id ? 'Редактирование' : 'Новый пользователь' }}</h2>
      <form @submit.prevent="save">
        <label>Email<input v-model="form.email" type="email" required /></label>
        <label>Пароль<input v-model="form.password" type="password" :placeholder="form.id ? 'Оставьте пустым, чтобы не менять' : ''" :required="!form.id" /></label>
        <label>ФИО / название<input v-model="form.name" required /></label>
        <fieldset class="roles-box">
          <legend>Роли</legend>
          <label v-for="r in ALL_ROLES" :key="r.value" class="check-row">
            <input type="checkbox" :value="r.value" v-model="form.roles" />
            <span>{{ r.label }}</span>
          </label>
        </fieldset>
        <label v-if="form.roles.length">Активная роль по умолчанию
          <select v-model="form.role" required>
            <option v-for="r in form.roles" :key="r" :value="r">{{ roleLabel(r) }}</option>
          </select>
        </label>
        <label>Статус одобрения
          <select v-model="form.approval_status">
            <option value="approved">approved</option>
            <option value="pending">pending</option>
            <option value="rejected">rejected</option>
          </select>
        </label>
        <label>Телефон<input v-model="form.phone" /></label>
        <label>Telegram<input v-model="form.telegram" placeholder="@username" /></label>
        <label>Дата рождения<input v-model="form.birth_date" type="date" /></label>
        <label>Компания<input v-model="form.company_name" /></label>
        <label>О себе<textarea v-model="form.about" rows="3"></textarea></label>
        <div class="form-actions">
          <button class="btn" type="submit" :disabled="saving">Сохранить</button>
          <button class="btn secondary" type="button" @click="editing=false">Отмена</button>
        </div>
      </form>
    </div>

    <div class="panel table-wrap" v-if="items.length">
      <table class="data-table">
        <thead>
          <tr>
            <th>Имя</th>
            <th>Email</th>
            <th>Роли</th>
            <th>Статус</th>
            <th></th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="u in items" :key="u.id">
            <td>{{ u.name }}</td>
            <td class="meta">{{ u.email }}</td>
            <td>
              <span v-for="r in (u.roles?.length ? u.roles : [u.role])" :key="r" class="badge" style="margin:0 0.25rem 0.25rem 0">
                {{ roleLabel(r) }}{{ r === u.role ? ' · активна' : '' }}
              </span>
            </td>
            <td class="meta">{{ u.approval_status }}</td>
            <td class="form-actions">
              <button class="btn secondary" @click="startEdit(u)">Изменить</button>
              <button class="btn danger" @click="remove(u)">Удалить</button>
            </td>
          </tr>
        </tbody>
      </table>
    </div>
  </section>
</template>

<script setup>
import { onMounted, reactive, ref, watch } from 'vue'
import { useAuthStore } from '../../stores/auth'
import { ROLE_LABELS, roleLabel } from '../../api'

const ALL_ROLES = Object.entries(ROLE_LABELS).map(([value, label]) => ({ value, label }))

const auth = useAuthStore()
const items = ref([])
const error = ref('')
const editing = ref(false)
const saving = ref(false)

const empty = () => ({
  id: '',
  email: '',
  password: '',
  name: '',
  role: 'investor',
  roles: ['investor'],
  approval_status: 'approved',
  phone: '',
  telegram: '',
  birth_date: '',
  company_name: '',
  about: '',
})
const form = reactive(empty())

watch(() => [...form.roles], (roles) => {
  if (!roles.length) return
  if (!roles.includes(form.role)) form.role = roles[0]
})

async function load() {
  items.value = await auth.authApi('/admin/users')
}

function startCreate() {
  Object.assign(form, empty())
  editing.value = true
  error.value = ''
}

function startEdit(u) {
  const roles = u.roles?.length ? [...u.roles] : [u.role]
  Object.assign(form, {
    id: u.id,
    email: u.email,
    password: '',
    name: u.name,
    role: roles.includes(u.role) ? u.role : roles[0],
    roles,
    approval_status: u.approval_status,
    phone: u.phone || '',
    telegram: u.telegram || '',
    birth_date: u.birth_date ? String(u.birth_date).slice(0, 10) : '',
    company_name: u.company_name || '',
    about: u.about || '',
  })
  editing.value = true
  error.value = ''
}

async function save() {
  if (!form.roles.length) {
    error.value = 'Выберите хотя бы одну роль'
    return
  }
  saving.value = true
  error.value = ''
  try {
    const body = {
      email: form.email,
      name: form.name,
      role: form.role,
      roles: form.roles,
      approval_status: form.approval_status,
      phone: form.phone,
      telegram: form.telegram,
      birth_date: form.birth_date || undefined,
      company_name: form.company_name,
      about: form.about,
    }
    if (form.password) body.password = form.password
    if (form.id) {
      await auth.authApi(`/admin/users/${form.id}`, { method: 'PUT', body })
    } else {
      body.password = form.password
      await auth.authApi('/admin/users', { method: 'POST', body })
    }
    editing.value = false
    await load()
  } catch (e) {
    error.value = e.message
  } finally {
    saving.value = false
  }
}

async function remove(u) {
  if (!confirm(`Удалить ${u.email}?`)) return
  error.value = ''
  try {
    await auth.authApi(`/admin/users/${u.id}`, { method: 'DELETE' })
    await load()
  } catch (e) {
    error.value = e.message
  }
}

onMounted(async () => {
  try { await load() } catch (e) { error.value = e.message }
})
</script>

<style scoped>
.roles-box {
  border: 1px solid var(--line);
  border-radius: 10px;
  padding: 0.75rem 1rem;
  margin-bottom: 0.85rem;
}
.roles-box legend {
  padding: 0 0.35rem;
  color: var(--ink-soft);
  font-size: 0.9rem;
}
.check-row {
  flex-direction: row !important;
  align-items: center;
  gap: 0.55rem;
  margin-bottom: 0.35rem;
}
.check-row input[type='checkbox'] {
  width: auto;
  margin: 0;
}
</style>
