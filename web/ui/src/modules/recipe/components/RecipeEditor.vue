<template>
  <div class="recipe-editor-overlay" @click.self="handleClose">
    <div class="recipe-editor">
      <!-- Header with title and actions -->
      <header class="editor-header">
        <button 
          class="close-btn" 
          @click="handleClose"
          aria-label="Close editor"
        >
          <svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="currentColor">
            <path fill-rule="evenodd" d="M5.47 5.47a.75.75 0 011.06 0L12 10.94l5.47-5.47a.75.75 0 111.06 1.06L13.06 12l5.47 5.47a.75.75 0 11-1.06 1.06L12 13.06l-5.47 5.47a.75.75 0 01-1.06-1.06L10.94 12 5.47 6.53a.75.75 0 010-1.06z" clip-rule="evenodd" />
          </svg>
        </button>
        
        <h1 class="editor-title">{{ recipe?.title || 'Loading...' }}</h1>
        
        <button 
          class="save-btn"
          :disabled="saving || !hasUnsavedChanges"
          @click="handleSave"
        >
          {{ saving ? 'Saving...' : 'Save' }}
        </button>
      </header>

      <!-- Save error toast -->
      <div v-if="saveError" class="save-error-toast">
        <span>{{ saveError }}</span>
        <button @click="clearSaveError" class="toast-close-btn" aria-label="Dismiss error">×</button>
      </div>

      <!-- Content area for active screen -->
      <main class="editor-content">
        <div v-if="loading" class="loading-state">
          <span>Loading recipe...</span>
        </div>
        
        <div v-else-if="loadError" class="error-state">
          <span>{{ loadError }}</span>
          <button @click="loadRecipe" class="retry-btn">Retry</button>
        </div>
        
        <div v-else class="screen-content">
          <!-- Basic Info Screen -->
          <BasicInfoScreen 
            v-if="activeScreen === 'info'"
            :editor-state="editorState"
          />
          
          <!-- Ingredients Screen -->
          <IngredientsScreen
            v-else-if="activeScreen === 'ingredients'"
            :editor-state="editorState"
          />
          
          <!-- Instructions Screen -->
          <InstructionsScreen
            v-else-if="activeScreen === 'instructions'"
            :editor-state="editorState"
          />
          
          <!-- Tags Screen -->
          <TagsScreen
            v-else-if="activeScreen === 'tags'"
            :editor-state="editorState"
          />
          
          <!-- Equipment Screen -->
          <EquipmentScreen
            v-else-if="activeScreen === 'equipment'"
            :editor-state="editorState"
          />
          
          <!-- Notes Screen -->
          <NotesScreen
            v-else-if="activeScreen === 'notes'"
            :editor-state="editorState"
          />
          
          <!-- Placeholder for other screens - will be implemented in later tasks -->
          <div v-else class="placeholder-screen">
            <p class="placeholder-text">{{ getScreenLabel(activeScreen) }} Screen</p>
            <p class="placeholder-hint">Content will be implemented in subsequent tasks</p>
          </div>
        </div>
      </main>

      <!-- Bottom tab navigation with 6 tabs -->
      <nav class="editor-tabs">
        <button
          v-for="tab in tabs"
          :key="tab.id"
          @click="activeScreen = tab.id"
          class="tab-btn"
          :class="{ active: activeScreen === tab.id }"
          :aria-label="`Switch to ${tab.label}`"
          :aria-current="activeScreen === tab.id ? 'page' : undefined"
        >
          <component :is="tab.icon" class="tab-icon" />
          <span class="tab-label">{{ tab.label }}</span>
        </button>
      </nav>

      <!-- Unsaved changes confirmation dialog -->
      <div v-if="showDiscardDialog" class="dialog-overlay" @click.self="showDiscardDialog = false">
        <div class="dialog">
          <h3 class="dialog-title">Unsaved Changes</h3>
          <p class="dialog-message">You have unsaved changes. Do you want to discard them?</p>
          <div class="dialog-actions">
            <button @click="confirmDiscard" class="dialog-btn dialog-btn-danger">
              Discard
            </button>
            <button @click="showDiscardDialog = false" class="dialog-btn dialog-btn-secondary">
              Keep Editing
            </button>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
/**
 * RecipeEditor - Full-screen recipe editing interface
 * 
 * Provides comprehensive editing capabilities for all recipe data:
 * - Basic info (title, timing, servings)
 * - Ingredients list
 * - Instructions list
 * - Tags management
 * - Equipment list
 * - Notes list
 * 
 * Requirements: 1.1, 1.2, 1.3, 1.4, 1.5, 8.1
 */
import { ref, computed, onMounted, h, type FunctionalComponent } from 'vue'
import { useRecipeEditorState, type EditorScreen } from '~/composables/useRecipeEditorState'
import BasicInfoScreen from './BasicInfoScreen.vue'
import IngredientsScreen from './IngredientsScreen.vue'
import InstructionsScreen from './InstructionsScreen.vue'
import TagsScreen from './TagsScreen.vue'
import EquipmentScreen from './EquipmentScreen.vue'
import NotesScreen from './NotesScreen.vue'

interface TabItem {
  id: EditorScreen
  label: string
  icon: FunctionalComponent
}

interface Props {
  /** The ID of the recipe to edit */
  recipeId: number
}

const props = defineProps<Props>()

const emit = defineEmits<{
  /** Emitted when the editor is closed */
  close: []
  /** Emitted when the recipe is saved successfully */
  saved: []
}>()

// Use the editor state composable
const editorState = useRecipeEditorState({
  recipeId: props.recipeId,
  onSaved: () => emit('saved'),
  onError: (err) => console.error('Editor error:', err)
})

// Destructure for template access
const { 
  recipe, 
  loading, 
  error, 
  saving, 
  hasUnsavedChanges,
  loadRecipe,
  save
} = editorState

// Local state for active screen, dialog, and save errors
const activeScreen = ref<EditorScreen>('info')
const showDiscardDialog = ref(false)
const saveError = ref<string | null>(null)

// Computed: separate load error from save error
// Load error shows when recipe fails to load initially
const loadError = computed(() => {
  // Only show as load error if we don't have a recipe loaded
  if (!recipe.value && error.value) {
    return error.value
  }
  return null
})

// Clear save error
function clearSaveError() {
  saveError.value = null
}
// Simple SVG icon components
const InfoIcon: FunctionalComponent = () => h('svg', { 
  xmlns: 'http://www.w3.org/2000/svg', 
  viewBox: '0 0 24 24', 
  fill: 'currentColor' 
}, [
  h('path', { 
    'fill-rule': 'evenodd',
    d: 'M2.25 12c0-5.385 4.365-9.75 9.75-9.75s9.75 4.365 9.75 9.75-4.365 9.75-9.75 9.75S2.25 17.385 2.25 12zm8.706-1.442c1.146-.573 2.437.463 2.126 1.706l-.709 2.836.042-.02a.75.75 0 01.67 1.34l-.04.022c-1.147.573-2.438-.463-2.127-1.706l.71-2.836-.042.02a.75.75 0 11-.671-1.34l.041-.022zM12 9a.75.75 0 100-1.5.75.75 0 000 1.5z',
    'clip-rule': 'evenodd'
  })
])


const ListIcon: FunctionalComponent = () => h('svg', { 
  xmlns: 'http://www.w3.org/2000/svg', 
  viewBox: '0 0 24 24', 
  fill: 'currentColor' 
}, [
  h('path', { 
    'fill-rule': 'evenodd',
    d: 'M2.625 6.75a1.125 1.125 0 112.25 0 1.125 1.125 0 01-2.25 0zm4.875 0A.75.75 0 018.25 6h12a.75.75 0 010 1.5h-12a.75.75 0 01-.75-.75zM2.625 12a1.125 1.125 0 112.25 0 1.125 1.125 0 01-2.25 0zM7.5 12a.75.75 0 01.75-.75h12a.75.75 0 010 1.5h-12A.75.75 0 017.5 12zm-4.875 5.25a1.125 1.125 0 112.25 0 1.125 1.125 0 01-2.25 0zm4.875 0a.75.75 0 01.75-.75h12a.75.75 0 010 1.5h-12a.75.75 0 01-.75-.75z',
    'clip-rule': 'evenodd'
  })
])

const NumberedListIcon: FunctionalComponent = () => h('svg', { 
  xmlns: 'http://www.w3.org/2000/svg', 
  viewBox: '0 0 24 24', 
  fill: 'currentColor' 
}, [
  h('path', { 
    'fill-rule': 'evenodd',
    d: 'M5.5 5.5a1 1 0 00-1-1H3a.5.5 0 000 1h.5v2H3a.5.5 0 000 1h2a.5.5 0 000-1h-.5v-2zm4 .25a.75.75 0 01.75-.75h10a.75.75 0 010 1.5h-10a.75.75 0 01-.75-.75zm0 6a.75.75 0 01.75-.75h10a.75.75 0 010 1.5h-10a.75.75 0 01-.75-.75zm0 6a.75.75 0 01.75-.75h10a.75.75 0 010 1.5h-10a.75.75 0 01-.75-.75zM3 11a.5.5 0 000 1h1.5a.5.5 0 01.5.5v.5H3.5a.5.5 0 000 1H5v.5a.5.5 0 01-.5.5H3a.5.5 0 000 1h1.5a1.5 1.5 0 001.5-1.5v-2A1.5 1.5 0 004.5 11H3zm0 6a.5.5 0 000 1h1.5a.5.5 0 01.5.5v.5H3.5a.5.5 0 000 1H5v.5a.5.5 0 01-.5.5H3a.5.5 0 000 1h1.5a1.5 1.5 0 001.5-1.5v-2A1.5 1.5 0 004.5 17H3z',
    'clip-rule': 'evenodd'
  })
])

const TagIcon: FunctionalComponent = () => h('svg', { 
  xmlns: 'http://www.w3.org/2000/svg', 
  viewBox: '0 0 24 24', 
  fill: 'currentColor' 
}, [
  h('path', { 
    'fill-rule': 'evenodd',
    d: 'M5.25 2.25a3 3 0 00-3 3v4.318a3 3 0 00.879 2.121l9.58 9.581c.92.92 2.39.92 3.31 0l4.908-4.908a2.25 2.25 0 000-3.182l-9.58-9.581a3 3 0 00-2.122-.879H5.25zM6.375 7.5a1.125 1.125 0 100-2.25 1.125 1.125 0 000 2.25z',
    'clip-rule': 'evenodd'
  })
])

const ToolsIcon: FunctionalComponent = () => h('svg', { 
  xmlns: 'http://www.w3.org/2000/svg', 
  viewBox: '0 0 24 24', 
  fill: 'currentColor' 
}, [
  h('path', { 
    'fill-rule': 'evenodd',
    d: 'M12 6.75a5.25 5.25 0 016.775-5.025.75.75 0 01.313 1.248l-3.32 3.319c.063.475.276.934.641 1.299.365.365.824.578 1.3.64l3.318-3.319a.75.75 0 011.248.313 5.25 5.25 0 01-5.472 6.756c-1.018-.086-1.87.1-2.309.634L7.344 21.3A3.298 3.298 0 112.7 16.657l8.684-7.151c.533-.44.72-1.291.634-2.309A5.342 5.342 0 0112 6.75zM4.117 19.125a.75.75 0 01.75-.75h.008a.75.75 0 01.75.75v.008a.75.75 0 01-.75.75h-.008a.75.75 0 01-.75-.75v-.008z',
    'clip-rule': 'evenodd'
  })
])

const NotesIcon: FunctionalComponent = () => h('svg', { 
  xmlns: 'http://www.w3.org/2000/svg', 
  viewBox: '0 0 24 24', 
  fill: 'currentColor' 
}, [
  h('path', { 
    'fill-rule': 'evenodd',
    d: 'M5.625 1.5c-1.036 0-1.875.84-1.875 1.875v17.25c0 1.035.84 1.875 1.875 1.875h12.75c1.035 0 1.875-.84 1.875-1.875V12.75A3.75 3.75 0 0016.5 9h-1.875a1.875 1.875 0 01-1.875-1.875V5.25A3.75 3.75 0 009 1.5H5.625zM7.5 15a.75.75 0 01.75-.75h7.5a.75.75 0 010 1.5h-7.5A.75.75 0 017.5 15zm.75 2.25a.75.75 0 000 1.5H12a.75.75 0 000-1.5H8.25z',
    'clip-rule': 'evenodd'
  }),
  h('path', { 
    d: 'M12.971 1.816A5.23 5.23 0 0114.25 5.25v1.875c0 .207.168.375.375.375H16.5a5.23 5.23 0 013.434 1.279 9.768 9.768 0 00-6.963-6.963z'
  })
])

// Tab configuration
const tabs: TabItem[] = [
  { id: 'info', label: 'Info', icon: InfoIcon },
  { id: 'ingredients', label: 'Ingredients', icon: ListIcon },
  { id: 'instructions', label: 'Steps', icon: NumberedListIcon },
  { id: 'tags', label: 'Tags', icon: TagIcon },
  { id: 'equipment', label: 'Equipment', icon: ToolsIcon },
  { id: 'notes', label: 'Notes', icon: NotesIcon },
]

// Methods
function getScreenLabel(screen: EditorScreen): string {
  const tab = tabs.find(t => t.id === screen)
  return tab?.label || screen
}

function handleClose() {
  if (hasUnsavedChanges.value) {
    showDiscardDialog.value = true
  } else {
    emit('close')
  }
}

function confirmDiscard() {
  showDiscardDialog.value = false
  emit('close')
}

async function handleSave() {
  // Clear any previous save error
  saveError.value = null
  
  const success = await save()
  if (success) {
    emit('close')
  } else {
    // Show save error (validation or API error)
    saveError.value = error.value || 'Failed to save recipe'
  }
}

// Lifecycle
onMounted(() => {
  loadRecipe()
})

// Expose state for child components (will be used in later tasks)
defineExpose({
  editorState,
  activeScreen
})
</script>


<style scoped>
/* Full-screen overlay */
.recipe-editor-overlay {
  position: fixed;
  inset: 0;
  background: rgba(0, 0, 0, 0.95);
  z-index: 100;
  display: flex;
  align-items: stretch;
  justify-content: center;
}

.recipe-editor {
  width: 100%;
  height: 100%;
  max-width: 100%;
  background: var(--dark-bg, #0a0a0a);
  display: flex;
  flex-direction: column;
  overflow: hidden;
}

/* Header */
.editor-header {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 12px 16px;
  /* Add safe area padding for iOS status bar */
  padding-top: max(12px, env(safe-area-inset-top));
  border-bottom: 1px solid var(--dark-border, #374151);
  background: var(--dark-bg, #0a0a0a);
  min-height: 56px;
}

.close-btn {
  flex-shrink: 0;
  width: 40px;
  height: 40px;
  background: rgba(255, 255, 255, 0.05);
  border: none;
  border-radius: 50%;
  color: var(--dark-text, white);
  cursor: pointer;
  display: flex;
  align-items: center;
  justify-content: center;
  transition: background 0.15s ease;
}

.close-btn:hover {
  background: rgba(255, 255, 255, 0.1);
}

.close-btn svg {
  width: 20px;
  height: 20px;
}

.editor-title {
  flex: 1;
  font-size: 1.125rem;
  font-weight: 500;
  color: var(--dark-text, white);
  margin: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.save-btn {
  flex-shrink: 0;
  padding: 8px 16px;
  background: #3b82f6;
  border: none;
  border-radius: 8px;
  color: white;
  font-size: 0.875rem;
  font-weight: 500;
  cursor: pointer;
  transition: background 0.15s ease, opacity 0.15s ease;
  min-width: 80px;
}

.save-btn:hover:not(:disabled) {
  background: #2563eb;
}

.save-btn:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}

/* Content area */
.editor-content {
  flex: 1;
  overflow-y: auto;
  -webkit-overflow-scrolling: touch;
}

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
}

.retry-btn:hover {
  background: rgba(255, 255, 255, 0.15);
}

.screen-content {
  height: 100%;
}

.placeholder-screen {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  height: 100%;
  gap: 8px;
  padding: 24px;
}

.placeholder-text {
  font-size: 1.25rem;
  color: var(--dark-text, white);
  margin: 0;
}

.placeholder-hint {
  font-size: 0.875rem;
  color: var(--dark-text-secondary, rgba(255, 255, 255, 0.5));
  margin: 0;
}

/* Bottom tab navigation */
.editor-tabs {
  display: flex;
  align-items: center;
  justify-content: space-around;
  padding: 4px 8px;
  border-top: 1px solid var(--dark-border, #374151);
  background: var(--dark-bg, #0a0a0a);
  /* Safe area for devices with home indicator */
  padding-bottom: max(4px, env(safe-area-inset-bottom));
}

.tab-btn {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  min-width: 44px;
  min-height: 44px;
  padding: 4px 8px;
  background: transparent;
  border: none;
  border-radius: 8px;
  color: var(--dark-text-secondary, rgba(255, 255, 255, 0.5));
  cursor: pointer;
  transition: color 0.15s ease, background 0.15s ease;
}

.tab-btn:hover {
  color: var(--dark-text, white);
  background: rgba(255, 255, 255, 0.05);
}

.tab-btn.active {
  color: #3b82f6;
}

.tab-icon {
  width: 20px;
  height: 20px;
  margin-bottom: 2px;
}

.tab-label {
  font-size: 0.625rem;
  font-weight: 500;
  text-transform: uppercase;
  letter-spacing: 0.02em;
}

/* Dialog overlay */
.dialog-overlay {
  position: fixed;
  inset: 0;
  background: rgba(0, 0, 0, 0.8);
  display: flex;
  align-items: center;
  justify-content: center;
  z-index: 110;
  padding: 16px;
}

.dialog {
  background: #1e1e1e;
  border: 1px solid var(--dark-border, #374151);
  border-radius: 12px;
  padding: 24px;
  max-width: 320px;
  width: 100%;
  box-shadow: 0 25px 50px -12px rgba(0, 0, 0, 0.5);
}

.dialog-title {
  font-size: 1.125rem;
  font-weight: 600;
  color: var(--dark-text, white);
  margin: 0 0 8px 0;
}

.dialog-message {
  font-size: 0.875rem;
  color: var(--dark-text-secondary, rgba(255, 255, 255, 0.7));
  margin: 0 0 20px 0;
  line-height: 1.5;
}

.dialog-actions {
  display: flex;
  gap: 12px;
}

.dialog-btn {
  flex: 1;
  padding: 10px 16px;
  border: none;
  border-radius: 8px;
  font-size: 0.875rem;
  font-weight: 500;
  cursor: pointer;
  transition: background 0.15s ease;
}

.dialog-btn-danger {
  background: #ef4444;
  color: white;
}

.dialog-btn-danger:hover {
  background: #dc2626;
}

.dialog-btn-secondary {
  background: var(--dark-border, #374151);
  color: var(--dark-text-secondary, rgba(255, 255, 255, 0.7));
}

.dialog-btn-secondary:hover {
  background: #4b5563;
  color: var(--dark-text, white);
}

/* Save error toast */
.save-error-toast {
  position: absolute;
  top: 68px;
  left: 16px;
  right: 16px;
  background: #dc2626;
  color: white;
  padding: 12px 16px;
  border-radius: 8px;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  z-index: 105;
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.3);
  animation: slideDown 0.2s ease-out;
}

@keyframes slideDown {
  from {
    opacity: 0;
    transform: translateY(-10px);
  }
  to {
    opacity: 1;
    transform: translateY(0);
  }
}

.save-error-toast span {
  flex: 1;
  font-size: 0.875rem;
  line-height: 1.4;
}

.toast-close-btn {
  flex-shrink: 0;
  width: 24px;
  height: 24px;
  background: rgba(255, 255, 255, 0.2);
  border: none;
  border-radius: 50%;
  color: white;
  font-size: 1rem;
  cursor: pointer;
  display: flex;
  align-items: center;
  justify-content: center;
  transition: background 0.15s ease;
}

.toast-close-btn:hover {
  background: rgba(255, 255, 255, 0.3);
}
</style>
