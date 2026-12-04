<template>
  <nav 
    class="fixed left-0 right-0 z-40 border-t border-dark-border bg-[#0a0a0a] safe-area-x recipe-subtabs-position"
    data-testid="recipe-sub-tabs"
  >
    <div class="flex items-center justify-around px-4 py-1">
      <button
        v-for="tab in tabs"
        :key="tab.id"
        @click="handleTabClick(tab.id)"
        class="flex-1 flex items-center justify-center min-h-[36px] px-3 py-1 rounded-lg transition-colors"
        :class="[
          activeTab === tab.id 
            ? 'text-dark-accent bg-dark-accent/10' 
            : 'text-dark-text-secondary hover:text-dark-text'
        ]"
        :aria-label="`Navigate to ${tab.label}`"
        :aria-current="activeTab === tab.id ? 'page' : undefined"
        :data-testid="`subtab-${tab.id}`"
      >
        <span 
          class="text-sm font-medium"
          :data-testid="`subtab-label-${tab.id}`"
        >
          {{ tab.label }}
        </span>
      </button>
    </div>
  </nav>
</template>

<script setup lang="ts">
/**
 * RecipeSubTabs - Secondary tab navigation for Recipe module
 * 
 * Displays above the BottomTabBar when Recipe module is active with:
 * - Three tabs: Import, Tags, Recipes
 * - Active tab highlighting with dark-accent color
 * - Fixed position above the bottom tab bar
 * 
 * Requirements: 4.2, 4.3, 4.4, 4.5
 */

export type RecipeTab = 'import' | 'tags' | 'recipes'

export interface SubTabItem {
  id: RecipeTab
  label: string
}

interface Props {
  /** The currently active sub-tab ID */
  activeTab: RecipeTab
}

const props = defineProps<Props>()

const emit = defineEmits<{
  /** Emitted when a sub-tab is clicked with the tab ID */
  tabChange: [tab: RecipeTab]
}>()

/** Sub-tab configuration in display order (left to right) */
const tabs: SubTabItem[] = [
  { id: 'import', label: 'Import' },
  { id: 'tags', label: 'Tags' },
  { id: 'recipes', label: 'Recipes' },
]

const handleTabClick = (tabId: RecipeTab) => {
  emit('tabChange', tabId)
}
</script>
