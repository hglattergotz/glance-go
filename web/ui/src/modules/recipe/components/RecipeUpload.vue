<template>
  <div class="recipe-upload-container">
    <!-- File Upload Area -->
    <div 
      class="recipe-upload-area"
      :class="{ 'dragover': isDragOver, 'processing': processing }"
      @click="triggerFileInput"
      @dragover.prevent="onDragOver"
      @dragleave.prevent="onDragLeave"
      @drop.prevent="onDrop"
    >
      <template v-if="!processing">
        <div class="upload-icon">📷</div>
        <div v-if="!isMobile" class="upload-text">
          <span class="upload-text-primary">Click to upload</span>
          <span> or drag and drop</span>
        </div>
        <div class="upload-hint">
          Images (JPG, PNG) or text files (TXT)
        </div>
        <div class="upload-hint-secondary">
          Select up to 3 images for multi-page recipes
        </div>
        <input 
          ref="fileInput"
          type="file"
          accept="image/*,.txt"
          multiple
          class="hidden-input"
          @change="onFileSelect"
        />
      </template>
      <template v-else>
        <div class="processing-indicator">
          <div class="recipe-spinner"></div>
          <div class="processing-text">Analyzing recipe...</div>
        </div>
      </template>
    </div>

    <!-- Divider -->
    <div class="upload-divider">
      <span class="divider-text">or</span>
    </div>

    <!-- URL Input -->
    <div class="url-input-section">
      <div class="url-input-label">🔗 Import from URL</div>
      <div class="url-input-row">
        <input
          v-model="urlInput"
          type="url"
          placeholder="https://example.com/recipe"
          class="url-input"
          :disabled="processing"
          @keydown.enter="handleUrlImport"
        />
        <button
          @click="handleUrlImport"
          :disabled="processing || !urlInput.trim()"
          class="url-import-btn"
        >
          Import
        </button>
      </div>
      <div class="url-hint">
        Works with recipe sites, GitHub markdown files, and more
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'

const MAX_IMAGES = 3
const MAX_FILE_SIZE = 20 * 1024 * 1024 // 20MB per file
const MAX_TOTAL_SIZE = 50 * 1024 * 1024 // 50MB total

const props = defineProps({
  processing: {
    type: Boolean,
    default: false
  }
})

const emit = defineEmits(['upload', 'upload-url'])

const fileInput = ref(null)
const isDragOver = ref(false)
const isMobile = ref(false)
const urlInput = ref('')

onMounted(() => {
  // Detect mobile device
  isMobile.value = /Android|webOS|iPhone|iPad|iPod|BlackBerry|IEMobile|Opera Mini/i.test(navigator.userAgent)
})

function handleUrlImport() {
  const url = urlInput.value.trim()
  if (!url || props.processing) return
  
  // Basic URL validation
  try {
    const parsed = new URL(url)
    if (parsed.protocol !== 'http:' && parsed.protocol !== 'https:') {
      alert('Please enter a valid http or https URL')
      return
    }
  } catch {
    alert('Please enter a valid URL')
    return
  }
  
  emit('upload-url', url)
  urlInput.value = ''
}

function triggerFileInput() {
  if (props.processing) return
  fileInput.value?.click()
}

function onDragOver() {
  if (props.processing || isMobile.value) return
  isDragOver.value = true
}

function onDragLeave() {
  isDragOver.value = false
}

function onDrop(event) {
  if (props.processing || isMobile.value) return
  isDragOver.value = false
  
  const files = event.dataTransfer?.files
  if (files && files.length > 0) {
    handleFiles(Array.from(files))
  }
}

function onFileSelect(event) {
  const files = event.target?.files
  if (files && files.length > 0) {
    handleFiles(Array.from(files))
  }
  // Reset input so same files can be selected again
  if (fileInput.value) {
    fileInput.value.value = ''
  }
}

/**
 * Extract numeric value from filename for sorting
 * Matches patterns like: page1, 001, img_2, recipe-3, IMG_20240101_001
 */
function extractNumber(filename) {
  // Try to find a sequence number at the end (common in camera photos)
  const match = filename.match(/(\d+)(?:\.[^.]+)?$/)
  if (match) {
    return parseInt(match[1], 10)
  }
  // Fall back to first number found
  const firstMatch = filename.match(/(\d+)/)
  return firstMatch ? parseInt(firstMatch[1], 10) : 0
}

/**
 * Sort files by filename (numeric) or lastModified timestamp
 * Camera photos typically have timestamps in filename or use lastModified
 */
function sortFiles(files) {
  return [...files].sort((a, b) => {
    const numA = extractNumber(a.name)
    const numB = extractNumber(b.name)
    
    // If both have numbers in filename, sort by those
    if (numA !== numB) {
      return numA - numB
    }
    
    // Fall back to lastModified for camera captures
    return (a.lastModified || 0) - (b.lastModified || 0)
  })
}

function handleFiles(files) {
  // Accept all image types for iOS camera roll compatibility
  const validImageTypes = ['image/jpeg', 'image/png', 'image/gif', 'image/webp', 'image/heic', 'image/heif']
  const validTextTypes = ['text/plain']
  const validImageExtensions = ['.jpg', '.jpeg', '.png', '.gif', '.webp', '.heic', '.heif']
  const validTextExtensions = ['.txt']
  
  // Separate images and text files
  const imageFiles = []
  const textFiles = []
  
  for (const file of files) {
    const fileExt = file.name.toLowerCase().substring(file.name.lastIndexOf('.'))
    const isImage = validImageTypes.includes(file.type) || validImageExtensions.includes(fileExt)
    const isText = validTextTypes.includes(file.type) || validTextExtensions.includes(fileExt)
    
    if (isImage) {
      imageFiles.push(file)
    } else if (isText) {
      textFiles.push(file)
    }
  }
  
  // Validate: can't mix images and text
  if (imageFiles.length > 0 && textFiles.length > 0) {
    alert('Please select either images OR a text file, not both.')
    return
  }
  
  // Handle text file (single only)
  if (textFiles.length > 0) {
    if (textFiles.length > 1) {
      alert('Please select only one text file.')
      return
    }
    const textFile = textFiles[0]
    if (textFile.size > MAX_FILE_SIZE) {
      alert('Text file is too large. Maximum size is 20MB.')
      return
    }
    emit('upload', [textFile])
    return
  }
  
  // Handle image files
  if (imageFiles.length === 0) {
    alert('Please select an image or text file (TXT)')
    return
  }
  
  if (imageFiles.length > MAX_IMAGES) {
    alert(`Please select up to ${MAX_IMAGES} images. Multi-page recipes longer than ${MAX_IMAGES} pages are not supported.`)
    return
  }
  
  // Validate individual file sizes
  for (const file of imageFiles) {
    if (file.size > MAX_FILE_SIZE) {
      alert(`File "${file.name}" is too large. Maximum size per file is 20MB.`)
      return
    }
  }
  
  // Validate total size
  const totalSize = imageFiles.reduce((sum, f) => sum + f.size, 0)
  if (totalSize > MAX_TOTAL_SIZE) {
    alert('Total file size is too large. Maximum combined size is 50MB.')
    return
  }
  
  // Sort images by filename/timestamp
  const sortedImages = sortFiles(imageFiles)
  
  // Emit all files as array
  emit('upload', sortedImages)
}
</script>

<style scoped>
.recipe-upload-container {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.recipe-upload-area {
  border: 2px dashed var(--dark-border, #374151);
  border-radius: 12px;
  padding: 16px;
  text-align: center;
  cursor: pointer;
  transition: all 0.2s ease;
  background: var(--dark-bg, #111827);
}

.recipe-upload-area:hover:not(.processing) {
  border-color: #3b82f6;
  background: rgba(59, 130, 246, 0.1);
}

.recipe-upload-area.dragover {
  border-color: #3b82f6;
  background: rgba(59, 130, 246, 0.15);
}

.recipe-upload-area.processing {
  cursor: wait;
  opacity: 0.8;
}

.upload-icon {
  font-size: 36px;
  margin-bottom: 4px;
}

.upload-text {
  font-size: 14px;
  color: var(--dark-text-secondary, #9ca3af);
  margin-bottom: 8px;
}

.upload-text-primary {
  color: #3b82f6;
  font-weight: 500;
}

.upload-hint {
  font-size: 12px;
  color: var(--dark-text-secondary, #9ca3af);
  opacity: 0.7;
}

.upload-hint-secondary {
  font-size: 11px;
  color: var(--dark-text-secondary, #9ca3af);
  opacity: 0.5;
  margin-top: 4px;
}

.hidden-input {
  display: none;
}

.processing-indicator {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 12px;
}

.processing-text {
  color: var(--dark-text, #f3f4f6);
  font-size: 14px;
}

.recipe-spinner {
  width: 40px;
  height: 40px;
  border: 3px solid var(--dark-border, #374151);
  border-top-color: #3b82f6;
  border-radius: 50%;
  animation: spin 1s linear infinite;
}

@keyframes spin {
  to { transform: rotate(360deg); }
}

/* Divider */
.upload-divider {
  display: flex;
  align-items: center;
  gap: 12px;
}

.upload-divider::before,
.upload-divider::after {
  content: '';
  flex: 1;
  height: 1px;
  background: var(--dark-border, #374151);
}

.divider-text {
  color: var(--dark-text-secondary, #9ca3af);
  font-size: 12px;
  text-transform: uppercase;
  letter-spacing: 0.05em;
}

/* URL Input Section */
.url-input-section {
  text-align: center;
}

.url-input-label {
  font-size: 14px;
  color: var(--dark-text-secondary, #9ca3af);
  margin-bottom: 8px;
}

.url-input-row {
  display: flex;
  gap: 8px;
}

.url-input {
  flex: 1;
  padding: 10px 14px;
  background: var(--dark-bg, #111827);
  border: 1px solid var(--dark-border, #374151);
  border-radius: 8px;
  color: var(--dark-text, #f3f4f6);
  font-size: 14px;
  outline: none;
  transition: border-color 0.2s ease;
}

.url-input:focus {
  border-color: #3b82f6;
}

.url-input:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}

.url-input::placeholder {
  color: var(--dark-text-secondary, #9ca3af);
  opacity: 0.6;
}

.url-import-btn {
  padding: 10px 20px;
  min-height: 44px;
  background: #3b82f6;
  color: white;
  border: none;
  border-radius: 8px;
  font-size: 14px;
  font-weight: 500;
  cursor: pointer;
  transition: background 0.2s ease;
}

.url-import-btn:hover:not(:disabled) {
  background: #2563eb;
}

.url-import-btn:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}

.url-hint {
  font-size: 11px;
  color: var(--dark-text-secondary, #9ca3af);
  opacity: 0.5;
  margin-top: 8px;
}
</style>
