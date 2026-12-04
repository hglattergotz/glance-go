// Record HTTP responses from a built glance Node server.
// Google Weather, Geocoding, and OpenAI are stubbed by stub-fetch.mjs.
//
//   node internal/contract/record.mjs \
//     --server /path/to/glance/.output/server/index.mjs \
//     --out internal/contract/testdata/node-contract.json
//
// --base http://127.0.0.1:3512 records against a server that is already
// running with this preload, TZ=UTC, and testdata/seed.json as data/config.json.
import { spawn } from 'node:child_process'
import { createHash } from 'node:crypto'
import { createServer } from 'node:http'
import { mkdtempSync, mkdirSync, readFileSync, rmSync, writeFileSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { dirname, join, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'

const here = dirname(fileURLToPath(import.meta.url))
const seed = JSON.parse(readFileSync(join(here, 'testdata/seed.json'), 'utf8'))
const pageHTML = readFileSync(join(here, 'testdata/recipe-page.html'))
const png = Buffer.from('iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mP8z8BQDwAEhQGAhKmMIQAAAABJRU5ErkJggg==', 'base64')
const recipeText = 'Sunday pancakes\n1 cup flour\nMix until smooth and cook on a griddle until both sides are golden.\n'

function args() {
  let server = ''
  let base = ''
  let out = join(here, 'testdata/node-contract.json')
  const argv = process.argv.slice(2)
  for (let i = 0; i < argv.length; i++) {
    if (argv[i] === '--server') server = argv[++i]
    else if (argv[i] === '--base') base = argv[++i]
    else if (argv[i] === '--out') out = argv[++i]
    else throw new Error('unknown argument ' + argv[i])
  }
  if (!server && !base) throw new Error('--server or --base is required')
  return { server, base, out: resolve(out) }
}

function filePart(name, filename, type, body) {
  return { name, filename, type, body: Buffer.from(body).toString('base64') }
}

function cases() {
  return [
    { id: 'health', method: 'GET', path: '/api/health' },
    { id: 'photos-refresh', method: 'GET', path: '/api/photos/refresh-stream' },
    { id: 'missing-route', method: 'GET', path: '/api/not-a-route' },
    { id: 'config', method: 'GET', path: '/api/config' },
    { id: 'config-clock', method: 'GET', path: '/api/config/clock' },
    { id: 'weather', method: 'GET', path: '/api/weather' },
    { id: 'geocode-forward', method: 'POST', path: '/api/weather/geocode', json: { address: 'Asheville, NC' } },
    { id: 'geocode-reverse', method: 'POST', path: '/api/weather/geocode', json: { latitude: 35.6, longitude: -82.5 } },
    { id: 'geocode-zero', method: 'POST', path: '/api/weather/geocode', json: { address: 'nowhere' } },
    { id: 'geocode-zero-reverse', method: 'POST', path: '/api/weather/geocode', json: { latitude: 0, longitude: 0 } },
    { id: 'geocode-empty', method: 'POST', path: '/api/weather/geocode', json: {} },
    { id: 'geocode-bad-types', method: 'POST', path: '/api/weather/geocode', json: { latitude: 'x', longitude: 1 } },
    { id: 'geocode-invalid', method: 'POST', path: '/api/weather/geocode', json: { latitude: 100, longitude: 0 } },
    { id: 'weather-location', method: 'POST', path: '/api/weather/location', json: { latitude: 35.6, longitude: -82.5, city: 'Asheville', state: 'NC', country: 'US' } },
    { id: 'calendar', method: 'GET', path: '/api/calendar' },
    { id: 'calendar-events', method: 'GET', path: '/api/calendar/events' },
    { id: 'config-clear-key', method: 'POST', path: '/api/config', json: { google: { apiKey: '' } } },
    { id: 'weather-no-key', method: 'GET', path: '/api/weather' },
    { id: 'geocode-no-key', method: 'POST', path: '/api/weather/geocode', json: { address: 'Asheville, NC' } },
    { id: 'config-restore-key', method: 'POST', path: '/api/config', json: { google: { apiKey: 'g-test' } } },
    { id: 'slideshow-upload', method: 'POST', path: '/api/slideshow/upload', multipart: [filePart('file_0', 'dot.png', 'image/png', png)] },
    { id: 'slideshow-images', method: 'GET', path: '/api/slideshow/images' },
    { id: 'slideshow-image', method: 'GET', path: '/api/slideshow/image/dot.png' },
    { id: 'slideshow-thumbnail', method: 'GET', path: '/api/slideshow/thumbnail/dot.png' },
    { id: 'slideshow-delete-missing', method: 'POST', path: '/api/slideshow/delete', json: { filenames: ['missing.png'] } },
    { id: 'slideshow-upload-fields', method: 'POST', path: '/api/slideshow/upload', multipart: [{ name: 'note', body: 'hello' }] },
    { id: 'slideshow-upload-raw', method: 'POST', path: '/api/slideshow/upload', raw: 'nope', contentType: 'text/plain' },
    { id: 'recipe-create-text', method: 'POST', path: '/api/recipe/create', multipart: [filePart('file_0', 'recipe.txt', 'text/plain', Buffer.from(recipeText))] },
    { id: 'recipe-list', method: 'GET', path: '/api/recipe' },
    { id: 'recipe-list-letter', method: 'GET', path: '/api/recipe?letter=P' },
    { id: 'recipe-list-time', method: 'GET', path: '/api/recipe?maxTime=20' },
    { id: 'recipe-get', method: 'GET', path: '/api/recipe/1' },
    { id: 'recipe-put', method: 'PUT', path: '/api/recipe/1', json: { title: 'Pancakes updated' } },
    { id: 'tags-list', method: 'GET', path: '/api/recipe/tags' },
    { id: 'tags-create', method: 'POST', path: '/api/recipe/tags/create', json: { name: 'eggs, bacon' } },
    { id: 'tags-create-short', method: 'POST', path: '/api/recipe/tags/create', json: { name: 'x' } },
    { id: 'recipe-tags-put', method: 'PUT', path: '/api/recipe/1/tags', json: { tagIds: [2] } },
    { id: 'recipe-get-comma-tag', method: 'GET', path: '/api/recipe/1' },
    { id: 'recipe-list-tag', method: 'GET', path: '/api/recipe?tags=2' },
    { id: 'tags-delete-in-use', method: 'DELETE', path: '/api/recipe/tags/2' },
    { id: 'tags-rename', method: 'PUT', path: '/api/recipe/tags/2', json: { name: 'eggs and bacon' } },
    { id: 'tags-delete-force', method: 'DELETE', path: '/api/recipe/tags/2?force=true' },
    { id: 'recipe-detect-text', method: 'POST', path: '/api/recipe/create', multipart: [{ name: 'detectOnly', body: 'true' }, filePart('file_0', 'recipe.txt', 'text/plain', Buffer.from(recipeText))] },
    { id: 'recipe-detect-image', method: 'POST', path: '/api/recipe/create', multipart: [{ name: 'detectOnly', body: 'true' }, filePart('file_0', 'page.png', 'image/png', png)] },
    { id: 'recipe-create-gif', method: 'POST', path: '/api/recipe/create', multipart: [filePart('file_0', 'a.gif', 'image/gif', Buffer.from('GIF89a'))] },
    { id: 'recipe-create-url', method: 'POST', path: '/api/recipe/create-from-url', json: { url: '{{page}}' } },
    { id: 'recipe-create-url-missing', method: 'POST', path: '/api/recipe/create-from-url', json: {} },
    { id: 'recipe-create-raw', method: 'POST', path: '/api/recipe/create', raw: 'nope', contentType: 'text/plain' },
    { id: 'config-clock-post', method: 'POST', path: '/api/config/clock', json: { timeFormat: '12h' } },
    { id: 'config-clock-after', method: 'GET', path: '/api/config/clock' },
    { id: 'config-after', method: 'GET', path: '/api/config' },
    { id: 'recipe-delete', method: 'DELETE', path: '/api/recipe/1' },
    { id: 'slideshow-delete', method: 'POST', path: '/api/slideshow/delete', json: { filenames: ['dot.png'] } },
  ]
}

function magic(buf) {
  if (buf.length >= 3 && buf[0] === 0xff && buf[1] === 0xd8 && buf[2] === 0xff) return 'jpeg'
  if (buf.length >= 8 && buf[0] === 0x89 && buf[1] === 0x50 && buf[2] === 0x4e && buf[3] === 0x47) return 'png'
  if (buf.length >= 6 && buf.subarray(0, 6).toString() === 'GIF89a') return 'gif'
  return 'bytes'
}

function stripStack(value) {
  if (Array.isArray(value)) return value.map(stripStack)
  if (value && typeof value === 'object') {
    const out = {}
    for (const [key, item] of Object.entries(value)) {
      if (key === 'stack') continue
      out[key] = stripStack(item)
    }
    return out
  }
  return value
}

async function send(base, pageURL, c) {
  const headers = {}
  let body
  if (c.json) {
    headers['content-type'] = 'application/json'
    body = JSON.stringify(c.json).replaceAll('{{page}}', pageURL)
  } else if (c.raw != null) {
    headers['content-type'] = c.contentType || 'text/plain'
    body = c.raw
  } else if (c.multipart) {
    const form = new FormData()
    for (const part of c.multipart) {
      if (part.filename) {
        const bytes = Buffer.from(part.body, 'base64')
        form.append(part.name, new Blob([bytes], { type: part.type || 'application/octet-stream' }), part.filename)
      } else {
        form.append(part.name, part.body)
      }
    }
    body = form
  }
  const res = await fetch(base + c.path, { method: c.method, headers, body })
  const buf = Buffer.from(await res.arrayBuffer())
  const recorded = {
    id: c.id,
    method: c.method,
    path: c.path,
    status: res.status,
  }
  if (c.json) recorded.json = c.json
  if (c.raw != null) {
    recorded.raw = c.raw
    recorded.contentType = c.contentType || 'text/plain'
  }
  if (c.multipart) recorded.multipart = c.multipart
  const type = res.headers.get('content-type') || ''
  const cache = res.headers.get('cache-control') || ''
  const looksJSON = type.includes('json') || buf[0] === 0x7b || buf[0] === 0x5b
  if (looksJSON) {
    recorded.response = stripStack(JSON.parse(buf.toString('utf8')))
  } else {
    recorded.headers = {}
    if (type) recorded.headers['content-type'] = type
    if (cache) recorded.headers['cache-control'] = cache
    recorded.bodyKind = magic(buf)
    recorded.bodySha256 = createHash('sha256').update(buf).digest('hex')
    recorded.compareBody = !c.path.includes('/thumbnail/')
  }
  return recorded
}

async function waitFor(base, child, log) {
  const deadline = Date.now() + 90000
  let last = ''
  while (Date.now() < deadline) {
    if (child && child.exitCode != null) {
      throw new Error('server exited ' + child.exitCode + '\n' + log())
    }
    try {
      const res = await fetch(base + '/api/health')
      if (res.status === 200 || res.status === 503) return
      last = String(res.status)
    } catch (err) {
      last = err instanceof Error ? err.message : String(err)
    }
    await new Promise((r) => setTimeout(r, 200))
  }
  throw new Error('server did not answer /api/health (' + last + ')\n' + log())
}

async function startServer(serverPath) {
  const work = mkdtempSync(join(tmpdir(), 'glance-contract-'))
  mkdirSync(join(work, 'data'), { recursive: true })
  writeFileSync(join(work, 'data/config.json'), JSON.stringify(seed, null, 2))
  const port = 3512
  let output = ''
  const child = spawn(process.execPath, ['--import', join(here, 'stub-fetch.mjs'), resolve(serverPath)], {
    cwd: work,
    env: {
      ...process.env,
      HOST: '127.0.0.1',
      PORT: String(port),
      NITRO_HOST: '127.0.0.1',
      NITRO_PORT: String(port),
      NODE_ENV: 'production',
      TZ: 'UTC',
    },
    stdio: ['ignore', 'pipe', 'pipe'],
  })
  child.stdout.on('data', (chunk) => { output += chunk })
  child.stderr.on('data', (chunk) => { output += chunk })
  const base = `http://127.0.0.1:${port}`
  try {
    await waitFor(base, child, () => output.slice(-4000))
  } catch (err) {
    child.kill('SIGTERM')
    rmSync(work, { recursive: true, force: true })
    throw err
  }
  return {
    base,
    stop() {
      child.kill('SIGTERM')
      rmSync(work, { recursive: true, force: true })
    },
  }
}

async function main() {
  const { server, base: given, out } = args()
  let base = given
  let stop = () => {}
  if (server) {
    const started = await startServer(server)
    base = started.base
    stop = started.stop
  }
  const pageServer = createServer((req, res) => {
    res.writeHead(200, { 'content-type': 'text/html; charset=utf-8' })
    res.end(pageHTML)
  })
  await new Promise((resolveListen) => pageServer.listen(0, '127.0.0.1', resolveListen))
  const pageURL = `http://127.0.0.1:${pageServer.address().port}/recipe`
  try {
    const recorded = []
    for (const c of cases()) {
      recorded.push(await send(base, pageURL, c))
      process.stderr.write(c.id + ' ' + recorded[recorded.length - 1].status + '\n')
    }
    writeFileSync(out, JSON.stringify({ seed, cases: recorded }, null, 2) + '\n')
    process.stderr.write('wrote ' + out + '\n')
  } finally {
    pageServer.close()
    stop()
  }
}

main().catch((err) => {
  console.error(err instanceof Error ? err.stack || err.message : err)
  process.exit(1)
})
