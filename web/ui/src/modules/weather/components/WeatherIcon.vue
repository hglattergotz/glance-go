<template>
  <span class="weather-icon" :class="sizeClass">{{ icon }}</span>
</template>

<script setup lang="ts">
/**
 * WeatherIcon Component
 * Displays weather condition as an emoji icon
 * Used throughout the weather module for consistency
 */

const props = defineProps<{
  icon: string  // Emoji icon from API response
  size?: 'small' | 'medium' | 'large' | 'xlarge'
}>()

const sizeClass = computed(() => {
  switch (props.size) {
    case 'small':
      return 'weather-icon-small'
    case 'large':
      return 'weather-icon-large'
    case 'xlarge':
      return 'weather-icon-xlarge'
    default:
      return 'weather-icon-medium'
  }
})
</script>

<style scoped>
.weather-icon {
  display: inline-block;
  line-height: 1;
}

.weather-icon-small {
  font-size: clamp(1rem, 2vw, 1.5rem);
}

.weather-icon-medium {
  font-size: clamp(1.5rem, 3vw, 2.5rem);
}

.weather-icon-large {
  font-size: clamp(2.5rem, 5vw, 4rem);
}

.weather-icon-xlarge {
  font-size: clamp(4rem, 8vw, 6rem);
}
</style>
