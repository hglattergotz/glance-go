<template>
  <div class="hourly-forecast-section">
    <div class="hourly-forecast-title">Hourly Forecast</div>
    <div 
      class="hourly-forecast-strip"
      ref="scrollContainer"
      @touchstart="handleTouchStart"
      @touchmove="handleTouchMove"
      @touchend="handleTouchEnd"
    >
      <div 
        v-for="(hour, index) in hourlyData" 
        :key="hour.time"
        class="hourly-item"
        :class="{ 'hourly-item-now': hour.isNow }"
      >
        <div class="hourly-temp">{{ hour.temperature }}°</div>
        <WeatherIcon :icon="hour.icon" size="medium" />
        <div class="hourly-time">{{ formatHourlyTime(hour.time, hour.isNow) }}</div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import WeatherIcon from './WeatherIcon.vue'
import { formatISOHour } from '~/utils/timeFormat'

interface HourlyForecast {
  time: string
  temperature: number
  icon: string
  isNow?: boolean
}

const props = defineProps<{
  hourly: HourlyForecast[]
  timeFormat: '12h' | '24h'
}>()

// Take only the first 24 hours
const hourlyData = computed(() => props.hourly.slice(0, 24))

const formatHourlyTime = (timeStr: string, isNow?: boolean) => {
  if (isNow) return 'Now'
  return formatISOHour(timeStr, props.timeFormat)
}

// Touch handling for horizontal scrolling
const scrollContainer = ref<HTMLElement | null>(null)
const touchStartX = ref(0)
const touchStartY = ref(0)
const scrollStartLeft = ref(0)

const handleTouchStart = (e: TouchEvent) => {
  if (!scrollContainer.value) return
  touchStartX.value = e.touches[0].clientX
  touchStartY.value = e.touches[0].clientY
  scrollStartLeft.value = scrollContainer.value.scrollLeft
}

const handleTouchMove = (e: TouchEvent) => {
  if (!scrollContainer.value) return
  
  const deltaX = touchStartX.value - e.touches[0].clientX
  const deltaY = Math.abs(touchStartY.value - e.touches[0].clientY)
  
  // Only scroll horizontally if movement is primarily horizontal
  if (Math.abs(deltaX) > deltaY) {
    e.preventDefault()
    e.stopPropagation()
    scrollContainer.value.scrollLeft = scrollStartLeft.value + deltaX
  }
}

const handleTouchEnd = () => {
  touchStartX.value = 0
  touchStartY.value = 0
  scrollStartLeft.value = 0
}
</script>

<style scoped>
/* Section container - no background, just layout */
.hourly-forecast-section {
  display: flex;
  flex-direction: column;
  gap: clamp(0.5rem, 1vw, 0.75rem);
  flex-shrink: 0;
}

/* Title sits outside the card */
.hourly-forecast-title {
  font-size: clamp(0.875rem, 1.5vw, 1.25rem);
  color: var(--color-text-secondary, rgba(255, 255, 255, 0.7));
  text-transform: uppercase;
  letter-spacing: 0.1em;
}

/* Card styling only on the strip itself */
.hourly-forecast-strip {
  display: flex;
  gap: clamp(0.75rem, 1.5vw, 1.25rem);
  overflow-x: auto;
  overflow-y: hidden;
  -webkit-overflow-scrolling: touch;
  scrollbar-width: none;
  -ms-overflow-style: none;
  background: rgba(255, 255, 255, 0.05);
  border-radius: clamp(0.75rem, 1.5vw, 1.5rem);
  padding: clamp(1rem, 2vw, 1.5rem);
}

.hourly-forecast-strip::-webkit-scrollbar {
  display: none;
}

.hourly-item {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: clamp(0.25rem, 0.5vw, 0.5rem);
  min-width: clamp(3rem, 6vw, 4.5rem);
  flex-shrink: 0;
  padding: clamp(0.5rem, 1vw, 0.75rem);
  border-radius: clamp(0.5rem, 1vw, 0.75rem);
  transition: background 0.2s ease;
}

.hourly-item-now {
  background: var(--color-card-highlighted, rgba(255, 255, 255, 0.1));
}

.hourly-temp {
  font-size: clamp(1rem, 2vw, 1.5rem);
  font-weight: 500;
  color: var(--color-text, white);
}

.hourly-time {
  font-size: clamp(0.75rem, 1.4vw, 1rem);
  color: var(--color-text-secondary, rgba(255, 255, 255, 0.7));
  white-space: nowrap;
}
</style>
