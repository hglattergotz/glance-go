<template>
  <nav 
    class="fixed left-0 right-0 z-40 border-t border-dark-border bg-[#0a0a0a] safe-area-x recipe-subtabs-position"
    data-testid="slideshow-sub-tabs"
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
 * SlideshowSubTabs - Secondary tab navigation for Slideshow module
 * 
 * Displays above the BottomTabBar when Slideshow module is active with:
 * - Two tabs: Settings, Manage Images
 * - Active tab highlighting with dark-accent color
 * - Fixed position above the bottom tab bar
 */

export type SlideshowTab = 'settings' | 'images'

export interface SubTabItem {
  id: SlideshowTab
  label: string
}

interface Props {
  /** The currently active sub-tab ID */
  activeTab: SlideshowTab
}

const props = defineProps<Props>()

const emit = defineEmits<{
  /** Emitted when a sub-tab is clicked with the tab ID */
  tabChange: [tab: SlideshowTab]
}>()

/** Sub-tab configuration in display order (left to right) */
const tabs: SubTabItem[] = [
  { id: 'settings', label: 'Settings' },
  { id: 'images', label: 'Manage Images' },
]

const handleTabClick = (tabId: SlideshowTab) => {
  emit('tabChange', tabId)
}
</script>
