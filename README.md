# imgshop

A tiny terminal image shop. Open an image, play with it using small
keystrokes — mirror, greyscale, sepia, crop, rotate, resize, invert — and
save it back out. Images are previewed right inside the terminal using
truecolor half-block glyphs (with 256-colour and ASCII fallbacks).

## Build

```sh
go build -o imgshop .
```

## Usage

```sh
./imgshop                 # start empty, press o to open a file
./imgshop photo.jpg       # start with an image already loaded
```

Supported input formats: PNG, JPEG, GIF (first frame), BMP, TIFF, WebP.
Saved as PNG by default, or JPEG when the output path ends in `.jpg`/`.jpeg`
(transparency is flattened onto white for JPEG).

## Keys

| Key       | Action                                                        |
| --------- | ------------------------------------------------------------- |
| `o`       | open an image                                                  |
| `s`       | save (suggests `<name>.edited<ext>`)                           |
| `m`       | mirror — flip horizontally                                     |
| `g`       | greyscale                                                      |
| `b`       | sepia (browning)                                               |
| `i`       | invert colours                                                 |
| `r`       | rotate 90° clockwise                                           |
| `R`       | rotate 90° counter-clockwise                                   |
| `c`       | crop — type how many pixels to cut from **left,top,right,bottom** (e.g. `20,0,20,0`) |
| `z`       | resize — type the target `width,height`                        |
| `u`       | undo the last edit (up to 24 steps)                            |
| `U`       | revert to the original image                                   |
| `?`       | toggle help                                                    |
| `q`       | quit (also `ctrl+c`)                                           |

While a prompt is open, `esc` cancels it.

## Notes

- The working image is never mutated in place; every edit pushes an undo
  snapshot, so `u` / `U` always get you back.
- Preview quality adapts to your terminal: truecolor → 256 colours →
  ASCII art (`NO_COLOR=1` or `TERM=dumb` forces ASCII).
- Run the tests with `go test ./...`.

## See also

[PhotoConsole](https://github.com/pya-h/PhotoConsole) is an earlier image
editor by the same author, written in C.
