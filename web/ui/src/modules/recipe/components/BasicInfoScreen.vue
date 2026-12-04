<template>
  <div class="basic-info-screen">
    <!-- Title Field (Required) -->
    <div class="form-group">
      <label for="recipe-title" class="form-label">
        Title <span class="required">*</span>
      </label>
      <input
        id="recipe-title"
        type="text"
        class="form-input"
        :value="title"
        @input="handleTitleChange"
        placeholder="Recipe title"
        required
      />
    </div>

    <!-- Timing Section -->
    <div class="form-section">
      <h3 class="section-title">Timing</h3>
      
      <div class="timing-grid">
        <!-- Prep Time -->
        <div class="form-group">
          <label for="prep-time" class="form-label">Prep Time</label>
          <div class="time-input-wrapper">
            <input
              id="prep-time"
              type="number"
              class="form-input time-input"
              :value="prepTimeMinutes ?? ''"
              @input="handlePrepTimeChange"
              placeholder="0"
              min="0"
            />
            <span class="time-unit">min</span>
          </div>
        </div>

        <!-- Cook Time -->
        <div class="form-group">
          <label for="cook-time" class="form-label">Cook Time</label>
          <div class="time-input-wrapper">
            <input
              id="cook-time"
              type="number"
              class="form-input time-input"
              :value="cookTimeMinutes ?? ''"
              @input="handleCookTimeChange"
              placeholder="0"
              min="0"
            />
            <span class="time-unit">min</span>
          </div>
        </div>
      </div>

      <!-- Total Time with Suggestion -->
      <div class="form-group total-time-group">
        <label for="total-time" class="form-label">Total Time</label>
        <div class="total-time-wrapper">
          <div class="time-input-wrapper">
            <input
              id="total-time"
              type="number"
              class="form-input time-input"
              :value="totalTimeMinutes ?? ''"
              @input="handleTotalTimeChange"
              placeholder="0"
              min="0"
            />
            <span class="time-unit">min</span>
          </div>
          
          <!-- Suggestion Banner -->
          <div 
            v-if="showSuggestion" 
            class="suggestion-banner"
          >
            <span class="suggestion-text">
              Suggested: {{ suggestedTotalTime }} min
            </span>
            <button 
              type="button"
              class="suggestion-btn"
              @click="acceptSuggestion"
            >
              Use
            </button>
          </div>
        </div>
      </div>
    </div>

    <!-- Servings Field -->
    <div class="form-group">
      <label for="servings" class="form-label">Servings</label>
      <input
        id="servings"
        type="text"
        class="form-input"
        :value="servings ?? ''"
        @input="handleServingsChange"
        placeholder="e.g., 4 servings, Makes 12 cookies"
      />
    </div>

    <!-- Timing Notes Field -->
    <div class="form-group">
      <label for="timing-notes" class="form-label">Timing Notes</label>
      <input
        id="timing-notes"
        type="text"
        class="form-input"
        :value="timingNotes ?? ''"
        @input="handleTimingNotesChange"
        placeholder="e.g., Plus cooling time, Marinate overnight"
      />
    </div>
  </div>
</template>

<script setup lang="ts">
/**
 * BasicInfoScreen - Edit screen for recipe basic information
 * 
 * Displays form fields for:
 * - Title (required)
 * - Prep time, Cook time, Total time (with auto-suggestion)
 * - Servings
 * - Timing notes
 * 
 * Requirements: 2.1, 2.2, 2.3, 2.4, 2.5, 2.6
 */
import { computed } from 'vue'
import type { RecipeEditorState } from '~/composables/useRecipeEditorState'

interface Props {
  /** The editor state from useRecipeEditorState */
  editorState: RecipeEditorState
}

const props = defineProps<Props>()

// Extract values from editor state for template use
const title = computed(() => props.editorState.recipe.value?.title ?? '')
const prepTimeMinutes = computed(() => props.editorState.recipe.value?.prepTimeMinutes)
const cookTimeMinutes = computed(() => props.editorState.recipe.value?.cookTimeMinutes)
const totalTimeMinutes = computed(() => props.editorState.recipe.value?.totalTimeMinutes)
const servings = computed(() => props.editorState.recipe.value?.servings)
const timingNotes = computed(() => props.editorState.recipe.value?.timingNotes)

/**
 * Calculate suggested total time from prep + cook
 * Requirements: 2.3
 */
const suggestedTotalTime = computed(() => {
  const prep = prepTimeMinutes.value
  const cook = cookTimeMinutes.value
  
  if (prep != null && prep > 0 && cook != null && cook > 0) {
    return prep + cook
  }
  return null
})

/**
 * Show suggestion when:
 * - Both prep and cook times are positive
 * - Total time is empty (null or 0)
 * Requirements: 2.3
 */
const showSuggestion = computed(() => {
  const suggested = suggestedTotalTime.value
  const total = totalTimeMinutes.value
  
  return suggested !== null && (total === null || total === 0)
})

// Event handlers that update state and mark fields dirty
function handleTitleChange(event: Event) {
  const value = (event.target as HTMLInputElement).value
  props.editorState.updateField('title', value)
}

function handlePrepTimeChange(event: Event) {
  const value = (event.target as HTMLInputElement).value
  const numValue = value === '' ? null : parseInt(value, 10)
  props.editorState.updateField('prepTimeMinutes', isNaN(numValue as number) ? null : numValue)
}

function handleCookTimeChange(event: Event) {
  const value = (event.target as HTMLInputElement).value
  const numValue = value === '' ? null : parseInt(value, 10)
  props.editorState.updateField('cookTimeMinutes', isNaN(numValue as number) ? null : numValue)
}

function handleTotalTimeChange(event: Event) {
  const value = (event.target as HTMLInputElement).value
  const numValue = value === '' ? null : parseInt(value, 10)
  props.editorState.updateField('totalTimeMinutes', isNaN(numValue as number) ? null : numValue)
}

function handleServingsChange(event: Event) {
  const value = (event.target as HTMLInputElement).value
  props.editorState.updateField('servings', value || null)
}

function handleTimingNotesChange(event: Event) {
  const value = (event.target as HTMLInputElement).value
  props.editorState.updateField('timingNotes', value || null)
}

/**
 * Accept the suggested total time
 * Requirements: 2.3
 */
function acceptSuggestion() {
  if (suggestedTotalTime.value !== null) {
    props.editorState.updateField('totalTimeMinutes', suggestedTotalTime.value)
  }
}
</script>

<style scoped>
.basic-info-screen {
  padding: 16px;
  display: flex;
  flex-direction: column;
  gap: 20px;
}

/* Form Section */
.form-section {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.section-title {
  font-size: 0.875rem;
  font-weight: 600;
  color: var(--dark-text-secondary, rgba(255, 255, 255, 0.7));
  text-transform: uppercase;
  letter-spacing: 0.05em;
  margin: 0;
}

/* Form Group */
.form-group {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.form-label {
  font-size: 0.875rem;
  font-weight: 500;
  color: var(--dark-text-secondary, rgba(255, 255, 255, 0.7));
}

.required {
  color: var(--dark-error, #ff3b30);
}

/* Form Input */
.form-input {
  width: 100%;
  padding: 12px 16px;
  background: rgba(255, 255, 255, 0.05);
  border: 1px solid rgba(255, 255, 255, 0.1);
  border-radius: 12px;
  color: var(--dark-text, white);
  font-size: 1rem;
  transition: border-color 0.15s ease, background 0.15s ease;
  /* Ensure minimum touch target height */
  min-height: 48px;
}

.form-input::placeholder {
  color: rgba(255, 255, 255, 0.3);
}

.form-input:focus {
  outline: none;
  border-color: #3b82f6;
  background: rgba(255, 255, 255, 0.08);
}

/* Timing Grid */
.timing-grid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 12px;
}

/* Time Input Wrapper */
.time-input-wrapper {
  display: flex;
  align-items: center;
  gap: 8px;
}

.time-input {
  flex: 1;
  /* Remove spinner buttons on number inputs */
  -moz-appearance: textfield;
}

.time-input::-webkit-outer-spin-button,
.time-input::-webkit-inner-spin-button {
  -webkit-appearance: none;
  margin: 0;
}

.time-unit {
  font-size: 0.875rem;
  color: var(--dark-text-secondary, rgba(255, 255, 255, 0.5));
  min-width: 28px;
}

/* Total Time Group */
.total-time-group {
  margin-top: 4px;
}

.total-time-wrapper {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

/* Suggestion Banner */
.suggestion-banner {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 10px 14px;
  background: rgba(59, 130, 246, 0.1);
  border: 1px solid rgba(59, 130, 246, 0.3);
  border-radius: 10px;
}

.suggestion-text {
  font-size: 0.875rem;
  color: #60a5fa;
}

.suggestion-btn {
  padding: 6px 14px;
  background: #3b82f6;
  border: none;
  border-radius: 6px;
  color: white;
  font-size: 0.8125rem;
  font-weight: 500;
  cursor: pointer;
  transition: background 0.15s ease;
  min-height: 32px;
}

.suggestion-btn:hover {
  background: #2563eb;
}

.suggestion-btn:active {
  transform: scale(0.98);
}

/* Responsive adjustments */
@media (max-width: 360px) {
  .timing-grid {
    grid-template-columns: 1fr;
  }
}
</style>
