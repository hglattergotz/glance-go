<template>
  <div :class="[
    (moduleId === 'recipe' && (activeRecipeSubTab === 'tags' || activeRecipeSubTab === 'recipes')) ||
    (moduleId === 'slideshow' && activeSlideshowSubTab === 'images')
      ? 'p-0' 
      : 'max-w-4xl mx-auto p-4 sm:p-8'
  ]">
    <!-- Success Toast -->
    <div 
      v-if="showSuccessToast" 
      class="fixed top-16 right-4 z-50 bg-green-600 text-white px-4 py-2 rounded-lg shadow-lg transition-all duration-300"
    >
      ✓ Settings saved successfully!
    </div>

    <!-- Loading state -->
    <div v-if="loading" class="bg-dark-surface rounded-lg shadow-md p-6 border border-dark-border">
      <div class="text-center">
        <div class="animate-spin rounded-full h-8 w-8 border-b-2 border-blue-600 mx-auto mb-4"></div>
        <p class="text-dark-text-secondary">Loading module configuration...</p>
      </div>
    </div>
    
    <!-- Module configuration -->
    <div v-else-if="moduleConfig" :class="[
      (moduleId === 'recipe' && (activeRecipeSubTab === 'tags' || activeRecipeSubTab === 'recipes')) ||
      (moduleId === 'slideshow' && activeSlideshowSubTab === 'images')
        ? '' 
        : 'bg-dark-surface rounded-lg shadow-md p-4 sm:p-6 border border-dark-border'
    ]">
      <!-- Recipe module with sub-tab content -->
      <template v-if="moduleId === 'recipe'">
        <RecipeImportSection v-if="activeRecipeSubTab === 'import'" />
        <RecipeTagsSection v-else-if="activeRecipeSubTab === 'tags'" />
        <RecipeListSection v-else-if="activeRecipeSubTab === 'recipes'" />
      </template>
      
      <!-- Slideshow module with sub-tab content -->
      <template v-else-if="moduleId === 'slideshow'">
        <SlideshowSettingsSection 
          v-if="activeSlideshowSubTab === 'settings'" 
          :config="moduleConfig?.config" 
          @update:config="saveModuleConfig"
          @images-uploaded="refreshSlideshowImages"
        />
        <SlideshowImagesSection 
          v-else-if="activeSlideshowSubTab === 'images'"
          ref="slideshowImagesRef"
        />
      </template>
      
      <!-- Other module configs -->
      <template v-else>
        <ClockConfig v-if="moduleId === 'clock'" :config="moduleConfig?.config" @update:config="saveModuleConfig" />
        <WeatherConfig v-else-if="moduleId === 'weather'" :config="moduleConfig?.config" @update:config="saveModuleConfig" />
        <CalendarConfig v-else-if="moduleId === 'calendar'" :config="moduleConfig?.config" @update:config="saveModuleConfig" />
      </template>
    </div>
    
    <!-- Module not found -->
    <div v-else class="bg-dark-surface rounded-lg shadow-md p-6 border border-dark-border">
      <div class="text-center">
        <h1 class="text-2xl font-bold text-dark-text mb-2">Module Not Found</h1>
        <p class="text-dark-text-secondary mb-4">The requested module configuration could not be found.</p>
        <NuxtLink 
          to="/manage/clock" 
          class="inline-flex items-center px-4 py-2 bg-blue-600 text-white rounded-md hover:bg-blue-700"
        >
          Back to Clock
        </NuxtLink>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
/**
 * Module Configuration Page
 * 
 * Displays configuration UI for each module. For the recipe module,
 * renders sub-tab content (Import, Tags, Recipes) based on the active
 * sub-tab from the parent layout. For slideshow module, renders
 * sub-tab content (Settings, Manage Images).
 * 
 * Requirements: 4.3, 4.4, 4.5, 6.1, 6.2, 6.3
 */
import { useGlanceConfig } from '~/composables/useAppConfig'
import ClockConfig from '~/modules/clock/ClockConfig.vue'
import WeatherConfig from '~/modules/weather/WeatherConfig.vue'
import CalendarConfig from '~/modules/calendar/CalendarConfig.vue'
import RecipeImportSection from '~/modules/recipe/components/RecipeImportSection.vue'
import RecipeTagsSection from '~/modules/recipe/components/RecipeTagsSection.vue'
import RecipeListSection from '~/modules/recipe/components/RecipeListSection.vue'
import SlideshowSettingsSection from '~/modules/slideshow/components/SlideshowSettingsSection.vue'
import SlideshowImagesSection from '~/modules/slideshow/components/SlideshowImagesSection.vue'
import type { RecipeTab } from '~/components/navigation/RecipeSubTabs.vue'
import type { SlideshowTab } from '~/components/navigation/SlideshowSubTabs.vue'

definePageMeta({
  layout: 'manage'
})

const route = useRoute()
const { getModuleById, loading, saveModuleConfig: saveModuleConfigAPI } = useGlanceConfig()

const showSuccessToast = ref(false)

// Inject sub-tab state from layout
const recipeSubTab = inject<Ref<RecipeTab>>('recipeSubTab')
const slideshowSubTab = inject<Ref<SlideshowTab>>('slideshowSubTab')
const activeRecipeSubTab = computed(() => recipeSubTab?.value ?? 'import')
const activeSlideshowSubTab = computed(() => slideshowSubTab?.value ?? 'settings')

// Reference to slideshow images section for refreshing after upload
const slideshowImagesRef = ref<InstanceType<typeof SlideshowImagesSection> | null>(null)

const moduleId = computed(() => {
  const param = route.params.module
  return Array.isArray(param) ? param[0] : param
})

const moduleConfig = computed(() => {
  const id = moduleId.value
  return getModuleById(id)
})

const saveModuleConfig = async (newConfig: Record<string, unknown>) => {
  try {
    await saveModuleConfigAPI(moduleId.value, newConfig)
    console.log('Module configuration saved successfully!')
    
    // Show success toast
    showSuccessToast.value = true
    setTimeout(() => {
      showSuccessToast.value = false
    }, 3000)
  } catch (error) {
    console.error('Failed to save module configuration:', error)
  }
}

/**
 * Refresh slideshow images after upload
 */
const refreshSlideshowImages = () => {
  slideshowImagesRef.value?.refresh()
}

// Set page title based on module
useHead({
  title: computed(() => moduleConfig.value ? `${moduleConfig.value.name} Configuration` : 'Module Not Found')
})
</script>
