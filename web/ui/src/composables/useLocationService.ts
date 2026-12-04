/**
 * Location Service Composable
 * 
 * Automatically detects and updates device location in the background.
 * Runs on app load and periodically checks if device has moved.
 * 
 * Features:
 * - Auto-detection on startup
 * - Periodic location checks (configurable interval)
 * - Only updates if device has moved significantly
 * - Completely seamless - no user interaction required
 */

// Distance threshold in kilometers - only update if moved more than this
const LOCATION_CHANGE_THRESHOLD_KM = 1.5 // ~1 mile

// Default check interval in milliseconds (30 minutes)
const DEFAULT_CHECK_INTERVAL_MS = 30 * 60 * 1000

// Minimum time between checks to avoid excessive API calls
const MIN_CHECK_INTERVAL_MS = 5 * 60 * 1000 // 5 minutes

interface StoredLocation {
  latitude: number
  longitude: number
  city: string
  state: string
  country: string
  lastUpdated: string
}

interface LocationServiceState {
  isInitialized: boolean
  isChecking: boolean
  lastCheck: string | null  // Store as ISO string for serialization
  currentLocation: StoredLocation | null
  error: string | null
  debugLog: string[]  // Add debug logging
}

/**
 * Calculate distance between two coordinates using Haversine formula
 * Returns distance in kilometers
 */
function calculateDistance(
  lat1: number,
  lon1: number,
  lat2: number,
  lon2: number
): number {
  const R = 6371 // Earth's radius in kilometers
  const dLat = toRad(lat2 - lat1)
  const dLon = toRad(lon2 - lon1)
  const a =
    Math.sin(dLat / 2) * Math.sin(dLat / 2) +
    Math.cos(toRad(lat1)) * Math.cos(toRad(lat2)) *
    Math.sin(dLon / 2) * Math.sin(dLon / 2)
  const c = 2 * Math.atan2(Math.sqrt(a), Math.sqrt(1 - a))
  return R * c
}

function toRad(deg: number): number {
  return deg * (Math.PI / 180)
}

/**
 * Check if a location is valid (has real coordinates)
 */
function isValidLocation(location: StoredLocation | null): boolean {
  if (!location) return false
  if (!location.latitude || !location.longitude) return false
  if (location.latitude === 0 && location.longitude === 0) return false
  if (!location.city || location.city === '') return false
  return true
}

// Callbacks to notify when location changes
type LocationChangeCallback = (location: StoredLocation) => void
const locationChangeCallbacks: Set<LocationChangeCallback> = new Set()

let checkIntervalId: ReturnType<typeof setInterval> | null = null

export function useLocationService() {
  // Use Nuxt's useState for truly shared reactive state across components
  const state = useState<LocationServiceState>('locationService', () => ({
    isInitialized: false,
    isChecking: false,
    lastCheck: null,
    currentLocation: null,
    error: null,
    debugLog: []
  }))

  const addLog = (message: string) => {
    const timestamp = new Date().toLocaleTimeString()
    const logEntry = `[${timestamp}] ${message}`
    console.log('[LocationService]', message)
    // Keep last 20 log entries
    state.value.debugLog = [...state.value.debugLog.slice(-19), logEntry]
  }

  /**
   * Register a callback to be notified when location changes
   * Returns an unsubscribe function
   */
  const onLocationChange = (callback: LocationChangeCallback): (() => void) => {
    locationChangeCallbacks.add(callback)
    return () => locationChangeCallbacks.delete(callback)
  }

  /**
   * Notify all registered callbacks that location has changed
   */
  const notifyLocationChange = (location: StoredLocation) => {
    addLog(`Notifying ${locationChangeCallbacks.size} listeners of location change`)
    locationChangeCallbacks.forEach(callback => {
      try {
        callback(location)
      } catch (err) {
        console.error('[LocationService] Error in location change callback:', err)
      }
    })
  }

  /**
   * Get current GPS coordinates using browser Geolocation API
   * Requires HTTPS (secure origin) - use Tailscale serve for this
   */
  const getCurrentGPSPosition = (): Promise<{ latitude: number; longitude: number }> => {
    return new Promise((resolve, reject) => {
      if (typeof window === 'undefined') {
        reject(new Error('Not in browser environment'))
        return
      }

      if (!navigator.geolocation) {
        reject(new Error('Geolocation not supported'))
        return
      }

      addLog('Requesting GPS position...')
      
      navigator.geolocation.getCurrentPosition(
        (position) => {
          const { latitude, longitude } = position.coords
          addLog(`GPS success: ${latitude.toFixed(4)}, ${longitude.toFixed(4)}`)
          resolve({ latitude, longitude })
        },
        (error) => {
          let errorMsg = error.message
          if (error.code === 1) {
            errorMsg = 'Location permission denied'
          } else if (error.code === 2) {
            errorMsg = 'Position unavailable'
          } else if (error.code === 3) {
            errorMsg = 'Request timed out'
          }
          addLog(`GPS error: ${errorMsg}`)
          reject(new Error(errorMsg))
        },
        {
          enableHighAccuracy: true,
          timeout: 15000,
          maximumAge: 0
        }
      )
    })
  }

  /**
   * Fetch stored location from server config
   */
  const fetchStoredLocation = async (): Promise<StoredLocation | null> => {
    try {
      addLog('Fetching stored location from config...')
      const response = await $fetch('/api/config/weather')
      const location = response?.config?.location || null
      addLog(`Stored location: ${location?.city || 'none'}`)
      return location
    } catch (err: any) {
      addLog(`Failed to fetch stored location: ${err.message}`)
      return null
    }
  }

  /**
   * Reverse geocode coordinates to get city/state/country
   */
  const reverseGeocode = async (latitude: number, longitude: number) => {
    addLog(`Reverse geocoding ${latitude.toFixed(4)}, ${longitude.toFixed(4)}...`)
    const result = await $fetch('/api/weather/geocode', {
      method: 'POST',
      body: { latitude, longitude }
    })
    
    if (!result.success) {
      throw new Error('Geocoding failed')
    }
    
    addLog(`Geocoded to: ${result.city}, ${result.state}`)
    
    return {
      city: result.city || '',
      state: result.state || '',
      country: result.country || ''
    }
  }

  /**
   * Save location to server config
   */
  const saveLocation = async (location: Omit<StoredLocation, 'lastUpdated'>) => {
    addLog(`Saving location: ${location.city}, ${location.state}...`)
    await $fetch('/api/weather/location', {
      method: 'POST',
      body: location
    })
    addLog('Location saved successfully')
  }

  /**
   * Check if location needs to be updated
   * Returns true if device has moved significantly or no location is stored
   */
  const shouldUpdateLocation = (
    stored: StoredLocation | null,
    current: { latitude: number; longitude: number }
  ): boolean => {
    // No stored location - definitely need to update
    if (!isValidLocation(stored)) {
      addLog('No valid stored location, needs update')
      return true
    }

    // Calculate distance from stored location
    const distance = calculateDistance(
      stored!.latitude,
      stored!.longitude,
      current.latitude,
      current.longitude
    )

    addLog(`Distance from stored location: ${distance.toFixed(2)} km`)

    // Update if moved more than threshold
    if (distance > LOCATION_CHANGE_THRESHOLD_KM) {
      addLog(`Device moved ${distance.toFixed(2)} km, updating location`)
      return true
    }

    return false
  }

  /**
   * Main location check function
   * Gets current GPS, compares to stored, updates if needed
   */
  const checkLocation = async (force: boolean = false): Promise<boolean> => {
    addLog(`checkLocation called (force=${force})`)
    
    // Prevent concurrent checks
    if (state.value.isChecking && !force) {
      addLog('Check already in progress, skipping')
      return false
    }

    // Rate limiting - don't check too frequently
    if (!force && state.value.lastCheck) {
      const lastCheckDate = new Date(state.value.lastCheck)
      const timeSinceLastCheck = Date.now() - lastCheckDate.getTime()
      if (timeSinceLastCheck < MIN_CHECK_INTERVAL_MS) {
        addLog('Checked recently, skipping')
        return false
      }
    }

    state.value.isChecking = true
    state.value.error = null

    try {
      addLog('Starting location check...')

      // Get current GPS position
      const { latitude, longitude } = await getCurrentGPSPosition()

      // Get stored location from config
      const storedLocation = await fetchStoredLocation()

      // Check if we need to update
      if (shouldUpdateLocation(storedLocation, { latitude, longitude })) {
        addLog('Updating location...')

        // Reverse geocode to get city/state/country
        const geocoded = await reverseGeocode(latitude, longitude)

        // Save new location
        const newLocation: Omit<StoredLocation, 'lastUpdated'> = {
          latitude,
          longitude,
          city: geocoded.city,
          state: geocoded.state,
          country: geocoded.country
        }

        await saveLocation(newLocation)

        const updatedLocation: StoredLocation = {
          ...newLocation,
          lastUpdated: new Date().toISOString()
        }
        state.value.currentLocation = updatedLocation
        state.value.lastCheck = new Date().toISOString()

        addLog('Location updated successfully!')

        // Notify listeners that location has changed
        notifyLocationChange(updatedLocation)

        return true
      } else {
        addLog('Location unchanged, no update needed')
        state.value.currentLocation = storedLocation
        state.value.lastCheck = new Date().toISOString()
        return false
      }
    } catch (err: any) {
      addLog(`Location check FAILED: ${err.message || err}`)
      
      if (err.code === 1) {
        state.value.error = 'Location access denied - check Fully Kiosk Browser settings'
      } else if (err.code === 2) {
        state.value.error = 'Unable to determine location'
      } else if (err.code === 3) {
        state.value.error = 'Location request timed out'
      } else {
        state.value.error = err.message || 'Location check failed'
      }
      
      // Still update lastCheck so we know an attempt was made
      state.value.lastCheck = new Date().toISOString()
      
      return false
    } finally {
      state.value.isChecking = false
    }
  }

  /**
   * Start the periodic location check
   */
  const startPeriodicCheck = (intervalMs: number = DEFAULT_CHECK_INTERVAL_MS) => {
    if (checkIntervalId) {
      addLog('Periodic check already running')
      return
    }

    addLog(`Starting periodic check every ${intervalMs / 1000 / 60} minutes`)

    checkIntervalId = setInterval(() => {
      checkLocation()
    }, intervalMs)
  }

  /**
   * Stop the periodic location check
   */
  const stopPeriodicCheck = () => {
    if (checkIntervalId) {
      clearInterval(checkIntervalId)
      checkIntervalId = null
      addLog('Periodic check stopped')
    }
  }

  /**
   * Initialize the location service
   * Call this once when the app starts
   */
  const initialize = async () => {
    // Only run on client side
    if (typeof window === 'undefined') {
      addLog('Not in browser, skipping initialization')
      return
    }
    
    if (state.value.isInitialized) {
      addLog('Already initialized')
      return
    }

    addLog('Initializing location service...')
    state.value.isInitialized = true

    // Do initial location check
    await checkLocation(true)

    // Start periodic checks
    startPeriodicCheck()

    addLog('Initialization complete')
  }

  /**
   * Cleanup - call when app is being destroyed
   */
  const cleanup = () => {
    stopPeriodicCheck()
    state.value.isInitialized = false
    addLog('Cleaned up')
  }

  return {
    state: readonly(state),
    initialize,
    checkLocation,
    startPeriodicCheck,
    stopPeriodicCheck,
    cleanup,
    onLocationChange
  }
}
