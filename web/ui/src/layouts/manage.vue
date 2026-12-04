<template>
  <!-- Fixed Top Header Bar - Outside flex container -->
  <ClientOnly>
    <TopHeaderBar 
      :title="headerTitle"
      :is-dev="isDev"
      :settings-active="showSettings"
      @settings-click="handleSettingsClick"
      data-testid="top-header"
    />
    <template #fallback>
      <header 
        class="fixed top-0 left-0 right-0 z-50 border-b border-dark-border safe-area-top safe-area-x bg-[#0a0a0a]"
        data-testid="top-header-bar"
      >
        <div class="flex items-center justify-between px-3 py-1">
          <h1 class="m-0 font-semibold text-dark-text leading-none flex items-center" style="font-size: 1.44rem;">
            {{ headerTitle }}
          </h1>
          <div class="flex items-center gap-1">
            <button class="touch-target w-9 h-9 flex items-center justify-center rounded-md">
              <svg class="w-6 h-6 text-dark-text" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M10.325 4.317c.426-1.756 2.924-1.756 3.35 0a1.724 1.724 0 002.573 1.066c1.543-.94 3.31.826 2.37 2.37a1.724 1.724 0 001.065 2.572c1.756.426 1.756 2.924 0 3.35a1.724 1.724 0 00-1.066 2.573c.94 1.543-.826 3.31-2.37 2.37a1.724 1.724 0 00-2.572 1.065c-.426 1.756-2.924 1.756-3.35 0a1.724 1.724 0 00-2.573-1.066c-1.543.94-3.31-.826-2.37-2.37a1.724 1.724 0 00-1.065-2.572c-1.756-.426-1.756-2.924 0-3.35a1.724 1.724 0 001.066-2.573c-.94-1.543.826-3.31 2.37-2.37.996.608 2.296.07 2.572-1.065z" />
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M15 12a3 3 0 11-6 0 3 3 0 016 0z" />
              </svg>
            </button>
          </div>
        </div>
      </header>
    </template>
  </ClientOnly>

  <!-- Fixed Bottom Tab Bar - Outside flex container -->
  <BottomTabBar 
    :active-tab="activeModule"
    :settings-active="showSettings"
    @tab-change="handleTabChange"
    data-testid="bottom-tab-bar"
  />

  <!-- Fixed Recipe Sub-Tabs - Outside flex container -->
  <RecipeSubTabs 
    v-if="isRecipeModule && !showSettings"
    :active-tab="recipeSubTab"
    @tab-change="handleRecipeSubTabChange"
    data-testid="recipe-sub-tabs"
  />

  <!-- Fixed Slideshow Sub-Tabs - Outside flex container -->
  <SlideshowSubTabs 
    v-if="isSlideshowModule && !showSettings"
    :active-tab="slideshowSubTab"
    @tab-change="handleSlideshowSubTabChange"
    data-testid="slideshow-sub-tabs"
  />

  <!-- Main scrollable content area -->
  <main 
    class="min-h-screen bg-dark-bg safe-area-x overflow-y-auto"
    :class="[contentPaddingClass, 'content-top-offset']"
    data-testid="content-area"
  >
    <!-- Settings Page -->
    <SettingsPage 
      v-if="showSettings" 
      data-testid="settings-content"
    />
    
    <!-- Module Content -->
    <slot v-else />
  </main>
</template>

<script setup lang="ts">
/**
 * Manage Layout - PWA navigation layout with bottom tab bar
 * 
 * Provides the navigation structure for the PWA management interface:
 * - Fixed TopHeaderBar at top with module name and settings access
 * - Scrollable content area in the middle
 * - RecipeSubTabs above bottom bar (only for recipe module)
 * - SlideshowSubTabs above bottom bar (only for slideshow module)
 * - Fixed BottomTabBar at bottom with module icons
 * 
 * Requirements: 1.1, 1.2, 1.3, 1.4, 2.1, 2.2, 2.4, 4.1, 4.6, 4.8, 7.1, 7.2, 7.4
 */
import TopHeaderBar from '~/components/navigation/TopHeaderBar.vue'
import BottomTabBar, { type ModuleId } from '~/components/navigation/BottomTabBar.vue'
import RecipeSubTabs, { type RecipeTab } from '~/components/navigation/RecipeSubTabs.vue'
import SlideshowSubTabs, { type SlideshowTab } from '~/components/navigation/SlideshowSubTabs.vue'
import SettingsPage from '~/components/navigation/SettingsPage.vue'

const router = useRouter()
const route = useRoute()
const { isDev } = useEnvironment()

// Navigation state
const showSettings = ref(false)
const recipeSubTab = ref<RecipeTab>('import')
const slideshowSubTab = ref<SlideshowTab>('settings')

// Provide sub-tab state to child components (e.g., module pages)
provide('recipeSubTab', recipeSubTab)
provide('slideshowSubTab', slideshowSubTab)

/**
 * Derive active module from current route
 * Maps route path to module ID
 */
const activeModule = computed<ModuleId>(() => {
  const path = route.path
  
  // Check for specific module routes
  if (path.includes('/manage/clock')) return 'clock'
  if (path.includes('/manage/weather')) return 'weather'
  if (path.includes('/manage/calendar')) return 'calendar'
  if (path.includes('/manage/recipe')) return 'recipe'
  if (path.includes('/manage/slideshow')) return 'slideshow'
  
  // Default to clock for /manage or unknown routes
  return 'clock'
})

/**
 * Check if recipe module is currently active
 */
const isRecipeModule = computed(() => activeModule.value === 'recipe')

/**
 * Check if slideshow module is currently active
 */
const isSlideshowModule = computed(() => activeModule.value === 'slideshow')

/**
 * Module display names for header
 */
const moduleNames: Record<ModuleId, string> = {
  clock: 'Clock',
  weather: 'Weather',
  calendar: 'Calendar',
  recipe: 'Recipes',
  slideshow: 'Slideshow'
}

/**
 * Header title based on current state
 * Shows "Settings" when settings page is open, otherwise shows module name
 */
const headerTitle = computed(() => {
  if (showSettings.value) return 'Settings'
  return moduleNames[activeModule.value]
})

/**
 * Content padding class based on whether sub-tabs are visible
 * Uses CSS classes that account for safe area insets
 * 
 * Bottom bar height: ~52px (44px touch target + 8px padding)
 * Safe area bottom: ~34px on iPhone with home indicator
 * Sub-tabs height: ~44px
 */
const contentPaddingClass = computed(() => {
  if ((isRecipeModule.value || isSlideshowModule.value) && !showSettings.value) {
    return 'content-bottom-offset-with-subtabs' // bottom bar + sub-tabs + safe area
  }
  return 'content-bottom-offset' // bottom bar + safe area
})

/**
 * Handle tab change from BottomTabBar
 * Navigates to the selected module and resets sub-tabs if navigating to recipe or slideshow
 */
const handleTabChange = (tabId: ModuleId) => {
  // Close settings if open
  showSettings.value = false
  
  // Reset recipe sub-tab when navigating to recipe module
  // This ensures we always start at Import tab per requirement 4.6, 4.7
  if (tabId === 'recipe') {
    recipeSubTab.value = 'import'
  }
  
  // Reset slideshow sub-tab when navigating to slideshow module
  if (tabId === 'slideshow') {
    slideshowSubTab.value = 'settings'
  }
  
  // Navigate to the module
  router.push(`/manage/${tabId}`)
}

/**
 * Handle recipe sub-tab change
 */
const handleRecipeSubTabChange = (tab: RecipeTab) => {
  recipeSubTab.value = tab
}

/**
 * Handle slideshow sub-tab change
 */
const handleSlideshowSubTabChange = (tab: SlideshowTab) => {
  slideshowSubTab.value = tab
}

/**
 * Handle settings click from TopHeaderBar
 * Toggles settings page visibility
 */
const handleSettingsClick = () => {
  showSettings.value = !showSettings.value
}

/**
 * Watch for route changes to reset sub-tabs when navigating away and back
 * Requirement 4.7: Reset to Import tab when re-navigating to Recipes
 */
watch(() => route.path, (newPath, oldPath) => {
  // If navigating to recipe module from a different module, reset sub-tab
  if (newPath.includes('/manage/recipe') && !oldPath?.includes('/manage/recipe')) {
    recipeSubTab.value = 'import'
  }
  
  // If navigating to slideshow module from a different module, reset sub-tab
  if (newPath.includes('/manage/slideshow') && !oldPath?.includes('/manage/slideshow')) {
    slideshowSubTab.value = 'settings'
  }
  
  // Close settings when navigating via URL
  if (newPath !== oldPath) {
    showSettings.value = false
  }
})
</script>
