<template>
  <div class="h-screen w-full flex content-buffer" :style="{ padding: 'clamp(1rem, 2vw, 2rem)', gap: 'clamp(1rem, 1.5vw, 2.5rem)' }">
    <!-- Left Column - Small Tiles -->
    <div class="w-1/3 flex flex-col h-full min-h-0" :style="{ gap: 'clamp(1rem, 1.5vw, 2.5rem)' }">
      <!-- Small Tile 1 -->
      <div class="flex-1 min-h-0 flex">
        <ClockTile v-if="smallTile1?.id === 'clock'" :config="smallTile1.config" class="w-full h-full" />
        <WeatherTile v-else-if="smallTile1?.id === 'weather'" :config="smallTile1.config" class="w-full h-full" />
        <GlanceCard v-else variant="relaxed" class="flex items-center justify-center text-dark-text-secondary w-full h-full">
          No module assigned
        </GlanceCard>
      </div>
      
      <!-- Small Tile 2 -->
      <div class="flex-1 min-h-0 flex">
        <ClockTile v-if="smallTile2?.id === 'clock'" :config="smallTile2.config" class="w-full h-full" />
        <WeatherTile v-else-if="smallTile2?.id === 'weather'" :config="smallTile2.config" class="w-full h-full" />
        <GlanceCard v-else variant="relaxed" class="flex items-center justify-center text-dark-text-secondary w-full h-full">
          No module assigned
        </GlanceCard>
      </div>
    </div>
    
    <!-- Right Column - Large Tile -->
    <div class="w-2/3 h-full min-h-0 flex">
      <WeatherTile v-if="largeTile?.id === 'weather'" :config="largeTile.config" class="w-full h-full" />
      <CalendarTile v-else-if="largeTile?.id === 'calendar'" :config="largeTile.config" class="w-full h-full" />
      <GlanceCard v-else variant="relaxed" class="h-full w-full flex items-center justify-center text-dark-text-secondary">
        No module assigned
      </GlanceCard>
    </div>
  </div>
</template>

<script setup>
import GlanceCard from '~/components/GlanceCard.vue'
import ClockTile from '~/modules/clock/ClockTile.vue'
import WeatherTile from '~/modules/weather/WeatherTile.vue'
import CalendarTile from '~/modules/calendar/CalendarTile.vue'

const { getEnabledModules } = useGlanceConfig()

const enabledModules = computed(() => getEnabledModules())

// Assign modules to tiles based on their tile configuration
const smallTile1 = computed(() => {
  return enabledModules.value.find(module => module.config.tile === 'small-1')
})

const smallTile2 = computed(() => {
  return enabledModules.value.find(module => module.config.tile === 'small-2')
})

const largeTile = computed(() => {
  return enabledModules.value.find(module => module.config.tile === 'large')
})
</script>
