<template>
  <div class="tag-cloud">
    <div v-if="tags.length > 0" class="tag-cloud-container">
      <button
        v-for="tag in tags"
        :key="tag.id"
        :class="[
          'tag-chip',
          { 'active': selectedTagIds.includes(tag.id) }
        ]"
        @click="handleToggle(tag.id)"
      >
        {{ tag.name }}
      </button>
    </div>
    <p v-else class="no-tags-message">
      No tags
    </p>
  </div>
</template>

<script setup>
const props = defineProps({
  tags: {
    type: Array,
    default: () => []
  },
  selectedTagIds: {
    type: Array,
    default: () => []
  }
})

const emit = defineEmits(['toggle'])

function handleToggle(tagId) {
  emit('toggle', tagId)
}
</script>

<style scoped>
.tag-cloud {
  height: 100%;
  overflow-y: auto;
  -webkit-overflow-scrolling: touch;
  scrollbar-width: none;
  -ms-overflow-style: none;
  padding: clamp(2px, 0.25vw, 4px);
}

.tag-cloud::-webkit-scrollbar {
  display: none;
}

.tag-cloud-container {
  display: flex;
  flex-wrap: wrap;
  gap: clamp(3px, 0.4vw, 5px);
  align-content: flex-start;
}

.tag-chip {
  padding: clamp(4px, 0.5vw, 6px) clamp(8px, 1vw, 12px);
  border-radius: clamp(10px, 1.25vw, 14px);
  font-size: clamp(0.85rem, 1.35vw, 1.125rem);
  font-weight: 400;
  transition: all 0.15s ease;
  border: none;
  cursor: pointer;
  background: var(--color-card, rgba(255, 255, 255, 0.05));
  color: var(--color-text-secondary, rgba(255, 255, 255, 0.7));
  white-space: nowrap;
}

.tag-chip:hover {
  background: var(--color-card-hover, rgba(255, 255, 255, 0.08));
  color: var(--color-text, white);
}

.tag-chip.active {
  background: var(--color-card-highlighted, rgba(255, 255, 255, 0.1));
  color: var(--color-text, white);
}

.no-tags-message {
  text-align: center;
  color: var(--color-text-tertiary, rgba(255, 255, 255, 0.5));
  font-size: clamp(0.625rem, 1vw, 0.8125rem);
  margin: 0;
  padding: clamp(0.5rem, 1vw, 0.75rem);
}
</style>
