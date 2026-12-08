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
const props = defineProps({
  config: {
    type: Object,
    default: () => ({})
  }
})

const emit = defineEmits(['update:config'])

// Only the fields this form edits. POST /api/config/weather replaces each top-level key it receives.
const settings = ref({
  units: 'imperial' as 'imperial' | 'metric',
  cache: { ttlMinutes: 60 } as Record<string, unknown>
})

watch(() => props.config, (newConfig) => {
  settings.value = {
    units: newConfig?.units || 'imperial',
    cache: { ttlMinutes: 60, ...(newConfig?.cache || {}) }
  }
}, { immediate: true, deep: true })

const setUnits = (units: 'imperial' | 'metric') => {
  settings.value.units = units
  saveSettings()
}

const saveSettings = () => {
  emit('update:config', { units: settings.value.units, cache: { ...settings.value.cache } })
}
</script>
