<template>
  <nav 
    class="fixed bottom-0 left-0 right-0 z-50 border-t border-dark-border bg-[#0a0a0a] safe-area-bottom safe-area-x"
    data-testid="bottom-tab-bar"
  >
    <div class="flex items-center justify-around px-2 py-1">
      <button
        v-for="tab in tabs"
        :key="tab.id"
        @click="handleTabClick(tab.id)"
        class="flex flex-col items-center justify-center min-w-[44px] min-h-[44px] px-2 py-0.5 rounded-lg transition-colors"
        :class="[
          !settingsActive && activeTab === tab.id 
            ? 'text-dark-accent' 
            : 'text-dark-text-secondary hover:text-dark-text'
        ]"
        :aria-label="`Navigate to ${tab.label}`"
        :aria-current="!settingsActive && activeTab === tab.id ? 'page' : undefined"
        :data-testid="`tab-${tab.id}`"
      >
        <component 
          :is="tab.icon" 
          class="w-6 h-6 mb-0.5"
          :data-testid="`icon-${tab.id}`"
        />
        <span 
          class="text-xs font-medium"
          :data-testid="`label-${tab.id}`"
        >
          {{ tab.label }}
        </span>
      </button>
    </div>
  </nav>
</template>

<script setup lang="ts">
/**
 * BottomTabBar - Fixed bottom navigation bar with module icons
 * 
 * Displays at the bottom of the viewport with:
 * - Five module icons in order: Clock, Weather, Calendar, Recipes, Slideshow
 * - Single-word labels beneath each icon
 * - Active tab highlighting with dark-accent color (disabled when settings is active)
 * - Touch-friendly sizing (min 44x44px touch targets)
 * 
 * Requirements: 2.1, 2.2, 2.3, 2.4, 2.5, 2.7
 */
import { type Component } from 'vue'
import ClockIcon from '~/components/icons/ClockIcon.vue'
import WeatherIcon from '~/components/icons/WeatherIcon.vue'
import CalendarIcon from '~/components/icons/CalendarIcon.vue'
import RecipesIcon from '~/components/icons/RecipesIcon.vue'
import SlideshowIcon from '~/components/icons/SlideshowIcon.vue'

export type ModuleId = 'clock' | 'weather' | 'calendar' | 'recipe' | 'slideshow'

export interface TabItem {
  id: ModuleId
  label: string
  icon: Component
}

interface Props {
  /** The currently active tab ID */
  activeTab: ModuleId
  /** Whether settings is currently active (disables tab highlighting) */
  settingsActive?: boolean
}

const props = withDefaults(defineProps<Props>(), {
  settingsActive: false
})

const emit = defineEmits<{
  /** Emitted when a tab is clicked with the tab ID */
  tabChange: [tabId: ModuleId]
}>()

/** Tab configuration in display order (left to right) */
const tabs: TabItem[] = [
  { id: 'clock', label: 'Clock', icon: ClockIcon },
  { id: 'weather', label: 'Weather', icon: WeatherIcon },
  { id: 'calendar', label: 'Calendar', icon: CalendarIcon },
  { id: 'recipe', label: 'Recipes', icon: RecipesIcon },
  { id: 'slideshow', label: 'Slideshow', icon: SlideshowIcon },
]

const handleTabClick = (tabId: ModuleId) => {
  emit('tabChange', tabId)
}
</script>
