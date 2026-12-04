import { inject, type InjectionKey } from 'vue'

/**
 * Navigation interface provided by SwipeContainer
 * Allows child components (like summary tiles) to navigate to module detail views
 * and control the inactivity timer
 */
export interface SwipeNavigation {
  goToModule: (moduleId: string) => void
  resetInactivityTimer: () => void
  pauseInactivityTimer: () => void
}

/**
 * Injection key for swipe navigation
 * Used by SwipeContainer to provide navigation, and by tiles to inject it
 */
export const SWIPE_NAVIGATION_KEY: InjectionKey<SwipeNavigation> = Symbol('swipe-navigation')

/**
 * Composable to access swipe navigation from child components
 * 
 * @example
 * ```vue
 * <script setup>
 * const { goToModule, resetInactivityTimer } = useSwipeNavigation()
 * 
 * const handleTap = () => {
 *   goToModule('weather') // Navigate to weather detail
 * }
 * 
 * const handlePopupClose = () => {
 *   resetInactivityTimer() // Reset screensaver timer
 * }
 * </script>
 * ```
 */
export function useSwipeNavigation(): SwipeNavigation {
  const navigation = inject(SWIPE_NAVIGATION_KEY)
  
  if (!navigation) {
    // Return a no-op if not within SwipeContainer context
    // This allows tiles to be used outside of SwipeContainer without errors
    return {
      goToModule: () => {
        console.warn('[useSwipeNavigation] Navigation not available - component may be outside SwipeContainer')
      },
      resetInactivityTimer: () => {
        // No-op when outside SwipeContainer
      },
      pauseInactivityTimer: () => {
        // No-op when outside SwipeContainer
      }
    }
  }
  
  return navigation
}
