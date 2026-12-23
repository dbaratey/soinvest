<template>
  <section>
    <div class="form-actions" style="justify-content:space-between;margin-bottom:1rem;flex-wrap:wrap;gap:0.75rem">
      <h1 style="margin:0">Документы по типам лотов</h1>
      <button class="btn" type="button" @click="startCreate">Добавить требование</button>
    </div>
    <p class="muted">Для каждого типа лота задайте шаблоны файлов. «Обязателен» — без файла нельзя отправить на проверку. «Убрать» удаляет поле из формы организатора.</p>
    <p v-if="error" class="error">{{ error }}</p>

    <div class="panel" v-if="editing" style="margin-bottom:1.25rem;max-width:560px">
      <h2>{{ form.id ? 'Изменить требование' : 'Новое требование' }}</h2>
      <form @submit.prevent="save">
        <label>Тип лота
          <select v-model="form.lot_type" required :disabled="!!form.id">
            <option v-for="t in LOT_TYPES" :key="t.value" :value="t.value">{{ t.label }}</option>
          </select>
        </label>
        <label v-if="!form.id">Код (латиница)
          <input v-model="form.code" required placeholder="egrn" />
        </label>
        <label v-else>Код <input :value="form.code" disabled /></label>
        <label>Название для организатора
          <input v-model="form.title" required placeholder="Выписка ЕГРН" />
        </label>
        <label>Порядок
          <input v-model.number="form.sort_order" type="number" required />
        </label>
        <label class="check-row">
          <input v-model="form.active" type="checkbox" />
          <span>Обязателен при отправке на проверку клубом</span>
        </label>
        <p class="muted" style="margin-top:-0.5rem">Без галочки поле остаётся в форме, но заполнять его не обязательно.</p>
        <div class="form-actions">
          <button class="btn" type="submit" :disabled="saving">Сохранить</button>
          <button class="btn secondary" type="button" @click="editing=false">Отмена</button>
        </div>
      </form>
    </div>

    <div v-for="t in LOT_TYPES" :key="t.value" class="panel" style="margin-bottom:1rem">
      <h2 style="margin:0 0 0.75rem;font-size:1.1rem">{{ t.label }}</h2>
      <div class="table-wrap" v-if="byType(t.value).length">
        <table class="data-table">
          <thead>
            <tr>
              <th>Порядок</th>
              <th>Код</th>
              <th>Название</th>
              <th>Обязательность</th>
              <th></th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="d in byType(t.value)" :key="d.id">
              <td class="meta">{{ d.sort_order }}</td>
              <td class="meta">{{ d.code }}</td>
              <td>{{ d.title }}</td>
              <td><span class="badge" :class="d.active ? '' : 'warn'">{{ d.active ? 'обязателен' : 'необязателен' }}</span></td>
              <td>
                <div class="form-actions" style="margin:0">
                  <button class="btn secondary" type="button" @click="startEdit(d)">Изменить</button>
                  <button class="btn danger" type="button" @click="remove(d)">Убрать</button>
                </div>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
      <p v-else class="muted">Пока нет требований — лот этого типа можно отправить без файлов.</p>
    </div>
  </section>
</template>

<script setup>
import { onMounted, reactive, ref } from 'vue'
import { useAuthStore } from '../../stores/auth'
import { LOT_TYPES } from '../../api'

const auth = useAuthStore()
const items = ref([])
const error = ref('')
const editing = ref(false)
const saving = ref(false)

const empty = () => ({
  id: '',
  lot_type: 'apartment',
  code: '',
  title: '',
  sort_order: 10,
  active: true,
})
const form = reactive(empty())

function byType(lotType) {
  return items.value
    .filter((d) => d.lot_type === lotType)
    .slice()
    .sort((a, b) => a.sort_order - b.sort_order || a.title.localeCompare(b.title, 'ru'))
}

async function load() {
  items.value = await auth.authApi('/admin/required-document-types')
}

function startCreate() {
  Object.assign(form, empty())
  editing.value = true
  error.value = ''
}

function startEdit(d) {
  Object.assign(form, {
    id: d.id,
    lot_type: d.lot_type,
    code: d.code,
    title: d.title,
    sort_order: d.sort_order,
    active: !!d.active,
  })
  editing.value = true
  error.value = ''
}

async function remove(d) {
  if (!confirm(`Убрать поле «${d.title}» для этого типа лота? Уже загруженные файлы останутся у лотов как дополнительные.`)) {
    return
  }
  error.value = ''
  try {
    await auth.authApi(`/admin/required-document-types/${d.id}`, { method: 'DELETE' })
    if (form.id === d.id) editing.value = false
    await load()
  } catch (e) {
    error.value = e.message
  }
}

async function save() {
  saving.value = true
  error.value = ''
  try {
    if (form.id) {
      await auth.authApi(`/admin/required-document-types/${form.id}`, {
        method: 'PUT',
        body: {
          title: form.title.trim(),
          sort_order: Number(form.sort_order) || 0,
          active: !!form.active,
        },
      })
    } else {
      await auth.authApi('/admin/required-document-types', {
        method: 'POST',
        body: {
          lot_type: form.lot_type,
          code: form.code.trim(),
          title: form.title.trim(),
          sort_order: Number(form.sort_order) || 0,
        },
      })
    }
    editing.value = false
    await load()
  } catch (e) {
    error.value = e.message
  } finally {
    saving.value = false
  }
}

onMounted(async () => {
  try { await load() } catch (e) { error.value = e.message }
})
</script>

<style scoped>
.check-row {
  flex-direction: row !important;
  align-items: center;
  gap: 0.6rem;
}
.check-row input[type='checkbox'] {
  width: auto;
  margin: 0;
  flex-shrink: 0;
}
</style>
