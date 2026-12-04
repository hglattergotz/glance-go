<template>
  <div class="notes-screen">
    <EditableList
      :items="notes"
      title="Notes"
      add-label="Add Note"
      empty-message="No notes yet. Add tips, variations, or observations about this recipe."
      :item-key="getNoteKey"
      @add="handleAdd"
      @item-click="handleItemClick"
      @delete="handleDelete"
      @reorder="handleReorder"
    >
      <template #items="{ items, reorderMode, onItemClick, onDelete, onDragStart, onDragOver, onDragEnd, onDrop, draggingIndex, dragOverIndex }">
        <DraggableListItem
          v-for="(item, index) in items"
          :key="getNoteKey(item, index)"
          :index="index"
          :reorder-mode="reorderMode"
          :is-dragging="draggingIndex === index"
          :is-drag-over="dragOverIndex === index"
          @click="onItemClick(item, index)"
          @delete="onDelete(item, index)"
          @drag-start="onDragStart(index)"
          @drag-over="onDragOver(index)"
          @drag-end="onDragEnd()"
          @drop="onDrop(index)"
        >
          <div class="note-content">
            <span class="note-bullet">•</span>
            <span class="note-text">{{ item }}</span>
          </div>
        </DraggableListItem>
      </template>
    </EditableList>

    <!-- Note Edit Modal -->
    <NoteEditModal
      v-if="showEditModal"
      :note="editingNote"
      :is-new="isNewNote"
      @save="handleSaveNote"
      @cancel="handleCancelEdit"
    />

    <!-- Delete Confirmation Dialog -->
    <div v-if="showDeleteConfirm" class="dialog-overlay" @click.self="cancelDelete">
      <div class="dialog">
        <h3 class="dialog-title">Delete Note</h3>
        <p class="dialog-message">
          Are you sure you want to delete this note?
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
 * NotesScreen - Edit screen for recipe notes
 * 
 * Displays all notes as a bulleted scrollable list with:
 * - Bullet point display for each note
 * - Tap to edit functionality
 * - Add new note
 * - Delete with confirmation
 * - Drag and drop reordering
 * - Empty state message when no notes
 * 
 * Requirements: 7.1, 7.2, 7.3, 7.4, 7.5, 7.6, 7.7
 */
import { ref, computed } from 'vue'
import type { RecipeEditorState } from '~/composables/useRecipeEditorState'
import EditableList from './EditableList.vue'
import DraggableListItem from './DraggableListItem.vue'
import NoteEditModal from './NoteEditModal.vue'

interface Props {
  /** The editor state from useRecipeEditorState */
  editorState: RecipeEditorState
}

const props = defineProps<Props>()

// Get notes from editor state
const notes = computed(() => props.editorState.recipe.value?.notes ?? [])

// Modal state
const showEditModal = ref(false)
const editingNote = ref<string | null>(null)
const editingIndex = ref<number | null>(null)
const isNewNote = ref(false)

// Delete confirmation state
const showDeleteConfirm = ref(false)
const deletingIndex = ref<number | null>(null)

/**
 * Generate a unique key for each note item
 */
function getNoteKey(item: string, index: number): string {
  return `${index}-${item.substring(0, 20)}`
}

/**
 * Handle add new note button click
 * Requirements: 7.3
 */
function handleAdd() {
  editingNote.value = ''
  editingIndex.value = null
  isNewNote.value = true
  showEditModal.value = true
}

/**
 * Handle note item click for editing
 * Requirements: 7.2
 */
function handleItemClick(item: string, index: number) {
  editingNote.value = item
  editingIndex.value = index
  isNewNote.value = false
  showEditModal.value = true
}

/**
 * Handle delete button click - show confirmation
 * Requirements: 7.4
 */
function handleDelete(_item: string, index: number) {
  deletingIndex.value = index
  showDeleteConfirm.value = true
}

/**
 * Confirm deletion of note
 * Requirements: 7.4
 */
function confirmDelete() {
  if (deletingIndex.value !== null) {
    const newNotes = [...notes.value]
    newNotes.splice(deletingIndex.value, 1)
    props.editorState.updateField('notes', newNotes)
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
 * Handle reorder of notes
 * Requirements: 7.5, 7.6
 */
function handleReorder(fromIndex: number, toIndex: number) {
  const newNotes = [...notes.value]
  const [removed] = newNotes.splice(fromIndex, 1)
  newNotes.splice(toIndex, 0, removed)
  props.editorState.updateField('notes', newNotes)
}

/**
 * Handle save from edit modal
 * Requirements: 7.2, 7.3
 */
function handleSaveNote(note: string) {
  const newNotes = [...notes.value]
  
  if (isNewNote.value) {
    // Adding new note at the bottom
    newNotes.push(note)
  } else if (editingIndex.value !== null) {
    // Updating existing note
    newNotes[editingIndex.value] = note
  }
  
  props.editorState.updateField('notes', newNotes)
  handleCancelEdit()
}

/**
 * Handle cancel from edit modal
 */
function handleCancelEdit() {
  showEditModal.value = false
  editingNote.value = null
  editingIndex.value = null
  isNewNote.value = false
}
</script>

<style scoped>
.notes-screen {
  height: 100%;
  display: flex;
  flex-direction: column;
}

/* Note content styling */
.note-content {
  display: flex;
  align-items: flex-start;
  gap: 10px;
  min-height: 24px;
}

.note-bullet {
  flex-shrink: 0;
  font-size: 1rem;
  color: var(--dark-text-secondary, rgba(255, 255, 255, 0.5));
  line-height: 1.4;
}

.note-text {
  font-size: 0.9375rem;
  color: var(--dark-text, white);
  line-height: 1.4;
  word-break: break-word;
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
