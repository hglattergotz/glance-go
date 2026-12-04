/**
 * Composable for detecting the current environment based on URL.
 * 
 * Auto-detects whether the app is running on production or development
 * server based on the current URL. No manual switching needed - just
 * install separate PWA icons for each environment.
 * 
 * Usage:
 * ```ts
 * const { currentEnvironment, isDev } = useEnvironment()
 * ```
 */

export interface Environment {
  id: 'production' | 'development'
  name: string
  url: string
}

export const ENVIRONMENTS: Environment[] = [
  {
    id: 'production',
    name: 'Production',
    url: 'https://ggvault.giraffa-skilift.ts.net'
  },
  {
    id: 'development',
    name: 'Development',
    url: 'http://aidas-macbook-pro.giraffa-skilift.ts.net:3003'
  }
]

/**
 * Detect environment from current URL
 * Checks if the current hostname/port matches the development server
 */
export function detectEnvironmentFromUrl(): Environment['id'] {
  if (typeof window === 'undefined') {
    return 'production' // Default during SSR
  }
  
  const currentHost = window.location.host // includes port
  const currentOrigin = window.location.origin
  
  // Check if we're on the development server
  const devEnv = ENVIRONMENTS.find(env => env.id === 'development')
  if (devEnv) {
    try {
      const devUrl = new URL(devEnv.url)
      // Match by host (hostname:port) or full origin
      if (currentHost === devUrl.host || currentOrigin === devEnv.url) {
        return 'development'
      }
    } catch {
      // Invalid URL, ignore
    }
  }
  
  // Also check for localhost or common dev patterns
  const hostname = window.location.hostname
  if (hostname === 'localhost' || hostname === '127.0.0.1' || window.location.port === '3003') {
    return 'development'
  }
  
  return 'production'
}

export const useEnvironment = () => {
  // Use Nuxt's useState for shared state across components
  const environmentId = useState<Environment['id']>(
    'glance-environment-id',
    () => 'production' // Default during SSR
  )
  const hasInitialized = useState<boolean>('glance-environment-initialized', () => false)
  
  // Auto-detect environment from URL on client side (only once)
  if (process.client && !hasInitialized.value) {
    hasInitialized.value = true
    environmentId.value = detectEnvironmentFromUrl()
  }
  
  /**
   * The current environment object
   */
  const currentEnvironment = computed<Environment>(() => {
    return ENVIRONMENTS.find(env => env.id === environmentId.value) || ENVIRONMENTS[0]
  })
  
  /**
   * Whether the current environment is development
   */
  const isDev = computed<boolean>(() => environmentId.value === 'development')
  
  return {
    currentEnvironment,
    isDev,
    environments: ENVIRONMENTS
  }
}
