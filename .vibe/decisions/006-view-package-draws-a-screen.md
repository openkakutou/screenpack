---
date: 2026-12-24
status: accepted
---
# A `view` package draws a screen, ported from the game's layout

**Context.** The screenpack-editor shows a screen as the game draws it. The game's layout is `game/native/internal/ui` (a draw list from a resolved screenpack and a state), `internal` to another module, mixed with the game's flow.
**Decision.** `screenpack/view` holds that layout: `Pack` (resolved screenpack, fonts, image sizes), `Layout` with one method per screen taking a state, `DrawList` of `Op` and `Glyph`, plus `Marks` that give each part of a screen its id (`title/logo`, `title/background/1`, `characterSelect/name/p1`) and `Pack.Draw(screen, w, h, elapsedMs)` which fills sample states and returns the list with the parts' boxes. The files are copies of the game's with the flow types (`game.Entry`, `game.MoveLine`, `match.MaxTeamSize`) replaced by their own, and the marks added. `go.mod` gains `golang.org/x/image` (the game's version, v0.48.0) and `x/sys`; `x/text` goes to v0.44.0 as `x/image` requires.
**Not done.** The game still has its own copy; it should later import this package and keep only the flow-facing part (decision 001 of screenpack-editor lists what). The two are kept equal by hand until then.
**Limits.** Portraits are ops the caller paints as stand-ins (no characters); the stage preview is the game's placeholder rectangle; the options tabs are not drawn (as in the game).

**Measured against the game (2026-12-24).** The press-start title at 1280 x 720 from the game's native build was compared with `Draw`: text and logo boxes agree to within the glyphs' side bearings (see screenpack-editor `docs/fidelity.md`). The other screens were not compared with a real capture.

**Measured against the game, again (2026-12-24).** Twenty states of the game's own screens, among them the results, continue and error screens and the character select with two players and the team menu, were compared with `view`'s layout: every box of ink is within one pixel. Nothing needed correcting. The sample states of `Draw` are now the game's own entries.
