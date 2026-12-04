---
name: verify
description: Re-run the glance-go unit tests and the healthcheck. Use after changing the CLI, the HTTP server, or /api/health, and when checking the scaffold.
---

# Verify glance-go

The unit tests cover CLI parsing and `glance healthcheck`. Re-run them from the repo root:

```bash
go test ./...
```

Expect every package to pass. `backup`, `restore`, `db check`, `geocode retry`, `thumbnails rebuild`, and `config validate` are supposed to exit 1 with `not implemented`. That is locked by the tests. Do not treat it as a failure to fix while checking the scaffold.

Then run the server and the healthcheck against it. Use a free port if 3012 is taken.

```bash
go build -o /tmp/glance-go ./cmd/glance
data="$(mktemp -d)"
/tmp/glance-go serve --addr 127.0.0.1:3012 --data-dir "${data}" >/tmp/glance-go-serve.log 2>&1 &
pid=$!
trap 'kill "${pid}"' EXIT
ok=0
for _ in 1 2 3 4 5 6 7 8 9 10 11 12 13 14 15 16 17 18 19 20; do
  if /tmp/glance-go healthcheck --url http://127.0.0.1:3012/api/health 2>/dev/null; then
    ok=1
    break
  fi
  sleep 0.1
done
test "${ok}" -eq 1
```

Success is exit 0 and a line `ok`. The log line names the address and the data directory. These should also answer:

```bash
curl -fsS http://127.0.0.1:3012/ | grep -q "Display placeholder"
curl -fsS http://127.0.0.1:3012/manage | grep -q "Management console placeholder"
curl -fsS http://127.0.0.1:3012/api/health | grep -q '"status":"ok"'
```

`/api/health` reports `checks.database` as `not_implemented` until SQLite is opened. `status` is still `ok`.

`glance version` prints `glance` and the build version. `glance --help` lists `serve`, `healthcheck`, `version`, `backup`, `restore`, `db check`, `geocode retry`, `thumbnails rebuild`, and `config validate`.

Do not run `scripts/deploy-nas`. That deploys to the NAS. `scripts/install-cli` is local: it runs `go install` and symlinks the binary into `~/.local/bin`.
