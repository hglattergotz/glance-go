<template>
  <CalendarSummary :config="config" class="h-full" />
</template>

<script setup>
import CalendarSummary from './CalendarSummary.vue'

const props = defineProps({
  config: {
    type: Object,
    default: () => ({})
  }
})
</script>
