package view

import (
	"math"
	"strings"
	"testing"
)

func dialogueOf(t *testing.T, s DialogueState) (*DrawList, *Pack) {
	t.Helper()
	pack := defaultPack(t, nil)
	dst := &DrawList{Marking: true}
	s.ElapsedMs = 10000
	NewLayout(pack).Dialogue(dst, View{W: 1280, H: 720}, s)
	return dst, pack
}

// textOf is what the ops of a part write, a line per run.
func textOf(dst *DrawList, pack *Pack, part string) string {
	var lines []string
	for _, p := range pack.parts(dst) {
		if p.ID != part {
			continue
		}
		for _, op := range dst.Ops[p.From:p.To] {
			var b strings.Builder
			for _, g := range dst.Glyphs[op.First : op.First+op.N] {
				b.WriteRune(g.R)
			}
			lines = append(lines, b.String())
		}
	}
	return strings.Join(lines, "|")
}

func pictures(dst *DrawList) (ops []Op) {
	for _, op := range dst.Ops {
		if op.Kind == OpPicture {
			ops = append(ops, op)
		}
	}
	return ops
}

const longLine = "You dare to stand in my way, you clearly do not know who I am, nor what I have done to the ones before you."

func TestDialogue_TypesALineWithoutMovingItsWords(t *testing.T) {
	whole, pack := dialogueOf(t, DialogueState{Started: true, Lines: [2]DialogueLine{{Text: longLine, Typed: 1000}}})
	lines := strings.Split(textOf(whole, pack, "dialogue/text/p1"), "|")
	if len(lines) < 2 || strings.Join(lines, " ") != longLine {
		t.Fatalf("the whole line shows as %q, want it on several lines", lines)
	}
	// Two characters into the second line, the space between the two lines typed too.
	part, pack := dialogueOf(t, DialogueState{Started: true, Lines: [2]DialogueLine{{Text: longLine, Typed: len(lines[0]) + 3}}})
	want := lines[0] + "|" + lines[1][:2]
	if got := textOf(part, pack, "dialogue/text/p1"); got != want {
		t.Errorf("typed %d characters shows %q, want %q", len(lines[0])+3, got, want)
	}
}

func TestDialogue_ANewLineOfTheTextAndLettersOfSeveralBytes(t *testing.T) {
	dst, pack := dialogueOf(t, DialogueState{Started: true, Lines: [2]DialogueLine{1: {Text: "Été\nchaud", Typed: 6}}})
	if got := textOf(dst, pack, "dialogue/text/p2"); got != "Été|ch" {
		t.Errorf("shows %q, want Été|ch", got)
	}
}

func TestDialogue_KeepsBlankLinesAndTheSpacesThatBeginALine(t *testing.T) {
	const text = "one\n\n  two"
	dst, pack := dialogueOf(t, DialogueState{Started: true, Lines: [2]DialogueLine{{Text: text, Typed: len(text)}}})
	if got := textOf(dst, pack, "dialogue/text/p1"); got != "one|  two" {
		t.Errorf("shows %q, want one then two with its spaces", got)
	}
	var ys []float32
	for _, op := range dst.Ops {
		if op.Kind == OpText {
			ys = append(ys, op.Y)
		}
	}
	plain, _ := dialogueOf(t, DialogueState{Started: true, Lines: [2]DialogueLine{{Text: "one\ntwo", Typed: 7}}})
	var near []float32
	for _, op := range plain.Ops {
		if op.Kind == OpText {
			near = append(near, op.Y)
		}
	}
	if len(ys) != 2 || len(near) != 2 || math.Abs(float64((ys[1]-ys[0])-2*(near[1]-near[0]))) > 0.01 {
		t.Errorf("lines at %v, and %v without the blank one", ys, near)
	}
}

func TestDialogue_ShowsItsElementsAloneBeforeItStarts(t *testing.T) {
	dst, _ := dialogueOf(t, DialogueState{Lines: [2]DialogueLine{{Name: "Alex", Text: "Hi", Typed: 2, Face: DialogueFace{Shown: true, W: 10, H: 10, BaseW: 10, BaseH: 10}}}})
	for _, op := range dst.Ops {
		if op.Kind != OpRect {
			t.Errorf("draws %+v before the start", op)
		}
	}
	if len(dst.Ops) == 0 {
		t.Error("draws nothing")
	}
}

func TestDialogue_TheSideThatTalksHasItsElements(t *testing.T) {
	none, _ := dialogueOf(t, DialogueState{})
	talks, _ := dialogueOf(t, DialogueState{Side: Player2})
	if len(talks.Ops) <= len(none.Ops) {
		t.Errorf("%d ops when player 2 talks, %d when nobody does", len(talks.Ops), len(none.Ops))
	}
}

func TestDialogue_AMovingPortraitKeepsTheScaleAndThePlaceOfTheStillOne(t *testing.T) {
	still := DialogueFace{Shown: true, Picture: 7, W: 100, H: 200, BaseW: 100, BaseH: 200}
	moving := DialogueFace{Shown: true, Picture: 8, X: 10, Y: 20, W: 50, H: 100, BaseW: 100, BaseH: 200}
	a, _ := dialogueOf(t, DialogueState{Started: true, Lines: [2]DialogueLine{{Face: still}, {Face: still}}})
	b, _ := dialogueOf(t, DialogueState{Started: true, Lines: [2]DialogueLine{{Face: moving}, {Face: moving}}})
	base, moved := pictures(a), pictures(b)
	if len(base) != 2 || len(moved) != 2 || moved[0].Picture != 8 {
		t.Fatalf("pictures %+v and %+v, want one a side", base, moved)
	}
	scale := base[0].H / 200
	same := func(got, want float32) bool { return math.Abs(float64(got-want)) < 0.01 }
	if !same(moved[0].X, base[0].X+10*scale) || !same(moved[0].Y, base[0].Y+20*scale) || !same(moved[0].W, 50*scale) {
		t.Errorf("player 1's moves to %+v from %+v at scale %v", moved[0], base[0], scale)
	}
	right := base[1].X + base[1].W
	if !same(moved[1].X+moved[1].W, right-10*scale) || moved[1].U0 != 1 || moved[1].U1 != 0 {
		t.Errorf("player 2's is %+v, want it mirrored inside %+v", moved[1], base[1])
	}
}
