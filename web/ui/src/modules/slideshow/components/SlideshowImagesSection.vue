<template>
  <div>
    <!-- Image Management Header -->
    <div class="flex items-center justify-between pt-4 mb-2 px-4">
      <span 
        class="text-dark-text-secondary font-medium"
        style="font-size: 1.32rem;"
      >
        Images
        <span v-if="images.length > 0" class="text-dark-text-secondary">({{ images.length }})</span>
      </span>
      
      <div v-if="images.length > 0">
        <button 
          v-if="!deleteMode"
          @click="enterDeleteMode"
          class="text-blue-400 hover:text-blue-300"
          style="font-size: 1.32rem;"
        >
          Select
        </button>
        <template v-else>
          <div class="flex items-center gap-3">
            <button 
              @click="exitDeleteMode"
              class="text-dark-text-secondary hover:text-dark-text"
              style="font-size: 1.32rem;"
            >
              Cancel
            </button>
            <button 
              @click="deleteSelected"
              :disabled="selectedImages.length === 0 || deleting"
              class="text-red-400 hover:text-red-300 disabled:opacity-50"
              style="font-size: 1.32rem;"
            >
              <span v-if="deleting">Deleting...</span>
              <span v-else>Delete ({{ selectedImages.length }})</span>
            </button>
          </div>
        </template>
      </div>
    </div>
    
    <!-- Loading state -->
    <div v-if="loading" class="slideshow-loading px-4">
      <div class="slideshow-spinner"></div>
    </div>
    
    <!-- Empty state -->
    <div v-else-if="images.length === 0" class="slideshow-empty-state px-4">
      <div class="slideshow-empty-icon">🖼️</div>
      <div class="slideshow-empty-text">No images yet</div>
      <div class="text-sm mt-2">Upload some images from the Settings tab</div>
    </div>
    
    <!-- Thumbnail grid -->
    <div v-else class="slideshow-thumbnail-grid px-4">
      <div 
        v-for="image in images" 
        :key="image.filename"
        class="slideshow-thumbnail-item"
        :class="{ selected: isSelected(image.filename) }"
        @click="onThumbnailClick(image.filename)"
      >
        <img 
          :src="image.thumbnailPath"
          :alt="image.filename"
          class="slideshow-thumbnail-img"
          loading="lazy"
        />
        
        <!-- Checkbox overlay (only in delete mode) -->
        <div 
          v-if="deleteMode"
          class="slideshow-thumbnail-checkbox"
          :class="{ checked: isSelected(image.filename) }"
        >
          <span class="slideshow-thumbnail-checkbox-icon">✓</span>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
/**
 * SlideshowImagesSection - Image management for Slideshow module
 * 
 * Contains:
 * - Image count display
 * - Select/Delete mode controls
 * - Thumbnail grid with selection
 */
import { ref, onMounted } from 'vue'

// Image management state
const loading = ref(true)
const images = ref([])
const deleteMode = ref(false)
const selectedImages = ref([])
const deleting = ref(false)

// Load images on mount
onMounted(async () => {
  await loadImages()
})

/**
 * Load images from API
 */
async function loadImages() {
  try {
    loading.value = true
    const response = await $fetch('/api/slideshow/images')
    images.value = response.images || []
  } catch (error) {
    console.error('Failed to load images:', error)
  } finally {
    loading.value = false
  }
}

/**
 * Enter delete mode
 */
function enterDeleteMode() {
  deleteMode.value = true
  selectedImages.value = []
}

/**
 * Exit delete mode
 */
function exitDeleteMode() {
  deleteMode.value = false
  selectedImages.value = []
}

/**
 * Check if image is selected
 */
function isSelected(filename) {
  return selectedImages.value.includes(filename)
}

/**
 * Toggle image selection
 */
function onThumbnailClick(filename) {
  if (!deleteMode.value) return
  
  const index = selectedImages.value.indexOf(filename)
  if (index === -1) {
    selectedImages.value.push(filename)
  } else {
    selectedImages.value.splice(index, 1)
  }
}

/**
 * Delete selected images
 */
async function deleteSelected() {
  if (selectedImages.value.length === 0) return
  
  deleting.value = true
  
  try {
    const response = await $fetch('/api/slideshow/delete', {
      method: 'POST',
      body: {
        filenames: selectedImages.value
      }
    })
    
    if (response.errors) {
      console.error('Some files failed to delete:', response.errors)
    }
    
    // Reload images and exit delete mode
    await loadImages()
    exitDeleteMode()
  } catch (error) {
    console.error('Failed to delete files:', error)
  } finally {
    deleting.value = false
  }
}

/**
 * Refresh images (called from parent when new images are uploaded)
 */
function refresh() {
  loadImages()
}

// Expose refresh method to parent
defineExpose({ refresh })
</script>

<style scoped>
@import '../slideshow.module.css';
</style>
