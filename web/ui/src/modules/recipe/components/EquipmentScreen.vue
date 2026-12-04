<template>
  <div class="equipment-screen">
    <EditableList
      :items="equipment"
      title="Equipment"
      add-label="Add Equipment"
      empty-message="No equipment listed. Add the tools needed for this recipe."
      :item-key="getEquipmentKey"
      @add="handleAdd"
      @item-click="handleItemClick"
      @delete="handleDelete"
      @reorder="handleReorder"
    >
      <template #items="{ items, reorderMode, onItemClick, onDelete, onDragStart, onDragOver, onDragEnd, onDrop, draggingIndex, dragOverIndex }">
        <DraggableListItem
          v-for="(item, index) in items"
          :key="getEquipmentKey(item, index)"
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
          <div class="equipment-content">
            <span class="equipment-text">{{ item }}</span>
          </div>
        </DraggableListItem>
      </template>
    </EditableList>

    <!-- Equipment Edit Modal -->
    <EquipmentEditModal
      v-if="showEditModal"
      :equipment="editingEquipment"
      :is-new="isNewEquipment"
      @save="handleSaveEquipment"
      @cancel="handleCancelEdit"
    />

    <!-- Delete Confirmation Dialog -->
    <div v-if="showDeleteConfirm" class="dialog-overlay" @click.self="cancelDelete">
      <div class="dialog">
        <h3 class="dialog-title">Delete Equipment</h3>
        <p class="dialog-message">
          Are you sure you want to delete "{{ deletingEquipment }}"?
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
 * EquipmentScreen - Edit screen for recipe equipment
 * 
 * Displays all equipment items as a scrollable list with:
 * - Simple text display for each item
 * - Tap to edit functionality
 * - Add new equipment
 * - Delete with confirmation
 * - Drag and drop reordering
 * - Empty state message when no equipment
 * 
 * Requirements: 6.1, 6.2, 6.3, 6.4, 6.5, 6.6, 6.7
 */
import { ref, computed } from 'vue'
import type { RecipeEditorState } from '~/composables/useRecipeEditorState'
import EditableList from './EditableList.vue'
import DraggableListItem from './DraggableListItem.vue'
import EquipmentEditModal from './EquipmentEditModal.vue'

interface Props {
  /** The editor state from useRecipeEditorState */
  editorState: RecipeEditorState
}

const props = defineProps<Props>()

// Get equipment from editor state
const equipment = computed(() => props.editorState.recipe.value?.equipment ?? [])

// Modal state
const showEditModal = ref(false)
const editingEquipment = ref<string | null>(null)
const editingIndex = ref<number | null>(null)
const isNewEquipment = ref(false)

// Delete confirmation state
const showDeleteConfirm = ref(false)
const deletingEquipment = ref<string | null>(null)
const deletingIndex = ref<number | null>(null)

/**
 * Generate a unique key for each equipment item
 */
function getEquipmentKey(item: string, index: number): string {
  return `${index}-${item.substring(0, 20)}`
}

/**
 * Handle add new equipment button click
 * Requirements: 6.3
 */
function handleAdd() {
  editingEquipment.value = ''
  editingIndex.value = null
  isNewEquipment.value = true
  showEditModal.value = true
}

/**
 * Handle equipment item click for editing
 * Requirements: 6.2
 */
function handleItemClick(item: string, index: number) {
  editingEquipment.value = item
  editingIndex.value = index
  isNewEquipment.value = false
  showEditModal.value = true
}

/**
 * Handle delete button click - show confirmation
 * Requirements: 6.4
 */
function handleDelete(item: string, index: number) {
  deletingEquipment.value = item
  deletingIndex.value = index
  showDeleteConfirm.value = true
}

/**
 * Confirm deletion of equipment
 * Requirements: 6.4
 */
function confirmDelete() {
  if (deletingIndex.value !== null) {
    const newEquipment = [...equipment.value]
    newEquipment.splice(deletingIndex.value, 1)
    props.editorState.updateField('equipment', newEquipment)
  }
  
  cancelDelete()
}

/**
 * Cancel deletion
 */
function cancelDelete() {
  showDeleteConfirm.value = false
  deletingEquipment.value = null
  deletingIndex.value = null
}

/**
 * Handle reorder of equipment
 * Requirements: 6.5, 6.6
 */
function handleReorder(fromIndex: number, toIndex: number) {
  const newEquipment = [...equipment.value]
  const [removed] = newEquipment.splice(fromIndex, 1)
  newEquipment.splice(toIndex, 0, removed)
  props.editorState.updateField('equipment', newEquipment)
}

/**
 * Handle save from edit modal
 * Requirements: 6.2, 6.3
 */
function handleSaveEquipment(item: string) {
  const newEquipment = [...equipment.value]
  
  if (isNewEquipment.value) {
    // Adding new equipment at the bottom
    newEquipment.push(item)
  } else if (editingIndex.value !== null) {
    // Updating existing equipment
    newEquipment[editingIndex.value] = item
  }
  
  props.editorState.updateField('equipment', newEquipment)
  handleCancelEdit()
}

/**
 * Handle cancel from edit modal
 */
function handleCancelEdit() {
  showEditModal.value = false
  editingEquipment.value = null
  editingIndex.value = null
  isNewEquipment.value = false
}
</script>

<style scoped>
.equipment-screen {
  height: 100%;
  display: flex;
  flex-direction: column;
}

/* Equipment content styling */
.equipment-content {
  display: flex;
  align-items: center;
  min-height: 24px;
}

.equipment-text {
  font-size: 0.9375rem;
  color: var(--dark-text, white);
  line-height: 1.4;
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
