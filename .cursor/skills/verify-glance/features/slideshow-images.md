# Slideshow images

Slideshow images lets a person upload a picture from Slideshow Settings and see it on Manage Images, then select it and delete it. An empty library says no images yet. The upload also writes the original file and a JPEG thumbnail under the data directory.

## Sub-features

- `slideshow-empty` shows the empty library before any upload.
- `slideshow-duration` shows `10 seconds` as the seeded display duration.
- `slideshow-upload` stores one PNG and shows it in the grid.
- `slideshow-delete` removes that image and returns the empty library.

## How to get to it (user POV)

- Open the management console and choose the `Slideshow` tab.
- The page starts on `Settings`. Choose a duration, or choose `Click to upload` and pick an image.
- Choose `Manage Images` to see the library.
- Choose `Select`, choose an image, and choose `Delete (1)`.

## Driving it with verify-glance

Preconditions:

- `verify-glance doctor` prints `environment production`, `database ok`, and a final line `ok`.
- `verify-glance config get modules.slideshow.displayDuration` prints `10`.
- `verify-glance files slideshow` prints nothing.

- **Open Slideshow.** Run `verify-glance browser start` and `verify-glance browser open /manage/slideshow`. Run `verify-glance browser wait --text "10 seconds"` and `verify-glance browser assert --role button --name "10 seconds" --class active`. The header reads `Slideshow` and `10 seconds` is selected.
- **See the empty library.** Choose `Manage Images`. Run `verify-glance browser click --role button --name "Navigate to Manage Images"` and `verify-glance browser wait --text "No images yet"`. The page says `No images yet` and `Upload some images from the Settings tab`.
- **Upload.** Return to Settings. Run `verify-glance browser click --role button --name "Navigate to Settings"` and `verify-glance browser wait --text "Click to upload"`. Run `verify-glance browser upload --selector 'input[type="file"][accept="image/*"]' --file fixtures/glance-verify.png`. The command prints `uploaded 1`.
- **See the image.** Run `verify-glance browser click --role button --name "Navigate to Manage Images"` and `verify-glance browser wait --role img --name "glance-verify.png"`. Run `verify-glance browser capture slideshow-images/uploaded`. The grid shows the image.
- **Confirm the files.** Run `verify-glance files slideshow | tee "$(verify-glance evidence)/slideshow-images/files.txt"`. The command prints `glance-verify.png`. Run `verify-glance files slideshow/.thumbnails | tee "$(verify-glance evidence)/slideshow-images/thumbnails.txt"`. The command prints `glance-verify.png`.
- **Delete.** Choose `Select`, choose the image, and choose `Delete (1)`. Run `verify-glance browser click --role button --name "Select"`, `verify-glance browser click --role img --name "glance-verify.png"`, and `verify-glance browser click --role button --name "Delete (1)"`. Run `verify-glance browser wait --text "No images yet"`. Run `verify-glance files slideshow`. The command prints nothing.

## Gotchas

- Slideshow opens on Settings, not on the image grid. The empty copy is on Manage Images.
- The file input is hidden. `browser upload` sets the file on `input[type="file"][accept="image/*"]`, which is the change the `Click to upload` control listens for. It does not open an OS file dialog. The command waits for the upload `POST` and fails when the response lists `errors`.
- The fixture `fixtures/glance-verify.png` has no GPS, so upload does not call Google geocoding. A photo with GPS would call Google using the placeholder API key.
- The thumbnail keeps the original file name and is a JPEG. Look in `slideshow/.thumbnails`, not only in `slideshow`.
- `10 seconds` uses class `active`, not `bg-blue-500`.
- `Select` is required before a thumbnail click does anything. Outside delete mode, a click on the image does not select it.
- The document title on this page is `Slideshow Configuration`.
- The wall slideshow screen says `No images in slideshow` until this upload exists, and it says that again after the delete.
