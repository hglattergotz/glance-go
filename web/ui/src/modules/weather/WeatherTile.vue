<template>
  <GlanceCard 
    variant="relaxed" 
    class="flex flex-col justify-center items-center h-full w-full weather-tile-tappable"
    @click="navigateToDetail"
  >
    <div v-if="weather" class="text-center">
      <!-- Temperature, Icon, and Description Group -->
      <div class="flex items-center justify-center mb-4">
        <!-- Temperature -->
        <div class="weather-temp font-light">
          {{ weather.current.temperature }}°
        </div>
        
        <!-- Weather Icon -->
        <div class="weather-icon ml-4">
          {{ weather.current.icon }}
        </div>
      </div>
      
      <!-- High/Low -->
      <div class="flex justify-center space-x-4 weather-hilo mb-2">
        <div class="flex items-center">
          <span class="text-dark-text-secondary">H:</span>
          <span class="ml-1 font-medium">{{ weather.today.high }}°</span>
        </div>
        <div class="flex items-center">
          <span class="text-dark-text-secondary">L:</span>
          <span class="ml-1 font-medium">{{ weather.today.low }}°</span>
        </div>
      </div>
      
      <!-- Location -->
      <div class="weather-location text-dark-text-secondary">
        {{ weather.location.displayName || weather.location.city }}
      </div>
    </div>
    
    <div v-else-if="error" class="text-center text-dark-text-secondary">
      <div class="text-xl mb-2">⚠️</div>
      <div class="text-sm">Weather unavailable</div>
    </div>
    
    <div v-else class="text-center text-dark-text-secondary">
      <div class="animate-pulse">Loading weather...</div>
    </div>
  </GlanceCard>
</template>

<script setup lang="ts">
import GlanceCard from '~/components/GlanceCard.vue'
import { useLocationService } from '~/composables/useLocationService'
import { useSwipeNavigation } from '~/composables/useSwipeNavigation'

const props = defineProps({
  config: {
    type: Object,
    default: () => ({})
  }
})

const weather = ref<any>(null)
const error = ref<string | null>(null)

// Navigation to weather detail view
const { goToModule } = useSwipeNavigation()

const navigateToDetail = () => {
  goToModule('weather')
}

const fetchWeather = async () => {
  try {
    const data = await $fetch('/api/weather')
    weather.value = data
    error.value = null
  } catch (err: any) {
    console.error('Failed to fetch weather:', err)
    error.value = err.message || 'Failed to load weather'
  }
}

onMounted(() => {
  fetchWeather()
  
  // Refresh weather every 10 minutes
  const interval = setInterval(fetchWeather, 10 * 60 * 1000)

  // Subscribe to location changes - refetch weather when location updates
  const locationService = useLocationService()
  const unsubscribe = locationService.onLocationChange((newLocation) => {
    console.log('[WeatherTile] Location changed to:', newLocation.city, '- refreshing weather')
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
</style>
