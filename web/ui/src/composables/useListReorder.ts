/**
 * useListReorder - Composable for managing list reordering with drag and drop
 * 
 * Provides:
 * - Drag state management
 * - Reorder logic for moving items
 * - Visual feedback state
 * - Touch and mouse support
 * 
 * Requirements: 3.8, 4.8
 */

import { ref, computed } from 'vue'

export interface UseListReorderOptions<T> {
  /** The list of items to reorder */
  items: T[]
  /** Callback when items are reordered */
  onReorder: (newItems: T[]) => void
}

export function useListReorder<T>() {
  // Drag state
  const draggingIndex = ref<number | null>(null)
  const dragOverIndex = ref<number | null>(null)
  const isDragging = computed(() => draggingIndex.value !== null)

  /**
   * Start dragging an item
   */
  function startDrag(index: number) {
    draggingIndex.value = index
  }

  /**
   * Update the drag over position
   */
  function updateDragOver(index: number) {
    if (draggingIndex.value !== null && index !== draggingIndex.value) {
      dragOverIndex.value = index
    }
  }

  /**
   * End the drag operation
   */
  function endDrag() {
    draggingIndex.value = null
    dragOverIndex.value = null
  }

  /**
   * Reorder items by moving an item from one index to another
   * Returns a new array with the item moved
   */
  function reorderItems<T>(items: T[], fromIndex: number, toIndex: number): T[] {
    if (fromIndex === toIndex) return items
    if (fromIndex < 0 || fromIndex >= items.length) return items
    if (toIndex < 0 || toIndex >= items.length) return items

    const newItems = [...items]
    const [movedItem] = newItems.splice(fromIndex, 1)
    newItems.splice(toIndex, 0, movedItem)
    return newItems
  }

  /**
   * Complete the drop operation and return the new order
   */
  function completeDrop<T>(items: T[], toIndex: number): T[] | null {
    if (draggingIndex.value === null) return null
    
    const fromIndex = draggingIndex.value
    const newItems = reorderItems(items, fromIndex, toIndex)
    
    endDrag()
    return newItems
  }

  /**
   * Check if an item is being dragged
   */
  function isItemDragging(index: number): boolean {
    return draggingIndex.value === index
  }

  /**
   * Check if an item is the current drag target
   */
  function isItemDragOver(index: number): boolean {
    return dragOverIndex.value === index
  }

  return {
    // State
    draggingIndex,
    dragOverIndex,
    isDragging,
    
    // Methods
    startDrag,
    updateDragOver,
    endDrag,
    reorderItems,
    completeDrop,
    isItemDragging,
    isItemDragOver
  }
}

export type ListReorderState = ReturnType<typeof useListReorder>
