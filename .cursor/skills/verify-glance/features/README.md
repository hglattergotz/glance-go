# Glance verification map

This directory is the maintained source for verifying the user-facing behavior of Glance. Read the index before driving the app, then use the matching feature file as the recipe.

## Baseline preconditions

- Launch Glance with `.cursor/skills/verify-glance/scripts/verify-glance launch` so the data directory is empty and the checkout's `config.example.json` is copied in on the first config read.
- The instance URL is `http://127.0.0.1:<port>` on a port launch chose. The data directory is `<GLANCE_VERIFY_HOME>/data`.
- The seeded clock is 12-hour on the small-1 tile. The seeded screensaver is `clock` with timeout `300`. Slideshow storage is empty. The tag table is empty.
- Run `verify-glance doctor` and require `environment production`, `database ok`, the printed URL, the printed data directory, and a final line `ok`.
- Never drive an instance that was not started by this verification run.

## Driving conventions

- Run each feature against a fresh launch. The journeys change the seed. Cleanup between features.
- Start every recipe from the baseline state unless its preconditions say otherwise.
- Prefer ARIA roles, accessible names, and `data-testid` over coordinates. The wall dots and the tag swipe buttons have neither a name nor a test id; those recipes say so and use the selector the file names.
- Treat every command as literal. Keep quoted names and flags unchanged.
- Run browser actions through `verify-glance browser`.
- Run config, tag, and file checks through `verify-glance config get`, `verify-glance tags`, and `verify-glance files`.
- Leave proof artifacts in the evidence directory. Cleanup removes the instance home only.

## Proof and skip reporting

- Capture the user action and the resulting state, not only the final screen.
- UI proof includes an ARIA snapshot and a screenshot. The snapshot file begins with the document `title` and `url`. On this URL the console header is the orange development header and the `DEV` badge is visible; that is the app's host check, and the screenshot should show it.
- Wall proof includes the document title `Glance - Information Hub` and the clock tile.
- Mutation proof includes a read-only second view: reopen the console or the wall, and read `config.json`, `tags`, or the slideshow directory.
- Record the feature id in the evidence path.
- Report an unreachable path with the attempted command and the unmet precondition.
- Do not report a skipped entry point as verified through a different path.

## Feature entry contract

Each feature file starts with an H1 title and one paragraph describing the user-visible behavior. It then uses exactly four H2 sections in this order.

1. `Sub-features` lists short IDs with one line for each behavior.
2. `How to get to it (user POV)` lists every user entry point.
3. `Driving it with verify-glance` starts with `Preconditions:` and uses labeled bullets that pair each user action with an exact command and observable result.
4. `Gotchas` lists traps that can waste or invalidate a verification run.

Keep implementation details out of the map. Name only user paths, stable handles, required state, commands, and observable proof.

## Features

- [Wall display](./wall-display.md) covers the summary clock, the document title, and the empty slideshow screen.
- [Display settings](./display-settings.md) covers the screensaver timeout and the screensaver module.
- [Clock format](./clock-format.md) covers 12-hour and 24-hour time on the console and on the wall.
- [Recipe tags](./recipe-tags.md) covers creating, rejecting, editing, and deleting a tag.
- [Slideshow images](./slideshow-images.md) covers the empty library, one upload, and delete.

Recipe import is not in this map. The Import screen sends the file or URL to OpenAI, and the seed has no API key. Weather on the wall requests Google with the placeholder key and can show `Weather unavailable`. Those outcomes are not a substitute for the journeys above.
