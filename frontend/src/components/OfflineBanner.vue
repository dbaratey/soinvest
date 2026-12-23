<template>
  <div v-if="visible" class="offline-banner" role="status" aria-live="polite">
    <strong>Нет интернета</strong>
    <span>Проверьте соединение — действия и загрузка данных временно недоступны.</span>
  </div>
</template>

<script setup>
import { onMounted, onUnmounted, ref } from 'vue'

const visible = ref(typeof navigator !== 'undefined' ? !navigator.onLine : false)

function sync() {
  visible.value = !navigator.onLine
}

onMounted(() => {
  window.addEventListener('online', sync)
  window.addEventListener('offline', sync)
  sync()
})

onUnmounted(() => {
  window.removeEventListener('online', sync)
  window.removeEventListener('offline', sync)
})
</script>
