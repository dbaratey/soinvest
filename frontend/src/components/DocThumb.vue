<template>
  <div class="thumb">
    <button type="button" class="preview" @click="$emit('download', doc)" :title="doc.original_filename">
      <img v-if="previewUrl" :src="previewUrl" :alt="doc.original_filename" />
      <div v-else class="file-fallback">
        <span class="ext">{{ extLabel }}</span>
        <span class="name">{{ doc.original_filename }}</span>
      </div>
    </button>
    <p v-if="showDescription && doc.description" class="desc">{{ doc.description }}</p>
    <p class="name-line">{{ doc.original_filename }}</p>
    <div class="actions" v-if="editable">
      <button class="btn secondary" type="button" @click="$emit('download', doc)">Скачать</button>
      <button class="btn danger" type="button" @click="$emit('remove', doc.id)">Удалить</button>
    </div>
    <button v-else class="btn secondary" type="button" @click="$emit('download', doc)">Скачать</button>
  </div>
</template>

<script setup>
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useAuthStore } from '../stores/auth'

const props = defineProps({
  doc: { type: Object, required: true },
  coinvestId: { type: String, required: true },
  editable: { type: Boolean, default: false },
  showDescription: { type: Boolean, default: false },
})

defineEmits(['download', 'remove'])

const auth = useAuthStore()
const previewUrl = ref('')

const extLabel = computed(() => {
  const n = (props.doc.original_filename || '').split('.').pop() || 'FILE'
  return n.toUpperCase().slice(0, 4)
})

async function loadPreview() {
  revoke()
  if (!props.doc.is_image) return
  try {
    const res = await auth.authApi(
      `/coinvests/${props.coinvestId}/documents/${props.doc.id}/file`,
      { raw: true },
    )
    const blob = await res.blob()
    previewUrl.value = URL.createObjectURL(blob)
  } catch {
    previewUrl.value = ''
  }
}

function revoke() {
  if (previewUrl.value) {
    URL.revokeObjectURL(previewUrl.value)
    previewUrl.value = ''
  }
}

onMounted(loadPreview)
watch(() => props.doc.id, loadPreview)
onBeforeUnmount(revoke)
</script>

<style scoped>
.thumb {
  display: flex;
  flex-direction: column;
  gap: 0.35rem;
  min-width: 0;
}
.preview {
  display: block;
  width: 100%;
  aspect-ratio: 1;
  border: 1px solid var(--line);
  border-radius: 10px;
  overflow: hidden;
  background: var(--paper);
  padding: 0;
  cursor: pointer;
}
.preview img {
  width: 100%;
  height: 100%;
  object-fit: cover;
  display: block;
}
.file-fallback {
  height: 100%;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 0.35rem;
  padding: 0.5rem;
  text-align: center;
}
.ext {
  font-weight: 700;
  font-size: 0.85rem;
  color: var(--accent);
}
.name, .name-line, .desc {
  font-size: 0.75rem;
  color: var(--ink-soft);
  margin: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.desc { white-space: normal; display: -webkit-box; -webkit-line-clamp: 2; -webkit-box-orient: vertical; }
.actions { display: flex; gap: 0.35rem; flex-wrap: wrap; }
.actions .btn { padding: 0.35rem 0.55rem; font-size: 0.78rem; }
</style>
