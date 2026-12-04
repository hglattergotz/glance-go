<template>
  <div class="recipe-list">
    <!-- Loading state -->
    <div v-if="loading" class="recipe-list-loading">
      <div class="recipe-spinner"></div>
      <p>Loading recipes...</p>
    </div>
    
    <!-- Empty state -->
    <div v-else-if="recipes.length === 0" class="recipe-list-empty">
      <div class="empty-icon">🍳</div>
      <p>No recipes found</p>
      <p class="empty-subtitle">Try adjusting your filters</p>
    </div>
    
    <!-- Recipe list -->
    <div v-else class="recipe-list-items">
      <div
        v-for="recipe in recipes"
        :key="recipe.id"
        class="recipe-list-item"
        @touchstart.stop="handleTouchStart"
        @touchend.stop.prevent="handleTouchEnd(recipe, $event)"
        @click.stop="handleSelect(recipe)"
      >
        <span class="recipe-title">{{ recipe.title }}</span>
        <span class="recipe-duration">{{ getFormattedDuration(recipe) }}</span>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref } from 'vue'
import { formatDuration } from '~/utils/timeFormat'

const props = defineProps({
  recipes: {
    type: Array,
    default: () => []
  },
  loading: {
    type: Boolean,
    default: false
  }
})

const emit = defineEmits(['select'])

// Touch tracking for tap detection
const touchStartPos = ref({ x: 0, y: 0 })
const touchStartTime = ref(0)

// Format duration for display, or return empty for no timing
function getFormattedDuration(recipe) {
  if (recipe.totalTimeMinutes != null) {
    return formatDuration(recipe.totalTimeMinutes)
  }
  return ''
}

function handleSelect(recipe) {
  console.log('Click select:', recipe.title)
  emit('select', recipe)
}

// Track touch start position
function handleTouchStart(event) {
  const touch = event.touches[0]
  touchStartPos.value = { x: touch.clientX, y: touch.clientY }
  touchStartTime.value = Date.now()
}

// Handle touch end - detect if it was a tap (minimal movement, short duration)
function handleTouchEnd(recipe, event) {
  const touch = event.changedTouches[0]
  const deltaX = Math.abs(touch.clientX - touchStartPos.value.x)
  const deltaY = Math.abs(touch.clientY - touchStartPos.value.y)
  const duration = Date.now() - touchStartTime.value
  
  // If minimal movement and short duration, treat as tap
  if (deltaX < 20 && deltaY < 20 && duration < 500) {
    console.log('Touch tap select:', recipe.title)
    emit('select', recipe)
  }
}
</script>

<style scoped>
.recipe-list {
  height: 100%;
  overflow-y: auto;
  -webkit-overflow-scrolling: touch;
  scrollbar-width: none;
  -ms-overflow-style: none;
}

.recipe-list::-webkit-scrollbar {
  display: none;
}

.recipe-list-loading,
.recipe-list-empty {
  height: 100%;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  color: var(--color-text-secondary, rgba(255, 255, 255, 0.7));
}

.recipe-list-loading p,
.recipe-list-empty p {
  font-size: clamp(0.875rem, 1.5vw, 1.25rem);
  margin-top: clamp(0.5rem, 1vw, 1rem);
}

.empty-icon {
  font-size: clamp(2rem, 4vw, 4rem);
  opacity: 0.5;
}

.empty-subtitle {
  font-size: clamp(0.75rem, 1.2vw, 1rem) !important;
  opacity: 0.7;
}

.recipe-list-items {
  display: flex;
  flex-direction: column;
  gap: clamp(0.375rem, 0.75vw, 0.5rem);
}

.recipe-list-item {
  width: 100%;
  text-align: left;
  padding: clamp(0.5rem, 1vw, 0.75rem) clamp(0.75rem, 1.25vw, 1rem);
  background: var(--color-card, rgba(255, 255, 255, 0.05));
  border-radius: clamp(0.375rem, 0.75vw, 0.625rem);
  cursor: pointer;
  transition: background 0.15s ease;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: clamp(0.5rem, 1vw, 1rem);
}

.recipe-list-item:hover {
  background: var(--color-card-hover, rgba(255, 255, 255, 0.08));
}

.recipe-list-item:active {
  background: var(--color-card-highlighted, rgba(255, 255, 255, 0.1));
}

.recipe-title {
  flex: 1;
  min-width: 0;
  font-size: clamp(1.1rem, 1.875vw, 1.5625rem);
  font-weight: 400;
  color: var(--color-text, white);
  line-height: 1.3;
}

.recipe-duration {
  flex-shrink: 0;
  font-size: clamp(0.875rem, 1.5vw, 1.125rem);
  color: var(--color-text-secondary, rgba(255, 255, 255, 0.6));
  min-width: clamp(3rem, 5vw, 4.5rem);
  text-align: right;
}

.recipe-spinner {
  width: clamp(1.5rem, 3vw, 2.5rem);
  height: clamp(1.5rem, 3vw, 2.5rem);
  border: 2px solid var(--color-border, rgba(255, 255, 255, 0.1));
  border-top-color: var(--color-text, white);
  border-radius: 50%;
  animation: spin 1s linear infinite;
}

@keyframes spin {
  to { transform: rotate(360deg); }
}
</style>
