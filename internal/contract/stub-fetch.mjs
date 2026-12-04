// Preload for the Node server. Replaces global fetch for Google Weather,
// Google Geocoding, and OpenAI. Every other URL, including recipe pages, is
// left to the real fetch. Calendar JWT uses node:https and is not stubbed.
import { readFileSync } from 'node:fs'
import { dirname, join } from 'node:path'
import { fileURLToPath } from 'node:url'

const upstream = JSON.parse(readFileSync(join(dirname(fileURLToPath(import.meta.url)), 'testdata/upstream.json'), 'utf8'))
const original = globalThis.fetch

function jsonResponse(body) {
  return new Response(JSON.stringify(body), {
    status: 200,
    headers: { 'content-type': 'application/json' },
  })
}

function chat(content) {
  const text = typeof content === 'string' ? content : JSON.stringify(content)
  return {
    id: 'chatcmpl-stub',
    object: 'chat.completion',
    created: 1,
    model: 'gpt-test',
    choices: [{
      index: 0,
      message: { role: 'assistant', content: text },
      finish_reason: 'stop',
    }],
  }
}

function requestURL(input) {
  if (typeof input === 'string') return input
  if (input instanceof URL) return input.toString()
  if (input && typeof input.url === 'string') return input.url
  return ''
}

globalThis.fetch = async (input, init) => {
  const url = requestURL(input)
  if (url.includes('weather.googleapis.com')) {
    if (url.includes('/forecast/hours')) return jsonResponse(upstream.hourly)
    if (url.includes('/forecast/days')) return jsonResponse(upstream.daily)
    return jsonResponse(upstream.current)
  }
  if (url.includes('maps.googleapis.com/maps/api/geocode')) {
    const parsed = new URL(url)
    const address = (parsed.searchParams.get('address') || '').toLowerCase()
    const latlng = parsed.searchParams.get('latlng') || ''
    if (address.includes('nowhere') || latlng.startsWith('0,0') || latlng.startsWith('0.0,0')) {
      return jsonResponse(upstream.geocodeZero)
    }
    return jsonResponse(upstream.geocodeOK)
  }
  if (url.includes('api.openai.com') || url.includes('/chat/completions')) {
    const raw = init && init.body != null ? String(init.body) : ''
    let content = upstream.recipe
    if (raw.includes('OCR assistant')) content = upstream.ocr
    else if (raw.includes('recipe detection assistant')) content = upstream.detection
    return jsonResponse(chat(content))
  }
  return original(input, init)
}
