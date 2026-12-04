# Clock format

Clock format lets a person switch the clock between 12-hour and 24-hour time from the Clock page. The wall clock shows AM/PM only in the 12-hour setting, and the saved choice is still selected after the Clock page is opened again.

## Sub-features

- `clock-seed` shows `12 Hour (AM/PM)` selected and an AM/PM period on the wall.
- `clock-24h` saves `24 Hour` and shows the saved toast.
- `clock-wall` removes the AM/PM period from the wall clock.
- `clock-persist` shows `24 Hour` selected after a fresh visit to Clock.

## How to get to it (user POV)

- Open the management console. It lands on Clock.
- Choose `12 Hour (AM/PM)` or `24 Hour` under Time Format.
- Open `/` to see the wall clock.

## Driving it with verify-glance

Preconditions:

- `verify-glance doctor` prints `environment production`, `database ok`, and a final line `ok`.
- `verify-glance config get modules.clock.timeFormat` prints `12h`.

- **See the 12-hour wall.** Run `verify-glance browser start` and `verify-glance browser open /`. Run `verify-glance browser wait --selector ".clock-date"` and `verify-glance browser assert --selector ".clock-period"`. Run `verify-glance browser capture clock-format/before`. The summary clock shows an AM or PM period.
- **Open Clock.** Run `verify-glance browser open /manage` and `verify-glance browser wait --text "12 Hour (AM/PM)"`. Run `verify-glance browser assert --role button --name "12 Hour (AM/PM)" --class bg-blue-500`. `12 Hour (AM/PM)` is the selected button.
- **Save 24-hour time.** Choose `24 Hour`. Run `verify-glance browser click --role button --name "24 Hour" --wait-text "Settings saved successfully!" --assert-role button --assert-name "24 Hour" --assert-class bg-blue-500 --capture clock-format/saved`. The toast is in the capture and `24 Hour` is selected.
- **Confirm the file.** Run `verify-glance config get modules.clock.timeFormat | tee "$(verify-glance evidence)/clock-format/config-after.txt"`. The command prints `24h`.
- **See the wall without a period.** Run `verify-glance browser open /` and `verify-glance browser wait --selector ".clock-date"`. Run `verify-glance browser assert --selector ".clock-period" --absent` and `verify-glance browser capture clock-format/after`. The summary clock has a date and no AM/PM node.
- **Reopen Clock.** Run `verify-glance browser open /manage` and `verify-glance browser wait --role button --name "24 Hour"`. Run `verify-glance browser assert --role button --name "24 Hour" --class bg-blue-500` and `verify-glance browser assert --role button --name "12 Hour (AM/PM)" --lacks-class bg-blue-500`. Run `verify-glance browser capture clock-format/reloaded`.

## Gotchas

- The format buttons have no test id. The accessible names are `12 Hour (AM/PM)` and `24 Hour`. Selection is the class `bg-blue-500`, not `aria-pressed`.
- The toast on this page has no `data-testid`. It still contains `Settings saved successfully!` and it is removed after 3 seconds. Capture it in the click command.
- The wall does not apply the new format until it loads config again. Open `/` after the save. Do not assert the digits of the time.
- `en-US` 24-hour output has no AM/PM. The absent `.clock-period` node is the proof. Weather text is not a substitute.
- Turning off Show Detail View while the screensaver module is `clock` switches the screensaver to `slideshow`. This journey does not click that control. The checkbox is `sr-only` and has no accessible name.
- The document title on this page is `Clock Configuration`.
