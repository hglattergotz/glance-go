<template>
  <div class="modal-overlay" @click.self="handleCancel">
    <div class="modal">
      <!-- Header -->
      <div class="modal-header">
        <h2 class="modal-title">{{ isNew ? 'Add Ingredient' : 'Edit Ingredient' }}</h2>
        <button 
          type="button" 
          class="close-btn"
          @click="handleCancel"
          aria-label="Close"
        >
          <svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="currentColor">
            <path fill-rule="evenodd" d="M5.47 5.47a.75.75 0 011.06 0L12 10.94l5.47-5.47a.75.75 0 111.06 1.06L13.06 12l5.47 5.47a.75.75 0 11-1.06 1.06L12 13.06l-5.47 5.47a.75.75 0 01-1.06-1.06L10.94 12 5.47 6.53a.75.75 0 010-1.06z" clip-rule="evenodd" />
          </svg>
        </button>
      </div>

      <!-- Form -->
      <form @submit.prevent="handleSave" class="modal-form">
        <!-- Amount Field -->
        <div class="form-group">
          <label for="ingredient-amount" class="form-label">Amount</label>
          <input
            id="ingredient-amount"
            ref="amountInputRef"
            type="text"
            class="form-input"
            v-model="form.amount"
            placeholder="e.g., 2, 1/2, 1-2"
            inputmode="text"
          />
        </div>

        <!-- Unit Field with Suggestions -->
        <div class="form-group">
          <label for="ingredient-unit" class="form-label">Unit</label>
          <input
            id="ingredient-unit"
            type="text"
            class="form-input"
            v-model="form.unit"
            placeholder="e.g., cups, tbsp, oz"
            @focus="showUnitSuggestions = true"
            @blur="handleUnitBlur"
          />
          
          <!-- Unit Suggestions -->
          <div v-if="showUnitSuggestions && filteredUnits.length > 0" class="suggestions">
            <button
              v-for="unit in filteredUnits"
              :key="unit"
              type="button"
              class="suggestion-btn"
              @mousedown.prevent="selectUnit(unit)"
            >
              {{ unit }}
            </button>
          </div>
        </div>

        <!-- Item Name Field -->
        <div class="form-group">
          <label for="ingredient-item" class="form-label">
            Item <span class="required">*</span>
          </label>
          <input
            id="ingredient-item"
            type="text"
            class="form-input"
            v-model="form.item"
            placeholder="e.g., all-purpose flour, butter"
            required
          />
        </div>

        <!-- Position Selector (only for new ingredients) -->
        <div v-if="isNew && ingredientsCount > 0" class="form-group">
          <label class="form-label">Position</label>
          <div class="position-options">
            <label class="position-option">
              <input
                type="radio"
                v-model="position.type"
                value="top"
                name="position"
              />
              <span class="position-label">Top</span>
            </label>
            <label class="position-option">
              <input
                type="radio"
                v-model="position.type"
                value="bottom"
                name="position"
              />
              <span class="position-label">Bottom</span>
            </label>
            <label class="position-option">
              <input
                type="radio"
                v-model="position.type"
                value="after"
                name="position"
              />
              <span class="position-label">After:</span>
            </label>
          </div>
          
          <!-- After Position Selector -->
          <select
            v-if="position.type === 'after'"
            v-model="position.afterIndex"
            class="form-select"
          >
            <option 
              v-for="i in ingredientsCount" 
              :key="i - 1" 
              :value="i - 1"
            >
              Ingredient {{ i }}
            </option>
          </select>
        </div>

        <!-- Actions -->
        <div class="modal-actions">
          <button 
            type="button" 
            class="action-btn cancel-btn"
            @click="handleCancel"
          >
            Cancel
          </button>
          <button 
            type="submit" 
            class="action-btn save-btn"
            :disabled="!isValid"
          >
            {{ isNew ? 'Add' : 'Save' }}
          </button>
        </div>
      </form>
    </div>
  </div>
</template>

<script setup lang="ts">
/**
 * IngredientEditModal - Modal for editing or adding an ingredient
 * 
 * Provides:
 * - Amount text input
 * - Unit text input with common unit suggestions
 * - Item name text input (required)
 * - Position selector for new items (top/bottom/after)
 * - Save and cancel buttons
 * 
 * Requirements: 3.2, 3.3, 3.4
 */
import { ref, reactive, computed, onMounted, nextTick } from 'vue'
import type { Ingredient } from '~/composables/useRecipeEditorState'

interface Props {
  /** The ingredient being edited (null for new) */
  ingredient: Ingredient | null
  /** Whether this is a new ingredient */
  isNew: boolean
  /** Total count of ingredients (for position selector) */
  ingredientsCount: number
}

interface Position {
  type: 'top' | 'bottom' | 'after'
  afterIndex?: number
}

const props = defineProps<Props>()

const emit = defineEmits<{
  /** Emitted when save is clicked with valid data */
  save: [ingredient: Ingredient, position?: Position]
  /** Emitted when cancel is clicked */
  cancel: []
}>()

// Common cooking units for suggestions
const commonUnits = [
  'cups', 'cup',
  'tbsp', 'tablespoons', 'tablespoon',
  'tsp', 'teaspoons', 'teaspoon',
  'oz', 'ounces', 'ounce',
  'lb', 'lbs', 'pounds', 'pound',
  'g', 'grams', 'gram',
  'kg', 'kilograms', 'kilogram',
  'ml', 'milliliters', 'milliliter',
  'l', 'liters', 'liter',
  'pinch', 'dash',
  'cloves', 'clove',
  'slices', 'slice',
  'pieces', 'piece',
  'cans', 'can',
  'packages', 'package', 'pkg',
  'bunches', 'bunch',
  'sprigs', 'sprig',
  'stalks', 'stalk',
  'heads', 'head',
  'large', 'medium', 'small'
]

// Form state
const form = reactive({
  amount: props.ingredient?.amount ?? '',
  unit: props.ingredient?.unit ?? '',
  item: props.ingredient?.item ?? ''
})

// Position state (for new ingredients)
const position = reactive<Position>({
  type: 'bottom',
  afterIndex: props.ingredientsCount > 0 ? props.ingredientsCount - 1 : 0
})

// UI state
const showUnitSuggestions = ref(false)
const amountInputRef = ref<HTMLInputElement | null>(null)

// Computed: filtered unit suggestions based on input
const filteredUnits = computed(() => {
  const input = form.unit.toLowerCase().trim()
  if (!input) {
    // Show common units when empty
    return ['cups', 'tbsp', 'tsp', 'oz', 'lb', 'g', 'ml', 'pinch']
  }
  return commonUnits.filter(unit => 
    unit.toLowerCase().startsWith(input)
  ).slice(0, 8)
})

// Computed: form validation
const isValid = computed(() => {
  return form.item.trim().length > 0
})

// Methods
function selectUnit(unit: string) {
  form.unit = unit
  showUnitSuggestions.value = false
}

function handleUnitBlur() {
  // Delay hiding to allow click on suggestion
  setTimeout(() => {
    showUnitSuggestions.value = false
  }, 150)
}

function handleSave() {
  if (!isValid.value) return
  
  const ingredient: Ingredient = {
    amount: form.amount.trim(),
    unit: form.unit.trim(),
    item: form.item.trim()
  }
  
  if (props.isNew) {
    emit('save', ingredient, { ...position })
  } else {
    emit('save', ingredient)
  }
}

function handleCancel() {
  emit('cancel')
}

// Focus amount input on mount
onMounted(() => {
  nextTick(() => {
    amountInputRef.value?.focus()
  })
})
</script>

<style scoped>
.modal-overlay {
  position: fixed;
  inset: 0;
  background: rgba(0, 0, 0, 0.85);
  display: flex;
  align-items: center;
  justify-content: center;
  z-index: 130;
  padding: 16px;
}

.modal {
  background: #1a1a1a;
  border: 1px solid var(--dark-border, #374151);
  border-radius: 16px;
  width: 100%;
  max-width: 400px;
  max-height: 90vh;
  overflow-y: auto;
  box-shadow: 0 25px 50px -12px rgba(0, 0, 0, 0.5);
}

/* Header */
.modal-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 16px 20px;
  border-bottom: 1px solid var(--dark-border, #374151);
}

.modal-title {
  font-size: 1.125rem;
  font-weight: 600;
  color: var(--dark-text, white);
  margin: 0;
}

.close-btn {
  width: 36px;
  height: 36px;
  background: rgba(255, 255, 255, 0.05);
  border: none;
  border-radius: 50%;
  color: var(--dark-text-secondary, rgba(255, 255, 255, 0.7));
  cursor: pointer;
  display: flex;
  align-items: center;
  justify-content: center;
  transition: all 0.15s ease;
}

.close-btn:hover {
  background: rgba(255, 255, 255, 0.1);
  color: var(--dark-text, white);
}

.close-btn svg {
  width: 18px;
  height: 18px;
}

/* Form */
.modal-form {
  padding: 20px;
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.form-group {
  display: flex;
  flex-direction: column;
  gap: 8px;
  position: relative;
}

.form-label {
  font-size: 0.875rem;
  font-weight: 500;
  color: var(--dark-text-secondary, rgba(255, 255, 255, 0.7));
}

.required {
  color: #ef4444;
}

.form-input,
.form-select {
  width: 100%;
  padding: 12px 16px;
  background: rgba(255, 255, 255, 0.05);
  border: 1px solid rgba(255, 255, 255, 0.1);
  border-radius: 10px;
  color: var(--dark-text, white);
  font-size: 1rem;
  transition: border-color 0.15s ease, background 0.15s ease;
  min-height: 48px;
}

.form-input::placeholder {
  color: rgba(255, 255, 255, 0.3);
}

.form-input:focus,
.form-select:focus {
  outline: none;
  border-color: #3b82f6;
  background: rgba(255, 255, 255, 0.08);
}

.form-select {
  cursor: pointer;
  appearance: none;
  background-image: url("data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' fill='none' viewBox='0 0 24 24' stroke='%23ffffff' stroke-width='2'%3E%3Cpath stroke-linecap='round' stroke-linejoin='round' d='M19 9l-7 7-7-7'/%3E%3C/svg%3E");
  background-repeat: no-repeat;
  background-position: right 12px center;
  background-size: 16px;
  padding-right: 40px;
}

.form-select option {
  background: #1a1a1a;
  color: white;
}

/* Unit Suggestions */
.suggestions {
  position: absolute;
  top: 100%;
  left: 0;
  right: 0;
  background: #252525;
  border: 1px solid var(--dark-border, #374151);
  border-radius: 8px;
  margin-top: 4px;
  padding: 8px;
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
  z-index: 10;
  box-shadow: 0 10px 25px rgba(0, 0, 0, 0.3);
}

.suggestion-btn {
  padding: 6px 12px;
  background: rgba(255, 255, 255, 0.08);
  border: 1px solid rgba(255, 255, 255, 0.1);
  border-radius: 6px;
  color: var(--dark-text, white);
  font-size: 0.8125rem;
  cursor: pointer;
  transition: all 0.15s ease;
}

.suggestion-btn:hover {
  background: rgba(59, 130, 246, 0.2);
  border-color: rgba(59, 130, 246, 0.4);
}

/* Position Options */
.position-options {
  display: flex;
  gap: 16px;
  flex-wrap: wrap;
}

.position-option {
  display: flex;
  align-items: center;
  gap: 8px;
  cursor: pointer;
}

.position-option input[type="radio"] {
  width: 18px;
  height: 18px;
  accent-color: #3b82f6;
  cursor: pointer;
}

.position-label {
  font-size: 0.9375rem;
  color: var(--dark-text, white);
}

/* Actions */
.modal-actions {
  display: flex;
  gap: 12px;
  margin-top: 8px;
}

.action-btn {
  flex: 1;
  padding: 12px 16px;
  border: none;
  border-radius: 10px;
  font-size: 0.9375rem;
  font-weight: 500;
  cursor: pointer;
  transition: all 0.15s ease;
  min-height: 48px;
}

.cancel-btn {
  background: rgba(255, 255, 255, 0.08);
  color: var(--dark-text-secondary, rgba(255, 255, 255, 0.7));
}

.cancel-btn:hover {
  background: rgba(255, 255, 255, 0.12);
  color: var(--dark-text, white);
}

.save-btn {
  background: #3b82f6;
  color: white;
}

.save-btn:hover:not(:disabled) {
  background: #2563eb;
}

.save-btn:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}
</style>
