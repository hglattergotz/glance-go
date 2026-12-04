<template>
  <div class="instructions-screen">
    <!-- Header with title and reorder toggle -->
    <div class="list-header">
      <h3 class="list-title">Instructions</h3>
      <button
        v-if="instructions.length > 1"
        type="button"
        class="reorder-btn"
        :class="{ active: reorderMode }"
        @click="toggleReorderMode"
      >
        {{ reorderMode ? 'Done' : 'Reorder' }}
      </button>
    </div>

    <!-- Empty state -->
    <div v-if="instructions.length === 0" class="empty-state">
      <p class="empty-message">No instructions yet. Add your first step.</p>
    </div>

    <!-- Scrollable list -->
    <div v-else class="list-container">
      <SwipeableListItem
        v-for="(instruction, index) in instructions"
        :key="getInstructionKey(instruction, index)"
        :index="index"
        :reorder-mode="reorderMode"
        :is-dragging="draggingIndex === index"
        :is-drag-over="dragOverIndex === index"
        @click="handleItemClick(instruction, index)"
        @delete="handleDelete(instruction, index)"
        @drag-start="handleDragStart"
        @drag-over="handleDragOver"
        @drag-end="handleDragEnd"
        @drop="handleDrop"
      >
        <div class="instruction-content">
          <span class="step-number">{{ index + 1 }}.</span>
          <span class="instruction-text">{{ instruction }}</span>
        </div>
      </SwipeableListItem>
    </div>

    <!-- Add button -->
    <button type="button" class="add-btn" @click="handleAdd">
      <svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="currentColor" class="add-icon">
        <path fill-rule="evenodd" d="M12 3.75a.75.75 0 01.75.75v6.75h6.75a.75.75 0 010 1.5h-6.75v6.75a.75.75 0 01-1.5 0v-6.75H4.5a.75.75 0 010-1.5h6.75V4.5a.75.75 0 01.75-.75z" clip-rule="evenodd" />
      </svg>
      <span>Add Step</span>
    </button>

    <!-- Instruction Edit Modal -->
    <InstructionEditModal
      v-if="showEditModal"
      :instruction="editingInstruction"
      :is-new="isNewInstruction"
      :instructions-count="instructions.length"
      @save="handleSaveInstruction"
      @cancel="handleCancelEdit"
    />

    <!-- Delete Confirmation Dialog -->
    <div v-if="showDeleteConfirm" class="dialog-overlay" @click.self="cancelDelete">
      <div class="dialog">
        <h3 class="dialog-title">Delete Step</h3>
        <p class="dialog-message">
          Are you sure you want to delete step {{ (deletingIndex ?? 0) + 1 }}?
        </p>
        <div class="dialog-actions">
          <button @click="confirmDelete" class="dialog-btn dialog-btn-danger">
            Delete
          </button>
          <button @click="cancelDelete" class="dialog-btn dialog-btn-secondary">
            Cancel
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
/**
 * InstructionsScreen - Edit screen for recipe instructions
 * 
 * Displays all instruction steps as a scrollable list with:
 * - Full-width rows with separator lines
 * - Swipe left to reveal delete button
 * - Tap to edit functionality
 * - Add new step
 * - Drag and drop reordering
 * 
 * Requirements: 4.1, 4.2, 4.3, 4.4, 4.5, 4.6, 4.7, 4.8, 4.9
 */
import { ref, computed } from 'vue'
import type { RecipeEditorState } from '~/composables/useRecipeEditorState'
import SwipeableListItem from './SwipeableListItem.vue'
import InstructionEditModal from './InstructionEditModal.vue'

interface Props {
  /** The editor state from useRecipeEditorState */
  editorState: RecipeEditorState
}

const props = defineProps<Props>()

// Get instructions from editor state
const instructions = computed(() => props.editorState.recipe.value?.instructions ?? [])

// Reorder mode state
const reorderMode = ref(false)
const draggingIndex = ref<number | null>(null)
const dragOverIndex = ref<number | null>(null)

// Modal state
const showEditModal = ref(false)
const editingInstruction = ref<string | null>(null)
const editingIndex = ref<number | null>(null)
const isNewInstruction = ref(false)

// Delete confirmation state
const showDeleteConfirm = ref(false)
const deletingIndex = ref<number | null>(null)

/**
 * Generate a unique key for each instruction
 */
function getInstructionKey(instruction: string, index: number): string {
  return `${index}-${instruction.substring(0, 20)}`
}

/**
 * Toggle reorder mode
 */
function toggleReorderMode() {
  reorderMode.value = !reorderMode.value
  if (!reorderMode.value) {
    draggingIndex.value = null
    dragOverIndex.value = null
  }
}

/**
 * Handle add new step button click
 */
function handleAdd() {
  editingInstruction.value = ''
  editingIndex.value = null
  isNewInstruction.value = true
  showEditModal.value = true
}

/**
 * Handle instruction item click for editing
 */
function handleItemClick(instruction: string, index: number) {
  editingInstruction.value = instruction
  editingIndex.value = index
  isNewInstruction.value = false
  showEditModal.value = true
}

/**
 * Handle delete - show confirmation
 */
function handleDelete(_instruction: string, index: number) {
  deletingIndex.value = index
  showDeleteConfirm.value = true
}

/**
 * Confirm deletion
 */
function confirmDelete() {
  if (deletingIndex.value !== null) {
    const newInstructions = [...instructions.value]
    newInstructions.splice(deletingIndex.value, 1)
    props.editorState.updateField('instructions', newInstructions)
  }
  cancelDelete()
}

/**
 * Cancel deletion
 */
function cancelDelete() {
  showDeleteConfirm.value = false
  deletingIndex.value = null
}

/**
 * Drag handlers for reordering
 */
function handleDragStart(index: number) {
  draggingIndex.value = index
}

function handleDragOver(index: number) {
  dragOverIndex.value = index
}

function handleDragEnd() {
  draggingIndex.value = null
  dragOverIndex.value = null
}

function handleDrop(toIndex: number) {
  if (draggingIndex.value !== null && draggingIndex.value !== toIndex) {
    const newInstructions = [...instructions.value]
    const [removed] = newInstructions.splice(draggingIndex.value, 1)
    newInstructions.splice(toIndex, 0, removed)
    props.editorState.updateField('instructions', newInstructions)
  }
  handleDragEnd()
}

/**
 * Handle save from edit modal
 */
function handleSaveInstruction(instruction: string, position?: { type: 'top' | 'bottom' | 'after', afterIndex?: number }) {
  const newInstructions = [...instructions.value]
  
  if (isNewInstruction.value) {
    if (position?.type === 'top') {
      newInstructions.unshift(instruction)
    } else if (position?.type === 'after' && position.afterIndex !== undefined) {
      newInstructions.splice(position.afterIndex + 1, 0, instruction)
    } else {
      newInstructions.push(instruction)
    }
  } else if (editingIndex.value !== null) {
    newInstructions[editingIndex.value] = instruction
  }
  
  props.editorState.updateField('instructions', newInstructions)
  handleCancelEdit()
}

/**
 * Handle cancel from edit modal
 */
function handleCancelEdit() {
  showEditModal.value = false
  editingInstruction.value = null
  editingIndex.value = null
  isNewInstruction.value = false
}
</script>

<style scoped>
.instructions-screen {
  height: 100%;
  display: flex;
  flex-direction: column;
  padding: 16px;
  gap: 12px;
}

/* Header */
.list-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  min-height: 36px;
}

.list-title {
  font-size: 0.875rem;
  font-weight: 600;
  color: var(--dark-text-secondary, rgba(255, 255, 255, 0.7));
  text-transform: uppercase;
  letter-spacing: 0.05em;
  margin: 0;
}

.reorder-btn {
  padding: 8px 16px;
  background: rgba(255, 255, 255, 0.05);
  border: 1px solid rgba(255, 255, 255, 0.1);
  border-radius: 8px;
  color: var(--dark-text-secondary, rgba(255, 255, 255, 0.7));
  font-size: 0.875rem;
  font-weight: 500;
  cursor: pointer;
  transition: all 0.15s ease;
}

.reorder-btn:hover {
  background: rgba(255, 255, 255, 0.1);
  color: var(--dark-text, white);
}

.reorder-btn.active {
  background: rgba(59, 130, 246, 0.2);
  border-color: rgba(59, 130, 246, 0.4);
  color: #60a5fa;
}

/* Empty state */
.empty-state {
  flex: 1;
  display: flex;
  align-items: center;
  justify-content: center;
}

.empty-message {
  font-size: 0.9375rem;
  color: var(--dark-text-secondary, rgba(255, 255, 255, 0.5));
  text-align: center;
}

/* List container */
.list-container {
  flex: 1;
  overflow-y: auto;
  -webkit-overflow-scrolling: touch;
  margin: 0 -16px;
}

/* Instruction content styling */
.instruction-content {
  display: flex;
  align-items: flex-start;
  gap: 12px;
  width: 100%;
}

.step-number {
  flex-shrink: 0;
  font-size: 0.9375rem;
  font-weight: 600;
  color: #3b82f6;
  min-width: 24px;
}

.instruction-text {
  flex: 1;
  font-size: 0.9375rem;
  color: var(--dark-text, white);
  line-height: 1.5;
  word-break: break-word;
  white-space: pre-wrap;
}

/* Add button */
.add-btn {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 8px;
  width: 100%;
  padding: 14px 16px;
  background: rgba(59, 130, 246, 0.1);
  border: 1px dashed rgba(59, 130, 246, 0.4);
  border-radius: 12px;
  color: #60a5fa;
  font-size: 0.9375rem;
  font-weight: 500;
  cursor: pointer;
  transition: all 0.15s ease;
  flex-shrink: 0;
}

.add-btn:hover {
  background: rgba(59, 130, 246, 0.15);
  border-color: rgba(59, 130, 246, 0.6);
}

.add-icon {
  width: 20px;
  height: 20px;
}

/* Delete confirmation dialog */
.dialog-overlay {
  position: fixed;
  inset: 0;
  background: rgba(0, 0, 0, 0.8);
  display: flex;
  align-items: center;
  justify-content: center;
  z-index: 120;
  padding: 16px;
}

.dialog {
  background: #1e1e1e;
  border: 1px solid var(--dark-border, #374151);
  border-radius: 12px;
  padding: 24px;
  max-width: 320px;
  width: 100%;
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
  min-height: 44px;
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
</style>
