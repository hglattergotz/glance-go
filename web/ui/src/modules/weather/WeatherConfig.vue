<template>
  <div class="space-y-6">
    <!-- Temperature Units -->
    <div>
      <label class="block text-sm font-medium text-dark-text-secondary mb-3">Temperature Units</label>
      <div class="flex bg-dark-border rounded-lg p-1">
        <button
          @click="setUnits('imperial')"
          :class="[
            'flex-1 py-3 px-4 min-h-[44px] text-sm font-medium rounded-md transition-colors',
            settings.units === 'imperial'
              ? 'bg-blue-500 text-white shadow-sm'
              : 'text-dark-text-secondary hover:bg-dark-bg'
          ]"
        >
          °F Fahrenheit
        </button>
        <button
          @click="setUnits('metric')"
          :class="[
            'flex-1 py-3 px-4 min-h-[44px] text-sm font-medium rounded-md transition-colors',
            settings.units === 'metric'
              ? 'bg-blue-500 text-white shadow-sm'
              : 'text-dark-text-secondary hover:bg-dark-bg'
          ]"
        >
          °C Celsius
        </button>
      </div>
    </div>

    <!-- Data Refresh -->
    <div>
      <label class="block text-sm font-medium text-dark-text-secondary mb-3">Data Refresh</label>
      <select 
        v-model="settings.cache.ttlMinutes" 
        @change="saveSettings" 
        class="w-full py-3 px-4 min-h-[44px] bg-dark-border border border-dark-border rounded-lg text-dark-text text-sm focus:outline-none focus:ring-2 focus:ring-blue-500"
      >
        <option :value="30">30 minutes</option>
        <option :value="60">1 hour</option>
        <option :value="120">2 hours</option>
      </select>
      <p class="text-xs text-dark-text-secondary mt-2">
        Weather data is cached to reduce API calls. Lower values mean fresher data but more API usage.
      </p>
    </div>
  </div>
</template>

<script setup lang="ts">
import type { WeatherConfig } from './config'

const props = defineProps({
  config: {
    type: Object,
    default: () => ({})
  }
})

const emit = defineEmits(['update:config'])

// Local state
const settings = ref<WeatherConfig>({
  enabled: true,
  tile: 'small-2',
  units: 'imperial',
  location: {
    latitude: 0,
    longitude: 0,
    city: '',
    state: '',
    country: '',
    lastUpdated: ''
  },
  cache: {
    ttlMinutes: 60
  }
})


// Initialize settings from props
onMounted(() => {
  if (props.config) {
    settings.value = {
      ...settings.value,
      ...props.config,
      location: {
        ...settings.value.location,
        ...(props.config.location || {})
      },
      cache: {
        ...settings.value.cache,
        ...(props.config.cache || {})
      }
    }
  }
})

// Watch for config changes from parent
watch(() => props.config, (newConfig) => {
  if (newConfig) {
    settings.value = {
      ...settings.value,
      ...newConfig,
      location: {
        ...settings.value.location,
        ...(newConfig.location || {})
      },
      cache: {
        ...settings.value.cache,
        ...(newConfig.cache || {})
      }
    }
  }
}, { deep: true })

// Set temperature units
const setUnits = async (units: 'imperial' | 'metric') => {
  settings.value.units = units
  await saveSettings()
}

// Save all settings
const saveSettings = async () => {
  try {
    await $fetch('/api/config/weather', {
      method: 'POST',
      body: settings.value
    })
    emit('update:config', settings.value)
  } catch (err: any) {
    console.error('Failed to save settings:', err)
  }
}
</script>
