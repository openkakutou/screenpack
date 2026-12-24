#!/usr/bin/env bash
# Makes default/images/stripes.png: an 8 x 8 tile of one white diagonal line on transparent, drawn
# with ImageMagick's own `left45` pattern. The default screenpack tiles it faintly over its bands.
#   tools/default-assets/stripes.sh
set -euo pipefail
here="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
convert -size 8x8 pattern:left45 -colorspace Gray -negate -alpha copy \
  -channel RGB -evaluate set 100% +channel "PNG32:$here/default/images/stripes.png"
