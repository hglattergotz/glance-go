<template>
  <div class="space-y-6">
    <!-- Recipe List Header -->
    <div>
      <div class="flex items-center justify-between pt-4 mb-2 px-4">
        <label class="block font-medium text-dark-text-secondary" style="font-size: 1.32rem;">
          All Recipes 
          <span v-if="allRecipes.length > 0">({{ allRecipes.length }})</span>
        </label>
      </div>
      
      <!-- Recipe list with swipe actions - full width, no card -->
      <div>
        <div 
          v-for="recipe in allRecipes"
          :key="recipe.id"
          class="recipe-swipe-container-fullwidth"
        >
          <div 
            class="recipe-swipe-item-fullwidth"
            :style="{ transform: `translateX(${getRecipeSwipeOffset(recipe.id)}px)` }"
            @touchstart="onRecipeTouchStart($event, recipe)"
            @touchmove="onRecipeTouchMove($event, recipe)"
            @touchend="onRecipeTouchEnd($event, recipe)"
            @click="handleRecipeClick(recipe)"
          >
            <div class="flex-1 min-w-0">
              <span class="text-dark-text block" style="font-size: 1.2rem;">{{ recipe.title }}</span>
              <span class="text-dark-text-secondary text-sm">
                {{ formatRecipeTiming(recipe) }}
              </span>
            </div>
          </div>
          <div class="recipe-swipe-actions">
            <button 
              class="recipe-action-btn recipe-action-delete"
              @click="confirmDeleteRecipe(recipe)"
            >
              <svg xmlns="http://www.w3.org/2000/svg" class="h-5 w-5" viewBox="0 0 20 20" fill="currentColor">
                <path fill-rule="evenodd" d="M9 2a1 1 0 00-.894.553L7.382 4H4a1 1 0 000 2v10a2 2 0 002 2h8a2 2 0 002-2V6a1 1 0 100-2h-3.382l-.724-1.447A1 1 0 0011 2H9zM7 8a1 1 0 012 0v6a1 1 0 11-2 0V8zm5-1a1 1 0 00-1 1v6a1 1 0 102 0V8a1 1 0 00-1-1z" clip-rule="evenodd" />
              </svg>
            </button>
          </div>
        </div>
        <p v-if="allRecipes.length === 0" class="text-dark-text-secondary text-sm py-4 text-center">
          No recipes yet. Upload an image or text file to add a recipe.
        </p>
      </div>
    </div>

    <!-- Recipe Editor (full-screen overlay) -->
    <RecipeEditor
      v-if="editingRecipeId !== null"
      :recipe-id="editingRecipeId"
      @close="handleEditorClose"
      @saved="handleEditorSaved"
    />

    <!-- Delete confirmation modal -->
    <div v-if="deleteConfirmation" class="fixed inset-0 bg-black flex items-center justify-center z-50">
      <div class="bg-[#1e1e1e] p-6 rounded-lg border border-dark-border max-w-md shadow-2xl">
        <h3 class="text-lg font-semibold text-dark-text mb-2">Confirm Delete</h3>
        <p class="text-dark-text-secondary mb-4">{{ deleteConfirmation.message }}</p>
        <div class="flex gap-3">
          <button 
            @click="executeDelete"
            class="flex-1 px-4 py-2 bg-red-500 text-white rounded-lg hover:bg-red-600 transition-colors"
          >
            Delete
          </button>
          <button 
            @click="deleteConfirmation = null"
            class="flex-1 px-4 py-2 bg-dark-border text-dark-text-secondary rounded-lg hover:bg-dark-bg transition-colors"
          >
            Cancel
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRecipeBroadcaster } from '~/composables/useRecipeUpdates'
import { formatDuration } from '~/utils/timeFormat'
import RecipeEditor from './RecipeEditor.vue'

interface Recipe {
  id: number
  title: string
  prepTimeMinutes?: number | null
  cookTimeMinutes?: number | null
  totalTimeMinutes?: number | null
  timingNotes?: string | null
  servings?: string | null
}

interface DeleteConfirmation {
  recipe: Recipe
  message: string
}

interface SwipeState {
  startX: number
  startY: number
  offset: number
  swiping: boolean
  wasOpen?: boolean
}

// Broadcaster to notify frontend of changes
const { broadcast } = useRecipeBroadcaster()

// State
const allRecipes = ref<Recipe[]>([])
const deleteConfirmation = ref<DeleteConfirmation | null>(null)

// Recipe editor state
const editingRecipeId = ref<number | null>(null)

// Recipe swipe state
const recipeSwipeState = ref<Record<number, SwipeState>>({})
const SWIPE_THRESHOLD = 50
const ACTION_WIDTH = 64 // Width of delete button only

// Track if currently swiping to prevent click
const isSwipingRecipe = ref(false)

// Format recipe timing for display in list
function formatRecipeTiming(recipe: Recipe): string {
  const parts: string[] = []
  if (recipe.totalTimeMinutes != null) {
    parts.push(formatDuration(recipe.totalTimeMinutes))
  }
  if (recipe.servings) {
    parts.push(recipe.servings)
  }
  return parts.length > 0 ? parts.join(' • ') : 'No timing info'
}

// Load recipes
async function loadRecipes() {
  try {
    const response = await $fetch<{ recipes: Recipe[] }>('/api/recipe')
    allRecipes.value = response.recipes || []
  } catch (error) {
    console.error('Failed to load recipes:', error)
  }
}

// Delete recipe
function confirmDeleteRecipe(recipe: Recipe) {
  closeAllRecipeSwipes()
  deleteConfirmation.value = {
    recipe,
    message: `Delete recipe "${recipe.title}"?`
  }
}

async function executeDelete() {
  if (!deleteConfirmation.value) return
  
  const { recipe } = deleteConfirmation.value
  
  try {
    await $fetch(`/api/recipe/${recipe.id}`, { method: 'DELETE' })
    await loadRecipes()
    // Notify frontend to refresh
    broadcast('recipe-deleted')
  } catch (error) {
    console.error('Failed to delete recipe:', error)
  }
  
  deleteConfirmation.value = null
}

// Recipe swipe functions
function getRecipeSwipeOffset(recipeId: number): number {
  return recipeSwipeState.value[recipeId]?.offset || 0
}

function onRecipeTouchStart(event: TouchEvent, recipe: Recipe) {
  const touch = event.touches[0]
  recipeSwipeState.value[recipe.id] = {
    startX: touch.clientX,
    startY: touch.clientY,
    offset: recipeSwipeState.value[recipe.id]?.offset || 0,
    swiping: false
  }
  isSwipingRecipe.value = false
}

function onRecipeTouchMove(event: TouchEvent, recipe: Recipe) {
  const state = recipeSwipeState.value[recipe.id]
  if (!state) return
  
  const touch = event.touches[0]
  const deltaX = touch.clientX - state.startX
  const deltaY = touch.clientY - state.startY
  
  // If vertical movement is greater, don't swipe
  if (!state.swiping && Math.abs(deltaY) > Math.abs(deltaX)) {
    return
  }
  
  state.swiping = true
  isSwipingRecipe.value = true
  
  // Calculate new offset (negative = swiped left)
  let newOffset = deltaX
  if (state.wasOpen) {
    newOffset = deltaX - ACTION_WIDTH
  }
  
  // Clamp between -ACTION_WIDTH and 0
  newOffset = Math.max(-ACTION_WIDTH, Math.min(0, newOffset))
  state.offset = newOffset
  
  // Prevent scrolling while swiping
  if (Math.abs(deltaX) > 10) {
    event.preventDefault()
  }
}

function onRecipeTouchEnd(_event: TouchEvent, recipe: Recipe) {
  const state = recipeSwipeState.value[recipe.id]
  if (!state) return
  
  // Snap to open or closed
  if (state.offset < -SWIPE_THRESHOLD) {
    state.offset = -ACTION_WIDTH
    state.wasOpen = true
  } else {
    state.offset = 0
    state.wasOpen = false
  }
  
  state.swiping = false
  // Reset swiping flag after a short delay to allow click to be prevented
  setTimeout(() => {
    isSwipingRecipe.value = false
  }, 50)
}

// Handle recipe click - open editor if not swiping
function handleRecipeClick(recipe: Recipe) {
  if (isSwipingRecipe.value) return
  
  const state = recipeSwipeState.value[recipe.id]
  // If swiped open, close it instead
  if (state?.wasOpen) {
    state.offset = 0
    state.wasOpen = false
    return
  }
  
  openRecipeEditor(recipe)
}

function closeAllRecipeSwipes() {
  for (const recipeId in recipeSwipeState.value) {
    recipeSwipeState.value[recipeId] = { startX: 0, startY: 0, offset: 0, swiping: false, wasOpen: false }
  }
}

// Recipe editor functions
function openRecipeEditor(recipe: Recipe) {
  closeAllRecipeSwipes()
  editingRecipeId.value = recipe.id
}

function handleEditorClose() {
  editingRecipeId.value = null
}

async function handleEditorSaved() {
  editingRecipeId.value = null
  await loadRecipes()
  // Notify frontend to refresh
  broadcast('recipe-updated')
}

// Lifecycle
onMounted(async () => {
  await loadRecipes()
})
</script>

<style scoped>
@import '../recipe.module.css';

/* Full-width recipe rows without card background */
.recipe-swipe-container-fullwidth {
  position: relative;
  overflow: hidden;
}

.recipe-swipe-item-fullwidth {
  display: flex;
  align-items: center;
  padding: 12px 16px;
  background: var(--dark-bg, #0a0a0a);
  border-bottom: 1px solid var(--dark-border, #374151);
  transition: transform 0.15s ease-out;
  position: relative;
  z-index: 1;
  cursor: pointer;
}

.recipe-swipe-item-fullwidth:active {
  background: rgba(255, 255, 255, 0.03);
}

/* Swipe actions hidden behind the item */
.recipe-swipe-actions {
  position: absolute;
  right: 0;
  top: 0;
  bottom: 0;
  display: flex;
  z-index: 0;
}

.recipe-action-btn {
  width: 64px;
  height: 100%;
  display: flex;
  align-items: center;
  justify-content: center;
  border: none;
  cursor: pointer;
  color: white;
}

.recipe-action-delete {
  background: #ef4444;
}

.recipe-action-btn:active {
  opacity: 0.8;
}
</style>
