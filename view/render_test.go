package view

import (
	"math"
	"slices"
	"strings"
	"testing"

	"github.com/openkakutou/screenpack"
)

func defaultPack(t *testing.T, edit func(*screenpack.Screenpack)) *Pack {
	t.Helper()
	sp, err := screenpack.Load(screenpack.DefaultFS())
	if err != nil {
		t.Fatal(err)
	}
	if edit != nil {
		edit(sp)
	}
	pack, err := NewPack(sp, sp, screenpack.DefaultFS(), screenpack.DefaultFS())
	if err != nil {
		t.Fatal(err)
	}
	return pack
}

func part(t *testing.T, d *Drawing, id string) Part {
	t.Helper()
	for _, p := range d.Parts {
		if p.ID == id {
			return p
		}
	}
	t.Fatalf("no part %q in %d parts", id, len(d.Parts))
	return Part{}
}

func near(t *testing.T, what string, got, want float32) {
	t.Helper()
	if math.Abs(float64(got-want)) > 1 {
		t.Errorf("%s = %v, want %v", what, got, want)
	}
}

// Every screen of the default screenpack is drawn, with something in it and
// every part inside the picture's bounds or at least touching it.
func TestPack_Draw_DrawsEveryScreenOfTheDefaultScreenpack(t *testing.T) {
	pack := defaultPack(t, nil)
	for _, name := range ScreenNames {
		t.Run(name, func(t *testing.T) {
			d, err := pack.Draw(name, 800, 450, 5000)
			if err != nil {
				t.Fatal(err)
			}
			if len(d.Ops) == 0 || len(d.Parts) == 0 {
				t.Fatalf("%d ops, %d parts", len(d.Ops), len(d.Parts))
			}
			for _, p := range d.Parts {
				if !strings.HasPrefix(p.ID, name+"/") {
					t.Errorf("part %q is not of screen %q", p.ID, name)
				}
				if p.X > 800 || p.Y > 450 || p.X+p.W < 0 || p.Y+p.H < 0 {
					t.Errorf("part %q at %v,%v %vx%v is outside the picture", p.ID, p.X, p.Y, p.W, p.H)
				}
			}
		})
	}
}

// A part is placed by its anchor and offset in units of 1/100 of the height,
// its width by its size, as the format says.
func TestPack_Draw_PlacesAPartByItsAnchorOffsetAndSize(t *testing.T) {
	pack := defaultPack(t, nil)

	d, err := pack.Draw("title", 800, 450, 5000)

	if err != nil {
		t.Fatal(err)
	}
	logo := part(t, d, "title/logo")
	near(t, "logo width (100 units)", logo.W, 450)
	near(t, "logo left (top anchor)", logo.X, 175)
	near(t, "logo top (offset 14 units)", logo.Y, 63)
}

// An offset written in the model moves the part by that many units.
func TestPack_Draw_FollowsAnEditedOffset(t *testing.T) {
	pack := defaultPack(t, func(sp *screenpack.Screenpack) { sp.Screens.Title.Logo.Offset[1] += 10 })

	d, err := pack.Draw("title", 800, 450, 5000)

	if err != nil {
		t.Fatal(err)
	}
	near(t, "logo top (24 units)", part(t, d, "title/logo").Y, 108)
}

func TestPack_Draw_NamesTheElementsOfAListByTheirIndex(t *testing.T) {
	pack := defaultPack(t, nil)

	d, err := pack.Draw("title", 800, 450, 5000)

	if err != nil {
		t.Fatal(err)
	}
	var ids []string
	for _, p := range d.Parts {
		ids = append(ids, p.ID)
	}
	if !slices.Contains(ids, "title/background/0") {
		t.Errorf("parts %v lack title/background/0", ids)
	}
}

func TestPack_Draw_RefusesWhatItCannotDraw(t *testing.T) {
	pack := defaultPack(t, nil)
	if _, err := pack.Draw("credits", 800, 450, 0); err == nil {
		t.Error("an unknown screen is drawn")
	}
	if _, err := pack.Draw("title", 0, 450, 0); err == nil {
		t.Error("an empty picture is drawn")
	}
}

// The title shows either the press-start prompt or the menu, as the game does by phase.
func TestPack_DrawWith_ShowsThePressStartPhaseOrTheMenu(t *testing.T) {
	pack := defaultPack(t, nil)

	start, err := pack.DrawWith("title", 1280, 720, 5000, Options{PressStart: true})
	if err != nil {
		t.Fatal(err)
	}
	menu, err := pack.DrawWith("title", 1280, 720, 5000, Options{})
	if err != nil {
		t.Fatal(err)
	}

	part(t, start, "title/pressStart")
	for _, p := range start.Parts {
		if p.ID == "title/menu" {
			t.Error("the press-start phase draws the menu")
		}
	}
	part(t, menu, "title/menu")
}

// With one player the second side has no cursor and no portrait on the character select.
func TestPack_DrawWith_ShowsOneOrTwoPlayersOnTheSelect(t *testing.T) {
	pack := defaultPack(t, nil)

	one, err := pack.DrawWith("characterSelect", 1280, 720, 5000, Options{Players: 1})
	if err != nil {
		t.Fatal(err)
	}
	two, err := pack.DrawWith("characterSelect", 1280, 720, 5000, Options{Players: 2})
	if err != nil {
		t.Fatal(err)
	}

	has := func(d *Drawing, id string) bool {
		for _, p := range d.Parts {
			if p.ID == id {
				return true
			}
		}
		return false
	}
	if has(one, "characterSelect/portrait/p2") || !has(one, "characterSelect/portrait/p1") {
		t.Error("one player: want the first portrait only")
	}
	if !has(two, "characterSelect/portrait/p2") {
		t.Error("two players: want both portraits")
	}
}

// The game opens a side's team menu before that side has a cursor, a portrait or a name: never over them.
func TestPack_DrawWith_ShowsATeamMenuInPlaceOfItsSide(t *testing.T) {
	pack := defaultPack(t, nil)
	cases := []struct {
		name    string
		options Options
		want    []string
		not     []string
	}{
		{"no team menu", Options{}, []string{"portrait/p1", "portrait/p2"}, []string{"teamMenu"}},
		{"player 1's", Options{TeamMenu: 1}, []string{"teamMenu"}, []string{"portrait/p1", "name/p1", "portrait/p2", "name/p2"}},
		{"player 2's", Options{TeamMenu: 2}, []string{"teamMenu", "portrait/p1", "name/p1"}, []string{"portrait/p2", "name/p2"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			drawing, err := pack.DrawWith("characterSelect", 1280, 720, 5000, c.options)
			if err != nil {
				t.Fatal(err)
			}
			has := func(id string) bool {
				return slices.ContainsFunc(drawing.Parts, func(p Part) bool { return p.ID == "characterSelect/"+id })
			}
			for _, id := range c.want {
				if !has(id) {
					t.Errorf("%s is not drawn", id)
				}
			}
			for _, id := range c.not {
				if has(id) {
					t.Errorf("%s is drawn", id)
				}
			}
			if menu := slices.IndexFunc(drawing.Parts, func(p Part) bool { return p.ID == "characterSelect/teamMenu" }); menu >= 0 {
				left := drawing.Parts[menu].X < 640
				if left != (c.options.TeamMenu == 1) {
					t.Errorf("the menu is at %v", drawing.Parts[menu].X)
				}
			}
		})
	}
}

// The sample names are made up: none belongs to a real game.
func TestSampleNames_AreNeutral(t *testing.T) {
	for _, real := range []string{"Kyo", "Iori", "Terry", "Mai", "Ryu", "Ken", "Chun-Li", "Guile", "Sagat", "Vega", "Zangief", "Blanka", "Dhalsim", "Honda", "Balrog", "Cammy", "Akuma", "Sakura", "Dan", "Rose"} {
		if slices.Contains(sampleNames, real) {
			t.Errorf("sample name %q is a real game's", real)
		}
	}
}

// An element with a side is drawn only for the side the game says won (results, victory) or continues
// (continue); an element with no side is always drawn.
func TestPack_Draw_DrawsAnElementOfASideOnlyForThatSide(t *testing.T) {
	red, blue, plain := "#ff0000", "#0000ff", "#00ff00"
	pack := defaultPack(t, func(sp *screenpack.Screenpack) {
		sp.Screens.Results.Background = append(sp.Screens.Results.Background,
			screenpack.Element{Type: "rect", Color: red, Side: "p1"},
			screenpack.Element{Type: "rect", Color: blue, Side: "p2"},
			screenpack.Element{Type: "rect", Color: plain})
		sp.Screens.Title.Background = append(sp.Screens.Title.Background, screenpack.Element{Type: "rect", Color: red, Side: "p1"})
	})
	has := func(d *Drawing, color string) bool {
		want := parseColor(color, 1)
		return slices.ContainsFunc(d.Ops, func(op Op) bool { return op.Kind == OpRect && op.Color == want })
	}
	cases := []struct {
		side              int
		wantRed, wantBlue bool
	}{{0, true, false}, {1, true, false}, {2, false, true}}
	for _, c := range cases {
		d, err := pack.DrawWith("results", 800, 450, 5000, Options{Side: c.side})
		if err != nil {
			t.Fatal(err)
		}
		if has(d, red) != c.wantRed || has(d, blue) != c.wantBlue || !has(d, plain) {
			t.Errorf("side %d: red %v blue %v plain %v", c.side, has(d, red), has(d, blue), has(d, plain))
		}
	}
	title, err := pack.Draw("title", 800, 450, 5000)
	if err != nil {
		t.Fatal(err)
	}
	if has(title, red) {
		t.Error("an element of a side is drawn on a screen that has no winner")
	}
}

// width is the pixel width of the first text run of d that holds text.
func runText(d *DrawList, op Op) string {
	var s []rune
	for _, g := range d.Glyphs[op.First : op.First+op.N] {
		s = append(s, g.R)
	}
	return string(s)
}

// A text style with fit shrinks a text that is too wide down to its floor size, then cuts it with an
// ellipsis; a text that fits is drawn at the style's size.
func TestLayout_Text_FitsTheStyleWidthByShrinkingThenCutting(t *testing.T) {
	pack := defaultPack(t, func(sp *screenpack.Screenpack) {
		st := sp.TextStyles["name"]
		st.Size = 8
		st.Fit = &screenpack.Fit{Width: 45, MinSize: 5}
		sp.TextStyles["name"] = st
	})
	v := View{W: 1280, H: 720}
	unit := float32(7.2)
	draw := func(name string) (Op, string, float32) {
		l := NewLayout(pack)
		var dst DrawList
		l.Versus(&dst, v, VersusState{P1: name, ElapsedMs: 5000})
		for _, op := range dst.Ops {
			if op.Kind == OpText && op.Color.R > 0.9 && op.Color.G > 0.9 && op.Color.B > 0.9 {
				last := dst.Glyphs[op.First+op.N-1]
				adv, _ := pack.Face(op.Font, op.Px).GlyphAdvance(last.R)
				return op, runText(&dst, op), last.X + float32(adv)/64
			}
		}
		t.Fatalf("no text for %q", name)
		return Op{}, "", 0
	}
	op, text, w := draw("Al")
	if op.Px != int(8*unit+0.5) || text != "Al" {
		t.Errorf("a short name: %d px %q, want %d px", op.Px, text, int(8*unit+0.5))
	}
	op, text, w = draw("Medium name")
	if op.Px >= int(8*unit+0.5) || op.Px < int(5*unit+0.5) || text != "Medium name" || w > 45*unit+0.5 {
		t.Errorf("a long name: %d px %q %.0f wide, want a size between 36 and 58 px, whole, within %.0f", op.Px, text, w, 45*unit)
	}
	op, text, w = draw("Doctor Strange (Mr.Giang) and more")
	if op.Px != int(5*unit+0.5) || !strings.HasSuffix(text, "…") || len([]rune(text)) >= len("Doctor Strange (Mr.Giang) and more") || w > 45*unit+0.5 {
		t.Errorf("a very long name: %d px %q %.0f wide, want the floor size 36, an ellipsis, within %.0f", op.Px, text, w, 45*unit)
	}
}

// A draw list that does not ask for marks gets none, and a warm frame allocates nothing for them: the game draws
// every frame with it.
func TestLayout_Frame_MarksNothingUnlessAsked(t *testing.T) {
	pack := defaultPack(t, nil)
	l := NewLayout(pack)
	var dst DrawList
	entries := []string{"Arcade", "Versus", "Options"}
	frame := func() {
		dst.Reset()
		l.Title(&dst, View{W: 1280, H: 720}, TitleState{Phase: PhaseMenu, Entries: entries, ElapsedMs: 5000})
	}
	frame()
	if len(dst.Marks) != 0 {
		t.Errorf("%d marks without asking", len(dst.Marks))
	}
	if got := testing.AllocsPerRun(20, frame); got != 0 {
		t.Errorf("a warm title frame allocates %v times, want 0", got)
	}
	dst.Marking = true
	frame()
	if len(dst.Marks) == 0 {
		t.Error("no marks when asked")
	}
}
