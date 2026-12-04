<template>
  <div
    ref="containerRef"
    class="swipeable-list-item"
    :class="{
      'reorder-mode': reorderMode,
      'is-dragging': isDragging,
      'is-drag-over': isDragOver
    }"
    :data-index="index"
  >
    <!-- Main content that slides -->
    <div
      ref="itemRef"
      class="swipe-content"
      :style="{ transform: `translateX(${swipeOffset}px)` }"
      :draggable="reorderMode ? 'true' : 'false'"
      @touchstart="handleTouchStart"
      @touchmove="handleTouchMove"
      @touchend="handleTouchEnd"
      @click="handleClick"
      @dragstart="handleDragStart"
      @dragover.prevent="handleDragOver"
      @dragend="handleDragEnd"
      @drop.prevent="handleDrop"
    >
      <!-- Drag handle (visible only in reorder mode) -->
      <div v-if="reorderMode" class="drag-handle" aria-label="Drag to reorder">
        <svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="currentColor">
          <path fill-rule="evenodd" d="M3 6.75A.75.75 0 013.75 6h16.5a.75.75 0 010 1.5H3.75A.75.75 0 013 6.75zM3 12a.75.75 0 01.75-.75h16.5a.75.75 0 010 1.5H3.75A.75.75 0 013 12zm0 5.25a.75.75 0 01.75-.75h16.5a.75.75 0 010 1.5H3.75a.75.75 0 01-.75-.75z" clip-rule="evenodd" />
        </svg>
      </div>

      <!-- Item content slot -->
      <div class="item-content">
        <slot />
      </div>
    </div>

    <!-- Delete action revealed on swipe -->
    <div class="swipe-actions">
      <button
        type="button"
        class="action-btn action-delete"
        @click="handleDeleteClick"
        aria-label="Delete item"
      >
        <svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 20 20" fill="currentColor">
          <path fill-rule="evenodd" d="M9 2a1 1 0 00-.894.553L7.382 4H4a1 1 0 000 2v10a2 2 0 002 2h8a2 2 0 002-2V6a1 1 0 100-2h-3.382l-.724-1.447A1 1 0 0011 2H9zM7 8a1 1 0 012 0v6a1 1 0 11-2 0V8zm5-1a1 1 0 00-1 1v6a1 1 0 102 0V8a1 1 0 00-1-1z" clip-rule="evenodd" />
        </svg>
      </button>
    </div>
  </div>
</template>

<script setup lang="ts">
/**
 * SwipeableListItem - List item with swipe-to-reveal delete action
 * 
 * Provides:
 * - Full-width row with bottom border separator
 * - Swipe left to reveal delete button
 * - Tap to edit (emits click)
 * - Drag handle for reorder mode
 */
import { ref } from 'vue'

interface Props {
  index: number
  reorderMode?: boolean
  isDragging?: boolean
  isDragOver?: boolean
}

const props = withDefaults(defineProps<Props>(), {
  reorderMode: false,
  isDragging: false,
  isDragOver: false
})

const emit = defineEmits<{
  click: [index: number]
  delete: [index: number]
  'drag-start': [index: number]
  'drag-over': [index: number]
  'drag-end': []
  drop: [index: number]
}>()

// Refs
const containerRef = ref<HTMLElement | null>(null)
const itemRef = ref<HTMLElement | null>(null)

// Swipe state
const swipeOffset = ref(0)
const touchStartX = ref(0)
const touchStartY = ref(0)
const isSwiping = ref(false)
const wasOpen = ref(false)

const SWIPE_THRESHOLD = 50
const ACTION_WIDTH = 64

// Touch handlers for swipe
function handleTouchStart(event: TouchEvent) {
  if (props.reorderMode) {
    // In reorder mode, handle drag instead of swipe
    handleReorderTouchStart(event)
    return
  }
  
  const touch = event.touches[0]
  touchStartX.value = touch.clientX
  touchStartY.value = touch.clientY
  isSwiping.value = false
}

function handleTouchMove(event: TouchEvent) {
  if (props.reorderMode) {
    handleReorderTouchMove(event)
    return
  }
  
  const touch = event.touches[0]
  const deltaX = touch.clientX - touchStartX.value
  const deltaY = touch.clientY - touchStartY.value
  
  // If vertical movement is greater, don't swipe
  if (!isSwiping.value && Math.abs(deltaY) > Math.abs(deltaX)) {
    return
  }
  
  isSwiping.value = true
  
  // Calculate new offset
  let newOffset = deltaX
  if (wasOpen.value) {
    newOffset = deltaX - ACTION_WIDTH
  }
  
  // Clamp between -ACTION_WIDTH and 0
  newOffset = Math.max(-ACTION_WIDTH, Math.min(0, newOffset))
  swipeOffset.value = newOffset
  
  // Prevent scrolling while swiping
  if (Math.abs(deltaX) > 10) {
    event.preventDefault()
  }
}

function handleTouchEnd() {
  if (props.reorderMode) {
    handleReorderTouchEnd()
    return
  }
  
  // Snap to open or closed
  if (swipeOffset.value < -SWIPE_THRESHOLD) {
    swipeOffset.value = -ACTION_WIDTH
    wasOpen.value = true
  } else {
    swipeOffset.value = 0
    wasOpen.value = false
  }
  
  isSwiping.value = false
}

// Click handler
function handleClick() {
  if (isSwiping.value) return
  
  // If swiped open, close it instead of triggering click
  if (wasOpen.value) {
    swipeOffset.value = 0
    wasOpen.value = false
    return
  }
  
  if (!props.reorderMode) {
    emit('click', props.index)
  }
}

// Delete handler
function handleDeleteClick() {
  swipeOffset.value = 0
  wasOpen.value = false
  emit('delete', props.index)
}

// Close swipe (can be called from parent)
function closeSwipe() {
  swipeOffset.value = 0
  wasOpen.value = false
}

// Reorder mode touch handling
const reorderTouchStartY = ref(0)
const isDraggingLocal = ref(false)
const dragOffsetY = ref(0)
const touchTargetIndex = ref<number | null>(null)

function handleReorderTouchStart(event: TouchEvent) {
  const touch = event.touches[0]
  reorderTouchStartY.value = touch.clientY
  isDraggingLocal.value = true
  dragOffsetY.value = 0
  emit('drag-start', props.index)
}

function handleReorderTouchMove(event: TouchEvent) {
  if (!isDraggingLocal.value) return
  
  event.preventDefault()
  const touch = event.touches[0]
  dragOffsetY.value = touch.clientY - reorderTouchStartY.value
  
  // Find element under touch
  const currentElement = itemRef.value
  if (currentElement) {
    currentElement.style.pointerEvents = 'none'
  }
  
  const elementBelow = document.elementFromPoint(touch.clientX, touch.clientY)
  
  if (currentElement) {
    currentElement.style.pointerEvents = ''
  }
  
  const listItem = elementBelow?.closest('.swipeable-list-item')
  if (listItem && listItem !== containerRef.value) {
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

function handleReorderTouchEnd() {
  if (isDraggingLocal.value && touchTargetIndex.value !== null && touchTargetIndex.value !== props.index) {
    emit('drop', touchTargetIndex.value)
  }
  
  isDraggingLocal.value = false
  dragOffsetY.value = 0
  touchTargetIndex.value = null
  emit('drag-end')
}

// HTML5 drag handlers
function handleDragStart(event: DragEvent) {
  if (!props.reorderMode) {
    event.preventDefault()
    return
  }
  if (event.dataTransfer) {
    event.dataTransfer.setData('text/plain', String(props.index))
    event.dataTransfer.effectAllowed = 'move'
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

defineExpose({
  closeSwipe
})
</script>

<style scoped>
.swipeable-list-item {
  position: relative;
  overflow: hidden;
}

.swipe-content {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 12px 16px;
  background: var(--dark-bg, #0a0a0a);
  border-bottom: 1px solid var(--dark-border, #374151);
  transition: transform 0.15s ease-out;
  position: relative;
  z-index: 1;
  min-height: 48px;
  cursor: pointer;
}

.swipe-content:active {
  background: rgba(255, 255, 255, 0.03);
}

/* Reorder mode styles */
.swipeable-list-item.reorder-mode .swipe-content {
  touch-action: none;
  user-select: none;
  cursor: grab;
}

.swipeable-list-item.reorder-mode .swipe-content:active {
  cursor: grabbing;
}

.swipeable-list-item.is-dragging .swipe-content {
  opacity: 0.5;
  background: rgba(59, 130, 246, 0.1);
}

.swipeable-list-item.is-drag-over .swipe-content {
  border-top: 2px solid #3b82f6;
}

/* Drag handle */
.drag-handle {
  flex-shrink: 0;
  width: 24px;
  height: 24px;
  display: flex;
  align-items: center;
  justify-content: center;
  color: var(--dark-text-secondary, rgba(255, 255, 255, 0.5));
}

.drag-handle svg {
  width: 18px;
  height: 18px;
}

/* Item content */
.item-content {
  flex: 1;
  min-width: 0;
}

/* Swipe actions */
.swipe-actions {
  position: absolute;
  right: 0;
  top: 0;
  bottom: 0;
  display: flex;
  z-index: 0;
}

.action-btn {
  width: 64px;
  height: 100%;
  display: flex;
  align-items: center;
  justify-content: center;
  border: none;
  cursor: pointer;
  color: white;
}

.action-delete {
  background: #ef4444;
}

.action-btn:active {
  opacity: 0.8;
}

.action-btn svg {
  width: 20px;
  height: 20px;
}
</style>
