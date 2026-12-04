<template>
  <div
    ref="itemRef"
    class="draggable-list-item"
    :class="{
      'reorder-mode': reorderMode,
      'is-dragging': isDragging,
      'is-drag-over': isDragOver,
      'delete-pending': showDeleteConfirm
    }"
    :style="dragStyle"
    :data-index="index"
    :draggable="reorderMode ? 'true' : 'false'"
    @dragstart="handleDragStart"
    @dragover.prevent="handleDragOver"
    @dragend="handleDragEnd"
    @drop.prevent="handleDrop"
    @touchstart="handleTouchStart"
    @touchmove="handleTouchMove"
    @touchend="handleTouchEnd"
    @click="handleClick"
  >
    <!-- Drag handle (visible only in reorder mode) -->
    <div 
      v-if="reorderMode" 
      class="drag-handle"
      aria-label="Drag to reorder"
    >
      <svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="currentColor">
        <path fill-rule="evenodd" d="M3 6.75A.75.75 0 013.75 6h16.5a.75.75 0 010 1.5H3.75A.75.75 0 013 6.75zM3 12a.75.75 0 01.75-.75h16.5a.75.75 0 010 1.5H3.75A.75.75 0 013 12zm0 5.25a.75.75 0 01.75-.75h16.5a.75.75 0 010 1.5H3.75a.75.75 0 01-.75-.75z" clip-rule="evenodd" />
      </svg>
    </div>

    <!-- Item content slot -->
    <div class="item-content">
      <slot />
    </div>

    <!-- Delete button -->
    <button
      v-if="!reorderMode && deletable"
      type="button"
      class="delete-btn"
      @click.stop="handleDeleteClick"
      aria-label="Delete item"
    >
      <svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="currentColor">
        <path fill-rule="evenodd" d="M16.5 4.478v.227a48.816 48.816 0 013.878.512.75.75 0 11-.256 1.478l-.209-.035-1.005 13.07a3 3 0 01-2.991 2.77H8.084a3 3 0 01-2.991-2.77L4.087 6.66l-.209.035a.75.75 0 01-.256-1.478A48.567 48.567 0 017.5 4.705v-.227c0-1.564 1.213-2.9 2.816-2.951a52.662 52.662 0 013.369 0c1.603.051 2.815 1.387 2.815 2.951zm-6.136-1.452a51.196 51.196 0 013.273 0C14.39 3.05 15 3.684 15 4.478v.113a49.488 49.488 0 00-6 0v-.113c0-.794.609-1.428 1.364-1.452zm-.355 5.945a.75.75 0 10-1.5.058l.347 9a.75.75 0 101.499-.058l-.346-9zm5.48.058a.75.75 0 10-1.498-.058l-.347 9a.75.75 0 001.5.058l.345-9z" clip-rule="evenodd" />
      </svg>
    </button>

    <!-- Delete confirmation overlay -->
    <div v-if="showDeleteConfirm" class="delete-confirm-overlay" @click.stop>
      <span class="delete-confirm-text">Delete?</span>
      <div class="delete-confirm-actions">
        <button 
          type="button" 
          class="confirm-btn confirm-yes"
          @click.stop="confirmDelete"
        >
          Yes
        </button>
        <button 
          type="button" 
          class="confirm-btn confirm-no"
          @click.stop="cancelDelete"
        >
          No
        </button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
/**
 * DraggableListItem - Individual list item with drag and delete support
 * 
 * Provides:
 * - Drag handle (visible only in reorder mode)
 * - Item content slot
 * - Delete button with confirmation
 * - Tap handler for editing
 * - Touch and mouse drag support
 * 
 * Requirements: 3.7, 4.7, 6.6, 7.6
 */
import { ref, computed } from 'vue'

interface Props {
  /** Index of this item in the list */
  index: number
  /** Whether reorder mode is active */
  reorderMode?: boolean
  /** Whether this item is currently being dragged */
  isDragging?: boolean
  /** Whether another item is being dragged over this one */
  isDragOver?: boolean
  /** Whether the delete button should be shown */
  deletable?: boolean
}

const props = withDefaults(defineProps<Props>(), {
  reorderMode: false,
  isDragging: false,
  isDragOver: false,
  deletable: true
})

const emit = defineEmits<{
  /** Emitted when item is clicked (for editing) */
  click: [index: number]
  /** Emitted when delete is confirmed */
  delete: [index: number]
  /** Emitted when drag starts */
  'drag-start': [index: number]
  /** Emitted when dragging over this item */
  'drag-over': [index: number]
  /** Emitted when drag ends */
  'drag-end': []
  /** Emitted when item is dropped on this position */
  drop: [index: number]
}>()

// Refs
const itemRef = ref<HTMLElement | null>(null)

// Local state
const showDeleteConfirm = ref(false)
const touchStartY = ref<number | null>(null)
const touchStartTime = ref<number | null>(null)

// Visual drag state
const isDraggingLocal = ref(false)
const dragOffsetY = ref(0)
const initialTouchY = ref(0)
const initialElementY = ref(0)

// Computed style for drag transform
const dragStyle = computed(() => {
  if (!isDraggingLocal.value) return {}
  return {
    transform: `translateY(${dragOffsetY.value}px)`,
    zIndex: 100,
    position: 'relative' as const,
    boxShadow: '0 8px 24px rgba(0, 0, 0, 0.4)',
    opacity: 0.95
  }
})

// Click handler for editing
function handleClick() {
  if (!props.reorderMode && !showDeleteConfirm.value) {
    emit('click', props.index)
  }
}

// Delete handlers
function handleDeleteClick() {
  showDeleteConfirm.value = true
}

function confirmDelete() {
  showDeleteConfirm.value = false
  emit('delete', props.index)
}

function cancelDelete() {
  showDeleteConfirm.value = false
}

// HTML5 Drag and Drop handlers
function handleDragStart(event: DragEvent) {
  if (!props.reorderMode) {
    event.preventDefault()
    return
  }
  
  // Set drag data and effect
  if (event.dataTransfer) {
    event.dataTransfer.setData('text/plain', String(props.index))
    event.dataTransfer.effectAllowed = 'move'
    event.dataTransfer.dropEffect = 'move'
  }
  emit('drag-start', props.index)
}

function handleDragOver(event: DragEvent) {
  if (!props.reorderMode) return
  
  if (event.dataTransfer) {
    event.dataTransfer.dropEffect = 'move'
  }
  emit('drag-over', props.index)
}

function handleDragEnd() {
  emit('drag-end')
}

function handleDrop() {
  if (!props.reorderMode) return
  emit('drop', props.index)
}

// Touch handlers for mobile drag support
const longPressTimer = ref<ReturnType<typeof setTimeout> | null>(null)
const isLongPress = ref(false)
const touchTargetIndex = ref<number | null>(null)
const touchStartX = ref<number | null>(null)

function handleTouchStart(event: TouchEvent) {
  if (!props.reorderMode) return
  
  const touch = event.touches[0]
  touchStartX.value = touch.clientX
  touchStartY.value = touch.clientY
  touchStartTime.value = Date.now()
  touchTargetIndex.value = null
  
  // Store initial touch position for visual drag
  initialTouchY.value = touch.clientY
  
  // Start drag immediately on touch in reorder mode
  isLongPress.value = true
  isDraggingLocal.value = true
  dragOffsetY.value = 0
  emit('drag-start', props.index)
}

function handleTouchMove(event: TouchEvent) {
  if (!props.reorderMode || !isLongPress.value) return
  
  // Prevent scrolling while dragging
  event.preventDefault()
  
  const touch = event.touches[0]
  
  // Update visual drag position
  dragOffsetY.value = touch.clientY - initialTouchY.value
  
  // Find element under touch point (need to temporarily hide current element's pointer events)
  const currentElement = itemRef.value
  if (currentElement) {
    currentElement.style.pointerEvents = 'none'
  }
  
  const elementBelow = document.elementFromPoint(touch.clientX, touch.clientY)
  
  if (currentElement) {
    currentElement.style.pointerEvents = ''
  }
  
  const listItem = elementBelow?.closest('.draggable-list-item')
  
  if (listItem && listItem !== currentElement) {
    const indexAttr = listItem.getAttribute('data-index')
    if (indexAttr !== null) {
      const index = parseInt(indexAttr, 10)
      if (!isNaN(index) && index !== touchTargetIndex.value) {
        touchTargetIndex.value = index
        emit('drag-over', index)
      }
    }
  }
}

function handleTouchEnd() {
  // Clear long press timer if it exists
  if (longPressTimer.value) {
    clearTimeout(longPressTimer.value)
    longPressTimer.value = null
  }
  
  if (!props.reorderMode) return
  
  // If we were dragging and have a valid target different from source, emit drop
  if (isLongPress.value && touchTargetIndex.value !== null && touchTargetIndex.value !== props.index) {
    emit('drop', touchTargetIndex.value)
  }
  
  // Reset all touch state
  touchStartX.value = null
  touchStartY.value = null
  touchStartTime.value = null
  isLongPress.value = false
  touchTargetIndex.value = null
  
  // Reset visual drag state
  isDraggingLocal.value = false
  dragOffsetY.value = 0
  
  emit('drag-end')
}

// Expose for parent access
defineExpose({
  showDeleteConfirm,
  cancelDelete
})
</script>

<style scoped>
.draggable-list-item {
  display: flex;
  align-items: flex-start;
  gap: 12px;
  padding: 12px 16px;
  background: rgba(255, 255, 255, 0.03);
  border: 1px solid rgba(255, 255, 255, 0.08);
  border-radius: 12px;
  cursor: pointer;
  transition: background 0.15s ease, border-color 0.15s ease, box-shadow 0.15s ease;
  position: relative;
  min-height: 56px;
  flex-shrink: 0;
  will-change: transform;
}

/* In reorder mode, disable touch-action to allow drag */
.draggable-list-item.reorder-mode {
  touch-action: none;
  user-select: none;
  -webkit-user-select: none;
  -webkit-user-drag: element;
}

.draggable-list-item:hover {
  background: rgba(255, 255, 255, 0.06);
  border-color: rgba(255, 255, 255, 0.12);
}

/* Only apply active scale when NOT in reorder mode */
.draggable-list-item:not(.reorder-mode):active {
  transform: scale(0.99);
}

/* Reorder mode cursor styles */
.draggable-list-item.reorder-mode:not(.is-dragging) {
  cursor: grab;
}

.draggable-list-item.reorder-mode:active,
.draggable-list-item.reorder-mode.is-dragging {
  cursor: grabbing;
}

/* Dragging state */
.draggable-list-item.is-dragging {
  opacity: 0.5;
  background: rgba(59, 130, 246, 0.1);
  border-color: rgba(59, 130, 246, 0.3);
}

/* Drag over state - show insertion indicator */
.draggable-list-item.is-drag-over {
  border-color: #3b82f6;
  background: rgba(59, 130, 246, 0.15);
}

.draggable-list-item.is-drag-over::before {
  content: '';
  position: absolute;
  top: -6px;
  left: 0;
  right: 0;
  height: 4px;
  background: #3b82f6;
  border-radius: 2px;
  box-shadow: 0 0 8px rgba(59, 130, 246, 0.5);
}

/* Delete pending state */
.draggable-list-item.delete-pending {
  pointer-events: none;
}

/* Drag handle */
.drag-handle {
  flex-shrink: 0;
  width: 32px;
  height: 32px;
  display: flex;
  align-items: center;
  justify-content: center;
  color: var(--dark-text-secondary, rgba(255, 255, 255, 0.5));
  cursor: grab;
  touch-action: none;
}

.drag-handle:active {
  cursor: grabbing;
}

.drag-handle svg {
  width: 20px;
  height: 20px;
}

/* Item content */
.item-content {
  flex: 1;
  min-width: 0;
  /* Allow content to wrap and expand the card height */
  overflow-wrap: break-word;
  word-wrap: break-word;
  display: flex;
  flex-direction: column;
}

/* Delete button */
.delete-btn {
  flex-shrink: 0;
  width: 40px;
  height: 40px;
  display: flex;
  align-items: center;
  justify-content: center;
  align-self: center;
  background: transparent;
  border: none;
  border-radius: 8px;
  color: var(--dark-text-secondary, rgba(255, 255, 255, 0.4));
  cursor: pointer;
  transition: all 0.15s ease;
}

.delete-btn:hover {
  background: rgba(239, 68, 68, 0.1);
  color: #ef4444;
}

.delete-btn:active {
  transform: scale(0.95);
}

.delete-btn svg {
  width: 18px;
  height: 18px;
}

/* Delete confirmation overlay */
.delete-confirm-overlay {
  position: absolute;
  inset: 0;
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 16px;
  background: rgba(0, 0, 0, 0.9);
  border-radius: 12px;
  pointer-events: auto;
  z-index: 5;
}

.delete-confirm-text {
  font-size: 0.9375rem;
  font-weight: 500;
  color: var(--dark-text, white);
}

.delete-confirm-actions {
  display: flex;
  gap: 8px;
}

.confirm-btn {
  padding: 8px 20px;
  border: none;
  border-radius: 8px;
  font-size: 0.875rem;
  font-weight: 500;
  cursor: pointer;
  transition: all 0.15s ease;
  min-height: 36px;
}

.confirm-yes {
  background: #ef4444;
  color: white;
}

.confirm-yes:hover {
  background: #dc2626;
}

.confirm-no {
  background: rgba(255, 255, 255, 0.1);
  color: var(--dark-text, white);
}

.confirm-no:hover {
  background: rgba(255, 255, 255, 0.15);
}
</style>
