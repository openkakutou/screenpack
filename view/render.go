package view

import (
	"fmt"
	"slices"
	"strconv"
	"unicode/utf8"
)

// ScreenNames are the screens of a screenpack, in the order the game's
// flow meets them.
var ScreenNames = []string{
	"title", "characterSelect", "stageSelect", "matchSetup", "versus", "options",
	"pause", "moveList", "dialogue", "results", "continue", "victory", "error",
}

// Part is a part of a screen as drawn: its id ("title/logo",
// "title/background/1") and the box its ops cover, in pixels, with the range
// of Ops it owns.
type Part struct {
	ID   string  `json:"id"`
	X    float32 `json:"x"`
	Y    float32 `json:"y"`
	W    float32 `json:"w"`
	H    float32 `json:"h"`
	From int     `json:"from"`
	To   int     `json:"to"`
}

// Drawing is a screen drawn at a size: the list to paint, and its parts.
type Drawing struct {
	Width  int     `json:"width"`
	Height int     `json:"height"`
	Ops    []Op    `json:"ops"`
	Glyphs []Glyph `json:"glyphs"`
	Parts  []Part  `json:"parts"`
}

// samplePortraits gives every character the same portraits: the real ones
// belong to characters, which a screenpack does not have.
type samplePortraits struct{}

func (samplePortraits) PortraitSize(_ int, large bool) (w, h float32, ok bool) {
	if large {
		return 140, 200, true
	}
	return 40, 40, true
}

// sampleNames are made up: a screenpack has no characters, and none of a real game's is used.
var sampleNames = []string{
	"Alex", "Blake", "Casey", "Drew", "Emery", "Frankie", "Gray", "Harper",
	"Indigo", "Jules", "Kai", "Lane", "Morgan", "Nico", "Orion", "Parker",
	"Quinn", "Riley", "Sage", "Tatum",
}

// sampleStages are made up too.
var sampleStages = []string{"Rooftop Dusk", "Harbour Lights", "Quiet Garden", "Old Gym", "Neon Alley"}

// Options choose the state a screen is shown in.
type Options struct {
	// PressStart shows the title's press-start prompt instead of its menu.
	PressStart bool
	// Players is how many sides pick on the character select, 1 or 2 (0 is 2).
	Players int
	// TeamMenu is the side whose team menu is open on the character select, 1 or 2 (0 is none): the side has no
	// cursor, portrait nor name yet, and neither has the one that picks after it.
	TeamMenu int
	// Side is the side shown as the winner (results, victory), as the one continuing (continue) or as the one that
	// talks (dialogue): 1 or 2 (0 is 1).
	Side int
}

func sampleRoster() (roster []Entry, cells []int) {
	for i, name := range sampleNames {
		roster = append(roster, Entry{Display: name})
		cells = append(cells, i)
	}
	return roster, cells
}

// Draw lays a screen out at w x h pixels, elapsedMs after it appeared, with
// sample content: menus with usual entries, a roster of twenty names, and a
// stand-in for each portrait.
func (p *Pack) Draw(screen string, w, h, elapsedMs int) (*Drawing, error) {
	return p.DrawWith(screen, w, h, elapsedMs, Options{})
}

// DrawWith is Draw in the state the options choose.
func (p *Pack) DrawWith(screen string, w, h, elapsedMs int, opts Options) (*Drawing, error) {
	if w < 1 || h < 1 {
		return nil, fmt.Errorf("size %dx%d", w, h)
	}
	l := NewLayout(p)
	v := View{W: w, H: h}
	dst := &DrawList{Marking: true}
	roster, cells := sampleRoster()
	var ports PortraitSizes = samplePortraits{}
	side := Side(opts.Side)
	if side != Player2 {
		side = Player1
	}
	menu := []string{"Arcade", "Free Battle", "Survival", "Survival Co-op", "Team Arcade", "Team Co-op", "Team Versus", "Time Attack", "Training", "Versus", "Versus Co-op", "Watch", "Replays", "Options", "Quit"}
	switch screen {
	case "title":
		phase := PhaseMenu
		if opts.PressStart {
			phase = PhasePressStart
		}
		l.Title(dst, v, TitleState{Phase: phase, Entries: menu, Cursor: 1, ElapsedMs: elapsedMs, Version: "0.1.0"})
	case "characterSelect":
		sides := [2]SideSelect{{Shown: true, Cursor: 2}, {Shown: opts.Players != 1, Cursor: 5}}
		var team TeamMenuState
		if opts.TeamMenu == 1 || opts.TeamMenu == 2 {
			picking := opts.TeamMenu - 1
			for i := picking; i < len(sides); i++ {
				sides[i].Shown = false
			}
			team = TeamMenuState{Open: true, Side: picking, Title: "Mode", Rows: []Row{{Label: "Single"}, {Label: "Simul"}, {Label: "Turns"}}, Cursor: 1, Counted: true, Count: 2}
		}
		l.CharacterSelect(dst, v, SelectState{
			Title: "Select your fighter", Roster: roster, Cells: cells,
			Sides:     sides,
			Focus:     2,
			TeamMenu:  team,
			Portraits: ports, ElapsedMs: elapsedMs,
		})
	case "stageSelect":
		var stages []Entry
		for _, name := range sampleStages {
			stages = append(stages, Entry{Display: name})
		}
		l.StageSelect(dst, v, StageSelectState{Title: "Select a stage", Roster: stages, Cells: []int{0, 1, 2, 3, 4}, Cursor: 1, ElapsedMs: elapsedMs})
	case "matchSetup":
		l.MatchSetup(dst, v, MatchSetupState{Title: "Match setup", Cursor: 3, ElapsedMs: elapsedMs, Rows: []Row{
			{Label: "Rounds", Values: [2]string{"best of 3"}}, {Label: "Time", Values: [2]string{"99 seconds"}},
			{Label: "Player 2", Values: [2]string{"Human"}}, {Label: "Start match"}}})
	case "versus":
		l.Versus(dst, v, VersusState{P1: "Alex", P2: "Blake", Stage: "Rooftop Dusk", P1Char: 0, P2Char: 1, Portraits: ports, ElapsedMs: elapsedMs})
	case "options":
		l.Options(dst, v, OptionsState{Title: "Options", Cursor: 0, ElapsedMs: elapsedMs, Rows: []Row{
			{Label: "Gameplay"}, {Label: "Audio"}, {Label: "Video"}, {Label: "Controls"}, {Label: "Appearance"}, {Label: "Back"}}})
	case "pause":
		l.Pause(dst, v, PauseState{Title: "Pause", Entries: []string{"Continue", "Restart", "Character Change", "Move List", "Options", "Exit"}, Cursor: 0, ElapsedMs: elapsedMs})
	case "moveList":
		line := func(name, keys string) MoveLine {
			return MoveLine{{Align: MoveLeft, Runs: []MoveRun{{Text: name}}}, {Align: MoveRight, Runs: []MoveRun{{Text: keys}}}}
		}
		l.MoveList(dst, v, MoveListState{Title: "Move list", ElapsedMs: elapsedMs, Lines: []MoveLine{
			line("Fireball", "D, DF, F + A"), line("Uppercut", "F, D, DF + B"), line("Spin kick", "D, DB, B + C"),
			line("Super", "D, DF, F, D, DF, F + A"), line("Throw", "F + C"), line("Taunt", "Start"),
			line("Dash", "F, F"), line("Backdash", "B, B"), line("Roll", "D, DF, F + A + B"), line("Guard cancel", "F + A + B")}})
	case "dialogue":
		l.sampleDialogue(dst, v, side, elapsedMs)
	case "results":
		l.Results(dst, v, ResultsState{Side: side, Message: "Player 1 wins", Score: "2 - 0", Winner: "Alex", WinnerChar: 0, Portraits: ports, Entries: []string{"Rematch", "Back to selection"}, Cursor: 0, ElapsedMs: elapsedMs})
	case "continue":
		l.Continue(dst, v, ContinueState{Side: side, Message: "Continue?", Countdown: "9", Char: 0, Portraits: ports, Entries: []string{"Yes", "No"}, ElapsedMs: elapsedMs})
	case "victory":
		l.Victory(dst, v, VictoryState{Side: side, Name: "Alex", Message: "Congratulations!", Char: 0, Portraits: ports, ElapsedMs: elapsedMs})
	case "error":
		l.Error(dst, v, ErrorState{Title: "Something went wrong", Message: "No characters found. Put character folders in the characters folder.", Hint: "Press Enter to quit", ElapsedMs: elapsedMs})
	default:
		return nil, fmt.Errorf("unknown screen %q", screen)
	}
	return &Drawing{Width: w, Height: h, Ops: dst.Ops, Glyphs: dst.Glyphs, Parts: p.parts(dst)}, nil
}

// sampleDialogue is a dialogue where side talks and the other has spoken, the portraits those of the sample roster.
func (l *Layout) sampleDialogue(dst *DrawList, v View, side Side, elapsedMs int) {
	const sampleW, sampleH = 140, 200
	state := DialogueState{Side: side, Started: true, ElapsedMs: elapsedMs, Lines: [2]DialogueLine{
		{Name: "Alex", Text: "So you came after all.\nI was about to go home."},
		{Name: "Blake", Text: "Go home? You would have missed the best part of the evening."},
	}}
	for i := range state.Lines {
		line := &state.Lines[i]
		line.Typed = utf8.RuneCountInString(line.Text)
		line.Face = DialogueFace{Picture: i, W: sampleW, H: sampleH, BaseW: sampleW, BaseH: sampleH, Shown: true}
	}
	l.Dialogue(dst, v, state)
	for i := range dst.Ops {
		if dst.Ops[i].Kind == OpPicture {
			dst.Ops[i].Kind = OpPortrait
			dst.Ops[i].Portrait = PortraitRef{Character: dst.Ops[i].Picture, Large: true}
		}
	}
}

// parts are the marks of a list with their boxes; a part with no op is left out.
func (p *Pack) parts(dst *DrawList) []Part {
	var parts []Part
	for i, m := range dst.Marks {
		end := len(dst.Ops)
		if i+1 < len(dst.Marks) {
			end = dst.Marks[i+1].At
		}
		if end <= m.At {
			continue
		}
		part := Part{ID: m.Part, From: m.At, To: end}
		minX, minY, maxX, maxY := float32(1e9), float32(1e9), float32(-1e9), float32(-1e9)
		for _, op := range dst.Ops[m.At:end] {
			x0, y0, x1, y1 := p.bounds(dst, op)
			minX, minY, maxX, maxY = min(minX, x0), min(minY, y0), max(maxX, x1), max(maxY, y1)
		}
		part.X, part.Y, part.W, part.H = minX, minY, maxX-minX, maxY-minY
		if j := slices.IndexFunc(parts, func(o Part) bool { return o.ID == m.Part }); j >= 0 {
			parts[j] = merge(parts[j], part)
			continue
		}
		parts = append(parts, part)
	}
	return parts
}

// merge joins two runs of the same part into the box covering both.
func merge(a, b Part) Part {
	x0, y0 := min(a.X, b.X), min(a.Y, b.Y)
	x1, y1 := max(a.X+a.W, b.X+b.W), max(a.Y+a.H, b.Y+b.H)
	return Part{ID: a.ID, X: x0, Y: y0, W: x1 - x0, H: y1 - y0, From: min(a.From, b.From), To: max(a.To, b.To)}
}

// bounds is the box an op covers: a text's is its run's width by the font's
// height.
func (p *Pack) bounds(dst *DrawList, op Op) (x0, y0, x1, y1 float32) {
	if op.Kind != OpText {
		return op.X, op.Y, op.X + op.W, op.Y + op.H
	}
	face := p.Face(op.Font, op.Px)
	if face == nil || op.N == 0 {
		return op.X, op.Y, op.X, op.Y
	}
	last := dst.Glyphs[op.First+op.N-1]
	adv, _ := face.GlyphAdvance(last.R)
	m := face.Metrics()
	return op.X, op.Y - float32(m.Ascent)/64, op.X + last.X + float32(adv)/64, op.Y + float32(m.Descent)/64
}

// PartID is the id of the i-th element of a list part.
func PartID(screen, list string, i int) string { return screen + "/" + list + "/" + strconv.Itoa(i) }
