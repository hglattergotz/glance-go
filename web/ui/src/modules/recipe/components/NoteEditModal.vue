<template>
  <div class="modal-overlay" @click.self="handleCancel">
    <div class="modal">
      <!-- Header -->
      <div class="modal-header">
        <h2 class="modal-title">{{ isNew ? 'Add Note' : 'Edit Note' }}</h2>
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
        <!-- Note Content Field -->
        <div class="form-group">
          <label for="note-content" class="form-label">
            Note <span class="required">*</span>
          </label>
          <textarea
            id="note-content"
            ref="textareaRef"
            class="form-textarea"
            v-model="content"
            placeholder="e.g., Can substitute honey for maple syrup"
            required
            rows="4"
          ></textarea>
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
 * NoteEditModal - Modal for editing or adding a recipe note
 * 
 * Provides:
 * - Multi-line text area for note content
 * - Save and cancel buttons
 * 
 * Requirements: 7.2, 7.3
 */
import { ref, computed, onMounted, nextTick } from 'vue'

interface Props {
  /** The note being edited (null for new) */
  note: string | null
  /** Whether this is a new note */
  isNew: boolean
}

const props = defineProps<Props>()

const emit = defineEmits<{
  /** Emitted when save is clicked with valid data */
  save: [note: string]
  /** Emitted when cancel is clicked */
  cancel: []
}>()

// Form state
const content = ref(props.note ?? '')

// UI state
const textareaRef = ref<HTMLTextAreaElement | null>(null)

// Computed: form validation
const isValid = computed(() => {
  return content.value.trim().length > 0
})

// Methods
function handleSave() {
  if (!isValid.value) return
  emit('save', content.value.trim())
}

function handleCancel() {
  emit('cancel')
}

// Focus textarea on mount
onMounted(() => {
  nextTick(() => {
    textareaRef.value?.focus()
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
  min-height: 100px;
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
