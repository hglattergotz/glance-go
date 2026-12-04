<template>
  <header 
    class="fixed top-0 left-0 right-0 z-50 border-b border-dark-border safe-area-top safe-area-x"
    :style="headerStyle"
    data-testid="top-header-bar"
  >
    <div class="flex items-center justify-between px-3 py-1">
      <!-- Module Title -->
      <h1 
        class="m-0 font-semibold text-dark-text leading-none flex items-center"
        style="font-size: 1.44rem;"
        data-testid="header-title"
      >
        {{ title }}
      </h1>
      
      <!-- Right side: DEV badge and Settings -->
      <div class="flex items-center gap-1">
        <span 
          v-if="props.isDev" 
          class="px-1.5 py-0.5 text-xs font-bold bg-white text-orange-500 rounded"
          data-testid="dev-badge"
        >
          DEV
        </span>
        <button 
          ref="settingsButtonRef"
          @click="handleSettingsClick"
          class="touch-target w-9 h-9 flex items-center justify-center rounded-md transition-colors focus:outline-none"
          :style="settingsButtonStyle"
          :class="[
            props.settingsActive 
              ? 'text-dark-accent' 
              : 'hover:bg-dark-border text-dark-text'
          ]"
          aria-label="Open settings"
          data-testid="settings-button"
        >
          <svg class="w-6 h-6" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M10.325 4.317c.426-1.756 2.924-1.756 3.35 0a1.724 1.724 0 002.573 1.066c1.543-.94 3.31.826 2.37 2.37a1.724 1.724 0 001.065 2.572c1.756.426 1.756 2.924 0 3.35a1.724 1.724 0 00-1.066 2.573c.94 1.543-.826 3.31-2.37 2.37a1.724 1.724 0 00-2.572 1.065c-.426 1.756-2.924 1.756-3.35 0a1.724 1.724 0 00-2.573-1.066c-1.543.94-3.31-.826-2.37-2.37a1.724 1.724 0 00-1.065-2.572c-1.756-.426-1.756-2.924 0-3.35a1.724 1.724 0 001.066-2.573c-.94-1.543.826-3.31 2.37-2.37.996.608 2.296.07 2.572-1.065z" />
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M15 12a3 3 0 11-6 0 3 3 0 016 0z" />
          </svg>
        </button>
      </div>
    </div>
  </header>
</template>

<script setup lang="ts">
/**
 * TopHeaderBar - Fixed header bar displaying module title and settings access
 * 
 * Displays at the top of the viewport with:
 * - Current module name as title
 * - DEV badge when in development environment
 * - Gear icon button for settings access
 * 
 * Requirements: 1.1, 1.2, 1.3, 1.4, 1.5, 1.6
 */

interface Props {
  /** The title to display (current module name) */
  title: string
  /** Whether to show the DEV badge (development environment indicator) */
  isDev?: boolean
  /** Whether settings is currently active (highlights the gear icon) */
  settingsActive?: boolean
}

const props = withDefaults(defineProps<Props>(), {
  isDev: false,
  settingsActive: false
})

const emit = defineEmits<{
  /** Emitted when the settings gear icon is clicked */
  settingsClick: []
}>()

const settingsButtonRef = ref<HTMLButtonElement | null>(null)

/**
 * Computed style for header background color
 * Using a computed ensures reactivity on initial load
 */
const headerStyle = computed(() => ({
  backgroundColor: props.isDev ? '#f97316' : '#0a0a0a'
}))

/**
 * Computed style for settings button background
 */
const settingsButtonStyle = computed(() => ({
  backgroundColor: props.settingsActive 
    ? (props.isDev ? '#fb923c' : '#1f1f1f') 
    : 'transparent'
}))

const handleSettingsClick = () => {
  emit('settingsClick')
  // Blur the button to remove focus state on mobile
  nextTick(() => {
    settingsButtonRef.value?.blur()
  })
}
</script>
