/**
 * useRecipeEditorState - Composable for managing recipe editor state
 * 
 * Provides centralized state management for the recipe editor including:
 * - Loading and storing recipe data
 * - Tracking dirty (modified) fields
 * - Computing unsaved changes status
 * - Managing form data updates
 * 
 * Requirements: 2.6, 8.7
 */

import { ref, computed, readonly } from 'vue'

// Re-define types locally to avoid server import issues
export type SourceType = 'image' | 'text' | 'url'
export type TimingSource = 'explicit' | 'calculated' | 'unavailable' | 'manual'

export interface Ingredient {
  item: string
  amount: string
  unit: string
}

export interface Tag {
  id: number
  name: string
  createdAt: string
  recipeCount?: number
}

export interface Recipe {
  id: number
  title: string
  ingredients: Ingredient[]
  instructions: string[]
  sourceType: SourceType
  originalLanguage: string | null
  prepTimeMinutes: number | null
  cookTimeMinutes: number | null
  totalTimeMinutes: number | null
  timingSource: TimingSource | null
  timingNotes: string | null
  servings: string | null
  equipment: string[]
  notes: string[]
  createdAt: string
  updatedAt: string
  tags?: Tag[]
}

export type EditorScreen = 'info' | 'ingredients' | 'instructions' | 'tags' | 'equipment' | 'notes'

export interface EditorFormData {
  title: string
  prepTimeMinutes: number | null
  cookTimeMinutes: number | null
  totalTimeMinutes: number | null
  timingNotes: string | null
  servings: string | null
  ingredients: Ingredient[]
  instructions: string[]
  equipment: string[]
  notes: string[]
  tags: Tag[]
}

export interface UseRecipeEditorStateOptions {
  recipeId: number
  onSaved?: () => void
  onError?: (error: string) => void
}

export function useRecipeEditorState(options: UseRecipeEditorStateOptions) {
  const { recipeId, onSaved, onError } = options

  // Core state
  const recipe = ref<Recipe | null>(null)
  const originalRecipe = ref<Recipe | null>(null)
  const loading = ref(true)
  const error = ref<string | null>(null)
  const saving = ref(false)
  const activeScreen = ref<EditorScreen>('info')
  
  // Track which fields have been modified
  const dirtyFields = ref<Set<string>>(new Set())

  // Computed: whether there are unsaved changes
  const hasUnsavedChanges = computed(() => dirtyFields.value.size > 0)

  // Form data derived from recipe
  const formData = computed<EditorFormData | null>(() => {
    if (!recipe.value) return null
    return {
      title: recipe.value.title,
      prepTimeMinutes: recipe.value.prepTimeMinutes,
      cookTimeMinutes: recipe.value.cookTimeMinutes,
      totalTimeMinutes: recipe.value.totalTimeMinutes,
      timingNotes: recipe.value.timingNotes,
      servings: recipe.value.servings,
      ingredients: recipe.value.ingredients,
      instructions: recipe.value.instructions,
      equipment: recipe.value.equipment || [],
      notes: recipe.value.notes || [],
      tags: recipe.value.tags || []
    }
  })

  /**
   * Load recipe data from API
   */
  async function loadRecipe(): Promise<void> {
    loading.value = true
    error.value = null
    
    try {
      const response = await $fetch<{ recipe: Recipe }>(`/api/recipe/${recipeId}`)
      recipe.value = { ...response.recipe }
      // Deep clone for comparison
      originalRecipe.value = JSON.parse(JSON.stringify(response.recipe))
      dirtyFields.value = new Set()
    } catch (err: any) {
      console.error('Failed to load recipe:', err)
      error.value = err.message || 'Failed to load recipe'
      if (error.value) {
        onError?.(error.value)
      }
    } finally {
      loading.value = false
    }
  }

  /**
   * Mark a field as dirty (modified)
   */
  function markDirty(field: string): void {
    // Create a new Set to ensure Vue reactivity triggers
    const newSet = new Set(dirtyFields.value)
    newSet.add(field)
    dirtyFields.value = newSet
  }

  /**
   * Mark a field as clean (unmodified)
   */
  function markClean(field: string): void {
    // Create a new Set to ensure Vue reactivity triggers
    const newSet = new Set(dirtyFields.value)
    newSet.delete(field)
    dirtyFields.value = newSet
  }

  /**
   * Clear all dirty flags
   */
  function clearDirty(): void {
    dirtyFields.value = new Set()
  }

  /**
   * Check if a specific field is dirty
   */
  function isDirty(field: string): boolean {
    return dirtyFields.value.has(field)
  }

  /**
   * Update a field value and mark it as dirty
   */
  function updateField<K extends keyof EditorFormData>(
    field: K, 
    value: EditorFormData[K]
  ): void {
    if (!recipe.value) return
    
    // Update the recipe value
    ;(recipe.value as any)[field] = value
    
    // Check if value differs from original
    const originalValue = originalRecipe.value ? (originalRecipe.value as any)[field] : undefined
    const hasChanged = JSON.stringify(value) !== JSON.stringify(originalValue)
    
    if (hasChanged) {
      markDirty(field)
    } else {
      markClean(field)
    }
  }

  /**
   * Update multiple fields at once
   */
  function updateFields(updates: Partial<EditorFormData>): void {
    for (const [field, value] of Object.entries(updates)) {
      updateField(field as keyof EditorFormData, value as any)
    }
  }

  /**
   * Reset a field to its original value
   */
  function resetField(field: keyof EditorFormData): void {
    if (!recipe.value || !originalRecipe.value) return
    
    const originalValue = (originalRecipe.value as any)[field]
    ;(recipe.value as any)[field] = JSON.parse(JSON.stringify(originalValue))
    markClean(field)
  }

  /**
   * Reset all fields to original values
   */
  function resetAll(): void {
    if (!originalRecipe.value) return
    recipe.value = JSON.parse(JSON.stringify(originalRecipe.value))
    clearDirty()
  }

  /**
   * Validate the form data
   * Returns null if valid, or an error message if invalid
   */
  function validate(): string | null {
    if (!recipe.value) return 'No recipe loaded'
    
    // Title is required
    if (!recipe.value.title?.trim()) {
      return 'Recipe title is required'
    }
    
    return null
  }

  /**
   * Build the update payload containing only dirty fields
   * Excludes 'tags' as they are saved via a separate API
   */
  function buildUpdatePayload(): Record<string, any> {
    if (!recipe.value) return {}
    
    const payload: Record<string, any> = {}
    
    for (const field of dirtyFields.value) {
      // Skip tags - they are saved separately
      if (field === 'tags') continue
      
      if (field in recipe.value) {
        payload[field] = (recipe.value as any)[field]
      }
    }
    
    return payload
  }

  /**
   * Save changes to the API
   * Handles recipe data and tags separately
   */
  async function save(): Promise<boolean> {
    if (!recipe.value || saving.value) return false
    
    // Validate first
    const validationError = validate()
    if (validationError) {
      error.value = validationError
      onError?.(validationError)
      return false
    }
    
    // Skip if no changes
    if (!hasUnsavedChanges.value) {
      return true
    }
    
    saving.value = true
    error.value = null
    
    try {
      const payload = buildUpdatePayload()
      const tagsChanged = dirtyFields.value.has('tags')
      
      // Save recipe data if there are non-tag changes
      if (Object.keys(payload).length > 0) {
        await $fetch(`/api/recipe/${recipeId}`, {
          method: 'PUT',
          body: payload
        })
      }
      
      // Save tags separately if they changed
      if (tagsChanged && recipe.value.tags) {
        const tagIds = recipe.value.tags.map(t => t.id)
        await $fetch(`/api/recipe/${recipeId}/tags`, {
          method: 'PUT',
          body: { tagIds }
        })
      }
      
      // Update original to match current (changes are now saved)
      originalRecipe.value = JSON.parse(JSON.stringify(recipe.value))
      clearDirty()
      
      onSaved?.()
      return true
    } catch (err: any) {
      console.error('Failed to save recipe:', err)
      error.value = err.message || 'Failed to save recipe'
      if (error.value) {
        onError?.(error.value)
      }
      return false
    } finally {
      saving.value = false
    }
  }

  /**
   * Set the active editor screen
   */
  function setActiveScreen(screen: EditorScreen): void {
    activeScreen.value = screen
  }

  return {
    // State (readonly where appropriate)
    recipe: readonly(recipe),
    originalRecipe: readonly(originalRecipe),
    loading: readonly(loading),
    error: readonly(error),
    saving: readonly(saving),
    activeScreen: readonly(activeScreen),
    dirtyFields: readonly(dirtyFields),
    hasUnsavedChanges,
    formData,
    
    // Methods
    loadRecipe,
    markDirty,
    markClean,
    clearDirty,
    isDirty,
    updateField,
    updateFields,
    resetField,
    resetAll,
    validate,
    buildUpdatePayload,
    save,
    setActiveScreen,
    
    // Direct refs for components that need to mutate
    _recipe: recipe,
    _error: error,
    _activeScreen: activeScreen
  }
}

export type RecipeEditorState = ReturnType<typeof useRecipeEditorState>
