<template>
  <div class="tags-screen">
    <!-- Loading state -->
    <div v-if="loadingTags" class="loading-state">
      <span>Loading tags...</span>
    </div>

    <!-- Error state -->
    <div v-else-if="tagsError" class="error-state">
      <span>{{ tagsError }}</span>
      <button @click="fetchAllTags" class="retry-btn">Retry</button>
    </div>

    <!-- Tag cloud content -->
    <div v-else class="tags-content">
      <div class="section-header">
        <h2 class="section-title">Tags</h2>
        <span class="tag-count">{{ assignedTagIds.size }} selected</span>
      </div>

      <!-- Tag cloud display -->
      <div v-if="allTags.length > 0" class="tag-cloud-container">
        <button
          v-for="tag in allTags"
          :key="tag.id"
          :class="[
            'tag-chip',
            { 'assigned': assignedTagIds.has(tag.id) }
          ]"
          @click="handleToggleTag(tag)"
          :aria-pressed="assignedTagIds.has(tag.id)"
        >
          {{ tag.name }}
        </button>
      </div>

      <!-- Empty state -->
      <div v-else class="empty-state">
        <p class="empty-message">No tags available yet.</p>
        <p class="empty-hint">Create your first tag below.</p>
      </div>

      <!-- Add new tag section -->
      <div class="add-tag-section">
        <button 
          v-if="!showNewTagInput"
          class="add-tag-btn"
          @click="showNewTagInput = true"
        >
          <svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="currentColor" class="add-icon">
            <path fill-rule="evenodd" d="M12 3.75a.75.75 0 01.75.75v6.75h6.75a.75.75 0 010 1.5h-6.75v6.75a.75.75 0 01-1.5 0v-6.75H4.5a.75.75 0 010-1.5h6.75V4.5a.75.75 0 01.75-.75z" clip-rule="evenodd" />
          </svg>
          Add New Tag
        </button>

        <!-- New tag input form -->
        <div v-else class="new-tag-form">
          <input
            ref="newTagInputRef"
            v-model="newTagName"
            type="text"
            class="new-tag-input"
            placeholder="Enter tag name..."
            maxlength="50"
            @keyup.enter="handleCreateTag"
            @keyup.escape="cancelNewTag"
          />
          <div class="new-tag-actions">
            <button 
              class="action-btn cancel-btn"
              @click="cancelNewTag"
            >
              Cancel
            </button>
            <button 
              class="action-btn create-btn"
              :disabled="!newTagName.trim() || creatingTag"
              @click="handleCreateTag"
            >
              {{ creatingTag ? 'Creating...' : 'Create' }}
            </button>
          </div>
          <p v-if="createTagError" class="error-message">{{ createTagError }}</p>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
/**
 * TagsScreen - Edit screen for recipe tags
 * 
 * Displays a tag cloud showing all available tags with:
 * - Visual highlighting for assigned tags
 * - Tap to toggle tag assignment
 * - Add new tag functionality
 * 
 * Requirements: 5.1, 5.2, 5.3, 5.4, 5.5, 5.6, 5.7, 5.8
 */
import { ref, computed, onMounted, nextTick } from 'vue'
import type { RecipeEditorState, Tag } from '~/composables/useRecipeEditorState'

interface Props {
  /** The editor state from useRecipeEditorState */
  editorState: RecipeEditorState
}

const props = defineProps<Props>()

// All available tags from API
const allTags = ref<Tag[]>([])
const loadingTags = ref(true)
const tagsError = ref<string | null>(null)

// New tag creation state
const showNewTagInput = ref(false)
const newTagName = ref('')
const creatingTag = ref(false)
const createTagError = ref<string | null>(null)
const newTagInputRef = ref<HTMLInputElement | null>(null)

// Computed: Set of assigned tag IDs for quick lookup
// Requirements: 5.2
const assignedTagIds = computed(() => {
  const tags = props.editorState.recipe.value?.tags ?? []
  return new Set(tags.map(t => t.id))
})

// Computed: Currently assigned tags
const assignedTags = computed(() => {
  return props.editorState.recipe.value?.tags ?? []
})

/**
 * Fetch all available tags from API
 * Requirements: 5.1
 */
async function fetchAllTags(): Promise<void> {
  loadingTags.value = true
  tagsError.value = null
  
  try {
    const response = await $fetch<{ tags: Tag[] }>('/api/recipe/tags')
    allTags.value = response.tags || []
  } catch (err: any) {
    console.error('Failed to fetch tags:', err)
    tagsError.value = err.message || 'Failed to load tags'
  } finally {
    loadingTags.value = false
  }
}

/**
 * Toggle tag assignment
 * Requirements: 5.3, 5.4, 5.8
 */
function handleToggleTag(tag: Tag): void {
  const currentTags = [...assignedTags.value]
  const isAssigned = assignedTagIds.value.has(tag.id)
  
  let newTags: Tag[]
  if (isAssigned) {
    // Remove tag
    newTags = currentTags.filter(t => t.id !== tag.id)
  } else {
    // Add tag
    newTags = [...currentTags, tag]
  }
  
  // Update editor state - this marks tags as dirty
  props.editorState.updateField('tags', newTags)
}

/**
 * Create a new tag and assign it to the recipe
 * Requirements: 5.5, 5.6, 5.7
 */
async function handleCreateTag(): Promise<void> {
  const name = newTagName.value.trim()
  if (!name || creatingTag.value) return
  
  creatingTag.value = true
  createTagError.value = null
  
  try {
    const response = await $fetch<{ success: boolean; tag: Tag; created: boolean }>('/api/recipe/tags/create', {
      method: 'POST',
      body: { name }
    })
    
    if (response.success && response.tag) {
      // Add to all tags list if it was newly created
      if (response.created) {
        allTags.value = [...allTags.value, response.tag]
      }
      
      // Assign the tag to the recipe if not already assigned
      if (!assignedTagIds.value.has(response.tag.id)) {
        const newTags = [...assignedTags.value, response.tag]
        props.editorState.updateField('tags', newTags)
      }
      
      // Reset form
      cancelNewTag()
    }
  } catch (err: any) {
    console.error('Failed to create tag:', err)
    createTagError.value = err.data?.message || err.message || 'Failed to create tag'
  } finally {
    creatingTag.value = false
  }
}

/**
 * Cancel new tag creation
 */
function cancelNewTag(): void {
  showNewTagInput.value = false
  newTagName.value = ''
  createTagError.value = null
}

// Focus input when showing new tag form
function focusNewTagInput(): void {
  nextTick(() => {
    newTagInputRef.value?.focus()
  })
}

// Watch for showNewTagInput changes to focus
import { watch } from 'vue'
watch(showNewTagInput, (show) => {
  if (show) {
    focusNewTagInput()
  }
})

// Lifecycle
onMounted(() => {
  fetchAllTags()
})

// Expose for testing
defineExpose({
  allTags,
  assignedTagIds,
  loadingTags,
  tagsError,
  fetchAllTags,
  handleToggleTag,
  handleCreateTag,
  showNewTagInput,
  newTagName,
  creatingTag,
  createTagError
})
</script>

<style scoped>
.tags-screen {
  height: 100%;
  display: flex;
  flex-direction: column;
  padding: 16px;
}

/* Loading and error states */
.loading-state,
.error-state {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  height: 100%;
  gap: 16px;
  color: var(--dark-text-secondary, rgba(255, 255, 255, 0.7));
}

.retry-btn {
  padding: 8px 16px;
  background: rgba(255, 255, 255, 0.1);
  border: none;
  border-radius: 8px;
  color: var(--dark-text, white);
  cursor: pointer;
  transition: background 0.15s ease;
  min-height: 44px;
}

.retry-btn:hover {
  background: rgba(255, 255, 255, 0.15);
}

/* Content area */
.tags-content {
  display: flex;
  flex-direction: column;
  height: 100%;
  gap: 16px;
}

/* Section header */
.section-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.section-title {
  font-size: 1.125rem;
  font-weight: 600;
  color: var(--dark-text, white);
  margin: 0;
}

.tag-count {
  font-size: 0.875rem;
  color: var(--dark-text-secondary, rgba(255, 255, 255, 0.6));
}

/* Tag cloud */
.tag-cloud-container {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  align-content: flex-start;
  flex: 1;
  overflow-y: auto;
  -webkit-overflow-scrolling: touch;
  padding: 4px 0;
}

.tag-chip {
  padding: 8px 16px;
  border-radius: 20px;
  font-size: 0.9375rem;
  font-weight: 400;
  transition: all 0.15s ease;
  border: 2px solid transparent;
  cursor: pointer;
  background: rgba(255, 255, 255, 0.08);
  color: var(--dark-text-secondary, rgba(255, 255, 255, 0.7));
  white-space: nowrap;
  min-height: 44px;
  display: flex;
  align-items: center;
}

.tag-chip:hover {
  background: rgba(255, 255, 255, 0.12);
  color: var(--dark-text, white);
}

.tag-chip:active {
  transform: scale(0.98);
}

/* Assigned tag styling - Requirements: 5.2 */
.tag-chip.assigned {
  background: rgba(59, 130, 246, 0.2);
  border-color: #3b82f6;
  color: #60a5fa;
}

.tag-chip.assigned:hover {
  background: rgba(59, 130, 246, 0.3);
}

/* Empty state */
.empty-state {
  flex: 1;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 8px;
  text-align: center;
}

.empty-message {
  font-size: 1rem;
  color: var(--dark-text-secondary, rgba(255, 255, 255, 0.7));
  margin: 0;
}

.empty-hint {
  font-size: 0.875rem;
  color: var(--dark-text-tertiary, rgba(255, 255, 255, 0.5));
  margin: 0;
}

/* Add tag section */
.add-tag-section {
  margin-top: auto;
  padding-top: 16px;
  border-top: 1px solid var(--dark-border, #374151);
}

.add-tag-btn {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 8px;
  width: 100%;
  padding: 12px 16px;
  background: rgba(255, 255, 255, 0.08);
  border: 1px dashed var(--dark-border, #374151);
  border-radius: 8px;
  color: var(--dark-text-secondary, rgba(255, 255, 255, 0.7));
  font-size: 0.9375rem;
  cursor: pointer;
  transition: all 0.15s ease;
  min-height: 48px;
}

.add-tag-btn:hover {
  background: rgba(255, 255, 255, 0.12);
  border-color: rgba(255, 255, 255, 0.3);
  color: var(--dark-text, white);
}

.add-icon {
  width: 20px;
  height: 20px;
}

/* New tag form */
.new-tag-form {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.new-tag-input {
  width: 100%;
  padding: 12px 16px;
  background: rgba(255, 255, 255, 0.08);
  border: 1px solid var(--dark-border, #374151);
  border-radius: 8px;
  color: var(--dark-text, white);
  font-size: 0.9375rem;
  outline: none;
  transition: border-color 0.15s ease;
  min-height: 48px;
}

.new-tag-input:focus {
  border-color: #3b82f6;
}

.new-tag-input::placeholder {
  color: var(--dark-text-tertiary, rgba(255, 255, 255, 0.4));
}

.new-tag-actions {
  display: flex;
  gap: 12px;
}

.action-btn {
  flex: 1;
  padding: 10px 16px;
  border: none;
  border-radius: 8px;
  font-size: 0.875rem;
  font-weight: 500;
  cursor: pointer;
  transition: background 0.15s ease;
  min-height: 44px;
}

.cancel-btn {
  background: var(--dark-border, #374151);
  color: var(--dark-text-secondary, rgba(255, 255, 255, 0.7));
}

.cancel-btn:hover {
  background: #4b5563;
  color: var(--dark-text, white);
}

.create-btn {
  background: #3b82f6;
  color: white;
}

.create-btn:hover:not(:disabled) {
  background: #2563eb;
}

.create-btn:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}

.error-message {
  font-size: 0.8125rem;
  color: #ef4444;
  margin: 0;
}
</style>
