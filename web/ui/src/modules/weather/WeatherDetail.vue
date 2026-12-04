<template>
  <div class="h-full w-full">
    <div class="content-boundary weather-detail-container flex flex-col overflow-hidden">
      <!-- Loading State -->
      <div v-if="loading" class="h-full flex items-center justify-center">
        <div class="text-center text-dark-text-secondary">
          <div class="animate-pulse text-2xl mb-4">Loading weather...</div>
          <div class="text-sm">Fetching current conditions and forecast</div>
        </div>
      </div>

      <!-- Error State -->
      <div v-else-if="error" class="h-full flex items-center justify-center">
        <div class="text-center text-dark-text-secondary">
          <div class="text-2xl mb-4">⚠️ Unable to load weather</div>
          <div class="text-sm">{{ error }}</div>
        </div>
      </div>

      <!-- Weather Content -->
      <div v-else-if="weather" class="flex-1 flex min-h-0 weather-layout">
        <!-- Left Column: Location + Forecast Days (25%) -->
        <div class="weather-left-column">
          <!-- Location Header -->
          <div class="weather-location-header">
            <h1 class="weather-location-name">{{ weather.location.city }}</h1>
            <div class="weather-location-state">{{ weather.location.state }}</div>
          </div>
          
          <!-- Forecast Days List -->
          <div 
            class="weather-forecast-list"
            @touchstart="handleForecastTouchStart"
            @touchmove="handleForecastTouchMove"
            @touchend="handleForecastTouchEnd"
          >
            <ForecastDayCard
              v-for="day in weather.forecast"
              :key="day.date"
              :day="day"
            />
          </div>
        </div>

        <!-- Right Column: Current + Hourly + Conditions (75%) -->
        <div class="weather-right-column">
          <!-- Current Conditions Header -->
          <CurrentConditionsHeader
            :current="weather.current"
            :today="weather.today"
            :time-format="weather.timeFormat"
          />

          <!-- Hourly Forecast Strip -->
          <HourlyForecastStrip
            :hourly="weather.hourly"
            :time-format="weather.timeFormat"
          />

          <!-- Current Conditions Section -->
          <div class="weather-conditions-section">
            <div class="weather-conditions-title">Current Conditions</div>
            <div class="weather-conditions-grid">
              <!-- Wind -->
              <ConditionCard
                icon="💨"
                title="Wind"
                :value="`${weather.current.windSpeed} ${weather.units.speed}`"
                :subtitle="`${weather.current.windDirection} ${weather.current.windArrow}`"
              />

              <!-- Humidity -->
              <ConditionCard
                icon="💧"
                title="Humidity"
                :value="`${weather.current.humidity}%`"
                :subtitle="`Dew: ${weather.current.dewPoint}°`"
              />

              <!-- UV Index -->
              <ConditionCard
                icon="☀️"
                title="UV Index"
                :value="String(weather.current.uvIndex)"
                :subtitle="weather.current.uvDescription"
              />

              <!-- Sunrise/Sunset -->
              <ConditionCard
                icon="🌅"
                title="Sun"
                :value="formatSunTime(weather.today.sunrise)"
                :subtitle="formatSunTime(weather.today.sunset)"
              />

              <!-- Alerts (if any) -->
              <ConditionCard
                v-if="weather.alerts && weather.alerts.length > 0"
                icon="⚠️"
                title="Alerts"
                :value="weather.alerts.length + ' Active'"
                :subtitle="weather.alerts[0]?.headline || ''"
              />
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { format, parse } from 'date-fns'
import { useLocationService } from '~/composables/useLocationService'
import ForecastDayCard from './components/ForecastDayCard.vue'
import CurrentConditionsHeader from './components/CurrentConditionsHeader.vue'
import HourlyForecastStrip from './components/HourlyForecastStrip.vue'
import ConditionCard from './components/ConditionCard.vue'

const props = defineProps({
  config: {
    type: Object,
    default: () => ({})
  }
})

const weather = ref<any>(null)
const loading = ref(true)
const error = ref<string | null>(null)

// Touch handling for forecast list scrolling
const forecastTouchStartX = ref(0)
const forecastTouchStartY = ref(0)

const handleForecastTouchStart = (e: TouchEvent) => {
  forecastTouchStartX.value = e.touches[0].clientX
  forecastTouchStartY.value = e.touches[0].clientY
}

const handleForecastTouchMove = (e: TouchEvent) => {
  const deltaX = Math.abs(e.touches[0].clientX - forecastTouchStartX.value)
  const deltaY = Math.abs(e.touches[0].clientY - forecastTouchStartY.value)
  
  // If vertical movement is greater, allow vertical scrolling and stop horizontal propagation
  if (deltaY > deltaX && deltaY > 10) {
    e.stopPropagation()
  }
}

const handleForecastTouchEnd = () => {
  forecastTouchStartX.value = 0
  forecastTouchStartY.value = 0
}

// Format sunrise/sunset times
const formatSunTime = (timeStr: string) => {
  if (!timeStr) return '--:--'
  
  // Get time format from weather data
  const is12h = weather.value?.timeFormat === '12h'
  
  try {
    // Handle ISO format
    if (timeStr.includes('T')) {
      const date = new Date(timeStr)
      return is12h
        ? format(date, 'h:mm a')
        : format(date, 'HH:mm')
    }
    
    // Handle "6:45 AM" format from some APIs
    if (timeStr.includes('AM') || timeStr.includes('PM')) {
      const parsed = parse(timeStr, 'h:mm a', new Date())
      return is12h
        ? format(parsed, 'h:mm a')
        : format(parsed, 'HH:mm')
    }
    
    return timeStr
  } catch {
    return timeStr
  }
}

const fetchWeather = async () => {
  loading.value = true
  error.value = null
  
  try {
    const data = await $fetch('/api/weather')
    weather.value = data
  } catch (err: any) {
    console.error('Failed to fetch weather:', err)
    error.value = err.data?.statusMessage || err.message || 'Failed to load weather data'
  } finally {
    loading.value = false
  }
}

onMounted(() => {
  fetchWeather()
  
  // Refresh weather every 10 minutes
  const interval = setInterval(fetchWeather, 10 * 60 * 1000)

  // Subscribe to location changes - refetch weather when location updates
  const locationService = useLocationService()
  const unsubscribe = locationService.onLocationChange((newLocation) => {
    console.log('[WeatherDetail] Location changed to:', newLocation.city, '- refreshing weather')
    fetchWeather()
  })
  
  onUnmounted(() => {
    clearInterval(interval)
    unsubscribe()
  })
})
</script>

<style scoped>
@import './weather.module.css';

.weather-layout {
  gap: clamp(1rem, 2vw, 2rem);
}

/* Left Column - 25% width */
.weather-left-column {
  width: 25%;
  min-width: 0;
  display: flex;
  flex-direction: column;
  gap: clamp(0.75rem, 1.5vw, 1rem);
  min-height: 0;
}

.weather-location-header {
  flex-shrink: 0;
}

.weather-location-name {
  font-size: clamp(1.5rem, 3vw, 2.5rem);
  font-weight: 500;
  color: var(--color-text, white);
  line-height: 1;
  margin: 0;
  /* Adjust to align top edge with "Now" label on right column */
  margin-top: clamp(-0.5rem, -0.75vw, -0.75rem);
}

.weather-location-state {
  font-size: clamp(0.875rem, 1.5vw, 1.25rem);
  color: var(--color-text-secondary, rgba(255, 255, 255, 0.7));
}

.weather-forecast-list {
  flex: 1;
  display: flex;
  flex-direction: column;
  gap: clamp(0.5rem, 1vw, 0.75rem);
  overflow-y: auto;
  overflow-x: hidden;
  -webkit-overflow-scrolling: touch;
  /* Hide scrollbar but keep scrollable */
  scrollbar-width: none;
  -ms-overflow-style: none;
}

.weather-forecast-list::-webkit-scrollbar {
  display: none;
}

/* Right Column - 75% width */
.weather-right-column {
  width: 75%;
  min-width: 0;
  display: flex;
  flex-direction: column;
  gap: clamp(0.75rem, 1.5vw, 1rem);
  min-height: 0;
}

/* Conditions Section */
.weather-conditions-section {
  flex: 1;
  display: flex;
  flex-direction: column;
  gap: clamp(0.5rem, 1vw, 0.75rem);
  min-height: 0;
}

.weather-conditions-title {
  font-size: clamp(0.875rem, 1.5vw, 1.25rem);
  color: var(--color-text-secondary, rgba(255, 255, 255, 0.7));
  text-transform: uppercase;
  letter-spacing: 0.1em;
  flex-shrink: 0;
}

.weather-conditions-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(clamp(100px, 15vw, 150px), 1fr));
  gap: clamp(0.5rem, 1vw, 0.75rem);
  flex: 1;
}
</style>
