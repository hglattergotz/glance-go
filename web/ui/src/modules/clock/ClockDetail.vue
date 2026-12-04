<template>
  <div class="h-full w-full flex flex-col justify-center items-center bg-dark-bg">
    <!-- Container with responsive margins - defines the box for text to fill -->
    <div ref="containerElement" class="content-boundary clock-detail-container flex flex-col justify-center items-center">
      <!-- Main Time Display - Vertically centered -->
      <div class="flex items-baseline justify-center w-full">
        <!-- Time Number -->
        <div ref="timeElement" class="clock-detail-time text-white" :style="{ fontSize: timeFontSize }">
          {{ currentTime }}
        </div>
        
        <!-- AM/PM Period (only for 12h format) - aligned to baseline -->
        <div v-if="timeFormat === '12h'" ref="periodElement" class="clock-detail-period text-white clock-detail-period-spacing" :style="{ fontSize: periodFontSize }">
          {{ currentTimePeriod }}
        </div>
      </div>
      
      <!-- Date String - Between time and navigation dots -->
      <div class="text-center clock-detail-date-spacing">
        <div class="clock-detail-date text-white">
          {{ formattedDateString }}
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
const props = defineProps({
  config: {
    type: Object,
    default: () => ({ timeFormat: '24h', timezone: 'local' })
  }
})

    const currentTime = ref('')
    const currentTimePeriod = ref('')
    const timeFontSize = ref('')
    const periodFontSize = ref('')
    const timeElement = ref(null)
    const periodElement = ref(null)
    const containerElement = ref(null)

    const timeFormat = computed(() => props.config?.timeFormat || '24h')
    
    const formattedDateString = computed(() => {
      const now = new Date()
      const dayOfWeek = now.toLocaleDateString('en-US', { weekday: 'long' })
      const month = now.toLocaleDateString('en-US', { month: 'long' })
      const day = now.getDate()
      const year = now.getFullYear()
      
      return `${dayOfWeek}, ${month} ${day}, ${year}`
    })

    const updateDateTime = () => {
      const now = new Date()
      
      if (timeFormat.value === '24h') {
        // 24-hour format - ensure 2-digit hours
        currentTime.value = now.toLocaleTimeString('en-US', {
          hour: '2-digit',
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
      
      // Update font sizes after text changes
      nextTick(() => {
        adjustFontSizes()
      })
    }
    
    const adjustFontSizes = () => {
      if (!containerElement.value || !timeElement.value) return
      
      const container = containerElement.value
      const timeEl = timeElement.value
      const periodEl = periodElement.value
      
      // Get container width
      const containerWidth = container.offsetWidth
      
      // Target width: 90% of container (leave some margin)
      const targetWidth = containerWidth * 0.9
      
      // Binary search to find the right font size for time
      let minSize = 1
      let maxSize = 200
      let bestSize = 50
      
      // Temporarily set font size to measure
      const originalSize = window.getComputedStyle(timeEl).fontSize
      
      for (let i = 0; i < 20; i++) {
        const testSize = (minSize + maxSize) / 2
        timeEl.style.fontSize = `${testSize}rem`
        
        // Force reflow
        void timeEl.offsetWidth
        
        const textWidth = timeEl.offsetWidth
        const periodWidth = periodEl ? periodEl.offsetWidth : 0
        const spacing = periodEl ? parseFloat(window.getComputedStyle(periodEl).marginLeft) : 0
        const totalWidth = textWidth + periodWidth + spacing
        
        if (totalWidth < targetWidth) {
          minSize = testSize
          bestSize = testSize
        } else {
          maxSize = testSize
        }
      }
      
      // Set the calculated font size
      timeFontSize.value = `${bestSize}rem`
      
      // Set period font size proportionally (about 1/4 of time size)
      if (periodEl) {
        periodFontSize.value = `${bestSize * 0.25}rem`
      }
    }

// Update every second
onMounted(() => {
  updateDateTime()
  const interval = setInterval(updateDateTime, 1000)
  
  // Adjust font sizes on mount and window resize
  nextTick(() => {
    adjustFontSizes()
  })
  
  const resizeObserver = new ResizeObserver(() => {
    adjustFontSizes()
  })
  
  if (containerElement.value) {
    resizeObserver.observe(containerElement.value)
  }
  
  window.addEventListener('resize', adjustFontSizes)
  
  onUnmounted(() => {
    clearInterval(interval)
    resizeObserver.disconnect()
    window.removeEventListener('resize', adjustFontSizes)
  })
})
</script>

<style scoped>
@import './clock.module.css';
</style>
