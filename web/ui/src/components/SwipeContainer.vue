<template>
  <div 
    ref="container"
    class="relative h-full w-full overflow-hidden"
    @touchstart="handleTouchStart"
    @touchmove="handleTouchMove"
    @touchend="handleTouchEnd"
    @mousedown="handleMouseDown"
    @mousemove="handleMouseMove"
    @mouseup="handleMouseUp"
    @mouseleave="handleMouseUp"
  >
    <!-- Screen Container -->
    <div 
      class="flex h-full transition-transform duration-300 ease-out"
      :style="{ transform: `translateX(-${currentScreen * 100}%)` }"
    >
      <!-- Summary Screen -->
      <div class="w-full h-full flex-shrink-0">
        <SummaryDashboard />
      </div>
      
      <!-- Module Detail Screens -->
      <div 
        v-for="(module, index) in modulesWithDetailView" 
        :key="module.id"
        class="w-full h-full flex-shrink-0"
      >
        <ClockDetail v-if="module.id === 'clock'" :config="module.config" />
        <WeatherDetail v-else-if="module.id === 'weather'" :config="module.config" />
        <CalendarDetail v-else-if="module.id === 'calendar'" :config="module.config" />
        <SlideshowDetail v-else-if="module.id === 'slideshow'" :config="module.config" />
        <RecipeDetail v-else-if="module.id === 'recipe'" :config="module.config" :is-active="currentScreen === index + 1" />
      </div>
    </div>

    <!-- Dot Navigation Indicator -->
    <div class="absolute bottom-6 left-1/2 transform -translate-x-1/2 flex space-x-2 z-50">
      <button
        v-for="(screen, index) in screens"
        :key="index"
        class="dot-nav touch-target"
        :class="{ active: currentScreen === index }"
        @click="goToScreen(index)"
        @touchend="handleDotTouch(index, $event)"
      />
    </div>
  </div>
</template>

<script setup>
import SummaryDashboard from '~/components/SummaryDashboard.vue'
import ClockDetail from '~/modules/clock/ClockDetail.vue'
import WeatherDetail from '~/modules/weather/WeatherDetail.vue'
import CalendarDetail from '~/modules/calendar/CalendarDetail.vue'
import SlideshowDetail from '~/modules/slideshow/SlideshowDetail.vue'
import RecipeDetail from '~/modules/recipe/RecipeDetail.vue'
import { SWIPE_NAVIGATION_KEY } from '~/composables/useSwipeNavigation'

const container = ref()
const currentScreen = ref(0) // Start with summary screen
const touchStartX = ref(0)
const touchStartY = ref(0)
const isDragging = ref(false)
const isHorizontalSwipe = ref(false) // Track if this is a horizontal swipe gesture
const inactivityTimer = ref(null)

const { getEnabledModules, getScreensaverModule, config, isFeatureEnabled } = useGlanceConfig()

const enabledModules = computed(() => getEnabledModules())
const screensaverModule = computed(() => getScreensaverModule())

// Filter modules to only include those that should show their detail view
const modulesWithDetailView = computed(() => {
  return enabledModules.value.filter(module => {
    // Hide recipe module if feature flag is off
    if (module.id === 'recipe' && !isFeatureEnabled('recipes')) {
      return false
    }
    // For clock module, check the showDetailView setting
    if (module.id === 'clock') {
      return module.config?.showDetailView === true
    }
    // All other modules show their detail view by default
    return true
  })
})

// Build screens array: summary + modules with detail views
const screens = computed(() => {
  const screenList = ['summary']
  modulesWithDetailView.value.forEach(module => {
    screenList.push(module.id)
  })
  return screenList
})

// Navigate to a specific module's detail view by module ID
const goToModule = (moduleId) => {
  const screenIndex = screens.value.indexOf(moduleId)
  if (screenIndex !== -1) {
    goToScreen(screenIndex)
  }
}

// Touch/Mouse handlers
// CRITICAL: Only prevent default for horizontal swipes to allow vertical scrolling
const handleTouchStart = (e) => {
  // Don't prevent default initially - we'll only do it if it's a horizontal swipe
  touchStartX.value = e.touches[0].clientX
  touchStartY.value = e.touches[0].clientY
  isDragging.value = false
  isHorizontalSwipe.value = false
  resetInactivityTimer()
}

const handleTouchMove = (e) => {
  if (!touchStartX.value) return
  
  const deltaX = e.touches[0].clientX - touchStartX.value
  const deltaY = e.touches[0].clientY - touchStartY.value
  const absDeltaX = Math.abs(deltaX)
  const absDeltaY = Math.abs(deltaY)
  
  // Determine if this is a horizontal swipe (horizontal movement > vertical)
  // Only prevent default if it's clearly a horizontal swipe to allow vertical scrolling
  if (absDeltaX > absDeltaY && absDeltaX > 10) {
    // This is a horizontal swipe - prevent default to stop scrolling
    if (!isHorizontalSwipe.value) {
      isHorizontalSwipe.value = true
      isDragging.value = true
    }
    e.preventDefault()
  } else if (absDeltaY > absDeltaX && absDeltaY > 10) {
    // This is a vertical scroll - allow it to proceed normally
    // Reset our tracking so we don't interfere
    touchStartX.value = 0
    touchStartY.value = 0
    isDragging.value = false
    isHorizontalSwipe.value = false
    return
  }
  // If movement is too small, don't do anything yet
}

const handleTouchEnd = (e) => {
  // Only process swipe if it was a horizontal swipe
  if (!isHorizontalSwipe.value || !touchStartX.value) {
    // Reset state
    touchStartX.value = 0
    touchStartY.value = 0
    isDragging.value = false
    isHorizontalSwipe.value = false
    return
  }
  
  // Prevent default only for horizontal swipes
  e.preventDefault()
  
  const deltaX = e.changedTouches[0].clientX - touchStartX.value
  const threshold = 50
  
  if (Math.abs(deltaX) > threshold) {
    if (deltaX > 0) {
      // Swipe right - go to previous screen
      goToPreviousScreen()
    } else {
      // Swipe left - go to next screen
      goToNextScreen()
    }
  }
  
  touchStartX.value = 0
  touchStartY.value = 0
  isDragging.value = false
  isHorizontalSwipe.value = false
  resetInactivityTimer()
}

// Mouse handlers for desktop testing
const handleMouseDown = (e) => {
  // Only start tracking if it's a left mouse button click
  if (e.button !== 0) return
  
  touchStartX.value = e.clientX
  touchStartY.value = e.clientY
  isDragging.value = false
  resetInactivityTimer()
}

const handleMouseMove = (e) => {
  if (!touchStartX.value) return
  
  const deltaX = e.clientX - touchStartX.value
  const deltaY = e.clientY - touchStartY.value
  
  // Require more significant movement to start dragging
  if (Math.abs(deltaX) > Math.abs(deltaY) && Math.abs(deltaX) > 20) {
    isDragging.value = true
  }
}

const handleMouseUp = (e) => {
  // Only process if we were actually dragging and it was a left mouse button
  if (!isDragging.value || !touchStartX.value || e.button !== 0) {
    // Reset state even if not dragging
    touchStartX.value = 0
    touchStartY.value = 0
    isDragging.value = false
    return
  }
  
  // Check if mouse is near browser UI areas (top 20px or right 20px)
  const isNearBrowserUI = e.clientY < 20 || e.clientX > window.innerWidth - 20
  
  if (isNearBrowserUI) {
    touchStartX.value = 0
    touchStartY.value = 0
    isDragging.value = false
    return
  }
  
  const deltaX = e.clientX - touchStartX.value
  const threshold = 80 // Increased threshold to prevent accidental triggers
  
  if (Math.abs(deltaX) > threshold) {
    if (deltaX > 0) {
      goToPreviousScreen()
    } else {
      goToNextScreen()
    }
  }
  
  touchStartX.value = 0
  touchStartY.value = 0
  isDragging.value = false
  resetInactivityTimer()
}

// Navigation methods
const goToScreen = (index) => {
  if (index >= 0 && index < screens.value.length) {
    currentScreen.value = index
    resetInactivityTimer()
  }
}

// Handle touch events on navigation dots
// This ensures dots work on touch devices even when preventDefault is used elsewhere
const handleDotTouch = (index, e) => {
  // Prevent the touch from triggering swipe navigation
  e.stopPropagation()
  // Navigate to the screen
  goToScreen(index)
}

const goToNextScreen = () => {
  const nextIndex = (currentScreen.value + 1) % screens.value.length
  goToScreen(nextIndex)
}

const goToPreviousScreen = () => {
  const prevIndex = currentScreen.value === 0 ? screens.value.length - 1 : currentScreen.value - 1
  goToScreen(prevIndex)
}

// Inactivity timer for screensaver
const startInactivityTimer = () => {
  resetInactivityTimer()
}

// Track if inactivity timer is paused (e.g., when recipe viewer is open)
const isTimerPaused = ref(false)

const resetInactivityTimer = () => {
  if (inactivityTimer.value) {
    clearTimeout(inactivityTimer.value)
  }
  
  // Don't start timer if paused
  if (isTimerPaused.value) {
    return
  }
  
  const timeout = config.value?.display.screensaverTimeout || 300
  if (timeout > 0) {
    inactivityTimer.value = setTimeout(() => {
      // Navigate to screensaver module
      if (screensaverModule.value) {
        const screensaverIndex = screens.value.indexOf(screensaverModule.value.id)
        if (screensaverIndex !== -1) {
          goToScreen(screensaverIndex)
        }
      }
    }, timeout * 1000)
  }
}

/**
 * Pause the inactivity timer (e.g., when recipe viewer is open)
 * Call resetInactivityTimer() to resume
 */
const pauseInactivityTimer = () => {
  isTimerPaused.value = true
  if (inactivityTimer.value) {
    clearTimeout(inactivityTimer.value)
    inactivityTimer.value = null
  }
}

/**
 * Resume and reset the inactivity timer after it was paused
 */
const resumeInactivityTimer = () => {
  isTimerPaused.value = false
  resetInactivityTimer()
}

// Provide navigation function and timer control for child components
provide(SWIPE_NAVIGATION_KEY, { goToModule, resetInactivityTimer: resumeInactivityTimer, pauseInactivityTimer })

// The first timer is armed before config loads, with the 300 second fallback.
watch(() => config.value?.display?.screensaverTimeout, () => resetInactivityTimer())

// Comprehensive user activity detection
const setupActivityListeners = () => {
  const resetTimer = () => {
    resetInactivityTimer()
  }

  // Keyboard events (only in development)
  const handleKeydown = (e) => {
    resetTimer()
    
    if (process.env.NODE_ENV === 'development') {
      switch (e.key) {
        case 'ArrowLeft':
          goToPreviousScreen()
          break
        case 'ArrowRight':
          goToNextScreen()
          break
      }
    }
  }

  // Mouse events
  const handleMouseActivity = () => resetTimer()
  
  // Touch events
  const handleTouchActivity = () => resetTimer()
  
  // Scroll events
  const handleScroll = () => resetTimer()
  
  // Focus events (when user switches back to tab)
  const handleFocus = () => resetTimer()

  // Add all event listeners
  window.addEventListener('keydown', handleKeydown)
  window.addEventListener('mousedown', handleMouseActivity)
  window.addEventListener('mousemove', handleMouseActivity)
  window.addEventListener('mouseup', handleMouseActivity)
  window.addEventListener('touchstart', handleTouchActivity)
  window.addEventListener('touchmove', handleTouchActivity)
  window.addEventListener('touchend', handleTouchActivity)
  window.addEventListener('scroll', handleScroll)
  window.addEventListener('focus', handleFocus)
  window.addEventListener('visibilitychange', handleFocus)

  // Return cleanup function
  return () => {
    window.removeEventListener('keydown', handleKeydown)
    window.removeEventListener('mousedown', handleMouseActivity)
    window.removeEventListener('mousemove', handleMouseActivity)
    window.removeEventListener('mouseup', handleMouseActivity)
    window.removeEventListener('touchstart', handleTouchActivity)
    window.removeEventListener('touchmove', handleTouchActivity)
    window.removeEventListener('touchend', handleTouchActivity)
    window.removeEventListener('scroll', handleScroll)
    window.removeEventListener('focus', handleFocus)
    window.removeEventListener('visibilitychange', handleFocus)
  }
}

onMounted(() => {
  // Setup comprehensive activity listeners
  const cleanupActivityListeners = setupActivityListeners()
  
  // Start inactivity timer
  startInactivityTimer()
  
  onUnmounted(() => {
    cleanupActivityListeners()
    if (inactivityTimer.value) {
      clearTimeout(inactivityTimer.value)
    }
  })
})
</script>
