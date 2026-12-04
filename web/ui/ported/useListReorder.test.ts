import { describe, it } from 'node:test'
import assert from 'node:assert/strict'
import { useListReorder } from '../src/composables/useListReorder.ts'

interface ListItem {
  id: number
  content: string
}

function reorderItems<T>(items: T[], fromIndex: number, toIndex: number): T[] {
  if (fromIndex === toIndex) return items
  if (fromIndex < 0 || fromIndex >= items.length) return items
  if (toIndex < 0 || toIndex >= items.length) return items
  const newItems = [...items]
  const [movedItem] = newItems.splice(fromIndex, 1)
  newItems.splice(toIndex, 0, movedItem)
  return newItems
}

function mulberry32(seed: number) {
  let a = seed >>> 0
  return () => {
    a = (a + 0x6d2b79f5) | 0
    let t = Math.imul(a ^ (a >>> 15), 1 | a)
    t = (t + Math.imul(t ^ (t >>> 7), 61 | t)) ^ t
    return ((t ^ (t >>> 14)) >>> 0) / 4294967296
  }
}

function intn(rand: () => number, n: number) {
  return Math.floor(rand() * n)
}

describe('useListReorder composable integration', () => {
  it('startDrag sets draggingIndex correctly', () => {
    const rand = mulberry32(1)
    for (let i = 0; i < 100; i++) {
      const index = intn(rand, 101)
      const { draggingIndex, startDrag, endDrag } = useListReorder()
      assert.equal(draggingIndex.value, null)
      startDrag(index)
      assert.equal(draggingIndex.value, index)
      endDrag()
      assert.equal(draggingIndex.value, null)
    }
  })

  it('updateDragOver sets dragOverIndex when dragging', () => {
    const rand = mulberry32(2)
    for (let i = 0; i < 100; i++) {
      const fromIndex = intn(rand, 101)
      let toIndex = intn(rand, 101)
      if (fromIndex === toIndex) toIndex = (toIndex + 1) % 101
      const { draggingIndex, dragOverIndex, startDrag, updateDragOver, endDrag } = useListReorder()
      startDrag(fromIndex)
      updateDragOver(toIndex)
      assert.equal(draggingIndex.value, fromIndex)
      assert.equal(dragOverIndex.value, toIndex)
      endDrag()
      assert.equal(draggingIndex.value, null)
      assert.equal(dragOverIndex.value, null)
    }
  })

  it('isItemDragging returns true only for dragging item', () => {
    const rand = mulberry32(3)
    for (let i = 0; i < 100; i++) {
      const draggingIdx = intn(rand, 51)
      const checkIdx = intn(rand, 51)
      const { startDrag, isItemDragging } = useListReorder()
      startDrag(draggingIdx)
      assert.equal(isItemDragging(checkIdx), checkIdx === draggingIdx)
    }
  })

  it('reorderItems in composable matches standalone function', () => {
    const rand = mulberry32(4)
    for (let i = 0; i < 100; i++) {
      const count = 2 + intn(rand, 19)
      const items: ListItem[] = []
      for (let n = 0; n < count; n++) {
        items.push({ id: n, content: `item-${n}` })
      }
      const fromIndex = intn(rand, items.length)
      const toIndex = intn(rand, items.length)
      const { reorderItems: composableReorder } = useListReorder()
      assert.deepEqual(composableReorder(items, fromIndex, toIndex), reorderItems(items, fromIndex, toIndex))
    }
  })
})
