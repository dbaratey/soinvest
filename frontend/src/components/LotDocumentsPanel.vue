<template>
  <div class="lot-docs">
    <p class="muted" v-if="editable">PDF или изображение, до 15 МБ каждый и до 60 МБ файлов за одну загрузку. Можно выбрать несколько файлов сразу.</p>
    <p v-if="error" class="error">{{ error }}</p>

    <div v-for="item in items" :key="item.type.id" class="doc-slot">
      <div class="doc-slot-head">
        <strong>{{ item.type.title }}</strong>
        <span class="badge" :class="item.required ? '' : 'warn'">
          {{ item.required ? 'обязательно' : 'необязательно' }}
        </span>
      </div>
      <div class="doc-grid" v-if="item.documents?.length">
        <DocThumb
          v-for="doc in item.documents"
          :key="doc.id"
          :doc="doc"
          :coinvest-id="coinvestId"
          :editable="editable"
          @download="download"
          @remove="remove"
        />
      </div>
      <p v-else class="meta" :class="item.required ? 'error' : ''">
        {{ item.required ? 'Не загружен' : 'Пока нет файлов' }}
      </p>
      <label v-if="editable" class="btn secondary upload-btn">
        {{ item.documents?.length ? 'Добавить файлы' : 'Загрузить' }}
        <input
          type="file"
          hidden
          multiple
          accept=".pdf,.jpg,.jpeg,.png,.webp,application/pdf,image/*"
          @change="onTypedUpload($event, item.type.id)"
        />
      </label>
    </div>

    <div class="doc-slot extra" v-if="editable || extra.length">
      <div class="doc-slot-head">
        <strong>Дополнительные файлы</strong>
        <span class="badge warn">по желанию</span>
      </div>
      <p class="muted">Любые файлы с кратким описанием (например, фото объекта, договор).</p>
      <div class="doc-grid" v-if="extra.length">
        <DocThumb
          v-for="doc in extra"
          :key="doc.id"
          :doc="doc"
          :coinvest-id="coinvestId"
          :editable="editable"
          show-description
          @download="download"
          @remove="remove"
        />
      </div>
      <template v-if="editable">
        <label>Описание
          <input v-model="extraDescription" placeholder="Например: фото подъезда" />
        </label>
        <label class="btn secondary upload-btn" :class="{ disabled: !extraDescription.trim() || uploading }">
          Добавить файлы
          <input
            type="file"
            hidden
            multiple
            accept=".pdf,.jpg,.jpeg,.png,.webp,application/pdf,image/*"
            :disabled="!extraDescription.trim() || uploading"
            @change="onExtraUpload"
          />
        </label>
      </template>
    </div>

    <p v-if="!items.length && !extra.length && !editable" class="muted">Документов пока нет.</p>
  </div>
</template>

<script setup>
import { computed, onMounted, ref, watch } from 'vue'
import { useAuthStore } from '../stores/auth'
import DocThumb from './DocThumb.vue'
import { documentUploadError } from '../documentUpload'

const props = defineProps({
  coinvestId: { type: String, required: true },
  editable: { type: Boolean, default: false },
})

const emit = defineEmits(['update:ready'])

const auth = useAuthStore()
const items = ref([])
const extra = ref([])
const error = ref('')
const uploading = ref(false)
const extraDescription = ref('')

const ready = computed(() =>
  items.value.every((x) => !x.required || (x.documents && x.documents.length > 0)),
)

watch(ready, (v) => emit('update:ready', v), { immediate: true })

async function load() {
  error.value = ''
  try {
    const res = await auth.authApi(`/coinvests/${props.coinvestId}/documents`)
    items.value = res.items || []
    extra.value = res.extra || []
  } catch (e) {
    items.value = []
    extra.value = []
    error.value = e.message
  }
}

async function uploadFiles(files, { typeId, description }) {
  if (!files?.length) return
  const validationError = documentUploadError(files)
  if (validationError) {
    error.value = validationError
    return
  }
  uploading.value = true
  error.value = ''
  try {
    const fd = new FormData()
    if (typeId) fd.append('required_document_type_id', typeId)
    if (description) fd.append('description', description)
    for (const f of files) fd.append('file', f)
    await auth.authApi(`/coinvests/${props.coinvestId}/documents`, { method: 'POST', formData: fd })
    await load()
  } catch (e) {
    error.value = e.message
  } finally {
    uploading.value = false
  }
}

function onTypedUpload(ev, typeId) {
  const files = [...(ev.target.files || [])]
  ev.target.value = ''
  uploadFiles(files, { typeId })
}

function onExtraUpload(ev) {
  const files = [...(ev.target.files || [])]
  ev.target.value = ''
  const desc = extraDescription.value.trim()
  if (!desc) {
    error.value = 'Укажите описание перед загрузкой'
    return
  }
  uploadFiles(files, { description: desc }).then(() => {
    if (!error.value) extraDescription.value = ''
  })
}

async function remove(docId) {
  if (!confirm('Удалить файл?')) return
  error.value = ''
  try {
    await auth.authApi(`/coinvests/${props.coinvestId}/documents/${docId}`, { method: 'DELETE' })
    await load()
  } catch (e) {
    error.value = e.message
  }
}

async function download(doc) {
  error.value = ''
  try {
    const res = await auth.authApi(`/coinvests/${props.coinvestId}/documents/${doc.id}/file`, { raw: true })
    const blob = await res.blob()
    const url = URL.createObjectURL(blob)
    const a = document.createElement('a')
    a.href = url
    a.download = doc.original_filename || 'document'
    a.click()
    URL.revokeObjectURL(url)
  } catch (e) {
    error.value = e.message
  }
}

onMounted(load)
watch(() => props.coinvestId, load)

defineExpose({ load, ready })
</script>

<style scoped>
.lot-docs { display: flex; flex-direction: column; gap: 1rem; }
.doc-slot {
  padding: 0.85rem 0;
  border-bottom: 1px solid var(--line);
}
.doc-slot:last-child { border-bottom: none; }
.doc-slot-head {
  display: flex;
  align-items: center;
  gap: 0.5rem;
  flex-wrap: wrap;
  margin-bottom: 0.65rem;
}
.doc-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(140px, 1fr));
  gap: 0.75rem;
  margin-bottom: 0.65rem;
}
.upload-btn {
  cursor: pointer;
  margin: 0;
  display: inline-flex;
  width: fit-content;
}
.upload-btn.disabled {
  opacity: 0.5;
  pointer-events: none;
}
</style>
