<template>
  <div class="alphabet-nav">
    <button
      v-for="letter in alphabet"
      :key="letter"
      :class="[
        'alphabet-letter',
        {
          'active': selectedLetter === letter,
          'available': availableLetters.includes(letter),
          'unavailable': !availableLetters.includes(letter)
        }
      ]"
      :disabled="!availableLetters.includes(letter)"
      @click="handleSelect(letter)"
    >
      {{ letter }}
    </button>
  </div>
</template>

<script setup>
const props = defineProps({
  availableLetters: {
    type: Array,
    default: () => []
  },
  selectedLetter: {
    type: String,
    default: null
  }
})

const emit = defineEmits(['select'])

const alphabet = 'ABCDEFGHIJKLMNOPQRSTUVWXYZ'.split('')

function handleSelect(letter) {
  // Toggle behavior - clicking selected letter deselects it
  if (letter === props.selectedLetter) {
    emit('select', null)
  } else {
    emit('select', letter)
  }
}
</script>

<style scoped>
.alphabet-nav {
  display: flex;
  flex-direction: column;
  gap: clamp(1px, 0.15vw, 2px);
  height: 100%;
  overflow-y: auto;
  scrollbar-width: none;
  -ms-overflow-style: none;
  padding: clamp(2px, 0.25vw, 4px) 0;
}

.alphabet-nav::-webkit-scrollbar {
  display: none;
}

.alphabet-letter {
  min-width: clamp(1.5rem, 2.5vw, 2rem);
  min-height: clamp(1.25rem, 2vw, 1.5rem);
  display: flex;
  align-items: center;
  justify-content: center;
  border-radius: clamp(3px, 0.4vw, 5px);
  font-size: clamp(0.625rem, 1vw, 0.8125rem);
  font-weight: 500;
  transition: all 0.15s ease;
  border: none;
  cursor: pointer;
  flex-shrink: 0;
}

.alphabet-letter.available {
  background: var(--color-card, rgba(255, 255, 255, 0.05));
  color: var(--color-text, white);
}

.alphabet-letter.available:hover {
  background: var(--color-card-hover, rgba(255, 255, 255, 0.08));
}

.alphabet-letter.unavailable {
  background: transparent;
  color: var(--color-text-tertiary, rgba(255, 255, 255, 0.5));
  opacity: 0.4;
  cursor: not-allowed;
}

.alphabet-letter.active {
  background: var(--color-card-highlighted, rgba(255, 255, 255, 0.1));
  color: var(--color-text, white);
}
</style>
