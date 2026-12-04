<template>
  <div class="ingredients-screen">
    <!-- Header with title and reorder toggle -->
    <div class="list-header">
      <h3 class="list-title">Ingredients</h3>
      <button
        v-if="ingredients.length > 1"
        type="button"
        class="reorder-btn"
        :class="{ active: reorderMode }"
        @click="toggleReorderMode"
      >
        {{ reorderMode ? 'Done' : 'Reorder' }}
      </button>
    </div>

    <!-- Empty state -->
    <div v-if="ingredients.length === 0" class="empty-state">
      <p class="empty-message">No ingredients yet. Add your first ingredient.</p>
    </div>

    <!-- Scrollable list -->
    <div v-else class="list-container">
      <SwipeableListItem
        v-for="(ingredient, index) in ingredients"
        :key="getIngredientKey(ingredient, index)"
        :index="index"
        :reorder-mode="reorderMode"
        :is-dragging="draggingIndex === index"
        :is-drag-over="dragOverIndex === index"
        @click="handleItemClick(ingredient, index)"
        @delete="handleDelete(ingredient, index)"
        @drag-start="handleDragStart"
        @drag-over="handleDragOver"
        @drag-end="handleDragEnd"
        @drop="handleDrop"
      >
        <span class="ingredient-text">{{ formatIngredient(ingredient) }}</span>
      </SwipeableListItem>
    </div>

    <!-- Add button -->
    <button type="button" class="add-btn" @click="handleAdd">
      <svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="currentColor" class="add-icon">
        <path fill-rule="evenodd" d="M12 3.75a.75.75 0 01.75.75v6.75h6.75a.75.75 0 010 1.5h-6.75v6.75a.75.75 0 01-1.5 0v-6.75H4.5a.75.75 0 010-1.5h6.75V4.5a.75.75 0 01.75-.75z" clip-rule="evenodd" />
      </svg>
      <span>Add Ingredient</span>
    </button>

    <!-- Ingredient Edit Modal -->
    <IngredientEditModal
      v-if="showEditModal"
      :ingredient="editingIngredient"
      :is-new="isNewIngredient"
      :ingredients-count="ingredients.length"
      @save="handleSaveIngredient"
      @cancel="handleCancelEdit"
    />

    <!-- Delete Confirmation Dialog -->
    <div v-if="showDeleteConfirm" class="dialog-overlay" @click.self="cancelDelete">
      <div class="dialog">
        <h3 class="dialog-title">Delete Ingredient</h3>
        <p class="dialog-message">
          Are you sure you want to delete "{{ formatIngredient(deletingIngredient!) }}"?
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
 * IngredientsScreen - Edit screen for recipe ingredients
 * 
 * Displays all ingredients as a scrollable list with:
 * - Full-width rows with separator lines
 * - Swipe left to reveal delete button
 * - Tap to edit functionality
 * - Add new ingredient
 * - Drag and drop reordering
 * 
 * Requirements: 3.1, 3.2, 3.3, 3.4, 3.5, 3.6, 3.7, 3.8
 */
import { ref, computed } from 'vue'
import type { RecipeEditorState, Ingredient } from '~/composables/useRecipeEditorState'
import SwipeableListItem from './SwipeableListItem.vue'
import IngredientEditModal from './IngredientEditModal.vue'

interface Props {
  /** The editor state from useRecipeEditorState */
  editorState: RecipeEditorState
}

const props = defineProps<Props>()

// Get ingredients from editor state
const ingredients = computed(() => props.editorState.recipe.value?.ingredients ?? [])

// Reorder mode state
const reorderMode = ref(false)
const draggingIndex = ref<number | null>(null)
const dragOverIndex = ref<number | null>(null)

// Modal state
const showEditModal = ref(false)
const editingIngredient = ref<Ingredient | null>(null)
const editingIndex = ref<number | null>(null)
const isNewIngredient = ref(false)

// Delete confirmation state
const showDeleteConfirm = ref(false)
const deletingIngredient = ref<Ingredient | null>(null)
const deletingIndex = ref<number | null>(null)

/**
 * Generate a unique key for each ingredient
 */
function getIngredientKey(ingredient: Ingredient, index: number): string {
  return `${index}-${ingredient.item}-${ingredient.amount}-${ingredient.unit}`
}

/**
 * Format ingredient for display
 */
function formatIngredient(ingredient: Ingredient): string {
  const parts: string[] = []
  if (ingredient.amount) parts.push(ingredient.amount)
  if (ingredient.unit) parts.push(ingredient.unit)
  if (ingredient.item) parts.push(ingredient.item)
  return parts.join(' ') || 'Empty ingredient'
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
 * Handle add new ingredient button click
 */
function handleAdd() {
  editingIngredient.value = { item: '', amount: '', unit: '' }
  editingIndex.value = null
  isNewIngredient.value = true
  showEditModal.value = true
}

/**
 * Handle ingredient item click for editing
 */
function handleItemClick(ingredient: Ingredient, index: number) {
  editingIngredient.value = { ...ingredient }
  editingIndex.value = index
  isNewIngredient.value = false
  showEditModal.value = true
}

/**
 * Handle delete - show confirmation
 */
function handleDelete(ingredient: Ingredient, index: number) {
  deletingIngredient.value = ingredient
  deletingIndex.value = index
  showDeleteConfirm.value = true
}

/**
 * Confirm deletion
 */
function confirmDelete() {
  if (deletingIndex.value !== null) {
    const newIngredients = [...ingredients.value]
    newIngredients.splice(deletingIndex.value, 1)
    props.editorState.updateField('ingredients', newIngredients)
  }
  cancelDelete()
}

/**
 * Cancel deletion
 */
function cancelDelete() {
  showDeleteConfirm.value = false
  deletingIngredient.value = null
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
    const newIngredients = [...ingredients.value]
    const [removed] = newIngredients.splice(draggingIndex.value, 1)
    newIngredients.splice(toIndex, 0, removed)
    props.editorState.updateField('ingredients', newIngredients)
  }
  handleDragEnd()
}

/**
 * Handle save from edit modal
 */
function handleSaveIngredient(ingredient: Ingredient, position?: { type: 'top' | 'bottom' | 'after', afterIndex?: number }) {
  const newIngredients = [...ingredients.value]
  
  if (isNewIngredient.value) {
    if (position?.type === 'top') {
      newIngredients.unshift(ingredient)
    } else if (position?.type === 'after' && position.afterIndex !== undefined) {
      newIngredients.splice(position.afterIndex + 1, 0, ingredient)
    } else {
      newIngredients.push(ingredient)
    }
  } else if (editingIndex.value !== null) {
    newIngredients[editingIndex.value] = ingredient
  }
  
  props.editorState.updateField('ingredients', newIngredients)
  handleCancelEdit()
}

/**
 * Handle cancel from edit modal
 */
function handleCancelEdit() {
  showEditModal.value = false
  editingIngredient.value = null
  editingIndex.value = null
  isNewIngredient.value = false
}
</script>

<style scoped>
.ingredients-screen {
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

/* Ingredient text */
.ingredient-text {
  font-size: 0.9375rem;
  color: var(--dark-text, white);
  line-height: 1.5;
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
