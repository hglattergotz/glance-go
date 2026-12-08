<template>
  <div class="settings-page overflow-y-auto" data-testid="settings-page">
    <!-- Success Toast -->
    <div 
      v-if="showSuccessToast" 
      class="fixed top-16 right-4 z-50 bg-green-600 text-white px-4 py-2 rounded-lg shadow-lg transition-all duration-300"
      data-testid="success-toast"
    >
      ✓ Settings saved successfully!
    </div>
    <div 
      v-if="showErrorToast" 
      class="fixed top-16 right-4 z-50 bg-red-600 text-white px-4 py-2 rounded-lg shadow-lg transition-all duration-300"
      data-testid="error-toast"
    >
      Failed to save settings
    </div>

    <!-- Loading state -->
    <div v-if="loading" class="text-center py-8" data-testid="loading-state">
      <div class="animate-spin rounded-full h-8 w-8 border-b-2 border-blue-600 mx-auto mb-4"></div>
      <p class="text-dark-text-secondary">Loading configuration...</p>
    </div>

    <div v-else class="p-4 space-y-6">
      <!-- Display Settings Section -->
      <section class="bg-dark-surface rounded-lg shadow-md p-4 border border-dark-border" data-testid="display-settings-section">
        <h2 class="text-lg font-semibold text-dark-text mb-4">Display Settings</h2>
        <div class="space-y-5">
          <!-- Screensaver Timeout -->
          <div>
            <label class="block text-sm font-medium text-dark-text-secondary mb-3">Screensaver Timeout</label>
            <div class="flex bg-dark-border rounded-lg p-1">
              <button
                v-for="option in timeoutOptions"
                :key="option.value"
                @click="selectTimeout(option.value)"
                :class="[
                  'flex-1 py-2 px-3 text-sm font-medium rounded-md transition-colors',
                  displaySettings.screensaverTimeout === option.value
                    ? 'bg-blue-500 text-white shadow-sm'
                    : 'text-dark-text-secondary hover:bg-dark-bg'
                ]"
                :data-testid="`timeout-option-${option.value}`"
              >
                {{ option.label }}
              </button>
            </div>
          </div>

          <!-- Screensaver Module -->
          <div>
            <label class="block text-sm font-medium text-dark-text-secondary mb-2">Screensaver Module</label>
            <select 
              v-model="displaySettings.screensaverModule"
              @change="updateScreensaverModule"
              class="w-full px-3 py-2 border border-dark-border rounded-md focus:outline-none focus:ring-2 focus:ring-blue-500 bg-dark-bg text-dark-text"
              data-testid="screensaver-module-select"
            >
              <option value="clock">Clock</option>
              <option value="slideshow">Slideshow</option>
            </select>
          </div>
        </div>
      </section>
    </div>
  </div>
</template>

<script setup lang="ts">
/**
 * SettingsPage - Full-page settings component for PWA navigation
 * 
 * Displays settings in a scrollable page format between TopHeaderBar and BottomTabBar.
 * Contains Display Settings section.
 * Auto-saves on any setting change.
 * 
 * Requirements: 5.1, 5.2, 5.3, 5.4, 5.5
 */

const { config, loading, saveDisplaySettings, saveModuleConfig } = useGlanceConfig()

const showSuccessToast = ref(false)
const showErrorToast = ref(false)

const displaySettings = ref({
  screensaverTimeout: 300,
  screensaverModule: 'clock'
})

const timeoutOptions = [
  { label: '3 min', value: 180 },
  { label: '5 min', value: 300 },
  { label: '7 min', value: 420 },
  { label: '10 min', value: 600 }
]

const flash = (toast: Ref<boolean>) => {
  toast.value = true
  setTimeout(() => {
    toast.value = false
  }, 3000)
}

/**
 * Select screensaver timeout - auto-save on change
 * Validates: Requirements 5.5
 */
const selectTimeout = async (value: number) => {
  displaySettings.value.screensaverTimeout = value
  try {
    await saveDisplaySettings({
      screensaverTimeout: value
    })
    flash(showSuccessToast)
  } catch (error) {
    console.error('Failed to save screensaver timeout:', error)
    flash(showErrorToast)
  }
}

/**
 * Update screensaver module - auto-save on change
 * If clock is selected and its detail view is disabled, enable it automatically
 * Validates: Requirements 5.5
 */
const updateScreensaverModule = async () => {
  try {
    const selectedModule = displaySettings.value.screensaverModule
    
    // If clock is selected as screensaver, ensure its detail view is enabled
    if (selectedModule === 'clock') {
      const clockConfig = config.value?.modules?.clock
      if (clockConfig && !clockConfig.showDetailView) {
        // Enable clock detail view
        await saveModuleConfig('clock', {
          ...clockConfig,
          showDetailView: true
        })
      }
    }
    
    await saveDisplaySettings({
      screensaverModule: selectedModule
    })
    flash(showSuccessToast)
  } catch (error) {
    console.error('Failed to save screensaver module:', error)
    flash(showErrorToast)
  }
}

/**
 * Sync local state with config when config loads or changes
 */
const syncFromConfig = () => {
  if (config.value?.display) {
    displaySettings.value = {
      screensaverTimeout: config.value.display.screensaverTimeout,
      screensaverModule: config.value.display.screensaverModule
    }
  }
}

// Watch for config changes and sync local state
watch(() => config.value, (newConfig) => {
  if (newConfig) {
    syncFromConfig()
  }
}, { immediate: true, deep: true })
</script>

<style scoped>
.settings-page {
  height: 100%;
}
</style>
