<template>
  <GlanceCard variant="relaxed" class="flex flex-col justify-center items-center h-full w-full">
    <!-- Time and Period Group -->
    <div class="flex items-end justify-center mb-4">
      <!-- Time Number -->
      <div class="clock-time font-light">
        {{ currentTime }}
      </div>
      
      <!-- AM/PM Period (only for 12h format) -->
      <div v-if="timeFormat === '12h'" class="clock-period text-dark-text-secondary ml-2">
        {{ currentTimePeriod }}
      </div>
    </div>
    
    <div class="clock-date text-dark-text-secondary">
      {{ currentDate }}
    </div>
    <div class="clock-day text-dark-text-secondary mt-2">
      {{ dayOfWeek }}
    </div>
  </GlanceCard>
</template>

<script setup>
import GlanceCard from '~/components/GlanceCard.vue'

const props = defineProps({
  config: {
    type: Object,
    default: () => ({ timeFormat: '24h', timezone: 'local' })
  }
})

const currentTime = ref('')
const currentTimePeriod = ref('')
const currentDate = ref('')
const dayOfWeek = ref('')

const timeFormat = computed(() => props.config?.timeFormat || '24h')

const updateDateTime = () => {
  const now = new Date()
  
  if (timeFormat.value === '24h') {
    // 24-hour format
    currentTime.value = now.toLocaleTimeString('en-US', {
      hour: 'numeric',
      minute: '2-digit',
      hour12: false
    })
    currentTimePeriod.value = ''
  } else {
    // 12-hour format
    const timeString = now.toLocaleTimeString('en-US', {
      hour: 'numeric',
      minute: '2-digit',
      hour12: true
    })
    
    // Split time and period (e.g., "1:51 PM" -> "1:51" and "PM")
    const timeParts = timeString.split(' ')
    currentTime.value = timeParts[0]
    currentTimePeriod.value = timeParts[1] || ''
  }
  
  // Format date
  currentDate.value = now.toLocaleDateString('en-US', {
    month: 'long',
    day: 'numeric',
    year: 'numeric'
  })
  
  // Format day of week
  dayOfWeek.value = now.toLocaleDateString('en-US', {
    weekday: 'long'
  })
}

// Update every second
onMounted(() => {
  updateDateTime()
  const interval = setInterval(updateDateTime, 1000)
  
  onUnmounted(() => {
    clearInterval(interval)
  })
})
</script>

<style scoped>
@import './clock.module.css';
</style>
