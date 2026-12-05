---
status: in_progress
depends_on: []
---
# Title demo settings

## Description
`game#091` (attract mode) needs the title screen's demo settings from the screenpack, as Ikemen GO's motif `[Demo Mode]` gives them (`src/resources/defaultMotif.ini:3172-3196` at the reference commit `54d4148a`: `enabled = 1`, `title.waittime = 600` ticks, `fight.endtime = 1500` ticks, `fight.bars.display = 0`). The title screen gains an optional `demo` part: whether the demo plays, how long the title sits idle before it starts, how long the demo fight lasts, and whether the fight shows the lifebar. A part left out takes the default screenpack's.

## Acceptance Criteria
- [x] The title screen's `demo` part (enabled, idle time, fight time, lifebar shown) is in the format, the JSON Schema and the docs, validated like the other parts
- [x] The default screenpack sets Ikemen GO's defaults (on, 10 s idle, 25 s fight, no lifebar)
- [x] A screenpack without the part takes the default's values
