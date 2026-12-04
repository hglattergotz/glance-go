<template>
  <div 
    class="h-full w-full slideshow-container"
    @touchstart="handleTouchStart"
    @touchmove="handleTouchMove"
    @touchend="handleTouchEnd"
  >
    <!-- Loading state -->
    <div v-if="loading" class="h-full w-full flex items-center justify-center">
      <div class="slideshow-spinner"></div>
    </div>
    
    <!-- No images state -->
    <div v-else-if="displayQueue.length === 0" class="h-full w-full flex flex-col items-center justify-center">
      <div class="slideshow-empty-icon">🖼️</div>
      <div class="slideshow-empty-text text-white">No images in slideshow</div>
      <div class="text-dark-text-secondary mt-2">Add images via the management console</div>
    </div>
    
    <!-- Slideshow display using slot A/B swap pattern -->
    <template v-else>
      <!-- Slot A -->
      <div 
        class="slide-wrapper"
        :class="[
          activeSlot === 'A' ? 'active' : 'inactive',
          `transition-${transitionMode}`
        ]"
      >
        <template v-if="slotA">
          <!-- Portrait pair -->
          <template v-if="slotA.type === 'pair'">
            <div class="portrait-pair-container">
              <div class="portrait-half">
                <div class="slide-background" :style="{ backgroundImage: `url(${slotA.left.path})` }"></div>
                <img :src="slotA.left.path" class="slide-main" @load="onImageLoaded" @error="onImageError" alt="" />
              </div>
              <div class="portrait-gap"></div>
              <div class="portrait-half">
                <div class="slide-background" :style="{ backgroundImage: `url(${slotA.right.path})` }"></div>
                <img :src="slotA.right.path" class="slide-main" alt="" />
              </div>
            </div>
            <!-- Overlay container for time + metadata -->
            <div class="slide-overlay-container" v-if="showTime || (showMetadata && pairHasMetadata(slotA))">
              <div class="slide-time" v-if="showTime">{{ currentTime }}</div>
              <div class="slide-metadata portrait-pair-metadata" v-if="showMetadata && pairHasMetadata(slotA)">
                <div class="metadata-line" v-if="imageHasMetadata(slotA.left)">
                  <span class="arrow-indicator">◀</span>
                  <span>{{ formatMetadata(slotA.left) }}</span>
                </div>
                <div class="metadata-line" v-if="imageHasMetadata(slotA.right)">
                  <span class="arrow-indicator">▶</span>
                  <span>{{ formatMetadata(slotA.right) }}</span>
                </div>
              </div>
            </div>
          </template>
          <!-- Single image -->
          <template v-else-if="slotA.type === 'single'">
            <div class="slide-background" :style="{ backgroundImage: `url(${slotA.image.path})` }"></div>
            <img :src="slotA.image.path" class="slide-main" @load="onImageLoaded" @error="onImageError" alt="" />
            <!-- Overlay container for time + metadata -->
            <div class="slide-overlay-container" v-if="showTime || (showMetadata && imageHasMetadata(slotA.image))">
              <div class="slide-time" v-if="showTime">{{ currentTime }}</div>
              <div class="slide-metadata" v-if="showMetadata && imageHasMetadata(slotA.image)">
                {{ formatMetadata(slotA.image) }}
              </div>
            </div>
          </template>
        </template>
      </div>
      
      <!-- Slot B -->
      <div 
        class="slide-wrapper"
        :class="[
          activeSlot === 'B' ? 'active' : 'inactive',
          `transition-${transitionMode}`
        ]"
      >
        <template v-if="slotB">
          <!-- Portrait pair -->
          <template v-if="slotB.type === 'pair'">
            <div class="portrait-pair-container">
              <div class="portrait-half">
                <div class="slide-background" :style="{ backgroundImage: `url(${slotB.left.path})` }"></div>
                <img :src="slotB.left.path" class="slide-main" @load="onImageLoaded" @error="onImageError" alt="" />
              </div>
              <div class="portrait-gap"></div>
              <div class="portrait-half">
                <div class="slide-background" :style="{ backgroundImage: `url(${slotB.right.path})` }"></div>
                <img :src="slotB.right.path" class="slide-main" alt="" />
              </div>
            </div>
            <!-- Overlay container for time + metadata -->
            <div class="slide-overlay-container" v-if="showTime || (showMetadata && pairHasMetadata(slotB))">
              <div class="slide-time" v-if="showTime">{{ currentTime }}</div>
              <div class="slide-metadata portrait-pair-metadata" v-if="showMetadata && pairHasMetadata(slotB)">
                <div class="metadata-line" v-if="imageHasMetadata(slotB.left)">
                  <span class="arrow-indicator">◀</span>
                  <span>{{ formatMetadata(slotB.left) }}</span>
                </div>
                <div class="metadata-line" v-if="imageHasMetadata(slotB.right)">
                  <span class="arrow-indicator">▶</span>
                  <span>{{ formatMetadata(slotB.right) }}</span>
                </div>
              </div>
            </div>
          </template>
          <!-- Single image -->
          <template v-else-if="slotB.type === 'single'">
            <div class="slide-background" :style="{ backgroundImage: `url(${slotB.image.path})` }"></div>
            <img :src="slotB.image.path" class="slide-main" @load="onImageLoaded" @error="onImageError" alt="" />
            <!-- Overlay container for time + metadata -->
            <div class="slide-overlay-container" v-if="showTime || (showMetadata && imageHasMetadata(slotB.image))">
              <div class="slide-time" v-if="showTime">{{ currentTime }}</div>
              <div class="slide-metadata" v-if="showMetadata && imageHasMetadata(slotB.image)">
                {{ formatMetadata(slotB.image) }}
              </div>
            </div>
          </template>
        </template>
      </div>
    </template>
  </div>
</template>

<script setup>
import { ref, computed, onMounted, onUnmounted, watch } from 'vue'
import { format, parseISO } from 'date-fns'
import { useGlanceConfig } from '~/composables/useAppConfig'
import { formatTime } from '~/utils/timeFormat'

const { config: appConfig } = useGlanceConfig()

const props = defineProps({
  config: {
    type: Object,
    default: () => ({ 
      displayDuration: 10,
      pairPortraits: true,
      showMetadata: true,
      showTime: false,
      showDate: true,
      showLocation: true,
      showCountry: true
    })
  }
})

// State
const loading = ref(true)
const images = ref([])
const displayQueue = ref([])
const currentQueueIndex = ref(0)

// A/B slot pattern: two permanent DOM slots that alternate
// This avoids content changes during CSS transitions
const activeSlot = ref('A')  // Which slot is currently visible
const slotA = ref(null)      // Content in slot A
const slotB = ref(null)      // Content in slot B

// Transition mode: 'fade' for auto-advance, 'slide-left'/'slide-right' for manual swipes
const transitionMode = ref('fade')

let slideTimer = null
let imageRefreshTimer = null
let slideshowStarted = false

const IMAGE_REFRESH_INTERVAL = 5000

// Image preload cache - keeps Image objects to prevent garbage collection
const preloadCache = new Map()

/**
 * Preload image(s) for a slide into browser cache
 * Uses Image objects which load into cache without affecting DOM
 */
function preloadSlide(slide) {
  if (!slide) return
  
  const urls = []
  if (slide.type === 'pair') {
    if (slide.left?.path) urls.push(slide.left.path)
    if (slide.right?.path) urls.push(slide.right.path)
  } else if (slide.type === 'single' && slide.image?.path) {
    urls.push(slide.image.path)
  }
  
  urls.forEach(url => {
    if (!preloadCache.has(url)) {
      const img = new Image()
      img.src = url
      preloadCache.set(url, img)
    }
  })
}

/**
 * Preload images for upcoming slides (next and previous)
 */
function preloadAdjacentSlides() {
  if (displayQueue.value.length <= 1) return
  
  const currentIdx = currentQueueIndex.value
  const nextIdx = (currentIdx + 1) % displayQueue.value.length
  const prevIdx = currentIdx === 0 ? displayQueue.value.length - 1 : currentIdx - 1
  
  preloadSlide(displayQueue.value[nextIdx])
  preloadSlide(displayQueue.value[prevIdx])
}

// Touch handling for segmented swipe zones
// Edge zones (10% on each side) = screen navigation (bubbles up to SwipeContainer)
// Center zone (80%) = image navigation (handled here)
const EDGE_ZONE_PERCENT = 0.10
const touchStartX = ref(0)
const touchStartY = ref(0)
const isInCenterZone = ref(false)
const isCenterSwipe = ref(false)

// Computed
const displayDuration = computed(() => (props.config?.displayDuration || 10) * 1000)
const showMetadata = computed(() => props.config?.showMetadata !== false)
const showTime = computed(() => props.config?.showTime === true)
const showDate = computed(() => props.config?.showDate !== false)
const showLocation = computed(() => props.config?.showLocation !== false)
const showCountry = computed(() => props.config?.showCountry !== false)

// Time display
const currentTime = ref('')
let timeTimer = null

// Get time format from clock module config (default to 12h)
const clockTimeFormat = computed(() => appConfig.value?.modules?.clock?.timeFormat || '12h')

function updateTime() {
  currentTime.value = formatTime(new Date(), clockTimeFormat.value)
}

function startTimeUpdates() {
  updateTime()
  // Update every second
  timeTimer = setInterval(updateTime, 1000)
}

function stopTimeUpdates() {
  if (timeTimer) {
    clearInterval(timeTimer)
    timeTimer = null
  }
}

// Check if location is in the United States
function isUSLocation(img) {
  const country = img?.country?.toLowerCase()
  return country === 'united states' || country === 'usa' || country === 'us' || country === 'united states of america'
}

// Helper functions
function hasLocation(img) {
  return img?.city || img?.country
}

function imageHasMetadata(img) {
  if (!img) return false
  return (showDate.value && img.dateTaken) || (showLocation.value && hasLocation(img))
}

function pairHasMetadata(slide) {
  if (!slide || slide.type !== 'pair') return false
  return imageHasMetadata(slide.left) || imageHasMetadata(slide.right)
}

function formatDate(dateString) {
  if (!dateString) return ''
  try {
    return format(parseISO(dateString), 'MMMM d, yyyy')
  } catch {
    return ''
  }
}

function formatLocation(img) {
  // Special formatting for US locations: City, ST (no country)
  if (isUSLocation(img)) {
    const parts = []
    if (img?.city) parts.push(img.city)
    // Use regionShort from database (state abbreviation like "CA")
    if (img?.regionShort) {
      parts.push(img.regionShort)
    }
    return parts.join(', ')
  }
  
  // Non-US locations: use standard format (City, Country)
  const parts = []
  if (img?.city) parts.push(img.city)
  if (showCountry.value && img?.country) parts.push(img.country)
  return parts.join(', ')
}

function formatMetadata(img) {
  const parts = []
  if (showDate.value && img?.dateTaken) {
    parts.push(formatDate(img.dateTaken))
  }
  if (showLocation.value && hasLocation(img)) {
    parts.push(formatLocation(img))
  }
  return parts.join(' • ')
}

function shuffleArray(array) {
  const shuffled = [...array]
  for (let i = shuffled.length - 1; i > 0; i--) {
    const j = Math.floor(Math.random() * (i + 1))
    ;[shuffled[i], shuffled[j]] = [shuffled[j], shuffled[i]]
  }
  return shuffled
}

function buildDisplayQueue(imageList) {
  if (!imageList || imageList.length === 0) return []
  
  const pairPortraits = props.config?.pairPortraits !== false
  
  const portraits = imageList.filter(img => img.orientation === 'portrait')
  const nonPortraits = imageList.filter(img => img.orientation !== 'portrait')
  
  const queue = []
  const shuffledPortraits = shuffleArray(portraits)
  const shuffledOthers = shuffleArray(nonPortraits)
  
  // Add non-portraits as single slides
  for (const img of shuffledOthers) {
    queue.push({ type: 'single', image: img })
  }
  
  // Handle portraits based on pairing setting
  if (pairPortraits && shuffledPortraits.length > 0) {
    // Pair portraits side-by-side
    for (let i = 0; i < shuffledPortraits.length; i += 2) {
      if (i + 1 < shuffledPortraits.length) {
        // Normal pair
        queue.push({ type: 'pair', left: shuffledPortraits[i], right: shuffledPortraits[i + 1] })
      } else if (shuffledPortraits.length > 1) {
        // Odd portrait: pair with random from earlier portraits
        const partnerIndex = Math.floor(Math.random() * i)
        queue.push({ type: 'pair', left: shuffledPortraits[i], right: shuffledPortraits[partnerIndex] })
      } else {
        // Only one portrait - show as single
        queue.push({ type: 'single', image: shuffledPortraits[i] })
      }
    }
  } else {
    // Show portraits as single slides (no pairing)
    for (const img of shuffledPortraits) {
      queue.push({ type: 'single', image: img })
    }
  }
  
  return shuffleArray(queue)
}

/**
 * Initialize the slots with the first slide
 */
function initializeSlots() {
  if (displayQueue.value.length === 0) return
  
  // Put first slide in slot A, make A active
  slotA.value = displayQueue.value[0]
  activeSlot.value = 'A'
  transitionMode.value = 'fade'
  
  currentQueueIndex.value = 0
  
  // Preload adjacent images into browser cache
  preloadAdjacentSlides()
  
  console.log(`Slideshow: Initialized with ${displayQueue.value.length} slides`)
}

async function loadImages() {
  try {
    loading.value = true
    const response = await $fetch('/api/slideshow/images')
    images.value = response.images || []
    
    if (images.value.length > 0) {
      displayQueue.value = buildDisplayQueue(images.value)
      initializeSlots()
    }
    
    startImageRefresh()
  } catch (error) {
    console.error('Failed to load slideshow images:', error)
  } finally {
    loading.value = false
  }
}

async function refreshImages() {
  try {
    const response = await $fetch('/api/slideshow/images')
    const newImages = response.images || []
    
    const currentKey = images.value.map(img => img.filename).sort().join(',')
    const newKey = newImages.map(img => img.filename).sort().join(',')
    
    if (currentKey !== newKey) {
      console.log('Slideshow: Image list changed, rebuilding...')
      images.value = newImages
      
      if (newImages.length === 0) {
        clearTimers()
        displayQueue.value = []
        slotA.value = null
        slotB.value = null
        slideshowStarted = false
        return
      }
      
      displayQueue.value = buildDisplayQueue(newImages)
      initializeSlots()
      slideshowStarted = false
    }
  } catch (error) {
    console.error('Failed to refresh images:', error)
  }
}

function startImageRefresh() {
  stopImageRefresh()
  imageRefreshTimer = setInterval(refreshImages, IMAGE_REFRESH_INTERVAL)
}

function stopImageRefresh() {
  if (imageRefreshTimer) {
    clearInterval(imageRefreshTimer)
    imageRefreshTimer = null
  }
}

function onImageLoaded() {
  if (!slideshowStarted && displayQueue.value.length > 1) {
    slideshowStarted = true
    console.log('Slideshow: Starting automatic advancement')
    startSlideTimer()
  }
}

function onImageError() {
  console.warn('Slideshow: Image load error, refreshing...')
  refreshImages()
}

function startSlideTimer() {
  clearTimers()
  slideTimer = setTimeout(advanceSlide, displayDuration.value)
}

/**
 * Advance to next slide using A/B slot swap
 * 
 * The key insight: we DON'T change content during the CSS transition.
 * 1. Load next content into the INACTIVE slot
 * 2. Swap which slot is active (triggers CSS fade)
 * 3. After fade completes, the previously-active slot now holds stale content
 *    but it's invisible, so we can update it for the next transition
 */
function advanceSlide() {
  if (displayQueue.value.length <= 1) return
  
  // Calculate next index
  const nextIdx = (currentQueueIndex.value + 1) % displayQueue.value.length
  const nextSlide = displayQueue.value[nextIdx]
  
  console.log(`Slideshow: ${currentQueueIndex.value} → ${nextIdx} (${activeSlot.value} → ${activeSlot.value === 'A' ? 'B' : 'A'}) [fade]`)
  
  // Use fade transition for auto-advance
  transitionMode.value = 'fade'
  
  // Load next slide into inactive slot and swap
  if (activeSlot.value === 'A') {
    slotB.value = nextSlide
    activeSlot.value = 'B'
  } else {
    slotA.value = nextSlide
    activeSlot.value = 'A'
  }
  
  currentQueueIndex.value = nextIdx
  
  // Preload adjacent images into browser cache for instant loading
  setTimeout(preloadAdjacentSlides, 100)
  
  // Schedule next advance
  startSlideTimer()
}

function clearTimers() {
  if (slideTimer) {
    clearTimeout(slideTimer)
    slideTimer = null
  }
}

watch(() => props.config?.displayDuration, () => {
  if (slideshowStarted && displayQueue.value.length > 1) {
    startSlideTimer()
  }
})

// Rebuild queue when pairing setting changes
watch(() => props.config?.pairPortraits, () => {
  if (images.value.length > 0) {
    console.log('Slideshow: Portrait pairing setting changed, rebuilding queue...')
    displayQueue.value = buildDisplayQueue(images.value)
    initializeSlots()
    slideshowStarted = false
  }
})

// Update time display when clock format changes
watch(clockTimeFormat, () => {
  updateTime()
})

// ============================================
// Touch handling for segmented swipe zones
// ============================================

/**
 * Determine if a touch X position is in the center zone (for image navigation)
 * or the edge zones (for screen navigation)
 */
function isInImageNavigationZone(clientX) {
  const screenWidth = window.innerWidth
  const edgeWidth = screenWidth * EDGE_ZONE_PERCENT
  return clientX > edgeWidth && clientX < (screenWidth - edgeWidth)
}

function handleTouchStart(e) {
  const touch = e.touches[0]
  touchStartX.value = touch.clientX
  touchStartY.value = touch.clientY
  isInCenterZone.value = isInImageNavigationZone(touch.clientX)
  isCenterSwipe.value = false
}

function handleTouchMove(e) {
  if (!touchStartX.value) return
  
  const touch = e.touches[0]
  const deltaX = touch.clientX - touchStartX.value
  const deltaY = touch.clientY - touchStartY.value
  const absDeltaX = Math.abs(deltaX)
  const absDeltaY = Math.abs(deltaY)
  
  // Only handle if started in center zone and is a horizontal swipe
  if (isInCenterZone.value && absDeltaX > absDeltaY && absDeltaX > 10) {
    // This is a horizontal swipe in the center zone - we'll handle image navigation
    isCenterSwipe.value = true
    e.preventDefault()
    e.stopPropagation()
  }
  // If in edge zone or vertical swipe, let it bubble up naturally
}

function handleTouchEnd(e) {
  if (!isCenterSwipe.value || !touchStartX.value) {
    // Reset and let the event bubble up to SwipeContainer
    resetTouchState()
    return
  }
  
  // Handle image navigation
  e.preventDefault()
  e.stopPropagation()
  
  const touch = e.changedTouches[0]
  const deltaX = touch.clientX - touchStartX.value
  const threshold = 50
  
  if (Math.abs(deltaX) > threshold) {
    if (deltaX > 0) {
      // Swipe right - go to previous image
      goToPreviousSlide()
    } else {
      // Swipe left - go to next image
      goToNextSlide()
    }
  }
  
  resetTouchState()
}

function resetTouchState() {
  touchStartX.value = 0
  touchStartY.value = 0
  isInCenterZone.value = false
  isCenterSwipe.value = false
}

/**
 * Go to next slide (manual navigation - swipe left to go forward)
 * Images slide left: outgoing exits left, incoming enters from right
 */
function goToNextSlide() {
  if (displayQueue.value.length <= 1) return
  
  // Calculate next index
  const nextIdx = (currentQueueIndex.value + 1) % displayQueue.value.length
  const nextSlide = displayQueue.value[nextIdx]
  
  console.log(`Slideshow: ${currentQueueIndex.value} → ${nextIdx} (${activeSlot.value} → ${activeSlot.value === 'A' ? 'B' : 'A'}) [slide-left]`)
  
  // Use slide-left animation for manual forward navigation
  transitionMode.value = 'slide-left'
  
  // Load next slide into inactive slot and swap
  if (activeSlot.value === 'A') {
    slotB.value = nextSlide
    activeSlot.value = 'B'
  } else {
    slotA.value = nextSlide
    activeSlot.value = 'A'
  }
  
  currentQueueIndex.value = nextIdx
  
  // Preload adjacent images into browser cache for instant loading
  setTimeout(preloadAdjacentSlides, 100)
  
  startSlideTimer()
}

/**
 * Go to previous slide (manual navigation - swipe right to go back)
 * Images slide right: outgoing exits right, incoming enters from left
 */
function goToPreviousSlide() {
  if (displayQueue.value.length <= 1) return
  
  // Calculate previous index (wrap around)
  const prevIdx = currentQueueIndex.value === 0 
    ? displayQueue.value.length - 1 
    : currentQueueIndex.value - 1
  const prevSlide = displayQueue.value[prevIdx]
  
  console.log(`Slideshow: ${currentQueueIndex.value} → ${prevIdx} (${activeSlot.value} → ${activeSlot.value === 'A' ? 'B' : 'A'}) [slide-right]`)
  
  // Use slide-right animation for manual backward navigation
  transitionMode.value = 'slide-right'
  
  // Load previous slide into inactive slot and swap
  if (activeSlot.value === 'A') {
    slotB.value = prevSlide
    activeSlot.value = 'B'
  } else {
    slotA.value = prevSlide
    activeSlot.value = 'A'
  }
  
  currentQueueIndex.value = prevIdx
  
  // Preload adjacent images into browser cache for instant loading
  setTimeout(preloadAdjacentSlides, 100)
  
  startSlideTimer()
}

onMounted(() => {
  loadImages()
  startTimeUpdates()
})

onUnmounted(() => {
  clearTimers()
  stopImageRefresh()
  stopTimeUpdates()
})
</script>

<style scoped>
@import './slideshow.module.css';
</style>
