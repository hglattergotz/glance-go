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
const isRefreshing = ref(false)

let consumers = 0
let timer: ReturnType<typeof setInterval> | null = null
let startPromise: Promise<void> | null = null

const loadConfig = async () => {
  try {
    loading.value = true
    config.value = await $fetch<AppConfig>('/api/config')
  } catch (err) {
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

// Reload even when the save fails, so forms show what is stored rather than what was attempted.
const saveModuleConfig = async (moduleId: ModuleId, moduleConfig: unknown) => {
  try {
    await $fetch(`/api/config/${moduleId}`, {
      method: 'POST',
      body: moduleConfig,
    })
  } finally {
    await loadConfig()
  }
}

const saveDisplaySettings = async (displayConfig: Partial<AppConfig['display']>) => {
  try {
    await $fetch('/api/config', {
      method: 'POST',
      body: { display: displayConfig },
    })
  } finally {
    await loadConfig()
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
    saveModuleConfig,
    saveDisplaySettings,
    getEnabledModules,
    getModuleById,
    getScreensaverModule,
    isFeatureEnabled,
  }
}
