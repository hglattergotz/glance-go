<template>
  <div v-if="hasFilters" class="filter-summary">
    <!-- Letter filter -->
    <div v-if="selectedLetter" class="filter-row letter-filter">
      <span class="filter-label">Recipes starting with</span>
      <span class="filter-letter">"{{ selectedLetter }}"</span>
      <button class="filter-clear-btn" @click="$emit('clear-letter')" aria-label="Clear letter filter">
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
          <path d="M18 6L6 18M6 6l12 12" />
        </svg>
      </button>
    </div>

    <!-- Tag filters -->
    <div v-if="selectedTags.length > 0" class="filter-row tag-filters">
      <span 
        v-for="tag in selectedTags" 
        :key="tag.id"
        class="filter-tag"
      >
        {{ tag.name }}
        <button 
          class="tag-clear-btn" 
          @click="$emit('clear-tag', tag.id)"
          :aria-label="`Remove ${tag.name} filter`"
        >
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
            <path d="M18 6L6 18M6 6l12 12" />
          </svg>
        </button>
      </span>
      <button 
        v-if="selectedTags.length > 1"
        class="clear-all-btn"
        @click="$emit('clear-all-tags')"
      >
        Clear all
      </button>
    </div>

    <!-- Result count -->
    <div class="filter-count">
      Showing {{ recipeCount }} recipe{{ recipeCount !== 1 ? 's' : '' }}
    </div>
  </div>
</template>

<script setup>
import { computed } from 'vue'

const props = defineProps({
  selectedLetter: {
    type: String,
    default: null
  },
  selectedTags: {
    type: Array,
    default: () => []
  },
  recipeCount: {
    type: Number,
    default: 0
  }
})

defineEmits(['clear-letter', 'clear-tag', 'clear-all-tags'])

const hasFilters = computed(() => {
  return props.selectedLetter || props.selectedTags.length > 0
})
</script>

<style scoped>
.filter-summary {
  display: flex;
  flex-direction: column;
  gap: clamp(0.375rem, 0.75vw, 0.5rem);
  padding-bottom: clamp(0.5rem, 1vw, 0.75rem);
  border-bottom: 1px solid var(--color-border, rgba(255, 255, 255, 0.1));
  margin-bottom: clamp(0.5rem, 1vw, 0.75rem);
}

.filter-row {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: clamp(0.25rem, 0.5vw, 0.375rem);
}

.filter-label {
  font-size: clamp(0.75rem, 1.25vw, 1rem);
  color: var(--color-text-secondary, rgba(255, 255, 255, 0.7));
}

.filter-letter {
  font-size: clamp(0.875rem, 1.5vw, 1.125rem);
  font-weight: 500;
  color: var(--color-text, white);
}

.filter-clear-btn {
  display: flex;
  align-items: center;
  justify-content: center;
  width: clamp(1.25rem, 2vw, 1.5rem);
  height: clamp(1.25rem, 2vw, 1.5rem);
  background: var(--color-card, rgba(255, 255, 255, 0.05));
  border: none;
  border-radius: 50%;
  color: var(--color-text-secondary, rgba(255, 255, 255, 0.7));
  cursor: pointer;
  transition: all 0.15s ease;
  margin-left: clamp(0.25rem, 0.5vw, 0.375rem);
}

.filter-clear-btn:hover {
  background: var(--color-card-hover, rgba(255, 255, 255, 0.08));
  color: var(--color-text, white);
}

.filter-clear-btn svg {
  width: clamp(0.625rem, 1vw, 0.75rem);
  height: clamp(0.625rem, 1vw, 0.75rem);
}

.filter-tag {
  display: inline-flex;
  align-items: center;
  gap: clamp(0.25rem, 0.4vw, 0.375rem);
  padding: clamp(0.1875rem, 0.375vw, 0.25rem) clamp(0.5rem, 0.75vw, 0.625rem);
  background: var(--color-card-highlighted, rgba(255, 255, 255, 0.1));
  border-radius: clamp(0.5rem, 0.75vw, 0.625rem);
  font-size: clamp(0.6875rem, 1.1vw, 0.875rem);
  color: var(--color-text, white);
}

.tag-clear-btn {
  display: flex;
  align-items: center;
  justify-content: center;
  width: clamp(0.875rem, 1.25vw, 1rem);
  height: clamp(0.875rem, 1.25vw, 1rem);
  background: transparent;
  border: none;
  color: var(--color-text-secondary, rgba(255, 255, 255, 0.7));
  cursor: pointer;
  transition: color 0.15s ease;
  padding: 0;
}

.tag-clear-btn:hover {
  color: var(--color-text, white);
}

.tag-clear-btn svg {
  width: clamp(0.5rem, 0.75vw, 0.625rem);
  height: clamp(0.5rem, 0.75vw, 0.625rem);
}

.clear-all-btn {
  padding: clamp(0.1875rem, 0.375vw, 0.25rem) clamp(0.5rem, 0.75vw, 0.625rem);
  background: transparent;
  border: 1px solid var(--color-border, rgba(255, 255, 255, 0.1));
  border-radius: clamp(0.5rem, 0.75vw, 0.625rem);
  font-size: clamp(0.6875rem, 1.1vw, 0.875rem);
  color: var(--color-text-secondary, rgba(255, 255, 255, 0.7));
  cursor: pointer;
  transition: all 0.15s ease;
}

.clear-all-btn:hover {
  background: var(--color-card, rgba(255, 255, 255, 0.05));
  color: var(--color-text, white);
}

.filter-count {
  font-size: clamp(0.6875rem, 1.1vw, 0.875rem);
  color: var(--color-text-tertiary, rgba(255, 255, 255, 0.5));
}
</style>
