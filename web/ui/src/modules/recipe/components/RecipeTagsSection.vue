<template>
  <div class="space-y-6">
    <!-- Tag Management Section -->
    <div>
      <div class="flex items-center justify-between pt-4 mb-2 px-4">
        <label class="block font-medium text-dark-text-secondary" style="font-size: 1.32rem;">Manage Tags</label>
        <button 
          @click="showNewTagInput = !showNewTagInput"
          class="text-blue-400 hover:text-blue-300"
          style="font-size: 1.32rem;"
        >
          + Add Tag
        </button>
      </div>
      
      <!-- New tag input -->
      <div v-if="showNewTagInput" class="mb-4 flex gap-2 px-4">
        <input 
          v-model="newTagName"
          type="text"
          placeholder="Enter tag name..."
          class="flex-1 px-3 py-2 bg-dark-bg border border-dark-border rounded-lg text-dark-text focus:outline-none focus:ring-2 focus:ring-blue-500"
          @keyup.enter="createTag"
        />
        <button 
          @click="createTag"
          :disabled="!newTagName.trim()"
          class="px-4 py-2 bg-blue-500 text-white rounded-lg hover:bg-blue-600 disabled:opacity-50 disabled:cursor-not-allowed transition-colors"
        >
          Add
        </button>
      </div>
      
      <!-- Tag list with swipe actions - full width, no card -->
      <div>
        <div 
          v-for="tag in allTags"
          :key="tag.id"
          class="tag-swipe-container-fullwidth"
        >
          <div 
            class="tag-swipe-item-fullwidth"
            :style="{ transform: `translateX(${getTagSwipeOffset(tag.id)}px)` }"
            @touchstart="onTagTouchStart($event, tag)"
            @touchmove="onTagTouchMove($event, tag)"
            @touchend="onTagTouchEnd($event, tag)"
          >
            <span class="text-dark-text" style="font-size: 1.2rem;">{{ tag.name }}</span>
            <span class="text-dark-text-secondary text-sm ml-2">({{ tag.recipeCount }})</span>
          </div>
          <div class="tag-swipe-actions">
            <button 
              class="tag-action-btn tag-action-edit"
              @click="startEditTag(tag)"
            >
              <svg xmlns="http://www.w3.org/2000/svg" class="h-5 w-5" viewBox="0 0 20 20" fill="currentColor">
                <path d="M17.414 2.586a2 2 0 00-2.828 0L7 10.172V13h2.828l7.586-7.586a2 2 0 000-2.828z" />
                <path fill-rule="evenodd" d="M2 6a2 2 0 012-2h4a1 1 0 010 2H4v10h10v-4a1 1 0 112 0v4a2 2 0 01-2 2H4a2 2 0 01-2-2V6z" clip-rule="evenodd" />
              </svg>
            </button>
            <button 
              class="tag-action-btn tag-action-delete"
              @click="confirmDeleteTag(tag)"
            >
              <svg xmlns="http://www.w3.org/2000/svg" class="h-5 w-5" viewBox="0 0 20 20" fill="currentColor">
                <path fill-rule="evenodd" d="M9 2a1 1 0 00-.894.553L7.382 4H4a1 1 0 000 2v10a2 2 0 002 2h8a2 2 0 002-2V6a1 1 0 100-2h-3.382l-.724-1.447A1 1 0 0011 2H9zM7 8a1 1 0 012 0v6a1 1 0 11-2 0V8zm5-1a1 1 0 00-1 1v6a1 1 0 102 0V8a1 1 0 00-1-1z" clip-rule="evenodd" />
              </svg>
            </button>
          </div>
        </div>
        <p v-if="allTags.length === 0" class="text-dark-text-secondary text-sm py-4 text-center">
          No tags yet. Tags will be created when you add recipes.
        </p>
      </div>
    </div>

    <!-- Tag Edit Modal -->
    <div v-if="editingTag" class="fixed inset-0 bg-black flex items-center justify-center z-50">
      <div class="bg-[#1e1e1e] p-6 rounded-lg border border-dark-border max-w-md w-full mx-4 shadow-2xl">
        <h3 class="text-lg font-semibold text-dark-text mb-4">Edit Tag</h3>
        
        <div>
          <label class="block text-sm text-dark-text-secondary mb-1">Tag Name</label>
          <input 
            v-model="editTagName"
            type="text"
            placeholder="Enter tag name..."
            class="w-full px-3 py-2 bg-dark-bg border border-dark-border rounded-lg text-dark-text focus:outline-none focus:ring-2 focus:ring-blue-500"
            @keyup.enter="saveTagEdit"
          />
        </div>
        
        <div class="flex gap-3 mt-6">
          <button 
            @click="saveTagEdit"
            :disabled="!editTagName.trim() || savingTag"
            class="flex-1 px-4 py-2 bg-blue-500 text-white rounded-lg hover:bg-blue-600 disabled:opacity-50 transition-colors"
          >
            {{ savingTag ? 'Saving...' : 'Save' }}
          </button>
          <button 
            @click="cancelTagEdit"
            :disabled="savingTag"
            class="px-4 py-2 bg-dark-border text-dark-text-secondary rounded-lg hover:bg-dark-bg transition-colors"
          >
            Cancel
          </button>
        </div>
      </div>
    </div>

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

interface Tag {
  id: number
  name: string
  recipeCount: number
}

interface DeleteConfirmation {
  tag: Tag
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
const allTags = ref<Tag[]>([])
const showNewTagInput = ref(false)
const newTagName = ref('')
const deleteConfirmation = ref<DeleteConfirmation | null>(null)

// Tag edit state
const editingTag = ref<Tag | null>(null)
const editTagName = ref('')
const savingTag = ref(false)

// Tag swipe state
const tagSwipeState = ref<Record<number, SwipeState>>({})
const SWIPE_THRESHOLD = 50
const ACTION_WIDTH = 96 // Width of both action buttons combined (48px each)

// Load tags
async function loadTags() {
  try {
    const response = await $fetch<{ tags: Tag[] }>('/api/recipe/tags')
    allTags.value = response.tags || []
  } catch (error) {
    console.error('Failed to load tags:', error)
  }
}

// Tag management
async function createTag() {
  const name = newTagName.value.trim()
  if (!name) return
  
  try {
    await $fetch('/api/recipe/tags/create', {
      method: 'POST',
      body: { name }
    })
    newTagName.value = ''
    showNewTagInput.value = false
    await loadTags()
    
    // Notify frontend to refresh
    broadcast('tag-created')
  } catch (error) {
    console.error('Failed to create tag:', error)
  }
}

function confirmDeleteTag(tag: Tag) {
  if (tag.recipeCount > 0) {
    deleteConfirmation.value = {
      tag,
      message: `Tag "${tag.name}" is assigned to ${tag.recipeCount} recipe(s). Are you sure you want to delete it?`
    }
  } else {
    deleteConfirmation.value = {
      tag,
      message: `Delete tag "${tag.name}"?`
    }
  }
}

async function executeDelete() {
  if (!deleteConfirmation.value) return
  
  const { tag } = deleteConfirmation.value
  
  try {
    await $fetch(`/api/recipe/tags/${tag.id}?force=true`, { method: 'DELETE' })
    await loadTags()
    // Notify frontend to refresh
    broadcast('tag-deleted')
  } catch (error) {
    console.error('Failed to delete tag:', error)
  }
  
  deleteConfirmation.value = null
}

// Tag swipe functions
function getTagSwipeOffset(tagId: number): number {
  return tagSwipeState.value[tagId]?.offset || 0
}

function onTagTouchStart(event: TouchEvent, tag: Tag) {
  const touch = event.touches[0]
  tagSwipeState.value[tag.id] = {
    startX: touch.clientX,
    startY: touch.clientY,
    offset: tagSwipeState.value[tag.id]?.offset || 0,
    swiping: false
  }
}

function onTagTouchMove(event: TouchEvent, tag: Tag) {
  const state = tagSwipeState.value[tag.id]
  if (!state) return
  
  const touch = event.touches[0]
  const deltaX = touch.clientX - state.startX
  const deltaY = touch.clientY - state.startY
  
  // If vertical movement is greater, don't swipe
  if (!state.swiping && Math.abs(deltaY) > Math.abs(deltaX)) {
    return
  }
  
  state.swiping = true
  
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

function onTagTouchEnd(_event: TouchEvent, tag: Tag) {
  const state = tagSwipeState.value[tag.id]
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
}

function closeAllTagSwipes() {
  for (const tagId in tagSwipeState.value) {
    tagSwipeState.value[tagId] = { startX: 0, startY: 0, offset: 0, swiping: false, wasOpen: false }
  }
}

// Tag edit functions
function startEditTag(tag: Tag) {
  closeAllTagSwipes()
  editingTag.value = tag
  editTagName.value = tag.name
}

function cancelTagEdit() {
  editingTag.value = null
  editTagName.value = ''
}

async function saveTagEdit() {
  if (!editingTag.value || !editTagName.value.trim()) return
  
  savingTag.value = true
  
  try {
    await $fetch(`/api/recipe/tags/${editingTag.value.id}`, {
      method: 'PUT',
      body: { name: editTagName.value.trim() }
    })
    
    await loadTags()
    cancelTagEdit()
    
    // Notify frontend to refresh
    broadcast('tag-updated')
  } catch (error) {
    console.error('Failed to update tag:', error)
  } finally {
    savingTag.value = false
  }
}

// Lifecycle
onMounted(async () => {
  await loadTags()
})
</script>

<style scoped>
@import '../recipe.module.css';

/* Full-width tag rows without card background */
.tag-swipe-container-fullwidth {
  position: relative;
  overflow: hidden;
}

.tag-swipe-item-fullwidth {
  display: flex;
  align-items: center;
  padding: 10px 16px;
  background: var(--dark-bg, #0a0a0a);
  border-bottom: 1px solid var(--dark-border, #374151);
  transition: transform 0.15s ease-out;
  position: relative;
  z-index: 1;
}

/* Override tag-swipe-actions to be hidden behind the item */
.tag-swipe-container-fullwidth .tag-swipe-actions {
  position: absolute;
  right: 0;
  top: 0;
  bottom: 0;
  display: flex;
  z-index: 0;
}
</style>
