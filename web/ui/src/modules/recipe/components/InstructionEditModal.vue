<template>
  <div class="modal-overlay" @click.self="handleCancel">
    <div class="modal">
      <!-- Header -->
      <div class="modal-header">
        <h2 class="modal-title">{{ isNew ? 'Add Step' : 'Edit Step' }}</h2>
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
        <!-- Step Content Field -->
        <div class="form-group">
          <label for="instruction-content" class="form-label">
            Step Instructions <span class="required">*</span>
          </label>
          <textarea
            id="instruction-content"
            ref="textareaRef"
            class="form-textarea"
            v-model="content"
            placeholder="Describe this step..."
            rows="5"
            required
          ></textarea>
        </div>

        <!-- Position Selector (only for new steps) -->
        <div v-if="isNew && instructionsCount > 0" class="form-group">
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
              v-for="i in instructionsCount" 
              :key="i - 1" 
              :value="i - 1"
            >
              Step {{ i }}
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
 * InstructionEditModal - Modal for editing or adding an instruction step
 * 
 * Provides:
 * - Multi-line text area for step content
 * - Position selector for new steps (top/bottom/after)
 * - Save and cancel buttons
 * 
 * Requirements: 4.2, 4.3, 4.4
 */
import { ref, reactive, computed, onMounted, nextTick } from 'vue'

interface Props {
  /** The instruction being edited (null for new) */
  instruction: string | null
  /** Whether this is a new instruction */
  isNew: boolean
  /** Total count of instructions (for position selector) */
  instructionsCount: number
}

interface Position {
  type: 'top' | 'bottom' | 'after'
  afterIndex?: number
}

const props = defineProps<Props>()

const emit = defineEmits<{
  /** Emitted when save is clicked with valid data */
  save: [instruction: string, position?: Position]
  /** Emitted when cancel is clicked */
  cancel: []
}>()

// Form state
const content = ref(props.instruction ?? '')

// Position state (for new instructions)
const position = reactive<Position>({
  type: 'bottom',
  afterIndex: props.instructionsCount > 0 ? props.instructionsCount - 1 : 0
})

// UI state
const textareaRef = ref<HTMLTextAreaElement | null>(null)

// Computed: form validation
const isValid = computed(() => {
  return content.value.trim().length > 0
})

// Methods
function handleSave() {
  if (!isValid.value) return
  
  const trimmedContent = content.value.trim()
  
  if (props.isNew) {
    emit('save', trimmedContent, { ...position })
  } else {
    emit('save', trimmedContent)
  }
}

function handleCancel() {
  emit('cancel')
}

// Focus textarea on mount and scroll to top
onMounted(() => {
  nextTick(() => {
    if (textareaRef.value) {
      textareaRef.value.focus()
      // Scroll textarea content to top
      textareaRef.value.scrollTop = 0
      // Also set cursor to beginning if editing existing content
      if (!props.isNew && props.instruction) {
        textareaRef.value.setSelectionRange(0, 0)
      }
    }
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
  max-width: 500px;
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
  min-width: 36px;
  min-height: 36px;
  background: rgba(255, 255, 255, 0.05);
  border: none;
  border-radius: 50%;
  color: var(--dark-text-secondary, rgba(255, 255, 255, 0.7));
  cursor: pointer;
  display: flex;
  align-items: center;
  justify-content: center;
  transition: all 0.15s ease;
  padding: 0;
  flex-shrink: 0;
}

.close-btn:hover {
  background: rgba(255, 255, 255, 0.1);
  color: var(--dark-text, white);
}

.close-btn svg {
  width: 18px;
  height: 18px;
  flex-shrink: 0;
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

.form-textarea {
  width: 100%;
  padding: 12px 16px;
  background: rgba(255, 255, 255, 0.05);
  border: 1px solid rgba(255, 255, 255, 0.1);
  border-radius: 10px;
  color: var(--dark-text, white);
  font-size: 1rem;
  font-family: inherit;
  line-height: 1.5;
  resize: vertical;
  min-height: 120px;
  transition: border-color 0.15s ease, background 0.15s ease;
}

.form-textarea::placeholder {
  color: rgba(255, 255, 255, 0.3);
}

.form-textarea:focus {
  outline: none;
  border-color: #3b82f6;
  background: rgba(255, 255, 255, 0.08);
}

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
  cursor: pointer;
  appearance: none;
  background-image: url("data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' fill='none' viewBox='0 0 24 24' stroke='%23ffffff' stroke-width='2'%3E%3Cpath stroke-linecap='round' stroke-linejoin='round' d='M19 9l-7 7-7-7'/%3E%3C/svg%3E");
  background-repeat: no-repeat;
  background-position: right 12px center;
  background-size: 16px;
  padding-right: 40px;
}

.form-select:focus {
  outline: none;
  border-color: #3b82f6;
  background-color: rgba(255, 255, 255, 0.08);
}

.form-select option {
  background: #1a1a1a;
  color: white;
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
