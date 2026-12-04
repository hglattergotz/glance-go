<template>
  <GlanceCard variant="standard" class="condition-card">
    <div class="condition-header">
      <span class="condition-icon">{{ icon }}</span>
      <span class="condition-title">{{ title }}</span>
    </div>
    <div class="condition-value">{{ value }}</div>
    <div v-if="subtitle" class="condition-subtitle">{{ subtitle }}</div>
  </GlanceCard>
</template>

<script setup lang="ts">
import GlanceCard from '~/components/GlanceCard.vue'

defineProps<{
  icon: string
  title: string
  value: string
  subtitle?: string
}>()
</script>

<style scoped>
/* Layout styles (GlanceCard handles background, padding, border-radius) */
.condition-card {
  display: flex;
  flex-direction: column;
  gap: clamp(0.25rem, 0.5vw, 0.5rem);
  justify-content: center;
}

.condition-header {
  display: flex;
  align-items: center;
  gap: clamp(0.25rem, 0.5vw, 0.5rem);
}

.condition-icon {
  font-size: clamp(1rem, 2vw, 1.5rem);
}

.condition-title {
  font-size: clamp(0.75rem, 1.4vw, 1rem);
  color: var(--color-text-secondary, rgba(255, 255, 255, 0.7));
  text-transform: uppercase;
  letter-spacing: 0.05em;
}

.condition-value {
  font-size: clamp(1.25rem, 2.5vw, 2rem);
  font-weight: 500;
  color: var(--color-text, white);
  line-height: 1.2;
}

.condition-subtitle {
  font-size: clamp(0.75rem, 1.4vw, 1rem);
  color: var(--color-text-secondary, rgba(255, 255, 255, 0.7));
}
</style>
