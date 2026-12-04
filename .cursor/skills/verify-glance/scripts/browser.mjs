// Browser daemon for verify-glance. `serve` launches Chrome and listens on
// $GLANCE_VERIFY_HOME/browser.sock. Every other invocation is one JSON command
// to that socket. The daemon process is the one cleanup kills.
import { chromium } from 'playwright-core'
import fs from 'node:fs'
import net from 'node:net'
import path from 'node:path'

const home = process.env.GLANCE_VERIFY_HOME
const sockPath = path.join(home, 'browser.sock')
const evidence = process.env.GLANCE_VERIFY_EVIDENCE
const baseURL = process.env.GLANCE_VERIFY_URL
const skillDir = process.env.GLANCE_VERIFY_SKILL

function chromePath() {
  const candidates = [
    process.env.GLANCE_CHROME,
    '/opt/google/chrome/chrome',
    '/usr/bin/google-chrome-stable',
    '/usr/bin/google-chrome',
  ].filter(Boolean)
  for (const candidate of candidates) {
    if (fs.existsSync(candidate)) return candidate
  }
  throw new Error('google-chrome is not installed')
}

function parseArgs(argv) {
  const flags = {}
  const positional = []
  for (let i = 0; i < argv.length; i++) {
    const arg = argv[i]
    if (arg.startsWith('--')) {
      const key = arg.slice(2)
      const next = argv[i + 1]
      if (next === undefined || next.startsWith('--')) flags[key] = true
      else {
        flags[key] = next
        i++
      }
    } else positional.push(arg)
  }
  return { flags, positional }
}

function target(page, flags) {
  let loc
  if (flags.testid) loc = page.getByTestId(flags.testid)
  else if (flags.role) {
    const opts = flags.name ? { name: flags.name, exact: true } : undefined
    loc = page.getByRole(flags.role, opts)
  } else if (flags.selector) loc = page.locator(flags.selector)
  else if (flags.text) loc = page.getByText(flags.text, { exact: true })
  else throw new Error('pass --role and --name, --testid, --selector, or --text')
  if (flags.nth !== undefined && flags.nth !== true) loc = loc.nth(Number(flags.nth))
  return loc
}

async function assertTarget(page, flags) {
  const textOnly = flags.text && !flags.testid && !flags.role && !flags.selector
  if (textOnly) {
    const loc = page.getByText(flags.text, { exact: false }).first()
    const visible = await loc.isVisible().catch(() => false)
    if (flags.absent) {
      if (visible) throw new Error(`text still visible: ${flags.text}`)
      return
    }
    if (!visible) throw new Error(`text not visible: ${flags.text}`)
    return
  }
  const loc = target(page, flags)
  if (flags.absent) {
    const visible = await loc.isVisible().catch(() => false)
    if (visible) throw new Error('element still visible')
    return
  }
  await loc.waitFor({ state: 'visible', timeout: 10000 })
  if (flags.text) {
    const body = (await loc.innerText()).replace(/\s+/g, ' ').trim()
    if (!body.includes(flags.text)) throw new Error(`text ${JSON.stringify(body)} does not include ${JSON.stringify(flags.text)}`)
  }
  const className = async () => ((await loc.getAttribute('class')) || '').split(/\s+/).filter(Boolean)
  if (flags.class) {
    const cls = await className()
    if (!cls.includes(flags.class)) throw new Error(`class ${flags.class} missing from ${cls.join(' ')}`)
  }
  if (flags['lacks-class']) {
    const cls = await className()
    if (cls.includes(flags['lacks-class'])) throw new Error(`class ${flags['lacks-class']} still present`)
  }
  if (flags.value !== undefined && flags.value !== true) {
    const value = await loc.inputValue()
    if (value !== String(flags.value)) throw new Error(`value ${JSON.stringify(value)} != ${JSON.stringify(String(flags.value))}`)
  }
}

async function capture(page, name) {
  if (!evidence) throw new Error('GLANCE_VERIFY_EVIDENCE is unset')
  const ariaPath = path.join(evidence, `${name}.aria.txt`)
  const pngPath = path.join(evidence, `${name}.png`)
  fs.mkdirSync(path.dirname(ariaPath), { recursive: true })
  const title = await page.title()
  const url = page.url()
  const aria = await page.locator('body').ariaSnapshot()
  const text = `title: ${title}\nurl: ${url}\n---\n${aria.endsWith('\n') ? aria : aria + '\n'}`
  fs.writeFileSync(ariaPath, text)
  await page.screenshot({ path: pngPath, type: 'png' })
  return `${ariaPath}\n${pngPath}`
}

async function failureShot(page) {
  if (!page || !evidence) return
  try {
    fs.mkdirSync(evidence, { recursive: true })
    await page.screenshot({ path: path.join(evidence, 'last-failure.png'), type: 'png' })
  } catch {
    // The original error is the one that matters.
  }
}

function resolveFile(file) {
  if (path.isAbsolute(file)) return file
  const fromSkill = path.resolve(skillDir, file)
  if (fs.existsSync(fromSkill)) return fromSkill
  return fromSkill
}

async function swipe(page, loc, dx) {
  const box = await loc.boundingBox()
  if (!box) throw new Error('swipe target has no box')
  const x = box.x + Math.min(box.width / 2, 80)
  const y = box.y + box.height / 2
  const session = await page.context().newCDPSession(page)
  const point = (px, py) => ({ x: Math.round(px), y: Math.round(py), id: 1 })
  await session.send('Input.dispatchTouchEvent', { type: 'touchStart', touchPoints: [point(x, y)] })
  const steps = 8
  for (let i = 1; i <= steps; i++) {
    await session.send('Input.dispatchTouchEvent', {
      type: 'touchMove',
      touchPoints: [point(x + (dx * i) / steps, y)],
    })
  }
  await session.send('Input.dispatchTouchEvent', { type: 'touchEnd', touchPoints: [] })
  await session.detach()
}

async function handle(page, msg) {
  const flags = msg.flags || {}
  const positional = msg.positional || []
  switch (msg.cmd) {
    case 'ping':
      return 'ready'
    case 'open': {
      const dest = positional[0]
      if (!dest) throw new Error('open requires a path')
      const url = dest.startsWith('http') ? dest : baseURL + (dest.startsWith('/') ? dest : `/${dest}`)
      await page.goto(url, { waitUntil: 'domcontentloaded', timeout: 20000 })
      return page.url()
    }
    case 'click': {
      const loc = target(page, flags)
      await loc.click({ timeout: 10000 })
      if (flags['wait-text']) {
        await page.getByText(flags['wait-text'], { exact: false }).first().waitFor({ state: 'visible', timeout: 10000 })
      }
      if (flags['assert-testid'] || flags['assert-role']) {
        await assertTarget(page, {
          testid: flags['assert-testid'],
          role: flags['assert-role'],
          name: flags['assert-name'],
          class: flags['assert-class'],
          'lacks-class': flags['assert-lacks-class'],
        })
      }
      if (flags.capture) return capture(page, flags.capture)
      return ''
    }
    case 'fill': {
      if (flags.value === undefined || flags.value === true) throw new Error('fill requires --value')
      const loc = target(page, flags)
      await loc.fill(String(flags.value), { timeout: 10000 })
      return ''
    }
    case 'select': {
      if (flags.value === undefined || flags.value === true) throw new Error('select requires --value')
      const loc = target(page, flags)
      const done = page.waitForResponse(
        (response) => response.request().method() === 'POST' && response.url().includes('/api/config'),
        { timeout: 10000 },
      )
      await loc.selectOption(String(flags.value))
      const response = await done
      if (!response.ok()) throw new Error(`select save failed: HTTP ${response.status()}`)
      if (flags['wait-text']) {
        await page.getByText(flags['wait-text'], { exact: false }).first().waitFor({ state: 'visible', timeout: 10000 })
      }
      if (flags.capture) return capture(page, flags.capture)
      return ''
    }
    case 'upload': {
      if (!flags.file) throw new Error('upload requires --file')
      const loc = target(page, flags)
      const done = page.waitForResponse(
        (response) => response.request().method() === 'POST' && response.url().includes('/api/'),
        { timeout: 20000 },
      )
      await loc.setInputFiles(resolveFile(flags.file))
      const response = await done
      const body = await response.json()
      const errors = body && body.errors
      if (!response.ok() || (Array.isArray(errors) && errors.length > 0) || !body || !body.count) {
        throw new Error(`upload failed: HTTP ${response.status()} ${JSON.stringify(body)}`)
      }
      return `uploaded ${body.count}`
    }
    case 'swipe': {
      if (flags.dx === undefined || flags.dx === true) throw new Error('swipe requires --dx')
      const loc = target(page, flags)
      await loc.waitFor({ state: 'visible', timeout: 10000 })
      await swipe(page, loc, Number(flags.dx))
      return ''
    }
    case 'wait':
      await assertTarget(page, flags)
      return ''
    case 'assert':
      await assertTarget(page, flags)
      return ''
    case 'count': {
      const flagsNoNth = { ...flags }
      delete flagsNoNth.nth
      const count = await target(page, flagsNoNth).count()
      return String(count)
    }
    case 'capture': {
      const name = positional[0] || flags.path
      if (!name) throw new Error('capture requires a name')
      return capture(page, name)
    }
    case 'title':
      return await page.title()
    case 'url':
      return page.url()
    default:
      throw new Error(`unknown browser command ${msg.cmd}`)
  }
}

function client(msg) {
  return new Promise((resolve, reject) => {
    const socket = net.createConnection(sockPath)
    let buf = ''
    let settled = false
    const finish = (fn) => {
      if (settled) return
      settled = true
      clearTimeout(timer)
      socket.end()
      fn()
    }
    const timer = setTimeout(() => {
      socket.destroy()
      finish(() => reject(new Error('browser command timed out after 60s')))
    }, 60000)
    socket.on('error', (err) => {
      if (err.code === 'ENOENT' || err.code === 'ECONNREFUSED') {
        finish(() => reject(new Error('browser is not started. Run verify-glance browser start')))
      } else finish(() => reject(err))
    })
    socket.on('data', (chunk) => {
      buf += chunk
      const nl = buf.indexOf('\n')
      if (nl < 0) return
      const line = buf.slice(0, nl)
      try {
        const res = JSON.parse(line)
        if (!res.ok) finish(() => reject(new Error(res.error || 'browser command failed')))
        else finish(() => resolve(res.out || ''))
      } catch (err) {
        finish(() => reject(err))
      }
    })
    socket.write(JSON.stringify(msg) + '\n')
  })
}

async function serve() {
  fs.mkdirSync(home, { recursive: true })
  fs.rmSync(sockPath, { force: true })
  const chromeHome = path.join(home, 'chrome-home')
  fs.mkdirSync(chromeHome, { recursive: true })
  const browser = await chromium.launch({
    executablePath: chromePath(),
    headless: true,
    env: { ...process.env, HOME: chromeHome },
    args: [
      '--no-sandbox',
      '--disable-dev-shm-usage',
      '--disable-gpu',
      '--touch-events=enabled',
      '--window-size=1280,800',
      '--no-first-run',
      '--no-default-browser-check',
    ],
  })
  const context = await browser.newContext({
    viewport: { width: 1280, height: 800 },
    hasTouch: true,
  })
  const page = await context.newPage()
  page.on('pageerror', (err) => console.error(`pageerror: ${err}`))
  page.on('console', (msg) => {
    if (msg.type() === 'error') console.error(`console: ${msg.text()}`)
  })

  let chain = Promise.resolve()
  const server = net.createServer((socket) => {
    let buf = ''
    const got = new Promise((resolve) => {
      socket.on('data', (chunk) => {
        buf += chunk
        if (buf.includes('\n')) resolve()
      })
      socket.on('error', () => resolve())
    })
    chain = chain.then(() => onConnection(socket, got, () => buf)).catch((err) => console.error(err))
  })

  async function onConnection(socket, got, readBuf) {
    await got
    const line = readBuf().split('\n', 1)[0]
    let payload
    try {
      const msg = JSON.parse(line)
      const out = await handle(page, msg)
      payload = JSON.stringify({ ok: true, out: out ?? '' }) + '\n'
    } catch (err) {
      await failureShot(page)
      payload = JSON.stringify({ ok: false, error: String(err && err.stack ? err.stack : err) }) + '\n'
    }
    if (!socket.destroyed) socket.write(payload)
  }

  await new Promise((resolve, reject) => {
    server.listen(sockPath, () => resolve())
    server.on('error', reject)
  })
  console.log(`browser ready ${sockPath}`)

  const shutdown = async () => {
    server.close()
    try { await browser.close() } catch { /* already closed */ }
    process.exit(0)
  }
  process.on('SIGTERM', () => { void shutdown() })
  process.on('SIGINT', () => { void shutdown() })
}

const argv = process.argv.slice(2)
if (argv[0] === 'serve') {
  serve().catch((err) => {
    console.error(err && err.stack ? err.stack : err)
    process.exit(1)
  })
} else {
  const parsed = parseArgs(argv.slice(1))
  const msg = { cmd: argv[0], flags: parsed.flags, positional: parsed.positional }
  client(msg).then((out) => {
    if (out) process.stdout.write(out.endsWith('\n') ? out : `${out}\n`)
    process.exit(0)
  }).catch((err) => {
    console.error(`verify-glance: ${err.message || err}`)
    process.exit(1)
  })
}
