# glance-go

Go rewrite of https://github.com/hglattergotz/glance. Commit straight to `main`. Do not open pull requests.

## Never deploy unless you were asked to

Do not run `scripts/deploy-nas`. Editing the script is fine. Running it deploys to the NAS.

## Data

`data/` is gitignored. A local copy is not production, and this repo's deploy script must not upload it.

## Verify

Follow `.cursor/skills/verify/SKILL.md`. `go test ./...` is the gate for the CLI and the healthcheck.
