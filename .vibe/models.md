# Data models

## Screenpack
| Field | Type | Notes |
|---|---|---|
| Name, Author, Version | string | from `screenpack.json` |
| Fonts | map[FontID]Path | font files by id |
| TextStyles | map[StyleID]TextStyle | root text styles, used when a screen has no style of that id |
| Sounds | Sounds | default sounds (move, confirm, cancel, error…) |
| Music | *Music | default music |
| WarningColor | string | tint of what the game flags; empty means `#dc3c3c` |
| Screens | Screens | screens the pack has; nil ones fall back to the default |
| Sheets | map[Path]*SpriteSheet | sprite sheets the screens use, by path |
| Warnings | Problems | non-blocking problems; `json:"-"` |
Defined in: `model.go`

## Problem
| Field | Type | Notes |
|---|---|---|
| File | string | file the problem is in |
| Path | string | JSON Pointer of the faulty value, `""` for the whole file |
| Reason | string | human-readable reason |
`Problems` is `[]Problem` and implements `error`, one problem per line.
Defined in: `load.go`

## Resolved
| Field | Type | Notes |
|---|---|---|
| Pack | *Screenpack | the selected pack |
| Default | *Screenpack | the default screenpack |
| Screens | Screens | every screen present, parts filled from the default |
| borrowed | map[string]bool | unexported; `"screen"` or `"screen/part"` taken from the default |
`Source` is `FromPack` or `FromDefault` (strings `"pack"`, `"default"`).
Defined in: `resolve.go`

## Screens
| Field | Type | Notes |
|---|---|---|
| Title | *Title | `screens/title.json` |
| CharacterSelect | *CharacterSelect | `screens/characterSelect.json` |
| StageSelect | *StageSelect | `screens/stageSelect.json` |
| MatchSetup | *MatchSetup | `screens/matchSetup.json` |
| Versus | *Versus | `screens/versus.json` |
| Options | *Options | `screens/options.json` |
| Pause | *Pause | `screens/pause.json` |
| MoveList | *MoveList | `screens/moveList.json` |
| Results | *Results | `screens/results.json` |
| Continue | *Continue | `screens/continue.json` |
| Victory | *Victory | `screens/victory.json` |
| Error | *Error | `screens/error.json` |
nil means the pack does not have the screen.
Defined in: `model.go`

## Screen
| Field | Type | Notes |
|---|---|---|
| Background, Foreground | []Element | drawn behind / in front of the parts |
| Music | *Music | screen music |
| Silent | bool | set when the file says `"music": null` |
| Sounds | Sounds | screen sounds |
| TextStyles | map[StyleID]TextStyle | looked up before the root's |
| Transition | *Transition | screen enter/leave effects |
Embedded in every screen type; never filled from the default.
Defined in: `model.go`

## Screen parts (per screen type)
| Screen | Parts (all pointers, nil = left out) |
|---|---|
| Title | Demo, Logo (Element), Menu, PressStart, Version (TextPart) |
| CharacterSelect | Grid, Sort, Cursor (Cursors), Portrait (Portraits), Name, Palette (Sides[TextPart]), Title, TeamMenu (Sides[TeamMenu]), TeamPortraits (Sides[[]Layout]) |
| StageSelect | Sort, Preview (Layout), Name, Title (TextPart), Arrows |
| MatchSetup | Menu, Title |
| Versus | Portrait (Portraits), TeamPortraits, Name (Sides[TextPart]), Stage (TextPart), DurationMs (int) |
| Options | Tabs, Menu (Menu), Controls (ControlSlots), Hint, Title |
| Pause | Dim, Title, Menu |
| MoveList | Title, List (MoveLines), Buttons (ButtonIcons), Scrollbar |
| Results | Winner, Message, Score, Menu |
| Continue | Portrait (Layout), Countdown, Message, Menu |
| Victory | Portrait (Layout), Name, Message, DurationMs (int) |
| Error | Title, Message (ErrorMessage), Hint |
Defined in: `model.go`

## Layout
| Field | Type | Notes |
|---|---|---|
| Anchor | string | point of the screen the element is set on |
| Pivot | string | point of the element set on the anchor |
| Offset | [2]float64 | in 1/100 of the screen height |
| Size | *[2]*float64 | a nil side keeps the image's aspect ratio |
Embedded in `Element`, `TextPart`, `Menu`, `Grid`, `TeamCount`.
Defined in: `model.go`

## Element
| Field | Type | Notes |
|---|---|---|
| Layout | Layout | embedded |
| Type | string | image, text or rectangle |
| Visible | *bool | |
| Opacity | *float64 | |
| Transition | *Transition | |
| Image | Path | still image |
| Sheet, Animation, Frame | Path, string, string | sprite-sheet image instead of a still one |
| Tile | string | `none`, `x`, `y` or `both`: repeats the image to fill Size |
| Scroll | *[2]float64 | moves a tiled image, units per second |
| Text, Style | string, StyleID | text element |
| Color, Radius | string, float64 | rectangle element |
Defined in: `model.go`

## TextPart
| Field | Type | Notes |
|---|---|---|
| Layout | Layout | embedded |
| Style | StyleID | text the game supplies, drawn in this style |
Embedded in `PressStart`, `ControlSlots`, `MoveLines`, `ErrorMessage`.
Defined in: `model.go`

## Menu
| Field | Type | Notes |
|---|---|---|
| Layout | Layout | embedded |
| Direction, Spacing, VisibleEntries | string, float64, int | arrangement |
| Style, ActiveStyle, DisabledStyle, FlaggedStyle | StyleID | entry styles by state |
| Cursor | *Element | |
| Order, Hidden | []string | order and hide the entries the game offers |
| Sounds | Sounds | |
| ValueStyle, ValueOffset, ValueOffsets | StyleID, *[2]float64, [][2]float64 | value columns of an entry |
Defined in: `model.go`

## TeamMenu
| Field | Type | Notes |
|---|---|---|
| Menu | Menu | embedded; entries are the team modes single, simul, turns, tag |
| Count | *TeamCount | Layout + Icon, EmptyIcon (*Element), Spacing |
| Title, EnemyTitle | *TextPart | own team / opponent's team chosen by player 1 |
`Load` reports a team menu whose `Hidden` hides every team mode.
Defined in: `model.go`

## Demo
| Field | Type | Notes |
|---|---|---|
| Enabled | bool | demo fight after idling on the title |
| IdleMs | int | idle time before the demo |
| FightMs | int | demo fight duration |
| Lifebar | bool | lifebar shown during the demo |
Defined in: `model.go`

## TextStyle
| Field | Type | Notes |
|---|---|---|
| Font | FontID | root font id |
| Size | float64 | |
| Color, Align | string | |
| Outline | *Outline | Color, Width |
| Shadow | *Shadow | Color, Offset [2]float64 |
| Uppercase | bool | |
Defined in: `model.go`

## Music
| Field | Type | Notes |
|---|---|---|
| File | Path | |
| Volume | *float64 | |
| LoopStartMs | int | loop start point |
Defined in: `model.go`

## Transition / Effect
| Field | Type | Notes |
|---|---|---|
| In, Out | *Effect | enter and leave halves |
| Effect.Kind, Ms, DelayMs, Easing | string, int, int, string | |
| Effect.From | any | side for `slide`, starting scale for `scale` |
Defined in: `model.go`

## SpriteSheet
| Field | Type | Notes |
|---|---|---|
| Image | Path | relative to the sheet's own folder |
| Frames | map[string][4]int | frame rectangles by name |
| Animations | map[string]Animation | Frames []AnimationFrame{Frame, Ms}, Loop *bool (true when unset) |
Defined in: `model.go`

## Sides[T] / Portraits / Cursors
| Field | Type | Notes |
|---|---|---|
| Sides.P1, Sides.P2 | *T | one part per player side |
| Portraits.MirrorP2 | *bool | Portraits embeds Sides[Layout] |
| Cursors.P1, P2, Both | *Element | Both is shown when both sides share a cell |
Defined in: `model.go`

## schema.Issue
| Field | Type | Notes |
|---|---|---|
| Path | string | JSON Pointer, `"/"` for the document |
| Reason | string | |
`schema.Invalid` is `[]Issue` and implements `error`.
Defined in: `schema/schema.go`
