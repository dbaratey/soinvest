<template>
  <OfflineBanner />
  <RouterView />
</template>

<script setup>
import { RouterView } from 'vue-router'
import OfflineBanner from './components/OfflineBanner.vue'
</script>
