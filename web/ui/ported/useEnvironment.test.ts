import { describe, it, afterEach } from 'node:test'
import assert from 'node:assert/strict'
import { detectEnvironmentFromUrl, ENVIRONMENTS } from '../src/composables/useEnvironment.ts'

const DEV_URL = 'http://aidas-macbook-pro.giraffa-skilift.ts.net:3003'
const PROD_URL = 'https://ggvault.giraffa-skilift.ts.net'

function setLocation(url: string) {
  const parsed = new URL(url)
  Object.defineProperty(globalThis, 'window', {
    value: {
      location: {
        host: parsed.host,
        hostname: parsed.hostname,
        origin: parsed.origin,
        port: parsed.port,
      },
    },
    writable: true,
    configurable: true,
  })
}

function clearWindow() {
  Reflect.deleteProperty(globalThis, 'window')
}

function mulberry32(seed: number) {
  let a = seed >>> 0
  return () => {
    a = (a + 0x6d2b79f5) | 0
    let t = Math.imul(a ^ (a >>> 15), 1 | a)
    t = (t + Math.imul(t ^ (t >>> 7), 61 | t)) ^ t
    return ((t ^ (t >>> 14)) >>> 0) / 4294967296
  }
}

describe('detectEnvironmentFromUrl', () => {
  afterEach(() => {
    clearWindow()
  })

  it('defaults to production during SSR, when there is no window', () => {
    clearWindow()
    assert.equal(typeof (globalThis as { window?: unknown }).window, 'undefined')
    assert.equal(detectEnvironmentFromUrl(), 'production')
  })

  it('detects development from the configured development URL', () => {
    setLocation(DEV_URL)
    assert.equal(detectEnvironmentFromUrl(), 'development')
  })

  it('detects development from the development host over a different scheme', () => {
    setLocation('https://aidas-macbook-pro.giraffa-skilift.ts.net:3003')
    assert.equal(detectEnvironmentFromUrl(), 'development')
  })

  it('detects development on localhost', () => {
    setLocation('http://localhost')
    assert.equal(detectEnvironmentFromUrl(), 'development')
  })

  it('detects development on 127.0.0.1', () => {
    setLocation('http://127.0.0.1')
    assert.equal(detectEnvironmentFromUrl(), 'development')
  })

  it('detects development on any host served from the dev port 3003', () => {
    setLocation('http://some-other-box.local:3003')
    assert.equal(detectEnvironmentFromUrl(), 'development')
  })

  it('detects production from the configured production URL', () => {
    setLocation(PROD_URL)
    assert.equal(detectEnvironmentFromUrl(), 'production')
  })

  it('falls back to production for an unrecognised host', () => {
    setLocation('https://example.com')
    assert.equal(detectEnvironmentFromUrl(), 'production')
  })

  it('returns production for any host that is neither a dev host nor on the dev port', () => {
    const rand = mulberry32(11)
    const devHost = new URL(DEV_URL).hostname
    for (let i = 0; i < 100; i++) {
      const hostname = `h${Math.floor(rand() * 1e6)}.example.com`
      let port = 1024 + Math.floor(rand() * (65535 - 1024))
      if (port === 3003) port = 3004
      assert.notEqual(hostname, 'localhost')
      assert.notEqual(hostname, '127.0.0.1')
      assert.notEqual(hostname, devHost)
      setLocation(`http://${hostname}:${port}`)
      assert.equal(detectEnvironmentFromUrl(), 'production')
    }
    setLocation('http://aidas-macbook-pro.giraffa-skilift.ts.net')
    assert.equal(detectEnvironmentFromUrl(), 'production')
  })

  it('returns an id that is always one of the known environments', () => {
    const known = ENVIRONMENTS.map((env) => env.id)
    const rand = mulberry32(12)
    for (let i = 0; i < 100; i++) {
      const port = 1 + Math.floor(rand() * 65534)
      const host = i % 5 === 0 ? 'localhost' : `box${i}.example.com`
      const scheme = i % 2 === 0 ? 'http' : 'https'
      setLocation(`${scheme}://${host}:${port}/path`)
      assert.ok(known.includes(detectEnvironmentFromUrl()))
    }
  })
})

describe('ENVIRONMENTS', () => {
  it('exposes exactly the production and development environments', () => {
    assert.deepEqual(ENVIRONMENTS.map((env) => env.id), ['production', 'development'])
  })
})
