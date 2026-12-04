import { ref, unref, watch, type Ref } from 'vue'

const states = new Map<string, Ref<unknown>>()

// Shared reactive slot, the same role Nuxt's useState played.
export function useState<T>(key: string, init: () => T): Ref<T> {
  const existing = states.get(key) as Ref<T> | undefined
  if (existing) return existing
  const created = ref(init()) as Ref<T>
  states.set(key, created)
  return created
}

export function definePageMeta(_meta?: unknown) {}

type FetchOptions = {
  method?: string
  body?: unknown
  query?: Record<string, unknown>
  headers?: HeadersInit
}

// Subset of ofetch used by the screens: JSON bodies, FormData, and query strings.
export async function $fetch<T = unknown>(url: string, opts: FetchOptions = {}): Promise<T> {
  const method = (opts.method || 'GET').toUpperCase()
  const headers = new Headers(opts.headers || {})
  let target = url
  if (opts.query) {
    const parsed = new URL(url, 'http://glance.local')
    for (const [key, value] of Object.entries(opts.query)) {
      if (value !== undefined && value !== null) parsed.searchParams.set(key, String(value))
    }
    target = parsed.pathname + parsed.search
  }
  let body: BodyInit | undefined
  if (opts.body != null && method !== 'GET' && method !== 'HEAD') {
    if (typeof FormData !== 'undefined' && opts.body instanceof FormData) {
      body = opts.body
    } else if (typeof opts.body === 'string') {
      body = opts.body
      if (!headers.has('Content-Type')) headers.set('Content-Type', 'text/plain')
    } else {
      body = JSON.stringify(opts.body)
      if (!headers.has('Content-Type')) headers.set('Content-Type', 'application/json')
    }
  }
  const response = await fetch(target, { method, headers, body })
  const text = await response.text()
  let data: unknown = null
  if (text) {
    try {
      data = JSON.parse(text)
    } catch {
      data = text
    }
  }
  if (!response.ok) {
    const record = data && typeof data === 'object' ? (data as Record<string, unknown>) : {}
    const message = String(record.error || record.message || response.statusText || 'request failed')
    const error = new Error(message) as Error & { status?: number; data?: unknown }
    error.status = response.status
    error.data = data
    throw error
  }
  return data as T
}

export async function useFetch(url: string) {
  const data = ref<unknown>(null)
  data.value = await $fetch(url)
  return { data }
}

type HeadInput = {
  title?: string | Ref<string>
  meta?: unknown[]
  link?: unknown[]
}

export function useHead(input: HeadInput) {
  const apply = () => {
    const title = unref(input.title)
    if (typeof title === 'string' && title) document.title = title
  }
  if (input.title && typeof input.title === 'object' && 'value' in input.title) {
    watch(input.title, apply, { immediate: true })
    return
  }
  apply()
}

export function navigateTo(to: string) {
  if (typeof window !== 'undefined') window.location.assign(to)
}
