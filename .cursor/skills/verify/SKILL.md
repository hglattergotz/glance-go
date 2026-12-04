---
name: verify
description: Re-run the glance-go unit tests, the embedded screens, the data commands, and the healthcheck. Use after changing the CLI, the HTTP API, SQLite, config, backups, the Vue screens, or /api/health.
---

# Verify glance-go

The unit tests cover CLI parsing, config reads and writes, the SQLite schema and migrations, recipe tags, backup and restore, geocode retry, the weather cache key, calendar token caching, the HTTP routes, and the embedded Vue screens. Re-run them from the repo root:

```bash
go test ./...
```

Expect every package to pass.

`glance thumbnails rebuild` writes a missing JPEG thumbnail under `slideshow/.thumbnails/` and leaves a thumbnail that already exists in place, including its filename. It prints `created N skipped N`. `POST /api/slideshow/upload` stores the original bytes and a JPEG thumbnail fitted inside 400×400 at quality 80, after EXIF rotation. GPS is reverse-geocoded when `google.apiKey` is set; a missing key leaves `geocode_status` pending.

`POST /api/recipe/create` and `POST /api/recipe/create-from-url` call OpenAI with the Node prompts, the same request payload, and the same normalisation. Imported recipes store equipment and notes. A URL import is stored as `source_type` `url`. There is no server-sent event stream. `GET /api/photos/refresh-stream` still answers `Photos module not implemented`.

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

On an empty data directory, thumbnail rebuild prints `created 0 skipped 0`. A JSON body with no URL is HTTP 400 and says `URL is required`. An upload that is not multipart is HTTP 500 and says `Failed to upload images`.

```bash
/tmp/glance-go thumbnails rebuild --data-dir "${data}" | grep -qx "created 0 skipped 0"
code=$(curl -sS -o /tmp/glance-url.json -w "%{http_code}" -X POST http://127.0.0.1:3012/api/recipe/create-from-url -H 'content-type: application/json' -d '{}')
test "${code}" = "400"
grep -q "URL is required" /tmp/glance-url.json
code=$(curl -sS -o /tmp/glance-upload.json -w "%{http_code}" -X POST http://127.0.0.1:3012/api/slideshow/upload)
test "${code}" = "500"
grep -q "Failed to upload images" /tmp/glance-upload.json
```

`glance version` prints `glance` and the build version. `glance --help` lists `serve`, `healthcheck`, `version`, `backup`, `restore`, `db check`, `geocode retry`, `thumbnails rebuild`, and `config validate`.

Do not run `scripts/deploy-nas`. That deploys to the NAS. `scripts/install-cli` is local: it runs `go install` and symlinks the binary into `~/.local/bin`.
