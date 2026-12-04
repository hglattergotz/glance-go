<template>
  <!-- Debug panel only shows when enabled in config (display.debugMode: true) -->
  <div v-if="isEnabled" class="location-debug-panel">
    <div class="debug-header">
      <span>📍 Location Debug</span>
    </div>
    <div class="debug-content">
      <div class="debug-row">
        <span class="label">Status:</span>
        <span :class="statusClass">{{ status }}</span>
      </div>
      <div class="debug-row">
        <span class="label">GPS:</span>
        <span>{{ gpsCoords }}</span>
      </div>
      <div class="debug-row">
        <span class="label">Stored:</span>
        <span>{{ storedLocation }}</span>
      </div>
      <div v-if="state?.error" class="debug-row error">
        <span class="label">Error:</span>
        <span>{{ state.error }}</span>
      </div>
      <div class="debug-row">
        <span class="label">Last Check:</span>
        <span>{{ lastCheck }}</span>
      </div>
      
      <button @click="forceCheck" class="check-btn" :disabled="state?.isChecking">
        {{ state?.isChecking ? 'Checking...' : 'Force Check Now' }}
      </button>
      
      <!-- Debug Log -->
      <div class="debug-log-section">
        <div class="debug-log-header">Activity Log:</div>
        <div class="debug-log">
          <div v-for="(log, i) in debugLog" :key="i" class="log-entry">
            {{ log }}
          </div>
          <div v-if="debugLog.length === 0" class="log-entry dim">
            No activity yet...
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { useLocationService } from '~/composables/useLocationService'

const locationService = useLocationService()

// Fetch config to check if debug mode is enabled
// Set display.debugMode: true in config.json to show this panel
const { data: configData } = await useFetch('/api/config')
const isEnabled = computed(() => configData.value?.display?.debugMode === true)

// Access state.value since it's a Ref from useState
const state = computed(() => locationService.state.value)

const debugLog = computed(() => state.value?.debugLog || [])

const status = computed(() => {
  if (!state.value) return 'Loading...'
  if (!state.value.isInitialized) return 'Not initialized'
  if (state.value.isChecking) return 'Checking...'
  if (state.value.error) return 'Error'
  if (state.value.currentLocation) return 'Ready'
  return 'Waiting'
})

const statusClass = computed(() => {
  if (!state.value) return 'status-waiting'
  if (state.value.error) return 'status-error'
  if (state.value.isChecking) return 'status-checking'
  if (state.value.currentLocation) return 'status-ok'
  return 'status-waiting'
})

const gpsCoords = computed(() => {
  if (state.value?.currentLocation) {
    return `${state.value.currentLocation.latitude.toFixed(4)}, ${state.value.currentLocation.longitude.toFixed(4)}`
  }
  return 'Not detected'
})

const storedLocation = computed(() => {
  if (state.value?.currentLocation) {
    return `${state.value.currentLocation.city}, ${state.value.currentLocation.state}`
  }
  return 'None'
})

const lastCheck = computed(() => {
  if (state.value?.lastCheck) {
    return new Date(state.value.lastCheck).toLocaleTimeString()
  }
  return 'Never'
})

const forceCheck = async () => {
  await locationService.checkLocation(true)
}
</script>

<style scoped>
.location-debug-panel {
  position: fixed;
  top: 10px;
  right: 10px;
  background: rgba(0, 0, 0, 0.95);
  border: 1px solid #444;
  border-radius: 8px;
  padding: 12px;
  z-index: 9999;
  font-family: monospace;
  font-size: 11px;
  color: #fff;
  min-width: 280px;
  max-width: 400px;
  max-height: 80vh;
  overflow-y: auto;
}

.debug-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 10px;
  padding-bottom: 8px;
  border-bottom: 1px solid #444;
  font-weight: bold;
  font-size: 13px;
}


.debug-content {
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.debug-row {
  display: flex;
  gap: 8px;
}

.label {
  color: #888;
  min-width: 75px;
}

.status-ok {
  color: #4ade80;
}

.status-checking {
  color: #fbbf24;
}

.status-error {
  color: #f87171;
}

.status-waiting {
  color: #94a3b8;
}

.error {
  color: #f87171;
}

.check-btn {
  margin-top: 10px;
  padding: 8px 12px;
  background: #3b82f6;
  border: none;
  border-radius: 4px;
  color: white;
  cursor: pointer;
  font-size: 12px;
}

.check-btn:hover:not(:disabled) {
  background: #2563eb;
}

.check-btn:disabled {
  background: #64748b;
  cursor: not-allowed;
}


.debug-log-section {
  margin-top: 12px;
  padding-top: 10px;
  border-top: 1px solid #444;
}

.debug-log-header {
  color: #888;
  margin-bottom: 6px;
  font-size: 10px;
  text-transform: uppercase;
}

.debug-log {
  background: rgba(0, 0, 0, 0.5);
  border-radius: 4px;
  padding: 8px;
  max-height: 200px;
  overflow-y: auto;
  font-size: 10px;
}

.log-entry {
  padding: 2px 0;
  border-bottom: 1px solid #333;
  word-break: break-word;
}

.log-entry:last-child {
  border-bottom: none;
}

.log-entry.dim {
  color: #666;
}
</style>
