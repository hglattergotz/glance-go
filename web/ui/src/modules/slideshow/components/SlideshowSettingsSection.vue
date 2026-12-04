<template>
  <div class="space-y-6">
    <!-- Display Duration -->
    <div>
      <label class="block text-sm font-medium text-dark-text-secondary mb-3">Display Duration</label>
      <div class="slideshow-duration-bar">
        <button
          v-for="option in durationOptions"
          :key="option.value"
          @click="updateDuration(option.value)"
          :class="[
            'slideshow-duration-btn',
            settings.displayDuration === option.value ? 'active' : ''
          ]"
        >
          {{ option.label }}
        </button>
      </div>
    </div>

    <!-- Portrait Pairing Toggle -->
    <div>
      <div class="flex items-center justify-between">
        <div>
          <label class="block text-sm font-medium text-dark-text-secondary">Pair Portrait Images</label>
          <p class="text-xs text-dark-text-secondary mt-1">Display two portrait photos side-by-side</p>
        </div>
        <label class="inline-flex items-center cursor-pointer min-w-[44px] min-h-[44px] justify-center">
          <input 
            type="checkbox"
            :checked="settings.pairPortraits"
            @change="togglePairPortraits"
            class="sr-only peer"
          />
          <div class="relative w-11 h-6 bg-gray-600 peer-focus:outline-none peer-focus:ring-4 peer-focus:ring-blue-300 rounded-full peer peer-checked:after:translate-x-full peer-checked:after:border-white after:content-[''] after:absolute after:top-[2px] after:left-[2px] after:bg-white after:border-gray-300 after:border after:rounded-full after:h-5 after:w-5 after:transition-all peer-checked:bg-blue-600"></div>
        </label>
      </div>
    </div>

    <!-- Show Metadata Toggle -->
    <div>
      <div class="flex items-center justify-between">
        <div>
          <label class="block text-sm font-medium text-dark-text-secondary">Show Metadata</label>
          <p class="text-xs text-dark-text-secondary mt-1">Display photo date and location overlay</p>
        </div>
        <label class="inline-flex items-center cursor-pointer min-w-[44px] min-h-[44px] justify-center">
          <input 
            type="checkbox"
            :checked="settings.showMetadata"
            @change="toggleShowMetadata"
            class="sr-only peer"
          />
          <div class="relative w-11 h-6 bg-gray-600 peer-focus:outline-none peer-focus:ring-4 peer-focus:ring-blue-300 rounded-full peer peer-checked:after:translate-x-full peer-checked:after:border-white after:content-[''] after:absolute after:top-[2px] after:left-[2px] after:bg-white after:border-gray-300 after:border after:rounded-full after:h-5 after:w-5 after:transition-all peer-checked:bg-blue-600"></div>
        </label>
      </div>
    </div>

    <!-- Show Time Toggle -->
    <div>
      <div class="flex items-center justify-between">
        <div>
          <label class="block text-sm font-medium text-dark-text-secondary">Show Current Time</label>
          <p class="text-xs text-dark-text-secondary mt-1">Display current time above metadata</p>
        </div>
        <label class="inline-flex items-center cursor-pointer min-w-[44px] min-h-[44px] justify-center">
          <input 
            type="checkbox"
            :checked="settings.showTime"
            @change="toggleShowTime"
            class="sr-only peer"
          />
          <div class="relative w-11 h-6 bg-gray-600 peer-focus:outline-none peer-focus:ring-4 peer-focus:ring-blue-300 rounded-full peer peer-checked:after:translate-x-full peer-checked:after:border-white after:content-[''] after:absolute after:top-[2px] after:left-[2px] after:bg-white after:border-gray-300 after:border after:rounded-full after:h-5 after:w-5 after:transition-all peer-checked:bg-blue-600"></div>
        </label>
      </div>
    </div>

    <!-- Upload Area -->
    <div>
      <label class="block text-sm font-medium text-dark-text-secondary mb-3">Upload Images</label>
      <div 
        class="slideshow-upload-area"
        :class="{ dragover: isDragOver }"
        @click="triggerFileInput"
        @dragover.prevent="onDragOver"
        @dragleave.prevent="onDragLeave"
        @drop.prevent="onDrop"
      >
        <div class="slideshow-upload-icon">📤</div>
        <div class="slideshow-upload-text">
          <span class="slideshow-upload-text-primary">Click to upload</span> or drag and drop
        </div>
        <div class="slideshow-upload-text mt-2">
          JPG, PNG, GIF, WebP up to 50MB each
        </div>
        <input 
          ref="fileInput"
          type="file"
          multiple
          accept="image/*"
          class="hidden"
          @change="onFileSelect"
        />
      </div>
      
      <!-- Upload progress -->
      <div v-if="uploading" class="mt-3 text-sm text-dark-text-secondary">
        <div class="flex items-center">
          <div class="slideshow-spinner mr-2" style="width: 1rem; height: 1rem;"></div>
          Uploading {{ uploadProgress }} images...
        </div>
      </div>
      
      <!-- Upload errors -->
      <div v-if="uploadErrors.length > 0" class="mt-3 text-sm text-red-400">
        <div v-for="(error, index) in uploadErrors" :key="index">
          {{ error }}
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
/**
 * SlideshowSettingsSection - Display settings and upload for Slideshow module
 * 
 * Contains:
 * - Display duration selector
 * - Pair portrait images toggle
 * - Show metadata toggle
 * - Show current time toggle
 * - Upload images area
 */
import { ref, watch, onMounted } from 'vue'

const props = defineProps({
  config: {
    type: Object,
    default: () => ({ displayDuration: 10 })
  }
})

const emit = defineEmits(['update:config', 'images-uploaded'])

// Settings state
const settings = ref({
  displayDuration: 10,
  pairPortraits: true,
  showMetadata: true,
  showTime: false
})

// Upload state
const fileInput = ref(null)
const isDragOver = ref(false)
const uploading = ref(false)
const uploadProgress = ref(0)
const uploadErrors = ref([])

// Duration options
const durationOptions = [
  { label: '5 seconds', value: 5 },
  { label: '10 seconds', value: 10 },
  { label: '20 seconds', value: 20 }
]

// Watch for prop changes and update settings
watch(() => props.config, (newConfig) => {
  if (newConfig) {
    settings.value = {
      displayDuration: newConfig.displayDuration || 10,
      pairPortraits: newConfig.pairPortraits !== false,
      showMetadata: newConfig.showMetadata !== false,
      showTime: newConfig.showTime === true
    }
  }
}, { immediate: true, deep: true })

// Load module config on mount if not provided via props
onMounted(async () => {
  if (!props.config || !props.config.displayDuration) {
    try {
      const moduleConfig = await $fetch('/api/config/slideshow')
      if (moduleConfig.config) {
        settings.value = {
          displayDuration: moduleConfig.config.displayDuration || 10,
          pairPortraits: moduleConfig.config.pairPortraits !== false,
          showMetadata: moduleConfig.config.showMetadata !== false,
          showTime: moduleConfig.config.showTime === true
        }
      }
    } catch (error) {
      console.error('Failed to load slideshow config:', error)
    }
  }
})

/**
 * Update display duration
 */
async function updateDuration(value) {
  settings.value.displayDuration = value
  await saveConfig()
}

/**
 * Toggle portrait pairing
 */
async function togglePairPortraits() {
  settings.value.pairPortraits = !settings.value.pairPortraits
  await saveConfig()
}

/**
 * Toggle metadata display
 */
async function toggleShowMetadata() {
  settings.value.showMetadata = !settings.value.showMetadata
  await saveConfig()
}

/**
 * Toggle time display
 */
async function toggleShowTime() {
  settings.value.showTime = !settings.value.showTime
  await saveConfig()
}

/**
 * Save configuration
 */
async function saveConfig() {
  try {
    emit('update:config', settings.value)
  } catch (error) {
    console.error('Failed to save slideshow config:', error)
  }
}

/**
 * Trigger file input click
 */
function triggerFileInput() {
  fileInput.value?.click()
}

/**
 * Handle drag over
 */
function onDragOver() {
  isDragOver.value = true
}

/**
 * Handle drag leave
 */
function onDragLeave() {
  isDragOver.value = false
}

/**
 * Handle file drop
 */
async function onDrop(event) {
  isDragOver.value = false
  const files = event.dataTransfer?.files
  if (files && files.length > 0) {
    await uploadFiles(files)
  }
}

/**
 * Handle file selection
 */
async function onFileSelect(event) {
  const files = event.target?.files
  if (files && files.length > 0) {
    await uploadFiles(files)
  }
  // Reset input so same file can be selected again
  if (fileInput.value) {
    fileInput.value.value = ''
  }
}

/**
 * Upload files
 */
async function uploadFiles(files) {
  uploading.value = true
  uploadProgress.value = files.length
  uploadErrors.value = []
  
  try {
    const formData = new FormData()
    for (const file of files) {
      formData.append('files', file)
    }
    
    const response = await $fetch('/api/slideshow/upload', {
      method: 'POST',
      body: formData
    })
    
    if (response.errors) {
      uploadErrors.value = response.errors
    }
    
    // Notify parent that images were uploaded
    emit('images-uploaded')
  } catch (error) {
    console.error('Failed to upload files:', error)
    uploadErrors.value = ['Failed to upload files. Please try again.']
  } finally {
    uploading.value = false
    uploadProgress.value = 0
  }
}
</script>

<style scoped>
@import '../slideshow.module.css';
</style>
