<template>
  <GlanceCard 
    variant="tight" 
    :padding="cardPadding"
    :highlighted="isToday"
    class="forecast-day-card"
  >
    <!-- Left: Icon + Day/Date -->
    <div class="forecast-left">
      <WeatherIcon :icon="day.icon" size="small" />
      <div class="forecast-day-info">
        <div class="forecast-day-name">{{ dayName }}</div>
        <div class="forecast-day-date">{{ formattedDate }}</div>
      </div>
    </div>
    
    <!-- Middle: Precipitation (if any) -->
    <div class="forecast-middle">
      <div v-if="day.precipChance > 0" class="forecast-precip">
        <span class="precip-icon">{{ day.precipIcon || '💧' }}</span>
        <span class="precip-chance">{{ day.precipChance }}%</span>
      </div>
    </div>
    
    <!-- Right: High/Low stacked -->
    <div class="forecast-temps">
      <div class="temp-high">{{ day.high }}°</div>
      <div class="temp-low">{{ day.low }}°</div>
    </div>
  </GlanceCard>
</template>

<script setup lang="ts">
import { format, parseISO, isToday as checkIsToday } from 'date-fns'
import GlanceCard from '~/components/GlanceCard.vue'
import WeatherIcon from './WeatherIcon.vue'

interface ForecastDay {
  date: string
  high: number
  low: number
  description: string
  icon: string
  precipChance: number
  precipType: string
  precipIcon?: string
}

const props = defineProps<{
  day: ForecastDay
}>()

// Asymmetric padding: tighter vertical, slightly more horizontal
const cardPadding = 'clamp(0.5rem, 1vw, 0.75rem) clamp(0.625rem, 1.25vw, 1rem)'

const parsedDate = computed(() => {
  try {
    return parseISO(props.day.date)
  } catch {
    return new Date()
  }
})

const isToday = computed(() => checkIsToday(parsedDate.value))

const dayName = computed(() => {
  if (isToday.value) return 'Today'
  return format(parsedDate.value, 'EEE')
})

const formattedDate = computed(() => {
  return format(parsedDate.value, 'M/d')
})
</script>

<style scoped>
/* Layout styles (GlanceCard handles background, padding, border-radius, highlighted state) */
.forecast-day-card {
  display: flex;
  align-items: center;
  gap: clamp(0.5rem, 1vw, 0.75rem);
}

/* Left section: Icon + Day/Date */
.forecast-left {
  display: flex;
  align-items: center;
  gap: clamp(0.375rem, 0.75vw, 0.5rem);
  min-width: 0;
}

.forecast-day-info {
  display: flex;
  flex-direction: column;
  min-width: 0;
}

.forecast-day-name {
  font-size: clamp(0.75rem, 1.4vw, 0.9rem);
  font-weight: 500;
  color: var(--color-text, white);
  line-height: 1.2;
}

.forecast-day-date {
  font-size: clamp(0.625rem, 1.1vw, 0.75rem);
  color: var(--color-text-secondary, rgba(255, 255, 255, 0.6));
  line-height: 1.2;
}

/* Middle section: Precipitation */
.forecast-middle {
  flex: 1;
  display: flex;
  justify-content: center;
  min-width: 0;
}

.forecast-precip {
  display: flex;
  align-items: center;
  gap: 0.125rem;
  font-size: clamp(0.625rem, 1.1vw, 0.75rem);
  color: var(--color-text-secondary, rgba(255, 255, 255, 0.7));
}

.precip-icon {
  font-size: clamp(0.75rem, 1.3vw, 0.875rem);
}

.precip-chance {
  white-space: nowrap;
}

/* Right section: Temps stacked */
.forecast-temps {
  display: flex;
  flex-direction: column;
  align-items: flex-end;
  min-width: clamp(1.75rem, 3.5vw, 2.5rem);
}

.temp-high {
  font-size: clamp(0.75rem, 1.4vw, 0.9rem);
  font-weight: 500;
  color: var(--color-text, white);
  line-height: 1.2;
}

.temp-low {
  font-size: clamp(0.625rem, 1.1vw, 0.75rem);
  color: var(--color-text-secondary, rgba(255, 255, 255, 0.6));
  line-height: 1.2;
}
</style>
