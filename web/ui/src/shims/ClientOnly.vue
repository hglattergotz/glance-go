<template>
  <slot v-if="ready" />
  <slot v-else name="fallback" />
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'

const ready = ref(false)
onMounted(() => {
  ready.value = true
})
</script>
