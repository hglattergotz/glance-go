---
name: verify-glance
description: Drive the Glance wall at / and the management console at /manage in a real browser against a disposable data directory. Use when proving a user-visible change to the wall, display settings, the clock, recipe tags, or slideshow images.
---

# Verify Glance

Glance is one binary. A person uses the wall at `/` and the management console at `/manage`. The same binary is the operator CLI (`serve`, `healthcheck`, `version`, `backup`, `restore`, `db check`, `geocode retry`, `thumbnails rebuild`, `config validate`). This skill drives the two web surfaces. `.cursor/skills/verify/SKILL.md` re-runs the unit tests and the CLI health check; leave that skill in place. Do not run `scripts/deploy-nas`.

There is no login. Two instances can run together when each has its own `GLANCE_VERIFY_HOME`, evidence directory, and port. The default home is one instance. Launch refuses to start a second server into a home that already has state.

The helper is `.cursor/skills/verify-glance/scripts/verify-glance`. Run it from anywhere. It finds the checkout by its own path.

## Launch

From a checkout that contains `config.example.json`:

```bash
.cursor/skills/verify-glance/scripts/verify-glance launch
```

Launch builds `./cmd/glance` into the instance home, then starts that binary with its working directory set to the checkout:

```text
glance serve --addr 127.0.0.1:<free-port> --data-dir <home>/data
```

`DATABASE_PATH`, `GLANCE_DATA_DIR`, `GLANCE_ADDR`, and `GLANCE_ENV` are unset for that process. `--addr` and `--data-dir` are explicit, so a parent `PORT` or `HOST` does not move the socket. The data directory starts empty. `serve` creates it, opens `glance.db`, and runs the SQLite migrations before it listens. The first `GET /api/config` copies `config.example.json` into `<data-dir>/config.json` because the process cwd is the checkout. That seed is the usable config: screensaver timeout `300`, screensaver module `clock`, clock `timeFormat` `12h` on tile `small-1`, weather on `small-2`, calendar on `large`. The example Google API key and calendar service account are placeholders. Weather and calendar calls fail closed. Recipe import calls OpenAI and is not part of these journeys.

Launch picks a free port unless `GLANCE_VERIFY_PORT` is set. The default home is `/tmp/glance-verify`. Override it with `GLANCE_VERIFY_HOME`. The evidence directory defaults to `.cursor/skills/verify-glance/artifacts` and must not sit inside the home.

Ready is the last stdout line `ready`. Before that line, launch has seen all of these:

- the log line `glance serve: addr 127.0.0.1:<port> data-dir <data-dir>`
- `glance healthcheck --data-dir <data-dir> --url http://127.0.0.1:<port>/api/health` printing `ok`, which also opens `glance.db` and runs `SELECT 1`
- `GET /` containing `<title>Glance</title>`
- `GET /manage` containing `<title>Glance Management</title>`
- `GET /api/config` containing an integer `display.screensaverTimeout`

Stdout also prints `url`, `data-dir`, `pid`, `version`, and `evidence`. A database health check by itself is not ready: the seed config has to be on disk.

Launch does not start the browser. Drive does that. If launch fails, it kills the server it started and removes the home it created. Evidence already written outside the home is left alone.

## Doctor

```bash
.cursor/skills/verify-glance/scripts/verify-glance doctor
```

Doctor is read-only. Run it before a drive and whenever the instance looks wrong. It exits 0 only when every check passes, and the last stdout line is `ok`. It also prints:

- `url http://127.0.0.1:<port>`
- `data-dir <data-dir>`
- `pid <pid>`
- `version <glance version output>`
- `environment production`
- `database ok`

The checks are: the recorded pid is alive, its command is exactly `glance serve --addr <addr> --data-dir <data-dir>`, its cwd is this checkout, it holds the listen socket, `/proc/<pid>/exe version` matches the version recorded at launch, `healthcheck` prints `ok`, `glance.db` exists, `GET /api/health` is HTTP 200 with `"status":"ok"` and `"database":"ok"`, the response header `X-Glance-Environment` is `production`, both HTML documents have their unhydrated titles, and `config.json` has an integer `display.screensaverTimeout`. Doctor does not require that timeout to still be `300`. A drive may have changed it.

Doctor does not check the `DEV` badge. On `127.0.0.1` the console shows that badge even when the server environment is production. See Drive.

There is no auth to refresh.

## Drive

Read `.cursor/skills/verify-glance/features/README.md`, then the feature file. Run each feature against a fresh launch. The journeys mutate the seed.

Start the browser once per instance:

```bash
.cursor/skills/verify-glance/scripts/verify-glance browser start
```

That installs `playwright-core` with `npm ci --ignore-scripts` under `scripts/` when `node_modules/playwright-core` is missing, then launches system Chrome through Playwright. The binary it prefers is `/opt/google/chrome/chrome`, then `/usr/bin/google-chrome-stable`, then `/usr/bin/google-chrome`. Chrome is headless, viewport 1280×800, touch enabled, with `--no-sandbox` and `--disable-dev-shm-usage`. The daemon pid is `BROWSER_PID` in the instance state. Later browser commands talk to that daemon. They do not launch another Chrome.

`browser open` uses `domcontentloaded`. Do not wait for network idle. The console polls `GET /api/config` every `display.autoRefreshInterval` milliseconds, or 5000 when that value is missing, and the wall requests weather.

Stable handles on the console:

- Gear: `role=button` name `Open settings`, `data-testid=settings-button`. The first paint is a gear with no name and no click handler. Wait for `Open settings`.
- Header title: `data-testid=header-title`. Text is `Clock`, `Weather`, `Calendar`, `Recipes`, `Slideshow`, or `Settings`.
- Dev badge: `data-testid=dev-badge`, text `DEV`. Visible on `127.0.0.1` and `localhost`.
- Tabs: `role=button` name `Navigate to Clock`, `Navigate to Weather`, `Navigate to Calendar`, `Navigate to Recipes`, `Navigate to Slideshow`. Test ids `tab-clock`, `tab-weather`, `tab-calendar`, `tab-recipe`, `tab-slideshow`.
- Recipe sub-tabs: `Navigate to Import`, `Navigate to Tags`, `Navigate to Recipes`. Test ids `subtab-import`, `subtab-tags`, `subtab-recipes`.
- Slideshow sub-tabs: `Navigate to Settings`, `Navigate to Manage Images`. Test ids `subtab-settings`, `subtab-images`.
- Screensaver timeouts: `data-testid=timeout-option-180` (`3 min`), `timeout-option-300` (`5 min`), `timeout-option-420` (`7 min`), `timeout-option-600` (`10 min`).
- Screensaver module: `data-testid=screensaver-module-select`, values `clock` and `slideshow`.
- Clock format buttons: names `12 Hour (AM/PM)` and `24 Hour`.
- Saved toast text: `Settings saved successfully!`. On the settings page the node is `data-testid=success-toast`. It is removed after 3 seconds.
- Wall dots: `button.dot-nav`. They have no accessible name. `browser count --selector "button.dot-nav"` and `browser click --selector "button.dot-nav" --nth <n>` with `--nth` zero-based.
- Clock on the wall: `.clock-date`, and `.clock-period` only in 12-hour format.
- Tag composer: button `+ Add Tag`, `input[placeholder="Enter tag name..."]`, button `Add`.
- Tag row actions, after a touch swipe: `.tag-action-edit`, `.tag-action-delete`. Those buttons have no accessible name.
- Slideshow file input: `input[type="file"][accept="image/*"]`.
- Uploaded image: `role=img` name `glance-verify.png` when the fixture name is free.

`browser click` can take `--wait-text`, `--assert-testid`, `--assert-role`, `--assert-name`, `--assert-class`, and `--capture <name>`. The capture runs in that same call, after the wait, so a 3-second toast is still on screen. `--capture display-settings/saved` writes `display-settings/saved.aria.txt` and `display-settings/saved.png` under the evidence directory.

`browser select --testid screensaver-module-select --value slideshow` waits for the `POST /api/config` that the change handler sends. `browser upload` sets the file on the input, waits for the next `POST /api/`, and exits non-zero when the JSON body has `errors` or a zero `count`. `browser swipe --text weeknight --dx -140` sends a touch drag. Tag edit and delete listen only to touch events.

The console's `useEnvironment` treats hostname `127.0.0.1` and `localhost` as development. Drives against this skill's URL show an orange header and the `DEV` badge. That is the host check in `web/ui/src/composables/useEnvironment.ts`. It is not `GLANCE_ENV`. Doctor still requires the server header `X-Glance-Environment: production`.

After Vue boots, `browser title` is not the raw HTML title. The wall becomes `Glance - Information Hub`. The console becomes `<Module> Configuration`, from `useHead` in `web/ui/src/pages/manage/[module].vue`, and it stays that title while Settings is open.

## Evidence

Proof artifacts go to the evidence directory printed by launch and by:

```bash
.cursor/skills/verify-glance/scripts/verify-glance evidence
```

The default is `.cursor/skills/verify-glance/artifacts/` in the checkout. That directory is gitignored. Cleanup never deletes it.

A UI proof records the action and the state it caused:

- `<feature>/saved.aria.txt` and `<feature>/saved.png`, written by one `--capture` or `browser capture` while the result of the action is on screen. The aria file starts with `title:` and `url:` lines, then a Playwright ARIA snapshot of `body`. The screenshot is the 1280×800 viewport, so the console header or the wall clock is in the frame.
- A second view of the same fact after a fresh navigation: `<feature>/reloaded.aria.txt` and `<feature>/reloaded.png`, or a return to the wall.
- The side effect beside the pixels. `config get` prints a JSON value from `config.json`. `tags` prints tag names from `glance.db`. `files <dir>` lists file names in that directory under the data dir. Redirect those commands into the evidence directory when the feature file says to.

Do not prove a screen by calling an internal setter or a test-only route. `POST /api/config` and `POST /api/recipe/tags/create` are what the buttons already call; the drive uses the buttons. Weather and recipe import reach Google and OpenAI. Those failures are real. Do not stub them in this skill. The seeded journeys avoid them: the clock tile, display settings, tag create, and a GPS-free slideshow upload.

`fixtures/glance-verify.png` is an 8×8 PNG with no GPS, kept so the slideshow journey has a file to choose. It is verification scaffolding, not user data. Cleanup does not remove it.

A failed browser command writes `last-failure.png` in the evidence root and leaves the server up. Fix the cause, then run cleanup before the next launch into that home.

## Cleanup

```bash
.cursor/skills/verify-glance/scripts/verify-glance cleanup
```

Cleanup reads the state file and signals only those pids: the browser daemon, the Chrome pid the daemon recorded in `<home>/chrome.pid`, and the `glance serve` pid. It then removes `GLANCE_VERIFY_HOME`. It does not signal processes by name. It does not remove the evidence directory. If that directory were inside the home, cleanup exits 1 and deletes nothing.

Run cleanup after a failed launch or a failed drive before starting again, so a dead pid and a full port are not left behind. A second cleanup prints `nothing to clean` when the state file is already gone.

After cleanup, the evidence files from the drive must still be at the paths the feature file named.

## Helpers

The executable is `.cursor/skills/verify-glance/scripts/verify-glance`. Browser commands go to `.cursor/skills/verify-glance/scripts/browser.mjs`, which `browser start` launches. Install its dependency, when the skill has not yet, with:

```bash
cd .cursor/skills/verify-glance/scripts && npm ci --ignore-scripts
```

`browser start` runs that install itself when `node_modules/playwright-core` is absent.

```bash
.cursor/skills/verify-glance/scripts/verify-glance launch
.cursor/skills/verify-glance/scripts/verify-glance doctor
.cursor/skills/verify-glance/scripts/verify-glance url
.cursor/skills/verify-glance/scripts/verify-glance evidence
.cursor/skills/verify-glance/scripts/verify-glance config get display.screensaverTimeout
.cursor/skills/verify-glance/scripts/verify-glance tags
.cursor/skills/verify-glance/scripts/verify-glance files slideshow
.cursor/skills/verify-glance/scripts/verify-glance browser start
.cursor/skills/verify-glance/scripts/verify-glance browser open /manage
.cursor/skills/verify-glance/scripts/verify-glance browser click --role button --name "Open settings"
.cursor/skills/verify-glance/scripts/verify-glance browser select --testid screensaver-module-select --value slideshow
.cursor/skills/verify-glance/scripts/verify-glance browser fill --selector 'input[placeholder="Enter tag name..."]' --value "Weeknight"
.cursor/skills/verify-glance/scripts/verify-glance browser upload --selector 'input[type="file"][accept="image/*"]' --file fixtures/glance-verify.png
.cursor/skills/verify-glance/scripts/verify-glance browser swipe --text weeknight --dx -140
.cursor/skills/verify-glance/scripts/verify-glance browser wait --text "Display Settings"
.cursor/skills/verify-glance/scripts/verify-glance browser assert --testid timeout-option-180 --class bg-blue-500
.cursor/skills/verify-glance/scripts/verify-glance browser count --selector "button.dot-nav"
.cursor/skills/verify-glance/scripts/verify-glance browser capture display-settings/saved
.cursor/skills/verify-glance/scripts/verify-glance browser title
.cursor/skills/verify-glance/scripts/verify-glance browser url
.cursor/skills/verify-glance/scripts/verify-glance cleanup
```

`--nth` is zero-based. `--file` is absolute, or relative to the skill directory. `config get` prints `missing` when the key is absent. `tags` prints one stored name per line. `files` prints file names in that directory only, not in subdirectories.

## Maintenance

When the screens change, run `/maintain-verification-skill` so this map stays honest.
