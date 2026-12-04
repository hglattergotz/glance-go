# glance-go

Go rewrite of [glance](https://github.com/hglattergotz/glance): one binary serves the wall display at `/` and the management console at `/manage`, and it is the operator CLI.

This tree is the scaffold. `serve`, `healthcheck`, and `version` run. `backup`, `restore`, `db check`, `geocode retry`, `thumbnails rebuild`, and `config validate` parse their flags and exit with `not implemented`. The pages are a static placeholder embedded in the binary. The API is not ported yet.

```bash
go test ./...
go run ./cmd/glance --help
go run ./cmd/glance serve --data-dir ./data
go run ./cmd/glance healthcheck
```

`scripts/install-cli` runs `go install`, then symlinks the binary into `~/.local/bin`.

`scripts/deploy-nas` builds a linux/amd64 image and deploys it to ggvault on host port 3012, beside the Node app. Do not run it unless you mean to deploy.

Verification steps: `.cursor/skills/verify/SKILL.md`.
