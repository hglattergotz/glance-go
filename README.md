# glance-go

Go rewrite of [glance](https://github.com/hglattergotz/glance): one binary serves the wall display at `/` and the management console at `/manage`, and it is the operator CLI.

`serve` opens `glance.db`, answers the JSON API under `/api`, and runs the nightly backup and geocode retry jobs. `/` and `/manage` serve the Vue screens. Slideshow upload and `thumbnails rebuild` write JPEG thumbnails, and recipe import accepts images, text, and a URL. `GET /api/photos/refresh-stream` stays disabled. The pages poll; there is no server-sent event stream.

```bash
go test ./...
go run ./cmd/glance --help
go run ./cmd/glance serve --data-dir ./data
go run ./cmd/glance healthcheck
```

`scripts/install-cli` runs `go install`, then symlinks the binary into `~/.local/bin`.

`scripts/deploy-nas` builds a linux/amd64 image and deploys it to ggvault on host port 3012, beside the Node app. Do not run it unless you mean to deploy.

Verification steps: `.cursor/skills/verify/SKILL.md`.
