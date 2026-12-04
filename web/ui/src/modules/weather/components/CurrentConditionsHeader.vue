<template>
  <div class="current-conditions-section">
    <!-- Title sits outside the card -->
    <div class="current-now-label">Now - {{ currentTime }}</div>
    
    <!-- Card container -->
    <div class="current-conditions-card">
      <!-- Left side: Temperature, Icon -->
      <div class="current-left">
        <div class="current-temp-row">
          <span class="current-temp">{{ current.temperature }}°</span>
          <WeatherIcon :icon="current.icon" size="large" />
        </div>
      </div>
      
      <!-- Right side: Description, Feels like, High/Low -->
      <div class="current-right">
        <div class="current-description">{{ current.description }}</div>
        <div class="current-feels-like">Feels like {{ current.feelsLike }}°</div>
        <div class="current-high-low">
          <span class="high">H: {{ today.high }}°</span>
          <span class="low">L: {{ today.low }}°</span>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import WeatherIcon from './WeatherIcon.vue'
import { formatTime } from '~/utils/timeFormat'

interface CurrentConditions {
  temperature: number
  feelsLike: number
  description: string
  icon: string
}

interface TodayForecast {
  high: number
  low: number
}

const props = defineProps<{
  current: CurrentConditions
  today: TodayForecast
  timeFormat: '12h' | '24h'
}>()

// Current time display
const currentTime = ref('')

const updateTime = () => {
  currentTime.value = formatTime(new Date(), props.timeFormat)
}

onMounted(() => {
  updateTime()
  // Update every minute
  const interval = setInterval(updateTime, 60000)
  
  onUnmounted(() => {
    clearInterval(interval)
  })
})
</script>

<style scoped>
/* Section container - no background, just layout */
.current-conditions-section {
  display: flex;
  flex-direction: column;
  gap: clamp(0.5rem, 1vw, 0.75rem);
  flex-shrink: 0;
}

/* Title sits outside the card */
.current-now-label {
  font-size: clamp(0.875rem, 1.5vw, 1.25rem);
  color: var(--color-text-secondary, rgba(255, 255, 255, 0.7));
  text-transform: uppercase;
  letter-spacing: 0.1em;
  line-height: 1;
}

/* Card styling */
.current-conditions-card {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: clamp(1rem, 2vw, 1.5rem);
  background: rgba(255, 255, 255, 0.05);
  border-radius: clamp(0.75rem, 1.5vw, 1.5rem);
  gap: clamp(1rem, 2vw, 2rem);
}

.current-left {
  display: flex;
  flex-direction: column;
  gap: clamp(0.25rem, 0.5vw, 0.5rem);
}

.current-temp-row {
  display: flex;
  align-items: center;
  gap: clamp(0.5rem, 1vw, 1rem);
}

.current-temp {
  font-size: clamp(3rem, 6vw, 5rem);
  font-weight: 300;
  line-height: 1;
  color: var(--color-text, white);
}

.current-right {
  display: flex;
  flex-direction: column;
  align-items: flex-end;
  gap: clamp(0.25rem, 0.5vw, 0.5rem);
  text-align: right;
}

.current-description {
  font-size: clamp(1rem, 2vw, 1.5rem);
  color: var(--color-text, white);
  font-weight: 500;
}

.current-feels-like {
  font-size: clamp(0.875rem, 1.5vw, 1.25rem);
  color: var(--color-text-secondary, rgba(255, 255, 255, 0.7));
}

.current-high-low {
  display: flex;
  gap: clamp(0.75rem, 1.5vw, 1.25rem);
  font-size: clamp(0.875rem, 1.5vw, 1.25rem);
}

.high {
  color: var(--color-text, white);
}

.low {
  color: var(--color-text-secondary, rgba(255, 255, 255, 0.7));
}
</style>
