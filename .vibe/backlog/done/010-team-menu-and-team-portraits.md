---
status: done
depends_on: []
---
# Team menu and team portraits

## Description
Roadmap decision `050`; needed by `game#083` (team select screen and team HUD). Before a team match, each side picks its team mode and the number of fighters, then one fighter per member, as Ikemen GO's select screen does (`external/script/start.lua` at the reference commit: `start.f_teamMenu`, start.lua:3296-3554). The format has no place for any of it today: `characterSelect` has no team menu, its `portrait` part shows one fighter per side, and `versus` shows one fighter per side (`docs/format.md`, `characterSelect.json` and `versus.json`).

Add to the format, the schemas and the default screenpack:
- `characterSelect.teamMenu`: per side (`p1`, `p2`), the menu position and style, the four modes (Single, Simul, Turns, Tag; Ratio is out, roadmap decision `052`) ordered and hidden as any menu's entries, their labels coming from the game (decision `003`), a mode the screenpack hides is not offered (Ikemen GO hides an item whose `teammenu.itemname.*` is blank, src/resources/defaultMotif.ini:2399-2402), the fighter-count display (an icon per chosen member, an empty icon up to the maximum: `teammenu.value.icon`/`value.empty.icon`, start.lua:3471-3500), a title for the side's own menu and one for the opponent's menu picked by player 1 (`selftitle`/`enemytitle`), and the move, value and done sounds.
- `teamPortraits` on `characterSelect` and `versus`: one layout per member (up to 4 per side), so every chosen fighter of a team shows (a part of its own, decision `003`).

## Acceptance Criteria
- [x] `docs/format.md` and the schemas describe the team menu and the per-member portraits, and refuse an invalid one
- [x] The default screenpack carries a team menu offering the four modes and lays out up to four portraits per side on the select and VS screens
- [x] A screenpack without these parts still loads, and takes the default screenpack's layout for them, as any part left out does

## Notes
OpenKakutou's own format (decision `029`), not Ikemen GO's `system.def`: the fields follow this format's conventions; Ikemen GO is the reference for what the screen offers, not for the field names.
