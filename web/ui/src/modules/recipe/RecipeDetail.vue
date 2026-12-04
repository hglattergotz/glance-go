<template>
  <div :class="['h-full w-full', { 'light-mode': isLightMode }]">
    <div class="content-boundary recipe-detail-container">
      <!-- Left Column (30%) - Navigation -->
      <div class="recipe-left-column">
        <!-- Header with title and mode toggle -->
        <div class="header-controls">
          <h1 class="header-title">Recipes</h1>
          <button 
            class="mode-toggle"
            @click="toggleLightMode"
            :title="isLightMode ? 'Switch to dark mode' : 'Switch to light mode'"
          >
            <svg v-if="isLightMode" xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="currentColor">
              <!-- Moon icon for switching to dark -->
              <path fill-rule="evenodd" d="M9.528 1.718a.75.75 0 01.162.819A8.97 8.97 0 009 6a9 9 0 009 9 8.97 8.97 0 003.463-.69.75.75 0 01.981.98 10.503 10.503 0 01-9.694 6.46c-5.799 0-10.5-4.701-10.5-10.5 0-4.368 2.667-8.112 6.46-9.694a.75.75 0 01.818.162z" clip-rule="evenodd" />
            </svg>
            <svg v-else xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="currentColor">
              <!-- Sun icon for switching to light -->
              <path d="M12 2.25a.75.75 0 01.75.75v2.25a.75.75 0 01-1.5 0V3a.75.75 0 01.75-.75zM7.5 12a4.5 4.5 0 119 0 4.5 4.5 0 01-9 0zM18.894 6.166a.75.75 0 00-1.06-1.06l-1.591 1.59a.75.75 0 101.06 1.061l1.591-1.59zM21.75 12a.75.75 0 01-.75.75h-2.25a.75.75 0 010-1.5H21a.75.75 0 01.75.75zM17.834 18.894a.75.75 0 001.06-1.06l-1.59-1.591a.75.75 0 10-1.061 1.06l1.59 1.591zM12 18a.75.75 0 01.75.75V21a.75.75 0 01-1.5 0v-2.25A.75.75 0 0112 18zM7.758 17.303a.75.75 0 00-1.061-1.06l-1.591 1.59a.75.75 0 001.06 1.061l1.591-1.59zM6 12a.75.75 0 01-.75.75H3a.75.75 0 010-1.5h2.25A.75.75 0 016 12zM6.697 7.757a.75.75 0 001.06-1.06l-1.59-1.591a.75.75 0 00-1.061 1.06l1.59 1.591z" />
            </svg>
          </button>
        </div>

        <!-- Navigation area (alphabet + tags) -->
        <div class="recipe-nav-area">
          <!-- Alphabet strip (far left) -->
          <div class="alphabet-section">
            <AlphabetNav 
              :available-letters="availableLetters"
              :selected-letter="selectedLetter"
              @select="handleLetterSelect"
            />
          </div>

          <!-- Filters section (right of alphabet) -->
          <div class="filters-section">
            <!-- Time filter -->
            <div class="time-filter-section">
              <div class="filter-label">Time</div>
              <div class="time-filter-options">
                <button
                  v-for="option in timeFilterOptions"
                  :key="option.value"
                  :class="['time-filter-btn', { active: selectedTimeFilter === option.value }]"
                  @click="handleTimeFilterSelect(option.value)"
                >
                  {{ option.label }}
                </button>
              </div>
            </div>
            
            <!-- Tags section -->
            <div class="tags-section">
              <TagCloud 
                :tags="allTags"
                :selected-tag-ids="selectedTagIds"
                @toggle="handleTagToggle"
              />
            </div>
          </div>
        </div>

      </div>

      <!-- Right Column (75%) - Results -->
      <div class="recipe-right-column">
        <!-- Filter summary (only when filters active) -->
        <FilterSummary
          :selected-letter="selectedLetter"
          :selected-tags="selectedTagObjects"
          :recipe-count="filteredRecipes.length"
          @clear-letter="handleClearLetter"
          @clear-tag="handleClearTag"
          @clear-all-tags="handleClearTags"
        />

        <!-- Recipe list -->
        <div class="recipe-list-section">
          <RecipeList 
            :recipes="filteredRecipes"
            :loading="loading"
            @select="handleRecipeSelect"
          />
        </div>
      </div>
    </div>
    
    <!-- Recipe viewer overlay - teleported to body to avoid transform issues -->
    <Teleport to="body">
      <RecipeViewer 
        v-if="selectedRecipe"
        :recipe="selectedRecipe"
        :is-light-mode="isLightMode"
        @close="handleCloseRecipe"
        @update:is-light-mode="isLightMode = $event"
      />
    </Teleport>
  </div>
</template>

<script setup>
import { ref, computed, watch, onMounted } from 'vue'
import AlphabetNav from './components/AlphabetNav.vue'
import TagCloud from './components/TagCloud.vue'
import FilterSummary from './components/FilterSummary.vue'
import RecipeList from './components/RecipeList.vue'
import RecipeViewer from './components/RecipeViewer.vue'
import { useSwipeNavigation } from '~/composables/useSwipeNavigation'
import { useRecipeListener } from '~/composables/useRecipeUpdates'

// Get access to inactivity timer control
const { resetInactivityTimer, pauseInactivityTimer } = useSwipeNavigation()

// Listen for updates from management console
useRecipeListener((message) => {
  console.log('Recipe update received, reloading data:', message.type)
  loadAllData()
})

const props = defineProps({
  config: {
    type: Object,
    default: () => ({})
  },
  isActive: {
    type: Boolean,
    default: false
  }
})

// Time filter options (single-select)
const timeFilterOptions = [
  { value: null, label: 'All' },
  { value: 15, label: '15m' },
  { value: 30, label: '30m' },
  { value: 45, label: '45m' },
  { value: 60, label: '1hr' },
  { value: 120, label: '2hr+', isMinFilter: true }  // This one uses minTime instead of maxTime
]

// State
const loading = ref(true)
const recipes = ref([])
const allTags = ref([])
const availableLetters = ref([])
const selectedLetter = ref(null)
const selectedTagIds = ref([])
const selectedTimeFilter = ref(null)  // Time filter (single-select)
const selectedRecipe = ref(null)
const totalRecipeCount = ref(0)
const isLightMode = ref(props.config?.lightMode ?? false)

// Computed
const filteredRecipes = computed(() => recipes.value)

// Get full tag objects for selected tags (for FilterSummary)
const selectedTagObjects = computed(() => {
  return allTags.value.filter(tag => selectedTagIds.value.includes(tag.id))
})

// API calls
async function loadRecipes() {
  try {
    loading.value = true
    
    // Build query params
    const params = new URLSearchParams()
    if (selectedLetter.value) {
      params.set('letter', selectedLetter.value)
    }
    if (selectedTagIds.value.length > 0) {
      params.set('tags', selectedTagIds.value.join(','))
    }
    
    // Add time filter params
    if (selectedTimeFilter.value !== null) {
      // Find the option to check if it's a min or max filter
      const option = timeFilterOptions.find(o => o.value === selectedTimeFilter.value)
      if (option?.isMinFilter) {
        params.set('minTime', String(selectedTimeFilter.value))
      } else {
        params.set('maxTime', String(selectedTimeFilter.value))
      }
    }
    
    const url = `/api/recipe${params.toString() ? '?' + params.toString() : ''}`
    const response = await $fetch(url)
    
    recipes.value = response.recipes || []
    availableLetters.value = response.availableLetters || []
    
    // If no filters, this is the total count
    if (!selectedLetter.value && selectedTagIds.value.length === 0 && selectedTimeFilter.value === null) {
      totalRecipeCount.value = recipes.value.length
    }
  } catch (error) {
    console.error('Failed to load recipes:', error)
  } finally {
    loading.value = false
  }
}

async function loadTags() {
  try {
    const response = await $fetch('/api/recipe/tags')
    allTags.value = response.tags || []
  } catch (error) {
    console.error('Failed to load tags:', error)
  }
}

async function loadTotalCount() {
  try {
    // Load all recipes to get total count
    const response = await $fetch('/api/recipe')
    totalRecipeCount.value = response.recipes?.length || 0
  } catch (error) {
    console.error('Failed to load total count:', error)
  }
}

async function loadAllData() {
  await Promise.all([loadRecipes(), loadTags()])
  // Also get total count if filters are active
  if (selectedLetter.value || selectedTagIds.value.length > 0) {
    await loadTotalCount()
  }
}

// Watch for when the component becomes active (visible via swipe)
watch(() => props.isActive, (newValue, oldValue) => {
  if (newValue && !oldValue) {
    // Component just became active - reload data
    console.log('RecipeDetail became active, reloading data')
    loadAllData()
  }
})

// Watch for config changes (e.g., if lightMode is updated from elsewhere)
watch(() => props.config?.lightMode, (newValue) => {
  if (newValue !== undefined) {
    isLightMode.value = newValue
  }
})

// Toggle light mode and save to config
async function toggleLightMode() {
  isLightMode.value = !isLightMode.value
  try {
    await $fetch('/api/config/recipe', {
      method: 'POST',
      body: { lightMode: isLightMode.value }
    })
  } catch (error) {
    console.error('Failed to save light mode setting:', error)
  }
}

// Event handlers - Selection (left side)
function handleLetterSelect(letter) {
  selectedLetter.value = letter
  loadRecipes()
}

function handleTagToggle(tagId) {
  const index = selectedTagIds.value.indexOf(tagId)
  if (index === -1) {
    selectedTagIds.value.push(tagId)
  } else {
    selectedTagIds.value.splice(index, 1)
  }
  loadRecipes()
}

// Time filter is single-select - clicking same one deselects, clicking different one switches
function handleTimeFilterSelect(value) {
  if (selectedTimeFilter.value === value) {
    // Clicking active filter sets to "All" (null)
    selectedTimeFilter.value = null
  } else {
    selectedTimeFilter.value = value
  }
  loadRecipes()
}

// Event handlers - Clearing (right side via FilterSummary)
function handleClearLetter() {
  selectedLetter.value = null
  loadRecipes()
}

function handleClearTag(tagId) {
  const index = selectedTagIds.value.indexOf(tagId)
  if (index !== -1) {
    selectedTagIds.value.splice(index, 1)
  }
  loadRecipes()
}

function handleClearTags() {
  selectedTagIds.value = []
  loadRecipes()
}

async function handleRecipeSelect(recipe) {
  console.log('Recipe selected:', recipe.title)
  // Fetch fresh data from API to ensure we have the latest
  // Use cache: 'no-store' to bypass any caching
  try {
    const response = await $fetch(`/api/recipe/${recipe.id}`, {
      cache: 'no-store',
      headers: {
        'Cache-Control': 'no-cache'
      }
    })
    selectedRecipe.value = response.recipe
  } catch (error) {
    console.error('Failed to fetch recipe details:', error)
    // Fallback to cached data if fetch fails
    selectedRecipe.value = recipe
  }
  // Pause screensaver timer while viewing a recipe
  pauseInactivityTimer()
}

function handleCloseRecipe() {
  selectedRecipe.value = null
  // Resume the screensaver timer now that we're back on the list
  resetInactivityTimer()
}

// Lifecycle - load data on mount
onMounted(async () => {
  await loadAllData()
})
</script>

<style scoped>
@import './recipe.module.css';

/* Header controls - title and mode toggle */
.header-controls {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: clamp(0.5rem, 1vw, 0.75rem);
  margin-bottom: clamp(0.5rem, 1vw, 0.75rem);
}

.header-title {
  font-size: clamp(1.5rem, 3vw, 2.5rem);
  font-weight: 500;
  color: var(--color-text, white);
  line-height: 1.2;
  margin: 0;
}

.mode-toggle {
  width: clamp(2.25rem, 3.75vw, 3rem);
  height: clamp(2.25rem, 3.75vw, 3rem);
  background: var(--color-card, rgba(255, 255, 255, 0.05));
  border: none;
  border-radius: clamp(0.5rem, 0.9vw, 0.625rem);
  color: var(--color-text-secondary, rgba(255, 255, 255, 0.7));
  cursor: pointer;
  display: flex;
  align-items: center;
  justify-content: center;
  transition: all 0.15s ease;
  flex-shrink: 0;
}

.mode-toggle:hover {
  background: var(--color-card-hover, rgba(255, 255, 255, 0.08));
  color: var(--color-text, white);
}

.mode-toggle svg {
  width: clamp(1.125rem, 1.9vw, 1.5rem);
  height: clamp(1.125rem, 1.9vw, 1.5rem);
}

/* Filters section layout */
.filters-section {
  display: flex;
  flex-direction: column;
  gap: clamp(0.75rem, 1.5vw, 1rem);
  flex: 1;
  min-width: 0;
}

/* Time filter section */
.time-filter-section {
  display: flex;
  flex-direction: column;
  gap: clamp(0.375rem, 0.75vw, 0.5rem);
}

.filter-label {
  font-size: clamp(0.625rem, 1vw, 0.75rem);
  font-weight: 500;
  text-transform: uppercase;
  letter-spacing: 0.05em;
  color: var(--color-text-tertiary, rgba(255, 255, 255, 0.5));
}

.time-filter-options {
  display: flex;
  flex-wrap: wrap;
  gap: clamp(0.25rem, 0.5vw, 0.375rem);
}

.time-filter-btn {
  padding: clamp(0.25rem, 0.5vw, 0.375rem) clamp(0.5rem, 1vw, 0.75rem);
  font-size: clamp(0.75rem, 1.25vw, 0.9375rem);
  font-weight: 500;
  border: 1px solid var(--color-border, rgba(255, 255, 255, 0.15));
  border-radius: clamp(0.25rem, 0.5vw, 0.375rem);
  background: transparent;
  color: var(--color-text-secondary, rgba(255, 255, 255, 0.7));
  cursor: pointer;
  transition: all 0.15s ease;
}

.time-filter-btn:hover {
  background: var(--color-card-hover, rgba(255, 255, 255, 0.08));
  border-color: var(--color-text-secondary, rgba(255, 255, 255, 0.3));
  color: var(--color-text, white);
}

.time-filter-btn.active {
  background: var(--color-time-filter-active, rgba(100, 150, 255, 0.2));
  border-color: var(--color-time-filter-border, rgba(100, 150, 255, 0.5));
  color: var(--color-time-filter-text, rgba(150, 200, 255, 1));
}

/* Light mode styles for list page */
.light-mode {
  --color-bg: #ffffff;
  --color-text: #1a1a1a;
  --color-text-secondary: rgba(0, 0, 0, 0.6);
  --color-text-tertiary: rgba(0, 0, 0, 0.4);
  --color-card: rgba(0, 0, 0, 0.05);
  --color-card-hover: rgba(0, 0, 0, 0.08);
  --color-card-highlighted: rgba(0, 0, 0, 0.1);
  --color-border: rgba(0, 0, 0, 0.1);
}

.light-mode .recipe-detail-container {
  background: var(--color-bg);
  /* Ensure the background is properly bounded */
  box-shadow: none;
}

.light-mode .mode-toggle {
  background: var(--color-card);
  color: var(--color-text-secondary);
}

.light-mode .mode-toggle:hover {
  background: var(--color-card-hover);
  color: var(--color-text);
}

.light-mode .header-title {
  color: var(--color-text);
}

.light-mode .time-filter-btn.active {
  background: rgba(50, 100, 200, 0.15);
  border-color: rgba(50, 100, 200, 0.4);
  color: rgba(30, 80, 180, 1);
}
</style>
