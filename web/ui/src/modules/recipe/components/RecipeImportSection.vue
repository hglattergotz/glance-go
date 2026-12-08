<template>
  <div class="space-y-6">
    <!-- Upload Section -->
    <div>
      <label class="block text-sm font-medium text-dark-text-secondary mb-3">Add New Recipe</label>
      <RecipeUpload 
        :processing="processing"
        @upload="handleUpload"
        @upload-url="handleUrlUpload"
      />
      
      <!-- Processing status -->
      <div v-if="processing" class="mt-4 p-4 bg-dark-bg rounded-lg border border-dark-border">
        <div class="flex items-center">
          <div class="recipe-spinner mr-3"></div>
          <span class="text-dark-text">Processing recipe with AI...</span>
        </div>
      </div>
      
      <!-- Error message -->
      <div v-if="uploadError" class="mt-4 p-4 bg-red-900/30 rounded-lg border border-red-500/50">
        <p class="text-red-400">{{ uploadError }}</p>
      </div>
    </div>

    <!-- Recipe Preview (after upload) -->
    <div v-if="pendingRecipe" class="bg-dark-bg rounded-lg p-4 border border-dark-border">
      <h3 class="text-lg font-semibold text-dark-text mb-4">Recipe Preview</h3>
      
      <div class="space-y-4">
        <div>
          <label class="block text-sm text-dark-text-secondary mb-1">Title</label>
          <p class="text-dark-text font-medium">{{ pendingRecipe.title }}</p>
        </div>
        
        <div>
          <label class="block text-sm text-dark-text-secondary mb-1">Ingredients ({{ pendingRecipe.ingredients.length }})</label>
          <ul class="text-dark-text text-sm space-y-1 max-h-32 overflow-y-auto">
            <li v-for="(ing, idx) in pendingRecipe.ingredients" :key="idx">
              {{ ing.amount }} {{ ing.unit }} {{ ing.item }}
            </li>
          </ul>
        </div>
        
        <div>
          <label class="block text-sm text-dark-text-secondary mb-1">Instructions ({{ pendingRecipe.instructions.length }} steps)</label>
          <ol class="text-dark-text text-sm space-y-1 max-h-32 overflow-y-auto list-decimal list-inside">
            <li v-for="(step, idx) in pendingRecipe.instructions" :key="idx">
              {{ step }}
            </li>
          </ol>
        </div>
        
        <!-- Tag selection -->
        <div>
          <label class="block text-sm text-dark-text-secondary mb-2">Tags</label>
          <div class="flex flex-wrap gap-2">
            <button
              v-for="tag in allTags"
              :key="tag.id"
              @click="togglePendingTag(tag.id)"
              :class="[
                'px-3 py-1 rounded-full text-sm transition-colors',
                pendingTagIds.includes(tag.id)
                  ? 'bg-blue-500 text-white'
                  : 'bg-dark-border text-dark-text-secondary hover:bg-dark-surface'
              ]"
            >
              {{ tag.name }}
            </button>
          </div>
        </div>
        
        <!-- Actions -->
        <div class="flex gap-3 pt-2">
          <button 
            @click="saveRecipe"
            class="flex-1 px-4 py-2 bg-blue-500 text-white rounded-lg hover:bg-blue-600 transition-colors"
          >
            Save Recipe
          </button>
          <button 
            @click="cancelPending"
            class="px-4 py-2 bg-dark-border text-dark-text-secondary rounded-lg hover:bg-dark-surface transition-colors"
          >
            Cancel
          </button>
        </div>
      </div>
    </div>

    <!-- Recipe selection modal (for multi-recipe pages) -->
    <RecipeSelectionModal
      v-if="detectedRecipes.length > 0"
      :recipes="detectedRecipes"
      @select="handleRecipeSelect"
      @cancel="cancelRecipeSelection"
    />
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import RecipeUpload from './RecipeUpload.vue'
import RecipeSelectionModal from './RecipeSelectionModal.vue'
import { useRecipeBroadcaster } from '~/composables/useRecipeUpdates'

// Broadcaster to notify frontend of changes
const { broadcast } = useRecipeBroadcaster()

// State
const processing = ref(false)
const uploadError = ref<string | null>(null)
const pendingRecipe = ref<any>(null)
const pendingTagIds = ref<number[]>([])
const allTags = ref<any[]>([])

// Multi-recipe detection state
const detectedRecipes = ref<any[]>([])
const extractedText = ref<string | null>(null)
const pendingFiles = ref<File[]>([])

// Load tags
async function loadTags() {
  try {
    const response = await $fetch<{ tags: any[] }>('/api/recipe/tags')
    allTags.value = response.tags || []
  } catch (error) {
    console.error('Failed to load tags:', error)
  }
}

// Upload handling - receives array of files (1-3 images or 1 text file)
async function handleUpload(files: File[]) {
  processing.value = true
  uploadError.value = null
  pendingRecipe.value = null
  detectedRecipes.value = []
  extractedText.value = null
  pendingFiles.value = files
  
  try {
    // First, detect if there are multiple recipes
    const formData = new FormData()
    for (let i = 0; i < files.length; i++) {
      formData.append(`file_${i}`, files[i])
    }
    formData.append('fileCount', files.length.toString())
    formData.append('detectOnly', 'true')
    
    const detectionResponse = await $fetch<any>('/api/recipe/create', {
      method: 'POST',
      body: formData
    })
    
    // Keep OCR text from images. A text file is uploaded again, because the
    // server stores an extractedText import as source_type image.
    const isTextUpload = files.some(file => file.name.toLowerCase().endsWith('.txt'))
    if (!isTextUpload) {
      extractedText.value = detectionResponse.detection?.extractedText || null
    }
    
    if (detectionResponse.detection?.multipleRecipes) {
      // Multiple recipes found - show selection modal
      detectedRecipes.value = detectionResponse.detection.recipes
      processing.value = false
      return
    }
    
    // Single recipe - proceed with extraction
    await extractRecipe(detectionResponse.detection?.recipes?.[0]?.title)
  } catch (error: any) {
    console.error('Upload failed:', error)
    uploadError.value = error.data?.message || error.message || 'Failed to process recipe'
    processing.value = false
  }
}

// Handle recipe selection from modal
async function handleRecipeSelect(recipeTitle: string) {
  detectedRecipes.value = []
  processing.value = true
  
  try {
    await extractRecipe(recipeTitle)
  } catch (error: any) {
    console.error('Extraction failed:', error)
    uploadError.value = error.data?.message || error.message || 'Failed to extract recipe'
    processing.value = false
  }
}

// Cancel recipe selection
function cancelRecipeSelection() {
  detectedRecipes.value = []
  extractedText.value = null
  pendingFiles.value = []
}

// Handle URL upload
async function handleUrlUpload(url: string) {
  processing.value = true
  uploadError.value = null
  pendingRecipe.value = null
  detectedRecipes.value = []
  extractedText.value = null
  
  try {
    // First, detect if there are multiple recipes
    const detectionResponse = await $fetch<any>('/api/recipe/create-from-url', {
      method: 'POST',
      body: { url, detectOnly: true }
    })
    
    if (detectionResponse.detection?.multipleRecipes) {
      // Multiple recipes found - show selection modal
      detectedRecipes.value = detectionResponse.detection.recipes
      extractedText.value = detectionResponse.detection.extractedText || null
      processing.value = false
      return
    }
    
    // Single recipe - proceed with extraction
    if (detectionResponse.detection?.extractedText) {
      extractedText.value = detectionResponse.detection.extractedText
    }
    
    await extractRecipeFromUrl(url, detectionResponse.detection?.recipes?.[0]?.title)
  } catch (error: any) {
    console.error('URL import failed:', error)
    uploadError.value = error.data?.message || error.message || 'Failed to import recipe from URL'
    processing.value = false
  }
}

// Extract recipe from URL
async function extractRecipeFromUrl(url: string, targetRecipe?: string) {
  const response = await $fetch<any>('/api/recipe/create-from-url', {
    method: 'POST',
    body: { 
      url, 
      selectedRecipe: targetRecipe,
    }
  })
  
  pendingRecipe.value = response.recipe
  // Pre-select suggested tags
  const suggestedTags = response.suggestedTags || []
  pendingTagIds.value = suggestedTags.map((t: any) => t.id)
  
  extractedText.value = null
  
  await loadTags()
  processing.value = false
}

// Extract a specific recipe (or the only one if no title specified)
async function extractRecipe(targetRecipe?: string) {
  const formData = new FormData()
  
  // If we have extracted text from previous OCR, use that instead of re-uploading files
  if (extractedText.value) {
    formData.append('extractedText', extractedText.value)
    if (targetRecipe) {
      formData.append('selectedRecipe', targetRecipe)
    }
  } else {
    // Re-upload files
    for (let i = 0; i < pendingFiles.value.length; i++) {
      formData.append(`file_${i}`, pendingFiles.value[i])
    }
    formData.append('fileCount', pendingFiles.value.length.toString())
    if (targetRecipe) {
      formData.append('selectedRecipe', targetRecipe)
    }
  }
  
  const response = await $fetch<any>('/api/recipe/create', {
    method: 'POST',
    body: formData
  })
  
  pendingRecipe.value = response.recipe
  // Pre-select suggested tags
  const suggestedTags = response.suggestedTags || []
  pendingTagIds.value = suggestedTags.map((t: any) => t.id)
  
  // Clear temporary state
  extractedText.value = null
  pendingFiles.value = []
  
  // Refresh tags list in case new ones were created
  await loadTags()
  processing.value = false
}

function togglePendingTag(tagId: number) {
  const index = pendingTagIds.value.indexOf(tagId)
  if (index === -1) {
    pendingTagIds.value.push(tagId)
  } else {
    pendingTagIds.value.splice(index, 1)
  }
}

async function saveRecipe() {
  if (!pendingRecipe.value) return
  
  try {
    // Update recipe tags
    await $fetch(`/api/recipe/${pendingRecipe.value.id}/tags`, {
      method: 'PUT',
      body: { tagIds: pendingTagIds.value }
    })
    
    // Reset state
    pendingRecipe.value = null
    pendingTagIds.value = []
    
    // Notify frontend to refresh
    broadcast('recipe-created')
  } catch (error) {
    console.error('Failed to save recipe:', error)
    uploadError.value = 'Failed to save recipe tags'
  }
}

function cancelPending() {
  // Delete the pending recipe if user cancels
  if (pendingRecipe.value) {
    $fetch(`/api/recipe/${pendingRecipe.value.id}`, { method: 'DELETE' })
      .catch(err => console.error('Failed to delete pending recipe:', err))
  }
  pendingRecipe.value = null
  pendingTagIds.value = []
}

// Lifecycle
onMounted(async () => {
  await loadTags()
})
</script>

<style scoped>
@import '../recipe.module.css';
</style>
