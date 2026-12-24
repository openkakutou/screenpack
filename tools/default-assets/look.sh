#!/usr/bin/env bash
# Makes the default screenpack's slanted look: the ground, the menu cursors, the accent, the side panels,
# the versus halves, the logo. Everything is drawn with ImageMagick's `convert`, polygons in units
# (1 unit = 1/100 of the screen height, drawn at 8 pixels), so a shape's size in the screens' JSON is
# its size here. Player 1 is red and comes from the left, player 2 is blue and comes from the right;
# every slanted edge leans the same way ("/", 0.22 across for 1 down).
#   tools/default-assets/look.sh [output folder]      (default: default/images)
set -euo pipefail
export LC_ALL=C  # awk prints decimals with a point
here="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
out="${1:-$here/default/images}"
bold="$here/default/fonts/NotoSans-Bold.ttf"
mkdir -p "$out"
tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT

S=8
RED='#f0384a'; BLUE='#3d8bff'; ORANGE='#f59e0b'
px() { awk -v u="$1" -v s="$S" 'BEGIN { printf "%d", u * s + 0.5 }'; }
calc() { awk "BEGIN { printf \"%.3f\", $1 }"; }

# make <file> <width> <height> "<fill>|x,y x,y ..." ...: polygons in units, drawn in this order.
make() {
  local file="$1" w="$2" h="$3"; shift 3
  : > "$tmp/shape.mvg"
  local layer
  for layer in "$@"; do
    awk -v s="$S" -v c="${layer%%|*}" -v p="${layer#*|}" 'BEGIN {
      if (match(c, /^rgba\(/)) {
        split(substr(c, 6, length(c) - 6), q, ",")
        c = sprintf("#%02x%02x%02x%02x", q[1], q[2], q[3], q[4] * 255 + 0.5)
      } else if (match(c, /^rgb\(/)) {
        split(substr(c, 5, length(c) - 5), q, ",")
        c = sprintf("#%02x%02x%02x", q[1], q[2], q[3])
      }
      printf "fill %s\npolygon", c
      n = split(p, a, " ")
      for (i = 1; i <= n; i++) { split(a[i], q, ","); printf " %.2f,%.2f", q[1] * s, q[2] * s }
      printf "\n" }' >> "$tmp/shape.mvg"
  done
  convert -size "$(px "$w")x$(px "$h")" xc:none -draw "$(cat "$tmp/shape.mvg")" -define png:compression-level=9 "PNG32:$out/$file"
}

# The ground: a near-black gradient and its faint grid.
convert -size 8x512 gradient:'#18181e-#09090c' -define png:compression-level=9 "PNG24:$out/background.png"
convert -size 64x64 xc:none -fill 'rgba(255,255,255,0.07)' -draw 'rectangle 0,0 63,0' -draw 'rectangle 0,0 0,63' \
  -define png:compression-level=9 "PNG32:$out/grid.png"

# The ground of a screen that faces two players: a red glow on the left, a blue one on the right.
convert -size 400x225 xc:'#0a0a0e' \
  \( -size 400x225 radial-gradient:'#4a0f1c-#0a0a0e' \) -compose lighten -geometry -90+0 -composite \
  \( -size 400x225 radial-gradient:'#0f2450-#0a0a0e' \) -compose lighten -geometry +90+0 -composite \
  -crop 400x225+0+0 +repage -define png:compression-level=9 "PNG24:$out/duel.png"

# The menu cursors: a slanted plate and a bar on its left, orange; red and blue for the team menus.
cursor() { # file width height r,g,b
  local d; d=$(calc "0.22 * $3")
  make "$1" "$2" "$3" "rgba($4,0.26)|$d,0 $2,0 $(calc "$2 - $d"),$3 0,$3" \
    "rgb($4)|$d,0 $(calc "$d + 1.1"),0 1.1,$3 0,$3"
}
cursor cursor-60.png 60 6 245,158,11
cursor cursor-96.png 96 6 245,158,11
cursor team-p1.png 26 6 240,56,74
cursor team-p2.png 26 6 61,139,255

# The accent under the titles: three slanted bars, fading; orange, and red and blue for the winner's side.
accent() { # file r,g,b
  make "$1" 18 2.6 "rgb($2)|0.57,0 5.17,0 4.6,2.6 0,2.6" "rgba($2,0.62)|6.77,0 11.37,0 10.8,2.6 6.2,2.6" \
    "rgba($2,0.3)|12.97,0 17.57,0 17,2.6 12.4,2.6"
}
accent accent.png 245,158,11
accent accent-p1.png 240,56,74
accent accent-p2.png 61,139,255
# The winner's name plate, flush with the left edge whatever the side.
make winner-p1.png 64 9.5 "rgba(22,7,12,0.96)|0,0 64,0 61.9,9.5 0,9.5" "$RED|62.6,0 64,0 61.9,9.5 60.5,9.5"
make winner-p2.png 64 9.5 "rgba(7,14,32,0.96)|0,0 64,0 61.9,9.5 0,9.5" "$BLUE|62.6,0 64,0 61.9,9.5 60.5,9.5"

# The title's two bands, a red one from the left and a blue one from the right.
make band-p1.png 27 62 "rgba(240,56,74,0.55)|13,0 20,0 7,62 0,62" "rgba(240,56,74,0.9)|24,0 26,0 13,62 11,62"
make band-p2.png 27 62 "rgba(61,139,255,0.9)|15,0 17,0 4,62 2,62" "rgba(61,139,255,0.55)|27,0 20,0 7,62 14,62"

# The character select: each side's panel (behind its portrait) and name plate.
make select-p1.png 58 40 "rgba(52,12,22,0.9)|0,0 58,0 49.2,40 0,40" "$RED|56.6,0 58,0 49.2,40 47.8,40" \
  "rgba(240,56,74,0.45)|53.2,0 54,0 45.2,40 44.4,40"
make select-p2.png 58 40 "rgba(14,32,70,0.9)|8.8,0 58,0 58,40 0,40" "$BLUE|8.8,0 10.2,0 1.4,40 0,40" \
  "rgba(61,139,255,0.45)|13.6,0 14.4,0 5.6,40 4.8,40"
make plate-p1.png 64 9.5 "rgba(22,7,12,0.96)|0,0 64,0 61.9,9.5 0,9.5" "$RED|62.6,0 64,0 61.9,9.5 60.5,9.5"
make plate-p2.png 64 9.5 "rgba(7,14,32,0.96)|2.1,0 64,0 64,9.5 0,9.5" "$BLUE|2.1,0 3.5,0 1.4,9.5 0,9.5"

# The grid cursors: a frame of 1.5 units around a cell (12 x 12 units, so 1.5 outside it), that pulses between a bright
# and a dim frame, and a tab with "1P" (red, top left) or "2P" (blue, top right) that does not pulse, so the side is
# told by a mark and a place as well as by its colour. The cursor of two sides on one cell shows both tabs.
tab() { # file label x0 x1 rgb: the tab in the frame's top corner, in units
  local d=0.77 x0=$3 x1=$4
  make "$1" 12 12 "rgb($5)|$(calc "$x0 + $d"),1.5 $(calc "$x1 + $d"),1.5 $x1,5.2 $x0,5.2"
  convert "$out/$1" \( -size "$(px "$(calc "$x1 - $x0")")x$(px 3.4)" xc:none -font "$bold" -pointsize 22 -gravity center \
    -fill white -annotate +0+0 "$2" \) -gravity NorthWest -geometry "+$(px "$(calc "$x0 + 0.38")")+$(px 1.5)" -composite "PNG32:$out/$1"
}
bars() { # file left-rgb right-rgb alpha: the four bars of the frame, the top and bottom ones half and half
  make "$1" 12 12 "rgba($2,$4)|0,0 6,0 6,1.5 0,1.5" "rgba($3,$4)|6,0 12,0 12,1.5 6,1.5" \
    "rgba($2,$4)|0,10.5 6,10.5 6,12 0,12" "rgba($3,$4)|6,10.5 12,10.5 12,12 6,12" \
    "rgba($2,$4)|0,1.5 1.5,1.5 1.5,10.5 0,10.5" "rgba($3,$4)|10.5,1.5 12,1.5 12,10.5 10.5,10.5"
}
gridcursor() { # name left-rgb right-rgb marks...  (marks: label:x0:x1:rgb)
  local name="$1" left="$2" right="$3"; shift 3
  local state alpha
  for state in on:1 off:0.55; do
    alpha=${state#*:}
    bars "frame-${state%%:*}.png" "$left" "$right" "$alpha"
    local mark
    for mark in "$@"; do
      IFS=: read -r label x0 x1 rgb <<< "$mark"
      tab mark.png "$label" "$x0" "$x1" "$rgb"
      convert "$out/frame-${state%%:*}.png" "$out/mark.png" -composite "PNG32:$out/frame-${state%%:*}.png"
    done
  done
  (cd "$out" && convert frame-on.png frame-off.png +append +repage -define png:compression-level=9 "PNG32:$name.png" && rm -f frame-on.png frame-off.png mark.png)
  cat > "$out/$name.json" <<JSON
{
  "image": "$name.png",
  "frames": { "on": [0, 0, 96, 96], "off": [96, 0, 96, 96] },
  "animations": { "pulse": { "frames": [{ "frame": "on", "ms": 450 }, { "frame": "off", "ms": 450 }] } }
}
JSON
}
gridcursor cursor 240,56,74 240,56,74 "1P:1.5:5.9:240,56,74"
gridcursor cursor-p2 61,139,255 61,139,255 "2P:6.1:10.5:61,139,255"
gridcursor cursor-both 240,56,74 61,139,255 "1P:1.5:5.9:240,56,74" "2P:6.1:10.5:61,139,255"

# The team count's pips: one per fighter, then the empty ones.
make pip-p1.png 3 3 "$RED|0.66,0 3,0 2.34,3 0,3"
make pip-p2.png 3 3 "$BLUE|0.66,0 3,0 2.34,3 0,3"
make pip-off.png 3 3 "rgba(164,164,176,0.35)|0.66,0 3,0 2.34,3 0,3"

# The versus: the two halves meet on one slanted seam through the middle of the screen.
make half-p1.png 130 100 "rgb(46,12,22)|0,0 130,0 108,100 0,100" "rgb(22,7,12)|0,0 130,0 126.5,16 0,16" \
  "rgba(240,56,74,0.07)|80,0 96,0 74,100 58,100" "$RED|127.4,0 130,0 108,100 105.4,100"
make half-p2.png 130 100 "rgb(12,26,58)|22,0 130,0 130,100 0,100" "rgb(6,12,28)|3.5,84 130,84 130,100 0,100" \
  "rgba(61,139,255,0.07)|34,0 50,0 28,100 12,100" "$BLUE|22,0 24.6,0 2.6,100 0,100"
make seam.png 23 100 "$ORANGE|22.5,0 23,0 0.5,100 0,100"
make stage-plate.png 58 6.4 "rgba(8,8,12,0.95)|0,0 58,0 56.6,6.4 0,6.4" "$ORANGE|57.2,0 58,0 56.6,6.4 55.8,6.4"

# The lettering: the logo (slanted capitals over a red and blue rule) and the versus emblem.
# lettering <file> <text> <pointsize> <fill> <outline width>: an outlined, slanted word, trimmed.
lettering() {
  local size
  size=$(convert -font "$bold" -pointsize "$3" label:"$2" -format '%wx%h' info:)
  convert -size "$(( ${size%x*} + 80 ))x$(( ${size#*x} + 80 ))" xc:none -font "$bold" -pointsize "$3" -gravity center \
    -stroke '#0b0b0f' -strokewidth "$5" -fill '#0b0b0f' -annotate +0+0 "$2" \
    -stroke none -fill "$4" -annotate +0+0 "$2" \
    -background none -shear -12x0 +repage -trim +repage -bordercolor none -border 14 "$tmp/$1"
}
lettering logo-text.png OPENKAKUTOU 150 '#f2f0ea' 12
lettering vs-text.png VS 120 "$ORANGE" 14
cp "$tmp/vs-text.png" "$out/vs.png"
w=$(identify -format %w "$tmp/logo-text.png")
h=$(identify -format %h "$tmp/logo-text.png")
mid=$(( w / 2 ))
convert "$tmp/logo-text.png" -background none -gravity north -extent "${w}x$(( h + 40 ))" \
  -fill "$RED" -draw "polygon 40,$(( h + 4 )) $(( mid + 6 )),$(( h + 4 )) $(( mid - 12 )),$(( h + 28 )) 22,$(( h + 28 ))" \
  -fill "$BLUE" -draw "polygon $(( mid + 20 )),$(( h + 4 )) $(( w - 8 )),$(( h + 4 )) $(( w - 26 )),$(( h + 28 )) $(( mid + 2 )),$(( h + 28 ))" \
  -define png:compression-level=9 "PNG32:$out/logo.png"

# The arrows of the stage select and the icons of the move list: 32 pixel frames in a strip, drawn at four times
# the size and reduced (the frames are named in arrows.json and buttons.json).
INK='#f2f0ea'
icon_frames() { # <output> <draw function> <frame>...
  local file="$1" draw="$2"; shift 2
  local frames=() frame
  for frame in "$@"; do
    "$draw" "$frame" "$tmp/icon.png"
    convert "$tmp/icon.png" -resize 25% +repage "$tmp/icon-$frame.png"
    frames+=("$tmp/icon-$frame.png")
  done
  convert "${frames[@]}" +append +repage -define png:compression-level=9 "PNG32:$out/$file"
}
draw_arrow() {
  local points="96,32 32,64 96,96"
  [ "$1" = right ] && points="32,32 96,64 32,96"
  convert -size 128x128 xc:none -fill "$INK" -draw "polygon ${points// / }" "$2"
}
draw_button() {
  local arrows
  case "$1" in
    up) arrows=270 ;; down) arrows=90 ;; forward) arrows=0 ;; back) arrows=180 ;;
  esac
  convert -size 128x128 xc:none -fill '#282838' -stroke "$INK" -strokewidth 8 -draw 'circle 64,64 64,10' "$2"
  if [ -n "${arrows:-}" ]; then
    local triangle
    triangle=$(awk -v a="$arrows" 'BEGIN {
      pi = 3.14159265; r = 128 * 0.28; a = a * pi / 180
      printf "%.1f,%.1f %.1f,%.1f %.1f,%.1f", 64 + r * cos(a), 64 + r * sin(a), 64 + r * cos(a + 2.5), 64 + r * sin(a + 2.5), 64 + r * cos(a - 2.5), 64 + r * sin(a - 2.5) }')
    convert "$2" -fill "$ORANGE" -stroke none -draw "polygon $triangle" "$2"
    return
  fi
  local letter="${1^^}"
  [ "$1" = start ] && letter=S
  convert "$2" -font "$bold" -pointsize 64 -gravity center -fill "$INK" -stroke none -annotate +0+0 "$letter" "$2"
}
icon_frames arrows.png draw_arrow left right
icon_frames buttons.png draw_button up down forward back a b c x y z start
