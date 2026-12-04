<template>
  <div class="editable-list">
    <!-- Header with title and reorder toggle -->
    <div class="list-header">
      <h3 v-if="title" class="list-title">{{ title }}</h3>
      <button
        v-if="items.length > 1"
        type="button"
        class="reorder-btn"
        :class="{ active: reorderMode }"
        @click="toggleReorderMode"
        :aria-label="reorderMode ? 'Done reordering' : 'Reorder items'"
      >
        {{ reorderMode ? 'Done' : 'Reorder' }}
      </button>
    </div>

    <!-- Empty state -->
    <div v-if="items.length === 0" class="empty-state">
      <p class="empty-message">{{ emptyMessage }}</p>
    </div>

    <!-- Scrollable list container -->
    <div v-else class="list-container" ref="listContainerRef">
      <slot 
        name="items" 
        :items="items" 
        :reorder-mode="reorderMode"
        :on-item-click="handleItemClick"
        :on-delete="handleDelete"
        :on-drag-start="handleDragStart"
        :on-drag-over="handleDragOver"
        :on-drag-end="handleDragEnd"
        :on-drop="handleDrop"
        :dragging-index="draggingIndex"
        :drag-over-index="dragOverIndex"
      >
        <!-- Default slot content if no items slot provided -->
        <div
          v-for="(item, index) in items"
          :key="getItemKey(item, index)"
          class="list-item-wrapper"
        >
          <slot 
            :item="item" 
            :index="index" 
            :reorder-mode="reorderMode"
            :is-dragging="draggingIndex === index"
            :is-drag-over="dragOverIndex === index"
          />
        </div>
      </slot>
    </div>

    <!-- Add button at bottom -->
    <button
      type="button"
      class="add-btn"
      @click="handleAdd"
      :aria-label="addLabel"
    >
      <svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="currentColor" class="add-icon">
        <path fill-rule="evenodd" d="M12 3.75a.75.75 0 01.75.75v6.75h6.75a.75.75 0 010 1.5h-6.75v6.75a.75.75 0 01-1.5 0v-6.75H4.5a.75.75 0 010-1.5h6.75V4.5a.75.75 0 01.75-.75z" clip-rule="evenodd" />
      </svg>
      <span>{{ addLabel }}</span>
    </button>
  </div>
</template>

<script setup lang="ts" generic="T">
/**
 * EditableList - Reusable list editor component
 * 
 * Provides:
 * - Scrollable list container
 * - Slot for custom item rendering
 * - Reorder button that toggles reorder mode
 * - Add button at bottom
 * - Drag and drop reordering support (HTML5 + touch)
 * 
 * Requirements: 3.6, 4.6, 6.5, 7.5, 3.8, 4.8
 */
import { ref, computed } from 'vue'
import { useListReorder } from '~/composables/useListReorder'

interface Props {
  /** Array of items to display */
  items: T[]
  /** Optional title for the list */
  title?: string
  /** Label for the add button */
  addLabel?: string
  /** Message to show when list is empty */
  emptyMessage?: string
  /** Function to get unique key for each item */
  itemKey?: (item: T, index: number) => string | number
}

const props = withDefaults(defineProps<Props>(), {
  title: '',
  addLabel: 'Add Item',
  emptyMessage: 'No items yet',
  itemKey: (_item: T, index: number) => index
})

const emit = defineEmits<{
  /** Emitted when add button is clicked */
  add: []
  /** Emitted when an item is clicked for editing */
  'item-click': [item: T, index: number]
  /** Emitted when an item should be deleted */
  delete: [item: T, index: number]
  /** Emitted when items are reordered */
  reorder: [fromIndex: number, toIndex: number]
  /** Emitted when reorder mode changes */
  'reorder-mode-change': [active: boolean]
}>()

// Local state
const reorderMode = ref(false)
const listContainerRef = ref<HTMLElement | null>(null)

// Use the reorder composable for drag state management
const {
  draggingIndex,
  dragOverIndex,
  startDrag,
  updateDragOver,
  endDrag,
  isItemDragging,
  isItemDragOver
} = useListReorder()

// Computed
const getItemKey = computed(() => props.itemKey)

// Methods
function toggleReorderMode() {
  reorderMode.value = !reorderMode.value
  emit('reorder-mode-change', reorderMode.value)
  
  // Reset drag state when exiting reorder mode
  if (!reorderMode.value) {
    endDrag()
  }
}

function handleAdd() {
  emit('add')
}

function handleItemClick(item: T, index: number) {
  // Don't trigger edit when in reorder mode
  if (!reorderMode.value) {
    emit('item-click', item, index)
  }
}

function handleDelete(item: T, index: number) {
  emit('delete', item, index)
}

// Drag and drop handlers
function handleDragStart(index: number) {
  if (!reorderMode.value) return
  startDrag(index)
}

function handleDragOver(index: number) {
  if (!reorderMode.value || draggingIndex.value === null) return
  updateDragOver(index)
}

function handleDragEnd() {
  endDrag()
}

function handleDrop(toIndex: number) {
  if (!reorderMode.value || draggingIndex.value === null) return
  
  const fromIndex = draggingIndex.value
  if (fromIndex !== toIndex) {
    emit('reorder', fromIndex, toIndex)
  }
  
  endDrag()
}

// Expose state and methods for parent components
defineExpose({
  reorderMode,
  toggleReorderMode,
  draggingIndex,
  dragOverIndex,
  isItemDragging,
  isItemDragOver
})
</script>

<style scoped>
.editable-list {
  display: flex;
  flex-direction: column;
  height: 100%;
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
  min-height: 36px;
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
  padding: 32px;
}

.empty-message {
  font-size: 0.9375rem;
  color: var(--dark-text-secondary, rgba(255, 255, 255, 0.5));
  text-align: center;
  margin: 0;
}

/* List container */
.list-container {
  flex: 1;
  overflow-y: auto;
  -webkit-overflow-scrolling: touch;
  display: flex;
  flex-direction: column;
  gap: 8px;
  overscroll-behavior: contain;
}

.list-item-wrapper {
  /* Wrapper for default slot items */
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
  min-height: 48px;
  flex-shrink: 0;
}

.add-btn:hover {
  background: rgba(59, 130, 246, 0.15);
  border-color: rgba(59, 130, 246, 0.6);
}

.add-btn:active {
  transform: scale(0.98);
}

.add-icon {
  width: 20px;
  height: 20px;
}
</style>
