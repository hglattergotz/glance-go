---
name: verify
description: Re-run the glance-go unit tests, the embedded screens, the data commands, and the healthcheck. Use after changing the CLI, the HTTP API, SQLite, config, backups, the Vue screens, or /api/health.
---

# Verify glance-go

The unit tests cover CLI parsing, config reads and writes, the SQLite schema and migrations, recipe tags, backup and restore, geocode retry, the weather cache key, calendar token caching, the HTTP routes, and the embedded Vue screens. They also replay the recorded Node HTTP contract and the ported backup, recipe-parser, recipe-repository, and composable cases. Re-run them from the repo root:

```bash
go test ./...
```

GitHub Actions workflow `.github/workflows/ci.yml` runs on pull requests and on pushes to `main`. It uses the Go version in `go.mod` and the module cache. `make check` is the same local gate:

- `gofmt -l` is empty
- `go vet ./...`
- `go build ./...`
- `golangci-lint run ./...` with `.golangci.yml` (govet, staticcheck, ineffassign, unused, gosimple). Install v1.61.0 so the binary matches CI.
- `go test -race -count=1 -covermode=atomic -coverprofile=coverage.out ./...`, then `scripts/coverage-summary` prints each package's coverage line

The `test` job installs `web/ui` with `npm ci` before `make check`. The `image` job runs `docker build` for the Dockerfile and does not push the image. Tests use local fakes. They do not call Google, OpenAI, or any other network service.

Expect every package to pass. `web/ui/node_modules` has to be present because `go test` runs the composable tests with `node --experimental-strip-types --test` inside `web/ui`. If `web/ui/node_modules/vue` is missing:

```bash
cd web/ui && npm ci
```

The contract fixture is `internal/contract/testdata/node-contract.json`. `go test ./internal/contract` replays it against the Go server. Google Weather, Geocoding, and OpenAI are stubbed from `internal/contract/testdata/upstream.json` on both sides. The test does not start Node and does not call Google or OpenAI. `internal/contract/testdata/divergences.json` lists the Go behaviors that stay different from the recording: stored equipment and notes, URL `source_type`, no mock calendar events, tag names that contain commas, and the health `environment`, `version`, and `commit` fields. Thumbnail bytes are not required to match. Timestamps are ignored. Node's extra `error` and `url` keys on error bodies are ignored.

A body that is not multipart is HTTP 400. `POST /api/slideshow/upload` says `No files provided`. `POST /api/recipe/create` says `No file provided`. Both use statusMessage `Server Error`. A tag name shorter than 2 characters, a gif on recipe create, and a recipe URL body with no `url` also use statusMessage `Server Error`, with the handler text in `message`. A created or renamed tag, and a suggested tag created by the first import, include `recipeCount`, the same field as `GET /api/recipe/tags`. A suggested tag that already exists omits `recipeCount`.

To record the fixture again, build the Node app (the glance repo, not this one) and run the recorder. `npm ci` there can fail when the lockfile is out of date; `npm install` is enough. The server is started with `stub-fetch.mjs` so those three hosts never leave the process. Calendar JWT is not stubbed; the recording uses the no-service-account paths.

```bash
cd /path/to/glance && npm install && npm run build
cd /path/to/glance-go
node internal/contract/record.mjs \
  --server /path/to/glance/.output/server/index.mjs \
  --out internal/contract/testdata/node-contract.json
go test ./...
```

The recorder writes a fresh data directory, serves `testdata/recipe-page.html` for URL import, and talks to the built server on `127.0.0.1:3512` with `TZ=UTC`. Pass `--base http://127.0.0.1:3512` instead of `--server` to record against a server you already started with `node --import internal/contract/stub-fetch.mjs`.

`glance thumbnails rebuild` writes a missing JPEG thumbnail under `slideshow/.thumbnails/` and leaves a thumbnail that already exists in place, including its filename. It prints `created N skipped N`. `POST /api/slideshow/upload` stores the original bytes and a JPEG thumbnail fitted inside 400×400 at quality 80, after EXIF rotation. GPS is reverse-geocoded when `google.apiKey` is set; a missing key leaves `geocode_status` pending.

`POST /api/recipe/create` and `POST /api/recipe/create-from-url` call OpenAI with the Node prompts, the same request payload, and the same normalisation. Imported recipes store equipment and notes. A URL import is stored as `source_type` `url`. A newly created suggested tag includes `recipeCount`. A suggested tag that already exists does not. There is no server-sent event stream. `GET /api/photos/refresh-stream` still answers `Photos module not implemented`.

Then run the server and the healthcheck against it. Use a free port if 3012 is taken. The data directory is empty at first, so the first `serve` creates `glance.db`.

```bash
go build -o /tmp/glance-go ./cmd/glance
data="$(mktemp -d)"
/tmp/glance-go serve --addr 127.0.0.1:3012 --data-dir "${data}" >/tmp/glance-go-serve.log 2>&1 &
pid=$!
trap 'kill "${pid}"' EXIT
ok=0
for _ in 1 2 3 4 5 6 7 8 9 10 11 12 13 14 15 16 17 18 19 20; do
  if /tmp/glance-go healthcheck --data-dir "${data}" --url http://127.0.0.1:3012/api/health 2>/dev/null; then
    ok=1
    break
  fi
  sleep 0.1
done
test "${ok}" -eq 1
```

Success is exit 0 and a line `ok`. Because `glance.db` is present, that healthcheck also opens the file and runs `SELECT 1`. The log line names the address and the data directory. These should also answer:

```bash
curl -fsS http://127.0.0.1:3012/ | grep -q "<title>Glance</title>"
curl -fsS http://127.0.0.1:3012/manage | grep -q "<title>Glance Management</title>"
curl -fsS http://127.0.0.1:3012/manage/clock | grep -q 'id="app"'
curl -fsS http://127.0.0.1:3012/api/health | grep -q '"status":"ok"'
curl -fsS http://127.0.0.1:3012/api/health | grep -q '"database":"ok"'
curl -fsS http://127.0.0.1:3012/api/health | grep -q '"version":'
curl -fsS http://127.0.0.1:3012/api/health | grep -q '"commit":'
```

`/` is the wall display and `/manage` is the console. Both are the Vite build of the Vue screens, not placeholders. The display bundle includes "No module assigned". The console bundle includes "Module Not Found" and "Settings saved successfully". Calendar week and day grids receive `weekStartDay` (`start-week-on-sunday`) and the clock `timeFormat` (`twelve-hour`). Each page polls `GET /api/config` from one shared timer, using `display.autoRefreshInterval` or 5000 ms.

The screen source is `web/ui`. Node is only needed to rebuild it. After a UI change:

```bash
cd web/ui && npm ci && npm run build
```

That writes `web/dist`, which `go test` and the binary embed. Then run `go test ./...` again.

`/api/health` is HTTP 503 with `checks.database` `error` when the database cannot be opened. `status` is `degraded` in that case, so the healthcheck fails.

With the server still up, these use the same data directory and must exit 0:

```bash
/tmp/glance-go config validate --data-dir "${data}" || true
printf '%s\n' '{"google":{"apiKey":""}}' > "${data}/config.json"
/tmp/glance-go config validate --data-dir "${data}"
/tmp/glance-go db check --data-dir "${data}"
/tmp/glance-go backup --data-dir "${data}"
/tmp/glance-go geocode retry --data-dir "${data}" --limit 1
```

`config validate` fails until `config.json` exists. `backup` prints a path under `backups/manual-`. `geocode retry` prints `skipped` when `google.apiKey` is empty. Do not `restore` while this server is running: it must refuse because the server holds `glance.lock`.

On an empty data directory, thumbnail rebuild prints `created 0 skipped 0`. A JSON body with no URL is HTTP 400, message `URL is required`, statusMessage `Server Error`. An upload that is not multipart is HTTP 400, message `No files provided`, statusMessage `Server Error`. A recipe create that is not multipart is HTTP 400, message `No file provided`, statusMessage `Server Error`.

```bash
/tmp/glance-go thumbnails rebuild --data-dir "${data}" | grep -qx "created 0 skipped 0"
code=$(curl -sS -o /tmp/glance-url.json -w "%{http_code}" -X POST http://127.0.0.1:3012/api/recipe/create-from-url -H 'content-type: application/json' -d '{}')
test "${code}" = "400"
grep -q "URL is required" /tmp/glance-url.json
grep -q '"statusMessage":"Server Error"' /tmp/glance-url.json
code=$(curl -sS -o /tmp/glance-upload.json -w "%{http_code}" -X POST http://127.0.0.1:3012/api/slideshow/upload)
test "${code}" = "400"
grep -q "No files provided" /tmp/glance-upload.json
grep -q '"statusMessage":"Server Error"' /tmp/glance-upload.json
code=$(curl -sS -o /tmp/glance-recipe.json -w "%{http_code}" -X POST http://127.0.0.1:3012/api/recipe/create -H 'content-type: text/plain' -d 'nope')
test "${code}" = "400"
grep -q "No file provided" /tmp/glance-recipe.json
grep -q '"statusMessage":"Server Error"' /tmp/glance-recipe.json
```

`glance version` prints `glance` and the build version. `glance --help` lists `serve`, `healthcheck`, `version`, `backup`, `restore`, `db check`, `geocode retry`, `thumbnails rebuild`, `config validate`, `recipe search`, `recipe create`, `recipe update`, and `recipe prompt`.

`glance recipe search` prints one JSON object per line (`id`, `title`, `tags`) for a case-insensitive title and body match. An empty query lists every recipe. `glance recipe create` reads recipe JSON from `--file` or stdin and writes it to the data directory. That is the primary path. `--url` POSTs the same JSON to `POST /api/recipe/json`. Neither path calls OpenAI or fetches a URL. `glance recipe update <id>` applies a partial JSON body with the `PUT /api/recipe/:id` field rules. `tagIds` replaces tags in one transaction. `glance recipe prompt` prints the ingestion prompt. `GET /llms.txt` serves the same instructions and that prompt.

Do not run `scripts/deploy-nas`. That deploys to the NAS. `scripts/install-cli` is local: it runs `go install` and symlinks the binary into `~/.local/bin`.
