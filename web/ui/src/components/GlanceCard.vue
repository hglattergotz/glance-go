<template>
  <div 
    class="glance-card"
    :class="[
      `glance-card--${variant}`,
      { 'glance-card--hover': hover },
      { 'glance-card--highlighted': highlighted },
      { 'glance-card--square': aspectRatio === '1' }
    ]"
    :style="customStyles"
  >
    <slot />
  </div>
</template>

<script setup lang="ts">
/**
 * GlanceCard - Reusable card component for consistent styling across the app
 * 
 * Variants:
 * - tight: Compact cards with minimal padding (like ForecastDayCard)
 * - standard: Regular cards (like ConditionCard) - DEFAULT
 * - relaxed: Larger container cards (dashboard tiles)
 * 
 * Usage:
 * <GlanceCard variant="standard">
 *   <!-- content -->
 * </GlanceCard>
 * 
 * With highlighted state (e.g., "Today" or "Now"):
 * <GlanceCard variant="tight" :highlighted="isToday">
 *   <!-- content -->
 * </GlanceCard>
 * 
 * With custom padding override:
 * <GlanceCard variant="tight" padding="clamp(0.5rem, 1vw, 0.75rem) clamp(0.625rem, 1.25vw, 1rem)">
 *   <!-- content -->
 * </GlanceCard>
 */

interface Props {
  /** Card variant controlling padding and border-radius */
  variant?: 'tight' | 'standard' | 'relaxed'
  /** Enable hover effect */
  hover?: boolean
  /** Highlighted state (e.g., for "Today" or "Now" cards) */
  highlighted?: boolean
  /** Aspect ratio (e.g., '1' for square) */
  aspectRatio?: string
  /** Custom padding override (CSS value) */
  padding?: string
  /** Custom border-radius override (CSS value) */
  borderRadius?: string
}

const props = withDefaults(defineProps<Props>(), {
  variant: 'standard',
  hover: false,
  highlighted: false,
  aspectRatio: undefined,
  padding: undefined,
  borderRadius: undefined
})

const customStyles = computed(() => {
  const styles: Record<string, string> = {}
  
  if (props.padding) {
    styles.padding = props.padding
  }
  
  if (props.borderRadius) {
    styles.borderRadius = props.borderRadius
  }
  
  if (props.aspectRatio && props.aspectRatio !== '1') {
    styles.aspectRatio = props.aspectRatio
  }
  
  return styles
})
</script>

<style scoped>
/* Base card styles */
.glance-card {
  background: var(--color-card, rgba(255, 255, 255, 0.05));
  transition: all 0.3s cubic-bezier(0.4, 0, 0.2, 1);
}

/* ============================================
   Variant: tight
   For compact cards like ForecastDayCard
   ============================================ */
.glance-card--tight {
  padding: clamp(0.5rem, 1vw, 0.75rem);
  border-radius: clamp(0.375rem, 0.75vw, 0.625rem);
}

/* ============================================
   Variant: standard (DEFAULT)
   For regular cards like ConditionCard
   ============================================ */
.glance-card--standard {
  padding: clamp(0.75rem, 1.5vw, 1.25rem);
  border-radius: clamp(0.75rem, 1.5vw, 1.25rem);
}

/* ============================================
   Variant: relaxed
   For larger container cards (dashboard tiles)
   ============================================ */
.glance-card--relaxed {
  padding: clamp(1rem, 2vw, 1.5rem);
  border-radius: clamp(1rem, 2.5vw, 3rem);
}

/* ============================================
   Modifiers
   ============================================ */

/* Hover effect (opt-in) */
.glance-card--hover:hover {
  background: var(--color-card-hover, rgba(255, 255, 255, 0.08));
}

/* Highlighted state (for "Today", "Now", active items) */
.glance-card--highlighted {
  background: var(--color-card-highlighted, rgba(255, 255, 255, 0.1));
}

/* Square aspect ratio */
.glance-card--square {
  aspect-ratio: 1;
}
</style>



