<template>
  <div class="space-y-6">
    <!-- Calendar List -->
    <div>
      <div class="flex items-center justify-between mb-3 gap-4">
        <label class="block text-sm font-medium text-dark-text-secondary">Select calendars to show on device</label>
        <button 
          @click="refreshCalendarList"
          :disabled="loadingCalendars"
          class="calendar-config-refresh-btn"
        >
          {{ loadingCalendars ? 'Loading...' : 'Refresh' }}
        </button>
      </div>
      
      <div v-if="availableCalendars.length === 0" class="text-sm text-dark-text-secondary p-4 border border-dark-border rounded">
        No calendars found. Click "Refresh" to load available calendars from Google.
      </div>
      
      <div v-else class="space-y-1">
        <div 
          v-for="calendar in availableCalendars" 
          :key="calendar.id"
          class="flex items-center justify-between p-2 border border-dark-border rounded hover:bg-dark-bg/50"
        >
          <div class="flex items-center space-x-3 flex-1">
            <div 
              class="w-3 h-3 rounded"
              :style="{ backgroundColor: calendar.color }"
            ></div>
            <div class="flex-1">
              <div class="font-medium text-dark-text">{{ calendar.name }}</div>
            </div>
          </div>
          <div class="flex items-center">
            <label class="relative inline-flex items-center cursor-pointer">
              <input 
                type="checkbox"
                :checked="isCalendarSelected(calendar.id)"
                @change="toggleCalendar(calendar)"
                class="sr-only peer"
              />
              <div class="w-11 h-6 bg-gray-600 peer-focus:outline-none peer-focus:ring-4 peer-focus:ring-blue-300 rounded-full peer peer-checked:after:translate-x-full peer-checked:after:border-white after:content-[''] after:absolute after:top-[2px] after:left-[2px] after:bg-white after:border-gray-300 after:border after:rounded-full after:h-5 after:w-5 after:transition-all peer-checked:bg-blue-600"></div>
            </label>
          </div>
        </div>
      </div>
    </div>

    <!-- Calendar Settings -->
    <div>
      <h3 class="text-lg font-medium text-dark-text mb-4">Settings</h3>
      <div class="space-y-4">
        <!-- Week Start Day -->
        <div>
          <label class="block text-sm font-medium text-dark-text-secondary mb-2">Week Start Day</label>
          <select 
            v-model="settings.weekStartDay"
            @change="saveCalendarSelection"
            class="w-full p-3 border border-dark-border rounded-lg bg-dark-bg text-dark-text"
          >
            <option value="monday">Monday</option>
            <option value="sunday">Sunday</option>
          </select>
        </div>


        <!-- Show All Day Events -->
        <div class="flex items-center space-x-3">
          <input 
            v-model="settings.showAllDayEvents"
            @change="saveCalendarSelection"
            type="checkbox"
            id="showAllDayEvents"
            class="w-4 h-4 text-blue-600 bg-dark-bg border-dark-border rounded focus:ring-blue-500"
          />
          <label for="showAllDayEvents" class="text-sm font-medium text-dark-text-secondary">
            Show All Day Events
          </label>
        </div>
      </div>
    </div>

    <!-- Service Account Configuration (Collapsible) -->
    <details class="calendar-config-details">
      <summary class="calendar-config-summary">
        <span class="calendar-config-summary-text">Google Service Account (Advanced)</span>
        <span class="calendar-config-summary-icon">▶</span>
      </summary>
      <div class="space-y-4 mt-4">
        <div>
          <label class="block text-sm font-medium text-dark-text-secondary mb-2">Service Account JSON</label>
          <textarea 
            v-model="serviceAccountJson"
            @input="onTextInputChange"
            placeholder="Paste your Google Service Account JSON here..."
            class="w-full p-3 border border-dark-border rounded-lg bg-dark-bg text-dark-text font-mono text-sm"
            rows="8"
          ></textarea>
        </div>
        
        <div>
          <label class="block text-sm font-medium text-dark-text-secondary mb-2">Impersonate User Email</label>
          <input 
            v-model="settings.impersonateUser"
            @input="onTextInputChange"
            type="email"
            placeholder="user@domain.com"
            class="w-full p-3 border border-dark-border rounded-lg bg-dark-bg text-dark-text"
          />
          <p class="text-xs text-dark-text-secondary mt-1">
            The email address of the user whose calendars to access (requires domain-wide delegation)
          </p>
        </div>
      </div>
    </details>

    <!-- Save Button (only show when text inputs have changed) -->
    <div v-if="hasUnsavedTextChanges" class="flex justify-end">
      <button 
        @click="saveSettings"
        class="px-6 py-3 bg-blue-600 text-white rounded-lg hover:bg-blue-700"
      >
        Save Settings
      </button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, computed } from 'vue'

const emit = defineEmits<{
  'update:config': [config: any]
}>()

const props = defineProps<{
  config?: any
}>()

const settings = ref({
  enabled: true,
  tile: 'large',
  calendars: [] as Array<{id: string, name: string, color: string}>,
  weekStartDay: 'monday' as 'monday' | 'sunday',
  showAllDayEvents: true,
  impersonateUser: '',
  serviceAccount: null as any
})

const serviceAccountJson = ref('')
const availableCalendars = ref<Array<{id: string, name: string, color: string}>>([])
const loadingCalendars = ref(false)
const hasUnsavedTextChanges = ref(false)
const isTogglingCalendar = ref(false)

const selectedCalendars = computed(() => settings.value.calendars)

const isCalendarSelected = (calendarId: string) => {
  return selectedCalendars.value.some(cal => cal.id === calendarId)
}

const toggleCalendar = async (calendar: any) => {
  isTogglingCalendar.value = true
  
  const existingIndex = selectedCalendars.value.findIndex(cal => cal.id === calendar.id)
  
  if (existingIndex >= 0) {
    // Remove calendar
    selectedCalendars.value.splice(existingIndex, 1)
  } else {
    // Add calendar
    selectedCalendars.value.push({
      id: calendar.id,
      name: calendar.name,
      color: calendar.color
    })
  }
  
  // Auto-save calendar selection immediately (iOS-style behavior)
  await saveCalendarSelection()
  
  isTogglingCalendar.value = false
}

const saveCalendarSelection = async () => {
  try {
    const configData = {
      ...settings.value,
      calendars: selectedCalendars.value
    }
    
    // Save directly to API
    await $fetch('/api/config/calendar', {
      method: 'POST',
      body: configData
    })
    
    // Don't emit config update during toggles to prevent list refresh
    // Calendar components will refresh via the global auto-refresh mechanism
  } catch (error) {
    console.error('Failed to save calendar selection:', error)
    alert('Failed to save settings')
  }
}

const onTextInputChange = () => {
  hasUnsavedTextChanges.value = true
}

const refreshCalendarList = async () => {
  // Skip refresh if we're currently toggling a calendar to prevent flash
  if (isTogglingCalendar.value) {
    return
  }
  
  loadingCalendars.value = true
  try {
    const response = await $fetch('/api/calendar') as { calendars: Array<{id: string, name: string, color: string}> }
    const googleCalendars = response.calendars || []
    
    // Create a map of currently selected calendars to preserve their colors
    const selectedMap = new Map()
    selectedCalendars.value.forEach(cal => {
      selectedMap.set(cal.id, cal)
    })
    
    const mergedCalendars = googleCalendars.map(googleCal => {
      const existingSelection = selectedMap.get(googleCal.id)
      return {
        ...googleCal,
        color: existingSelection?.color || googleCal.color || '#3b82f6'
      }
    })
    
    // Sort calendars alphabetically by name
    availableCalendars.value = mergedCalendars.sort((a, b) => a.name.localeCompare(b.name))
    
    // Update selected calendars to only include those that are still available
    const stillAvailable = selectedCalendars.value.filter(selected => 
      googleCalendars.some(google => google.id === selected.id)
    )
    settings.value.calendars = stillAvailable
  } catch (error) {
    console.error('Failed to fetch Google calendar list:', error)
  } finally {
    loadingCalendars.value = false
  }
}

const saveSettings = () => {
  let serviceAccount = null
  if (serviceAccountJson.value.trim()) {
    try {
      serviceAccount = JSON.parse(serviceAccountJson.value)
    } catch (error) {
      alert('Invalid JSON format for service account')
      return
    }
  }

  emit('update:config', { ...settings.value, serviceAccount })
  hasUnsavedTextChanges.value = false
}

onMounted(async () => {
  // A copy, so edits here do not mutate the shared config before they are saved
  settings.value = { ...props.config, calendars: [...(props.config?.calendars || [])] }
  
  // Set service account JSON for editing
  if (settings.value.serviceAccount) {
    serviceAccountJson.value = JSON.stringify(settings.value.serviceAccount, null, 2)
    
    // Load available calendars if we have service account configured
    await refreshCalendarList()
  }
})
</script>

<style scoped>
@import './calendar.module.css';
</style>