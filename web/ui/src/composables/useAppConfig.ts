import { moduleRegistry, type ModuleId } from '~/moduleRegistry'

export interface AppConfig {
  features?: {
    recipes?: boolean
    [key: string]: boolean | undefined
  }
  display: {
    defaultScreen: string
    screensaverTimeout: number
    screensaverModule: string
    dateTimeFormat: '12h' | '24h'
    autoRefreshInterval?: number
    debugMode?: boolean
  }
  modules: Record<ModuleId, {
    enabled: boolean
    tile?: string
    [key: string]: unknown
  }>
  screens: {
    enabled: string[]
    order: string[]
  }
}

// One poller for the whole page. Every caller shares these refs.
const config = ref<AppConfig | null>(null)
const loading = ref(true)
const error = ref<string | null>(null)
const isRefreshing = ref(false)

let consumers = 0
let timer: ReturnType<typeof setInterval> | null = null
let startPromise: Promise<void> | null = null

const loadConfig = async () => {
  try {
    loading.value = true
    error.value = null
    config.value = await $fetch<AppConfig>('/api/config')
  } catch (err) {
    error.value = 'Failed to load configuration'
    console.error('Config loading error:', err)
  } finally {
    loading.value = false
  }
}

const refreshConfig = async () => {
  if (isRefreshing.value) return
  try {
    isRefreshing.value = true
    const data = await $fetch<AppConfig>('/api/config')
    if (JSON.stringify(config.value) !== JSON.stringify(data)) {
      config.value = data
      console.log('Configuration refreshed automatically')
    }
  } catch (err) {
    console.error('Config refresh error:', err)
  } finally {
    isRefreshing.value = false
  }
}

const refreshIntervalMs = () => {
  const value = Number(config.value?.display?.autoRefreshInterval)
  return value > 0 ? value : 5000
}

const arm = () => {
  if (timer || consumers <= 0) return
  const intervalMs = refreshIntervalMs()
  timer = setInterval(() => {
    void refreshConfig()
  }, intervalMs)
  console.log(`Started auto-refresh every ${intervalMs}ms`)
}

const ensure = () => {
  if (timer || startPromise) return
  startPromise = (async () => {
    try {
      if (!config.value) await loadConfig()
    } finally {
      startPromise = null
      arm()
    }
  })()
}

const stopAutoRefresh = () => {
  if (!timer) return
  clearInterval(timer)
  timer = null
  console.log('Stopped auto-refresh')
}

const loadModuleConfig = async (moduleId: ModuleId) => {
  try {
    const response = await $fetch<{ module: string; config: unknown }>(`/api/config/${moduleId}`)
    return response.config
  } catch (err) {
    console.error(`Failed to load ${moduleId} config:`, err)
    return null
  }
}

const saveModuleConfig = async (moduleId: ModuleId, moduleConfig: unknown) => {
  try {
    await $fetch(`/api/config/${moduleId}`, {
      method: 'POST',
      body: moduleConfig,
    })
    await loadConfig()
  } catch (err) {
    console.error(`Failed to save ${moduleId} config:`, err)
    throw err
  }
}

const saveDisplaySettings = async (displayConfig: Partial<AppConfig['display']>) => {
  try {
    await $fetch('/api/config', {
      method: 'POST',
      body: { display: displayConfig },
    })
    await loadConfig()
  } catch (err) {
    console.error('Failed to save display settings:', err)
    throw err
  }
}

const getEnabledModules = () => {
  if (!config.value?.modules) return []
  return Object.entries(config.value.modules)
    .filter(([, moduleConfig]) => moduleConfig.enabled)
    .map(([moduleId, moduleConfig]) => ({
      id: moduleId as ModuleId,
      ...moduleRegistry[moduleId as ModuleId],
      config: moduleConfig,
    }))
}

const getModuleById = (id: ModuleId) => {
  if (!config.value?.modules?.[id]) return null
  return {
    id,
    ...moduleRegistry[id],
    config: config.value.modules[id],
  }
}

const isModuleEnabled = (id: ModuleId) => {
  return config.value?.modules[id]?.enabled ?? false
}

const getScreensaverModule = () => {
  if (!config.value) return null
  const screensaverModuleId = config.value.display.screensaverModule as ModuleId
  return getModuleById(screensaverModuleId)
}

const isFeatureEnabled = (featureId: string) => {
  return config.value?.features?.[featureId] ?? false
}

export const useGlanceConfig = () => {
  onMounted(() => {
    consumers++
    ensure()
  })

  onUnmounted(() => {
    consumers = Math.max(0, consumers - 1)
    if (consumers === 0) stopAutoRefresh()
  })

  return {
    config,
    loading: readonly(loading),
    error: readonly(error),
    isRefreshing: readonly(isRefreshing),
    loadConfig,
    refreshConfig,
    startAutoRefresh: (intervalMs?: number) => {
      stopAutoRefresh()
      const ms = intervalMs && intervalMs > 0 ? intervalMs : refreshIntervalMs()
      if (consumers <= 0) return
      timer = setInterval(() => {
        void refreshConfig()
      }, ms)
    },
    stopAutoRefresh,
    loadModuleConfig,
    saveModuleConfig,
    saveDisplaySettings,
    getEnabledModules,
    getModuleById,
    isModuleEnabled,
    getScreensaverModule,
    isFeatureEnabled,
  }
}
