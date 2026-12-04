<template>
  <div class="space-y-6">
    <!-- Time Format -->
    <div>
      <label class="block text-sm font-medium text-dark-text-secondary mb-3">Time Format</label>
      <div class="flex bg-dark-border rounded-lg p-1">
        <button
          v-for="option in timeFormatOptions"
          :key="option.value"
          @click="updateTimeFormat(option.value)"
          :class="[
            'flex-1 py-3 px-4 min-h-[44px] text-sm font-medium rounded-md transition-colors',
            settings.timeFormat === option.value
              ? 'bg-blue-500 text-white shadow-sm'
              : 'text-dark-text-secondary hover:bg-dark-bg'
          ]"
        >
          {{ option.label }}
        </button>
      </div>
    </div>

    <!-- Show Detail View Toggle -->
    <div class="flex items-center justify-between">
      <div>
        <label class="block text-sm font-medium text-dark-text-secondary">Show Detail View</label>
        <p class="text-xs text-dark-text-secondary mt-1">Enable full-screen clock display (useful as a screen saver)</p>
      </div>
      <label class="inline-flex items-center cursor-pointer min-w-[44px] min-h-[44px] justify-center">
        <input 
          type="checkbox"
          :checked="settings.showDetailView"
          @change="toggleDetailView"
          class="sr-only peer"
        />
        <div class="relative w-11 h-6 bg-gray-600 peer-focus:outline-none peer-focus:ring-4 peer-focus:ring-blue-300 rounded-full peer peer-checked:after:translate-x-full peer-checked:after:border-white after:content-[''] after:absolute after:top-[2px] after:left-[2px] after:bg-white after:border-gray-300 after:border after:rounded-full after:h-5 after:w-5 after:transition-all peer-checked:bg-blue-600"></div>
      </label>
    </div>

  </div>
</template>

<script setup>
import { ref, onMounted, watch } from 'vue'

const props = defineProps({
  config: {
    type: Object,
    default: () => ({ timeFormat: '24h', showDetailView: false })
  }
})

const emit = defineEmits(['update:config'])

const settings = ref({
  timeFormat: '24h',
  showDetailView: false
})

// Watch for prop changes and update settings
watch(() => props.config, (newConfig) => {
  if (newConfig) {
    settings.value = {
      timeFormat: newConfig.timeFormat || '24h',
      showDetailView: newConfig.showDetailView ?? false
    }
  }
}, { immediate: true, deep: true })

// Load module config on mount if not provided via props
onMounted(async () => {
  if (!props.config || !props.config.timeFormat) {
    try {
      const moduleConfig = await $fetch('/api/config/clock')
      if (moduleConfig.config) {
        settings.value = {
          timeFormat: moduleConfig.config.timeFormat || '24h',
          showDetailView: moduleConfig.config.showDetailView ?? false
        }
      }
    } catch (error) {
      console.error('Failed to load clock config:', error)
    }
  }
})

const timeFormatOptions = [
  { label: '12 Hour (AM/PM)', value: '12h' },
  { label: '24 Hour', value: '24h' }
]

const updateTimeFormat = async (timeFormat) => {
  settings.value.timeFormat = timeFormat
  await saveConfig()
}

const toggleDetailView = async () => {
  const newValue = !settings.value.showDetailView
  settings.value.showDetailView = newValue
  
  // If turning off detail view, check if clock is currently the screensaver
  // and switch to slideshow if so
  if (!newValue) {
    try {
      // Fetch current config directly from API to ensure we have latest state
      const currentConfig = await $fetch('/api/config')
      if (currentConfig?.display?.screensaverModule === 'clock') {
        // Update screensaver to slideshow
        await $fetch('/api/config', {
          method: 'POST',
          body: {
            display: {
              screensaverModule: 'slideshow'
            }
          }
        })
      }
    } catch (error) {
      console.error('Failed to update screensaver module:', error)
    }
  }
  
  await saveConfig()
}

const saveConfig = async () => {
  try {
    // Emit the updated config to the parent component
    emit('update:config', settings.value)
  } catch (error) {
    console.error('Failed to save clock config:', error)
  }
}
</script>
