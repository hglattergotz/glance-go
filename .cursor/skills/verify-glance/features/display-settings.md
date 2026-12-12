# Display settings

Display settings lets a person change how long the wall waits before the screensaver and which module that screensaver shows. The console saves the choice immediately, confirms it with a toast, and shows the same choice after the console is opened again.

## Sub-features

- `settings-open` opens Display Settings from the header gear.
- `settings-timeout` saves a screensaver timeout and shows the saved toast.
- `settings-module` saves the screensaver module.
- `settings-persist` shows the saved timeout and module after a fresh visit.

## How to get to it (user POV)

- Open the management console. It lands on Clock.
- Choose the gear button named `Open settings`.
- The header title becomes `Settings` and the page heading is `Display Settings`.

## Driving it with verify-glance

Preconditions:

- `verify-glance doctor` prints `environment production`, `database ok`, the launch URL, the launch data directory, and a final line `ok`.
- `verify-glance config get display.screensaverTimeout` prints `300`.
- `verify-glance config get display.screensaverModule` prints `clock`.

- **Open the console.** Run `verify-glance browser start` and `verify-glance browser open /manage`. Run `verify-glance browser wait --role button --name "Open settings"` and `verify-glance browser wait --text "12 Hour (AM/PM)"`. Run `verify-glance browser assert --testid header-title --text Clock`, `verify-glance browser assert --testid dev-badge --text DEV`, and `verify-glance browser title`. The title command prints `Clock Configuration`. The `DEV` badge is visible because the host is `127.0.0.1`.
- **Open settings.** Choose the gear. Run `verify-glance browser click --role button --name "Open settings"` and `verify-glance browser wait --text "Display Settings"`. Run `verify-glance browser assert --testid header-title --text Settings` and `verify-glance browser assert --testid timeout-option-300 --class bg-blue-500`. The header reads `Settings` and `5 min` is the selected timeout.
- **Save 3 minutes.** Choose `3 min`. Run `verify-glance browser click --role button --name "3 min" --wait-text "Settings saved successfully!" --assert-testid timeout-option-180 --assert-class bg-blue-500 --capture display-settings/saved`. The toast is in `saved.aria.txt` and `saved.png`, and `3 min` is the selected button.
- **Confirm the timeout file.** Run `verify-glance config get display.screensaverTimeout | tee "$(verify-glance evidence)/display-settings/config-after.txt"`. The command prints `180`.
- **Save the screensaver module.** Choose `Slideshow` in Screensaver Module. Run `verify-glance browser select --testid screensaver-module-select --value slideshow --wait-text "Settings saved successfully!" --capture display-settings/module`. Run `verify-glance browser assert --testid screensaver-module-select --value slideshow`. Run `verify-glance config get display.screensaverModule | tee "$(verify-glance evidence)/display-settings/module-after.txt"`. The command prints `slideshow`.
- **Reopen.** Run `verify-glance browser open /manage`, `verify-glance browser wait --role button --name "Open settings"`, `verify-glance browser wait --text "12 Hour (AM/PM)"`, `verify-glance browser click --role button --name "Open settings"`, and `verify-glance browser wait --text "Display Settings"`. Run `verify-glance browser assert --testid timeout-option-180 --class bg-blue-500`, `verify-glance browser assert --testid timeout-option-300 --lacks-class bg-blue-500`, and `verify-glance browser assert --testid screensaver-module-select --value slideshow`. Run `verify-glance browser capture display-settings/reloaded`. The reloaded header reads `Settings`, `3 min` is selected, and Screensaver Module is Slideshow.

## Gotchas

- The gear is in the HTML only after Vue mounts. Wait for the button named `Open settings`.
- The console treats `127.0.0.1` and `localhost` as development, so the header is orange and the `DEV` badge shows. Doctor still requires `X-Glance-Environment: production`.
- After Clock loads, the document title is `Clock Configuration`, including while the header says `Settings`. The HTML title `Glance Management` is only the document before Vue boots.
- The saved toast is removed after 3 seconds and is not an ARIA status. Capture it in the same command that waits for `Settings saved successfully!`.
- The selected timeout uses class `bg-blue-500`. The buttons do not set `aria-pressed`.
- A reload closes Settings, because that screen is not a route. Open the gear again.
- The timeout choices are `3 min`, `5 min`, `7 min`, and `10 min`. This journey stays on the console. The idle timer runs on the wall, so the screensaver does not start during this drive.
- Choosing `Clock` as the screensaver turns on the clock detail view when it was off. This journey chooses `Slideshow`, which leaves the clock detail view unchanged.
- `config get` reads `config.json`. Launch already waited until `screensaverTimeout` existed.
