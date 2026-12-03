---
date: 2026-12-04
status: accepted
---
# Team menu and team portraits as parts of their own
**Context:** The character select screen needs a team menu per side and every team member's portrait, on the select and VS screens (backlog 010, for game#083).
**Decision:** `characterSelect.teamMenu` is a new part, one menu per side (`p1`, `p2`) with the usual menu fields plus the fighter-count icons, the opponent's-menu title and a `value` sound; the game supplies the four mode entries (`single`, `simul`, `turns`, `tag`) and their translated labels, the screenpack orders and hides them with `order` and `hidden`, and hiding all four is refused. Member portraits are a new part, `teamPortraits`, on both screens: per side, a list of up to four layouts, one per member.
**Reason:** The format already says labels come from the game and the screenpack only styles and arranges menu entries; separate parts take the default screenpack's layout when left out, as every part does, which a sub-field of `portrait` would not.
**Rejected alternatives:** Mode labels written in the screenpack, as Ikemen GO's `teammenu.itemname.*` does (contradicts the format's menu rule and its translation); member layouts nested in `portrait` (a pack setting `portrait` alone would get no member layout, not the default's).
