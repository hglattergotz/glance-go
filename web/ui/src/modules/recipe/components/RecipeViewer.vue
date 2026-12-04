<template>
  <div :class="['recipe-viewer-overlay', { 'light-mode': lightMode }]" @click.self="handleClose">
    <div class="recipe-viewer">
      <!-- Top right controls -->
      <div class="top-controls">
        <!-- Light/Dark mode toggle -->
        <button 
          class="mode-toggle"
          @click="toggleLightMode"
          :title="lightMode ? 'Switch to dark mode' : 'Switch to light mode'"
        >
          <svg v-if="lightMode" xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="currentColor">
            <!-- Moon icon for switching to dark -->
            <path fill-rule="evenodd" d="M9.528 1.718a.75.75 0 01.162.819A8.97 8.97 0 009 6a9 9 0 009 9 8.97 8.97 0 003.463-.69.75.75 0 01.981.98 10.503 10.503 0 01-9.694 6.46c-5.799 0-10.5-4.701-10.5-10.5 0-4.368 2.667-8.112 6.46-9.694a.75.75 0 01.818.162z" clip-rule="evenodd" />
          </svg>
          <svg v-else xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="currentColor">
            <!-- Sun icon for switching to light -->
            <path d="M12 2.25a.75.75 0 01.75.75v2.25a.75.75 0 01-1.5 0V3a.75.75 0 01.75-.75zM7.5 12a4.5 4.5 0 119 0 4.5 4.5 0 01-9 0zM18.894 6.166a.75.75 0 00-1.06-1.06l-1.591 1.59a.75.75 0 101.06 1.061l1.591-1.59zM21.75 12a.75.75 0 01-.75.75h-2.25a.75.75 0 010-1.5H21a.75.75 0 01.75.75zM17.834 18.894a.75.75 0 001.06-1.06l-1.59-1.591a.75.75 0 10-1.061 1.06l1.59 1.591zM12 18a.75.75 0 01.75.75V21a.75.75 0 01-1.5 0v-2.25A.75.75 0 0112 18zM7.758 17.303a.75.75 0 00-1.061-1.06l-1.591 1.59a.75.75 0 001.06 1.061l1.591-1.59zM6 12a.75.75 0 01-.75.75H3a.75.75 0 010-1.5h2.25A.75.75 0 016 12zM6.697 7.757a.75.75 0 001.06-1.06l-1.59-1.591a.75.75 0 00-1.061 1.06l1.59 1.591z" />
          </svg>
        </button>

        <!-- Text size control -->
        <div class="text-size-control">
          <button 
            :class="['size-btn', { active: textSize === 'small' }]"
            @click="textSize = 'small'"
            title="Small text"
          >
            <span class="size-label size-small">A</span>
          </button>
          <button 
            :class="['size-btn', { active: textSize === 'medium' }]"
            @click="textSize = 'medium'"
            title="Medium text"
          >
            <span class="size-label size-medium">A</span>
          </button>
          <button 
            :class="['size-btn', { active: textSize === 'large' }]"
            @click="textSize = 'large'"
            title="Large text"
          >
            <span class="size-label size-large">A</span>
          </button>
        </div>
      </div>

      <!-- Recipe title with close button -->
      <div class="recipe-title-section">
        <button class="close-btn" @click="handleClose">
          <svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="currentColor">
            <path fill-rule="evenodd" d="M5.47 5.47a.75.75 0 011.06 0L12 10.94l5.47-5.47a.75.75 0 111.06 1.06L13.06 12l5.47 5.47a.75.75 0 11-1.06 1.06L12 13.06l-5.47 5.47a.75.75 0 01-1.06-1.06L10.94 12 5.47 6.53a.75.75 0 010-1.06z" clip-rule="evenodd" />
          </svg>
        </button>
        <div class="title-content">
          <h1 class="recipe-title">{{ recipe.title }}</h1>
          <!-- Timing and servings display -->
          <div v-if="hasTimingOrServings" class="recipe-meta">
            <span v-if="recipe.totalTimeMinutes" class="meta-item">
              <svg class="meta-icon" xmlns="http://www.w3.org/2000/svg" viewBox="0 0 20 20" fill="currentColor">
                <path fill-rule="evenodd" d="M10 18a8 8 0 100-16 8 8 0 000 16zm.75-13a.75.75 0 00-1.5 0v5c0 .414.336.75.75.75h4a.75.75 0 000-1.5h-3.25V5z" clip-rule="evenodd" />
              </svg>
              {{ formattedDuration }}
            </span>
            <span v-if="recipe.totalTimeMinutes && recipe.servings" class="meta-divider">|</span>
            <span v-if="recipe.servings" class="meta-item">
              <svg class="meta-icon" xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
                <!-- Fork (Lucide style) -->
                <path d="M3 2v7c0 1.1.9 2 2 2h4a2 2 0 0 0 2-2V2"/>
                <path d="M7 2v20"/>
                <path d="M3 2h8"/>
                <!-- Knife -->
                <path d="M21 15V2a5 5 0 0 0-5 5v6c0 1.1.9 2 2 2h3"/>
                <path d="M18 22v-7"/>
              </svg>
              {{ recipe.servings }}
            </span>
          </div>
        </div>
      </div>

      <!-- Content area with two columns -->
      <div class="recipe-content">
        <!-- Left column: Equipment, Ingredients, Notes -->
        <div class="recipe-left-column">
          <div class="left-column-content">
            <!-- Equipment section (only if equipment exists) -->
            <div v-if="hasEquipment" class="section equipment-section">
              <h2 class="section-header">Equipment</h2>
              <ul class="equipment-list">
                <li 
                  v-for="(item, idx) in recipe.equipment" 
                  :key="`equip-${idx}`"
                  class="equipment-item"
                >{{ item }}</li>
              </ul>
            </div>

            <!-- Ingredients section (always shown) -->
            <div class="section ingredients-section">
              <h2 class="section-header">Ingredients</h2>
              <ul class="ingredients-list">
                <li 
                  v-for="(ingredient, idx) in recipe.ingredients" 
                  :key="idx"
                  class="ingredient-item"
                >{{ ingredient.amount ? `${ingredient.amount} ${ingredient.unit} ` : '' }}{{ ingredient.item }}</li>
              </ul>
            </div>

            <!-- Notes section (only if notes exist) -->
            <div v-if="hasNotes" class="section notes-section">
              <h2 class="section-header">Notes</h2>
              <ul class="notes-list">
                <li 
                  v-for="(note, idx) in recipe.notes" 
                  :key="`note-${idx}`"
                  class="note-item"
                >{{ note }}</li>
              </ul>
            </div>
          </div>
        </div>

        <!-- Right column: Instructions -->
        <div class="recipe-instructions-column">
          <h2 class="column-header">Instructions</h2>
          <ol :class="['instructions-list', `text-${textSize}`]">
            <li 
              v-for="(step, idx) in recipe.instructions" 
              :key="`step-${idx}`"
              :class="getStepClass(idx)"
              @click="toggleHighlight(idx)"
            >
              <span class="step-number">{{ idx + 1 }}</span>
              <span class="step-text" v-html="formatStep(step)"></span>
            </li>
          </ol>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, watch } from 'vue'
import { formatDuration } from '~/utils/timeFormat'

const props = defineProps({
  recipe: {
    type: Object,
    required: true
  },
  isLightMode: {
    type: Boolean,
    default: false
  }
})

const emit = defineEmits(['close', 'update:is-light-mode'])

// Computed to expose prop to template reactively
const lightMode = computed(() => props.isLightMode)

// Check if recipe has timing or servings info to display
const hasTimingOrServings = computed(() => {
  return props.recipe?.totalTimeMinutes != null || props.recipe?.servings
})

// Check if recipe has equipment
const hasEquipment = computed(() => {
  return props.recipe?.equipment && props.recipe.equipment.length > 0
})

// Check if recipe has notes
const hasNotes = computed(() => {
  return props.recipe?.notes && props.recipe.notes.length > 0
})

// Format the total duration
const formattedDuration = computed(() => {
  if (props.recipe?.totalTimeMinutes != null) {
    return formatDuration(props.recipe.totalTimeMinutes)
  }
  return ''
})

// Track highlighted instruction step - use -1 instead of null to avoid any type coercion issues
const highlightedStep = ref(-1)

// Text size control: small, medium (default), large
const textSize = ref('medium')

// Reset highlighted step when recipe changes
watch(() => props.recipe?.id, () => {
  highlightedStep.value = -1
}, { immediate: true })

// Function to get class for each step - avoids reactivity issues with inline object
function getStepClass(idx) {
  const isHighlighted = highlightedStep.value === idx
  return isHighlighted ? 'instruction-step highlighted' : 'instruction-step'
}

function handleClose() {
  emit('close')
}

async function toggleLightMode() {
  const newMode = !props.isLightMode
  emit('update:is-light-mode', newMode)
  // Also save to config for persistence
  try {
    await $fetch('/api/config/recipe', {
      method: 'POST',
      body: { lightMode: newMode }
    })
  } catch (error) {
    console.error('Failed to save light mode setting:', error)
  }
}

function toggleHighlight(idx) {
  // Toggle: if same step clicked, unhighlight; otherwise highlight new step
  if (highlightedStep.value === idx) {
    highlightedStep.value = -1
  } else {
    highlightedStep.value = idx
  }
}

/**
 * Format instruction step text:
 * - Convert **text** to <strong>text</strong> for bold
 * - Convert newlines to <br/> for line breaks
 * - Preserve indentation with non-breaking spaces
 */
function formatStep(step) {
  if (!step) return ''
  
  // Escape HTML first to prevent XSS
  let formatted = step
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
  
  // Convert **text** to <strong>text</strong>
  formatted = formatted.replace(/\*\*([^*]+)\*\*/g, '<strong>$1</strong>')
  
  // Convert leading spaces on each line to non-breaking spaces for indentation
  formatted = formatted.replace(/^( +)/gm, (match) => '&nbsp;'.repeat(match.length))
  
  // Convert newlines to <br/>
  formatted = formatted.replace(/\n/g, '<br/>')
  
  return formatted
}
</script>

<style scoped>
.recipe-viewer-overlay {
  position: fixed;
  inset: 0;
  background: rgba(10, 10, 10, 0.98);
  z-index: 100;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: clamp(1rem, 2vw, 2rem);
  transition: background 0.2s ease;
}

.recipe-viewer {
  width: 100%;
  height: 100%;
  max-width: 1600px;
  background: var(--viewer-bg, #0a0a0a);
  border-radius: clamp(0.75rem, 1.5vw, 1.25rem);
  display: flex;
  flex-direction: column;
  overflow: hidden;
  position: relative;
  transition: background 0.2s ease;
}

/* Top right controls container */
.top-controls {
  position: absolute;
  top: clamp(0.75rem, 1.5vw, 1.25rem);
  right: clamp(0.75rem, 1.5vw, 1.25rem);
  display: flex;
  flex-direction: row;
  align-items: center;
  gap: clamp(0.75rem, 1.25vw, 1rem);
  z-index: 10;
}

/* Text size control - 20% larger */
.text-size-control {
  display: flex;
  background: var(--viewer-card, rgba(255, 255, 255, 0.05));
  border-radius: clamp(0.5rem, 0.9vw, 0.625rem);
  overflow: hidden;
}

.size-btn {
  background: transparent;
  border: none;
  color: var(--viewer-text-secondary, rgba(255, 255, 255, 0.7));
  cursor: pointer;
  padding: clamp(0.5rem, 0.9vw, 0.625rem) clamp(0.625rem, 1.2vw, 0.9rem);
  transition: all 0.15s ease;
  display: flex;
  align-items: center;
  justify-content: center;
}

.size-btn:hover {
  background: var(--viewer-card-hover, rgba(255, 255, 255, 0.08));
  color: var(--viewer-text, white);
}

.size-btn.active {
  background: var(--viewer-card-highlighted, rgba(255, 255, 255, 0.1));
  color: var(--viewer-text, white);
}

.size-label {
  font-weight: 500;
}

.size-label.size-small {
  font-size: clamp(0.75rem, 1.2vw, 1rem);
}

.size-label.size-medium {
  font-size: clamp(1rem, 1.55vw, 1.2rem);
}

.size-label.size-large {
  font-size: clamp(1.2rem, 1.9vw, 1.5rem);
}

/* Light/Dark mode toggle */
.mode-toggle {
  width: clamp(2.25rem, 3.75vw, 3rem);
  height: clamp(2.25rem, 3.75vw, 3rem);
  background: var(--viewer-card, rgba(255, 255, 255, 0.05));
  border: none;
  border-radius: clamp(0.5rem, 0.9vw, 0.625rem);
  color: var(--viewer-text-secondary, rgba(255, 255, 255, 0.7));
  cursor: pointer;
  display: flex;
  align-items: center;
  justify-content: center;
  transition: all 0.15s ease;
}

.mode-toggle:hover {
  background: var(--viewer-card-hover, rgba(255, 255, 255, 0.08));
  color: var(--viewer-text, white);
}

.mode-toggle svg {
  width: clamp(1.125rem, 1.9vw, 1.5rem);
  height: clamp(1.125rem, 1.9vw, 1.5rem);
}

/* Title section with inline close button */
.recipe-title-section {
  padding: clamp(1rem, 2vw, 1.5rem);
  padding-right: clamp(12rem, 22vw, 18rem);
  border-bottom: 1px solid var(--viewer-border, rgba(255, 255, 255, 0.1));
  display: flex;
  align-items: center;
  gap: clamp(0.75rem, 1.5vw, 1.25rem);
  min-height: clamp(3.5rem, 6vw, 5rem);
}

.close-btn {
  flex-shrink: 0;
  width: clamp(2rem, 3.5vw, 2.75rem);
  height: clamp(2rem, 3.5vw, 2.75rem);
  background: var(--viewer-card, rgba(255, 255, 255, 0.05));
  border: none;
  border-radius: 50%;
  color: var(--viewer-text, white);
  cursor: pointer;
  display: flex;
  align-items: center;
  justify-content: center;
  transition: background 0.15s ease;
}

.close-btn:hover {
  background: var(--viewer-card-hover, rgba(255, 255, 255, 0.08));
}

.close-btn svg {
  width: clamp(1rem, 1.75vw, 1.375rem);
  height: clamp(1rem, 1.75vw, 1.375rem);
}

.title-content {
  display: flex;
  flex-direction: column;
  gap: clamp(0.25rem, 0.5vw, 0.375rem);
  min-width: 0;
}

.recipe-title {
  font-size: clamp(1.5rem, 3vw, 2.5rem);
  font-weight: 500;
  color: var(--viewer-text, white);
  margin: 0;
  line-height: 1.2;
  word-wrap: break-word;
  overflow-wrap: break-word;
}

.recipe-meta {
  display: flex;
  align-items: center;
  gap: clamp(0.5rem, 1vw, 0.75rem);
  font-size: clamp(0.875rem, 1.5vw, 1.125rem);
  color: var(--viewer-text-secondary, rgba(255, 255, 255, 0.7));
}

.meta-item {
  display: flex;
  align-items: center;
  gap: clamp(0.25rem, 0.5vw, 0.375rem);
}

.meta-icon {
  width: clamp(0.875rem, 1.5vw, 1.125rem);
  height: clamp(0.875rem, 1.5vw, 1.125rem);
  opacity: 0.8;
}

.meta-divider {
  opacity: 0.5;
}

.recipe-content {
  flex: 1;
  display: flex;
  overflow: hidden;
  gap: 1px;
  background: var(--viewer-border, rgba(255, 255, 255, 0.1));
}

.recipe-left-column {
  width: 35%;
  background: var(--viewer-bg, #0a0a0a);
  display: flex;
  flex-direction: column;
  overflow: hidden;
}

.left-column-content {
  flex: 1;
  overflow-y: auto;
  -webkit-overflow-scrolling: touch;
}

.section {
  padding: clamp(0.75rem, 1.5vw, 1.25rem);
}

.section:not(:last-child) {
  border-bottom: 1px solid var(--viewer-border, rgba(255, 255, 255, 0.1));
}

.section-header {
  font-size: clamp(0.875rem, 1.5vw, 1.25rem);
  font-weight: 500;
  color: var(--viewer-text-secondary, rgba(255, 255, 255, 0.7));
  text-transform: uppercase;
  letter-spacing: 0.05em;
  margin: 0 0 clamp(0.5rem, 1vw, 0.75rem) 0;
}

.equipment-list,
.ingredients-list,
.notes-list {
  list-style: none;
  padding: 0;
  margin: 0;
}

.equipment-item,
.ingredient-item,
.note-item {
  padding: clamp(0.375rem, 0.75vw, 0.625rem) 0;
  border-bottom: 1px solid var(--viewer-border, rgba(255, 255, 255, 0.1));
  font-size: clamp(1.05rem, 1.8vw, 1.5rem);
  color: var(--viewer-text, white);
}

.equipment-item:last-child,
.ingredient-item:last-child,
.note-item:last-child {
  border-bottom: none;
}

/* Equipment items with bullet */
.equipment-item {
  padding-left: clamp(1.25rem, 2vw, 1.5rem);
  position: relative;
}

.equipment-item::before {
  content: '•';
  position: absolute;
  left: 0;
  font-size: clamp(1.5rem, 2.5vw, 2rem);
  line-height: 1;
  color: var(--viewer-text-secondary, rgba(255, 255, 255, 0.7));
}

/* Notes items with bullet */
.note-item {
  padding-left: clamp(1.25rem, 2vw, 1.5rem);
  position: relative;
}

.note-item::before {
  content: '•';
  position: absolute;
  left: 0;
  font-size: clamp(1.5rem, 2.5vw, 2rem);
  line-height: 1;
  color: var(--viewer-text-secondary, rgba(255, 255, 255, 0.7));
}

.recipe-instructions-column {
  width: 65%;
  background: var(--viewer-bg, #0a0a0a);
  display: flex;
  flex-direction: column;
  overflow: hidden;
}

.column-header {
  font-size: clamp(0.875rem, 1.5vw, 1.25rem);
  font-weight: 500;
  color: var(--viewer-text-secondary, rgba(255, 255, 255, 0.7));
  text-transform: uppercase;
  letter-spacing: 0.05em;
  padding: clamp(0.75rem, 1.5vw, 1.25rem);
  margin: 0;
  border-bottom: 1px solid var(--viewer-border, rgba(255, 255, 255, 0.1));
  flex-shrink: 0;
}

.instructions-list {
  list-style: none;
  padding: clamp(0.75rem, 1.5vw, 1.25rem);
  margin: 0;
  overflow-y: auto;
  flex: 1;
  -webkit-overflow-scrolling: touch;
  counter-reset: none;
}

/* Ensure no default list item styling */
.instructions-list li {
  list-style: none;
  list-style-type: none;
}

.instructions-list li::marker {
  content: none;
  display: none;
}

.instruction-step {
  display: flex;
  gap: clamp(0.75rem, 1.25vw, 1rem);
  padding: clamp(0.5rem, 1vw, 0.75rem);
  margin: 0 clamp(-0.5rem, -1vw, -0.75rem);
  border-bottom: 1px solid var(--viewer-border, rgba(255, 255, 255, 0.1));
  border-left: clamp(3px, 0.4vw, 5px) solid transparent;
  border-top: none;
  border-right: none;
  border-radius: clamp(0.375rem, 0.75vw, 0.5rem);
  cursor: pointer;
  /* No transitions to prevent flash */
  transition: none;
  background: transparent;
}

.instruction-step.highlighted {
  background: var(--viewer-highlight-bg, rgba(255, 255, 255, 0.15));
  border-left-color: var(--viewer-highlight-accent, rgba(255, 255, 255, 0.8));
}

.instruction-step.highlighted .step-number {
  background: var(--viewer-text, white);
  color: var(--viewer-bg, #0a0a0a);
}

.instruction-step.highlighted .step-text {
  color: var(--viewer-text, white);
  font-weight: 500;
}

.instruction-step:last-child {
  border-bottom: none;
}

.step-number {
  flex-shrink: 0;
  width: clamp(1.5rem, 2.5vw, 2rem);
  height: clamp(1.5rem, 2.5vw, 2rem);
  background: var(--viewer-card-highlighted, rgba(255, 255, 255, 0.1));
  color: var(--viewer-text, white);
  border-radius: 50%;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: clamp(0.75rem, 1.25vw, 1rem);
  font-weight: 500;
}

.step-text {
  flex: 1;
  color: var(--viewer-text, white);
  line-height: 1.5;
}

/* Bold ingredient styling within instructions */
.step-text :deep(strong) {
  font-weight: 600;
  color: var(--viewer-text, white);
}

/* Text size variations - All sizes shifted up 20% */
.text-small .step-text {
  font-size: clamp(1.05rem, 1.8vw, 1.5rem);
}

.text-small .step-number {
  width: clamp(1.5rem, 2.5vw, 2rem);
  height: clamp(1.5rem, 2.5vw, 2rem);
  font-size: clamp(0.75rem, 1.25vw, 1rem);
}

.text-medium .step-text {
  font-size: clamp(1.25rem, 2.15vw, 1.8rem);
}

.text-medium .step-number {
  width: clamp(1.75rem, 3vw, 2.5rem);
  height: clamp(1.75rem, 3vw, 2.5rem);
  font-size: clamp(0.875rem, 1.5vw, 1.25rem);
}

.text-large .step-text {
  font-size: clamp(1.5rem, 2.6vw, 2.15rem);
}

.text-large .step-number {
  width: clamp(2rem, 3.5vw, 3rem);
  height: clamp(2rem, 3.5vw, 3rem);
  font-size: clamp(1rem, 1.75vw, 1.5rem);
}

/* ============================================
   Light Mode Styles
   ============================================ */
.light-mode {
  --viewer-bg: #ffffff;
  --viewer-text: #1a1a1a;
  --viewer-text-secondary: rgba(0, 0, 0, 0.6);
  --viewer-card: rgba(0, 0, 0, 0.05);
  --viewer-card-hover: rgba(0, 0, 0, 0.08);
  --viewer-card-highlighted: rgba(0, 0, 0, 0.1);
  --viewer-border: rgba(0, 0, 0, 0.1);
  --viewer-highlight-bg: rgba(0, 0, 0, 0.08);
  --viewer-highlight-accent: rgba(0, 0, 0, 0.7);
}

.light-mode .recipe-viewer-overlay {
  background: rgba(255, 255, 255, 0.98);
}

.light-mode .instruction-step.highlighted .step-number {
  background: var(--viewer-text, #1a1a1a);
  color: var(--viewer-bg, #ffffff);
}
</style>
