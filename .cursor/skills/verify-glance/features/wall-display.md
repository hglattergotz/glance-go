# Wall display

The wall is the full-screen page at `/`. From the seeded config it shows a summary: a 12-hour clock, a weather tile, and a calendar tile. Dots along the bottom open each detail screen. With no uploaded images, the slideshow screen says it is empty.

## Sub-features

- `wall-summary` shows the clock time, date, and AM/PM period on the summary screen.
- `wall-title` sets the document title to `Glance - Information Hub`.
- `wall-slideshow` opens the slideshow detail from its dot and shows the empty library.

## How to get to it (user POV)

- Open `/`.
- Choose a bottom dot to move to a detail screen. The dots are not named.

## Driving it with verify-glance

Preconditions:

- `verify-glance doctor` prints `environment production`, `database ok`, and a final line `ok`.
- `verify-glance config get modules.clock.timeFormat` prints `12h`.
- `verify-glance config get modules.clock.showDetailView` prints `missing` or `false`.
- `verify-glance files slideshow` prints nothing.

- **Open the wall.** Run `verify-glance browser start` and `verify-glance browser open /`. Run `verify-glance browser wait --selector ".clock-date"` and `verify-glance browser assert --selector ".clock-period"`. Run `verify-glance browser title`. The title command prints `Glance - Information Hub`. The clock shows a date and an AM or PM period. Weather may say `Weather unavailable` or `Loading weather...`; that does not fail this journey.
- **Count the dots.** Run `verify-glance browser count --selector "button.dot-nav"`. The command prints `4`. Dot 0 is the summary. Clock detail is not in the list while `showDetailView` is missing or false.
- **Proof of the summary.** Run `verify-glance browser capture wall-display/summary`. The aria file's `title` line is `Glance - Information Hub` and the snapshot contains the clock date.
- **Open the slideshow.** Choose the last dot. Run `verify-glance browser click --selector "button.dot-nav" --nth 3` and `verify-glance browser wait --text "No images in slideshow"`. Run `verify-glance browser capture wall-display/slideshow`. The capture shows `No images in slideshow`.

## Gotchas

- The dots have no accessible name and no test id. Use `button.dot-nav` and a zero-based `--nth`. If `showDetailView` is true, the count is not 4 and this journey stops on the count. Do not click a different dot to compensate.
- The summary clock uses `modules.clock.timeFormat`. The seeded value is `12h`, so `.clock-period` is present. A 24-hour clock removes that node. Do not assert a particular hour or minute.
- Weather requests Google with the placeholder API key. `Weather unavailable` is an expected tile state, not a failed clock.
- The document title in the HTML shell is `Glance`. Vue replaces it with `Glance - Information Hub`. Wait for `.clock-date` before reading `browser title`.
- The wall polls config and weather. `browser open` waits for `domcontentloaded` only.
- Screensaver timeout is 300 seconds in the seed. This journey does not wait that long.
