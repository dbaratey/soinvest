<template>
  <div class="auth-wrap">
    <div class="panel auth-panel" style="width:min(520px,100%)">
      <p class="brand">SoInvest</p>
      <p class="muted">Заявка на участие в клубе</p>

      <form v-if="!done" @submit.prevent="onSubmit" style="margin-top:1.25rem">
        <label>Роль
          <select v-model="form.role">
            <option value="investor">Инвестор</option>
            <option value="organizer">Организатор</option>
          </select>
        </label>
        <label>ФИО<input v-model="form.name" required placeholder="Иванов Иван Иванович" /></label>
        <label>Email<input v-model="form.email" type="email" required /></label>
        <label>Пароль<input v-model="form.password" type="password" minlength="6" required /></label>
        <label>Телефон<input v-model="form.phone" required placeholder="+7 …" /></label>
        <label>Telegram<input v-model="form.telegram" required placeholder="@username или t.me/…" /></label>
        <label>Дата рождения<input v-model="form.birth_date" type="date" required /></label>
        <label v-if="form.role==='organizer'">Компания / ИП (необяз.)
          <input v-model="form.company_name" />
        </label>
        <label v-if="form.role==='organizer'">Опыт организатора
          <textarea v-model="form.about" rows="3" required placeholder="Кратко: опыт на торгах, сделки…"></textarea>
        </label>
        <p class="muted" style="font-size:0.85rem">
          После отправки заявка попадёт в клуб на проверку. Войти можно только после одобрения.
        </p>
        <p v-if="error" class="error">{{ error }}</p>
        <div class="form-actions">
          <button class="btn" type="submit" :disabled="loading">Отправить заявку</button>
          <RouterLink class="btn secondary" to="/login">Вход</RouterLink>
        </div>
      </form>

      <div v-else style="margin-top:1.25rem">
        <p style="color:var(--ok);font-weight:600">{{ message }}</p>
        <p class="muted">Мы уведомим клуб. Когда заявку одобрят — войдите с тем же email.</p>
        <div class="form-actions">
          <RouterLink class="btn" to="/login">К входу</RouterLink>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { reactive, ref } from 'vue'
import { RouterLink } from 'vue-router'
import { useAuthStore } from '../stores/auth'

const auth = useAuthStore()
const error = ref('')
const loading = ref(false)
const done = ref(false)
const message = ref('')

const form = reactive({
  role: 'investor',
  name: '',
  email: '',
  password: '',
  phone: '',
  telegram: '',
  birth_date: '',
  company_name: '',
  about: '',
})

async function onSubmit() {
  error.value = ''
  loading.value = true
  try {
    const res = await auth.register({ ...form })
    message.value = res.message || 'Заявка отправлена'
    done.value = true
  } catch (e) {
    error.value = e.message
  } finally {
    loading.value = false
  }
}
</script>
