<template>
  <div class="h-screen w-screen overflow-hidden bg-dark-bg">
    <SwipeContainer />
    <!-- Location debug panel - enable by setting display.debugMode: true in config.json -->
    <LocationDebugPanel />
  </div>
</template>

<script setup>
import SwipeContainer from '~/components/SwipeContainer.vue'
import LocationDebugPanel from '~/components/LocationDebugPanel.vue'
import { useLocationService } from '~/composables/useLocationService'

// Global app setup
useHead({
  title: 'Glance - Information Hub',
  meta: [
    { name: 'viewport', content: 'width=device-width, initial-scale=1, user-scalable=no' },
    { name: 'apple-mobile-web-app-capable', content: 'yes' },
    { name: 'apple-mobile-web-app-status-bar-style', content: 'black-translucent' }
  ]
})

// Initialize location service for automatic location detection
// This runs in the background and updates location when device moves
const locationService = useLocationService()

onMounted(() => {
  // Start location service when app loads
  locationService.initialize()
})

onUnmounted(() => {
  // Cleanup when app is destroyed
  locationService.cleanup()
})
</script>
