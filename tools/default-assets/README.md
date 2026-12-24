# Default screenpack assets

The default screenpack's images and sounds are original (`default/ASSETS.md` records each one's license).

- `look.sh` draws every image but the stripes: the ground, the slanted look (menu cursors, accent, side panels, versus halves, logo) and the arrow and button icons. It needs ImageMagick (`convert`) only; polygons are written in units of the screens' layout (1 unit is 1/100 of the screen height, drawn at 8 pixels), so a shape's size in a screen's JSON is its size in the script. Player 1 is red and comes from the left, player 2 is blue and comes from the right; every slanted edge leans the same way.

  ```sh
  tools/default-assets/look.sh                # into default/images/
  ```

- `stripes.sh` makes `default/images/stripes.png`, the faint diagonal tile over the victory and results screens' bands. ImageMagick only: the tile is ImageMagick's own `left45` pattern, made translucent white.
- `generate.py` makes the sounds (Python 3, and ffmpeg with libvorbis to encode them):

  ```sh
  python3 tools/default-assets/generate.py /tmp/wav    # WAV into /tmp/wav
  for f in /tmp/wav/*.wav; do
    ffmpeg -loglevel error -y -i "$f" -c:a libvorbis -q:a 3 "default/sounds/$(basename "$f" .wav).ogg"
  done
  ```

The fonts are Noto Sans, copied unmodified; `look.sh` reads `default/fonts/NotoSans-Bold.ttf` for the logo, the versus emblem and the button letters.
