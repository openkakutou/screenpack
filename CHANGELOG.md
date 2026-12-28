# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.19.0] - 2026-12-28

### Added
- The screen `dialogue` (`screens/dialogue.json`): what two fighters say to each other over the match, with a portrait, a name and a text typed letter by letter on each side. A pack without it uses the default's.
- `view.Layout.Dialogue` draws it, and `view.OpPicture` is an op for a picture of the host's own, which the host numbers.
- An element with a `side` is drawn on `dialogue` while the line shown is that side's.

## [0.18.0] - 2026-12-25

### Added
- `view.Options.TeamMenu` (`"teamMenu": 1|2` in the WASM's options) draws the character select with a side's team menu open, in place of that side's cursor, portrait and name.

### Changed
- Without it, `Draw` shows no team menu: it drew player 1's over the portrait, which the game never does.

### Fixed
- An element taken out of a screen's list, put in it or moved in it changes its own lines only when the screenpack is saved: the elements after it were written again over one another, and their comments ended beside the wrong one.
- A save adds no field the edit did not touch (`"offset": [0, 0]` in an element whose colour changed).
- A wrong value is one problem: every field around it was also reported, "not allowed here", `$schema` and `formatVersion` among them.

## [0.17.0] - 2026-12-24

### Added
- `view.Pack` opens its assets (`Open`), names a font's file (`FontFile`), finds the sound of a menu cue on a screen (`Sound`, `TeamMenuSound`) and the music of a screen (`Music`, `MenuMusic`): what a game needs to play and draw a screenpack, so it carries no copy of the layout.
- `view.DrawList.Marking`: the parts' marks are made only when a host asks for them (`DrawWith`, the editor's picture, does); a game's frame, which does not, allocates nothing for them.

### Removed
- The options screen's `tabs` part (model, default, format): no game draws it, because the game's options are a list of pages and a screen for each, and tabs would change how they are navigated, which a screenpack cannot do. A screenpack that still has one (every one started from the default of 0.16.0 does) loads as before: the part is read and ignored, with a notice ("the tabs part is no longer used", with its line), kept as it is when the screenpack is saved, and not offered by an editor.

## [0.16.0] - 2026-12-24

### Added
- An element takes an optional `side` (`p1` or `p2`): it is drawn only when that side won the match (results, victory) or is the one continuing (continue), so a screen can wear the winner's colour. The game says the side in `ResultsState.Side`, `ContinueState.Side` and `VictoryState.Side` (`view.Player1`, `view.Player2`); an element with a side is not drawn when the game says none, nor on any other screen. `view.Options.Side` (`"side": 1|2` in the WASM's options) shows a side in the editor's picture. A screenpack that uses no `side` is drawn as before.
- A text style takes an optional `fit` (`width` and `minSize`, in units): a one-line text wider than `width` is drawn smaller down to `minSize`, then cut and ended with an ellipsis. A style without it is drawn as before.

### Changed
- The default screenpack wears the winner's colour on the results, continue and victory screens (a red or blue band, accent and name plate), and its `name` style fits its plates by `fit` (size 4.6, down to 3.4, within 56 units), so a name longer than the plates is made to fit.
- The grid cursors are bigger (12 units around a 9 unit cell), with a "1P" or "2P" tab that does not pulse, so a side is told by a mark and a place as well as by its colour; two sides on one cell show both tabs (`images/cursor-both.png`).
- The versus halves are 130 units wide, so they reach both edges of a 21:9 screen; they meet with no gap on one seam, which appears once they have met (the halves slide in 200 ms).

## [0.15.0] - 2026-12-24

### Changed
- The default screenpack has a look of its own: one idea carried through its twelve screens, player 1 red and coming from the left, player 2 blue and coming from the right, on slanted shapes (every slanted edge leans the same way), over a near-black ground with a faint grid and an orange accent.
  - The character select has a red panel and name plate on the left, a blue one on the right, a grid cursor per side (red, blue, both) and the team menus inside each side's panel. The versus screen is two slanted halves that slide in (250 ms) and meet on a seam, each name at its half's corner and a "VS" emblem on top. The title has a red and a blue band and a slanted logo.
  - The other screens stay quiet: a bordered panel under a slanted three-bar accent, and a slanted menu cursor (orange) behind the active entry. The pause menu, the options, the match setup, the results, the continue and the error screens, and the move list use it; the victory and results keep their banded strip with a faint diagonal texture (`images/stripes.png`).
  - Every text has a contrast of at least 4.5:1 with what is behind it, the disabled entries included. A name of 25 characters fits its plate at 4:3 and 16:9; the results and the continue screens' panel hangs from the right edge so a portrait cannot cover it at 4:3.
  - The images are drawn by `tools/default-assets/look.sh` (ImageMagick only; the arrows and the button icons too), named in `default/ASSETS.md`. `generate.py` now makes the sounds only, and no longer needs Pillow. The grid cursors of the two players are sprite sheets that pulse (`images/cursor.json`, `images/cursor-p2.json`).

## [0.14.0] - 2026-12-24

### Changed
- The sample content `draw` fills in is the game's own entries: the title's fifteen menu entries, the pause menu, the options, the match setup rows, "Player 1 wins", "Continue?", "Congratulations!" and the game's error text, with made-up names where the game shows a character's. Measured against the game's own captures (screenpack-editor `docs/fidelity.md`): every box of text is within one pixel.

## [0.13.0] - 2026-12-24

### Added
- `view.Options` and `Pack.DrawWith` choose the state a screen is drawn in: the title's press-start prompt or its menu, one player or two on the character select; the WebAssembly `draw` takes them as a seventh argument, a JSON string (`"{}"` for the usual state).

### Changed
- The sample content `draw` fills in is made up: twenty neutral first names and five stage names (the stage screen lists stages) replace names of characters of real games. `draw` takes the new seventh argument, so callers of v0.12.0 must pass `"{}"`.

## [0.12.0] - 2026-12-24

### Added
- A `view` package draws a screen of a screenpack as the game lays it out (units, anchors, pivots, offsets, sizes, menus, grids, text, transitions) into a flat list of rects, image regions and text runs, with sample content in place of a match's state; each part is marked with its id and box, so a tool can outline and move it. The WebAssembly module has `draw(files, screenpackJSON, screen, width, height, elapsedMs)` and `defaultFiles()` for the coming screenpack-editor.

## [0.11.0] - 2026-12-24

### Added
- A screenpack can be written back: `LoadDocument` reads one and keeps its files, `Save` writes the edited model. A file the edit did not touch is written byte for byte, comments and line ends included; a file that changed has only the lines of the edit rewritten, and the comments around them stay. A screen taken out of the model is removed, a new screen is written as a new file. The written screenpack is checked like a loaded one before it is returned.
- `New` writes a screenpack that has no files yet, in a formatted layout (`$schema` and `formatVersion` first, two-space indent, short objects on one line).
- A problem carries the `line` of the file it is about, when there is one, and `Problems` prints it as `file:line: path: reason`.
- The WebAssembly module has `save(files, screenpackJSON)` and `create(screenpackJSON)`, which return the written files, the paths changed and removed, or the problems with file and line; its smoke test covers both.

## [0.10.0] - 2026-12-21

### Added
- Web pages can load and resolve a screenpack without a Go toolchain: each release ships a WebAssembly module that takes the pack's files and returns the screenpack, its warnings or the full list of problems, and, once resolved, every screen with what was taken from the default screenpack. A screen that asks for no music stays told apart from one that sets none. A release is published only if the module passes its smoke test.

## [0.9.0] - 2026-12-05

### Added
- The title screen can set its demo (`demo`: on or off, idle time before it starts, fight length, lifebar shown or not); the default screenpack uses Ikemen GO's values (on, 10 s idle, 25 s fight, no lifebar), and a pack without `demo` takes them.

## [0.8.0] - 2026-12-04

### Added
- A team menu per side on the character select (`teamMenu`: modes, fighter count, titles, `value` sound) and the portraits of up to four team members per side on the select and VS screens (`teamPortraits`); the default screenpack carries both. A team menu hiding all four modes is refused.

## [0.7.0] - 2026-11-20

### Added
- Screenpacks can set the colour the game gives to a problem it flags (`warningColor`), and a menu can pick the text style of a flagged entry (`flaggedStyle`).
- A menu can place each value column of an entry with several values, such as a key and a button (`valueOffsets`).
- A new optional error screen (title, wrapped message, hint); a pack without it gets the default's, which is now part of the default screenpack.
- The format now states how a blinking prompt times its blinks, that text alignment only applies between lines and entries, and that the options tabs are optional for a game.

## [0.6.2] - 2026-11-20

### Fixed
- Default pack: on the character select, the large portrait, name and palette sit higher so the name no longer overlaps the grid's top row.

## [0.6.1] - 2026-11-20

### Fixed
- Default pack: the options and match setup menus start under their heading (top pivot) instead of in the middle of the screen, and their cursor spans the label and its value.

## [0.6.0] - 2026-11-20

### Added
- `screenpack.DefaultFS` returns the default screenpack built into the program, so a game can fall back on it without a folder on disk.

## [0.5.0] - 2026-11-19

### Added
- `screenpack.Resolve` completes a screenpack from the default one: a missing screen is the default's, a part a screen leaves out is the default screen's part, and `Source` says which pack each screen and part comes from.

## [0.4.0] - 2026-11-19

### Added
- The default screenpack in `default/`: every screen of the format, original images and sounds (MIT, made by `tools/default-assets/generate.py`) and Noto Sans fonts (OFL-1.1), each asset's license recorded in `default/ASSETS.md`.

## [0.3.0] - 2026-11-19

### Added
- `screenpack.Load` reads a screenpack folder (or an in-memory file set) into a typed model: every file checked against its schema, then every referenced file, font, text style, sprite-sheet frame and animation checked to exist. All problems are reported at once, each with its file, JSON path and reason; unknown files in `screens/` are warnings, not errors.

## [0.2.0] - 2026-11-19

### Added
- JSON Schemas for format version 1 in `schema/v1/`: `screenpack.json`, sprite sheets and every screen, published at `https://raw.githubusercontent.com/openkakutou/screenpack/main/schema/v1/<kind>.schema.json` for editor completion. The `schema` Go package validates a JSONC document against them and names the JSON path of each problem.

## [0.1.0] - 2026-11-19

### Added
- Screenpack format specification (`docs/format.md`), format version 1: root `screenpack.json`, one JSONC file per screen with per-screen fallback to `default`, anchor + offset layout in screen-height units, sprite sheets, text styles, transitions, menus, music and sounds, every screen's parts, a complete example and the validation rules.

[Unreleased]: https://github.com/openkakutou/screenpack/compare/v0.19.0...HEAD
[0.19.0]: https://github.com/openkakutou/screenpack/compare/v0.18.0...v0.19.0
[0.18.0]: https://github.com/openkakutou/screenpack/compare/v0.17.0...v0.18.0
[0.17.0]: https://github.com/openkakutou/screenpack/compare/v0.16.0...v0.17.0
[0.16.0]: https://github.com/openkakutou/screenpack/compare/v0.15.0...v0.16.0
[0.15.0]: https://github.com/openkakutou/screenpack/compare/v0.14.0...v0.15.0
[0.14.0]: https://github.com/openkakutou/screenpack/compare/v0.13.0...v0.14.0
[0.13.0]: https://github.com/openkakutou/screenpack/compare/v0.12.0...v0.13.0
[0.12.0]: https://github.com/openkakutou/screenpack/compare/v0.11.0...v0.12.0
[0.11.0]: https://github.com/openkakutou/screenpack/compare/v0.10.0...v0.11.0
[0.10.0]: https://github.com/openkakutou/screenpack/compare/v0.9.0...v0.10.0
[0.9.0]: https://github.com/openkakutou/screenpack/compare/v0.8.0...v0.9.0
[0.8.0]: https://github.com/openkakutou/screenpack/compare/v0.7.0...v0.8.0
[0.7.0]: https://github.com/openkakutou/screenpack/compare/v0.6.2...v0.7.0
[0.6.2]: https://github.com/openkakutou/screenpack/compare/v0.6.1...v0.6.2
[0.6.1]: https://github.com/openkakutou/screenpack/compare/v0.6.0...v0.6.1
[0.6.0]: https://github.com/openkakutou/screenpack/compare/v0.5.0...v0.6.0
[0.5.0]: https://github.com/openkakutou/screenpack/compare/v0.4.0...v0.5.0
[0.4.0]: https://github.com/openkakutou/screenpack/compare/v0.3.0...v0.4.0
[0.3.0]: https://github.com/openkakutou/screenpack/compare/v0.2.0...v0.3.0
[0.2.0]: https://github.com/openkakutou/screenpack/compare/v0.1.0...v0.2.0
[0.1.0]: https://github.com/openkakutou/screenpack/releases/tag/v0.1.0
