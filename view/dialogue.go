package view

import (
	"strings"
	"unicode/utf8"

	"github.com/openkakutou/screenpack"
)

// DialogueState is what the game shows of a dialogue between two fighters, over the match.
type DialogueState struct {
	Lines [2]DialogueLine
	// Side is the side whose line is shown: the elements of that side are drawn.
	Side Side
	// Started is false until the portraits, the names and the texts show: the screen's elements stand alone.
	Started   bool
	ElapsedMs int
}

// DialogueLine is what one side shows.
type DialogueLine struct {
	Name string
	// Text is the whole line, a newline in it ends a line of the screen; Typed is how many of its characters show.
	// The line is wrapped whole, so a word does not jump to the next line while it is typed.
	Text  string
	Typed int
	Face  DialogueFace
}

// DialogueFace is the portrait a side shows: a picture of the host's own (OpPicture).
type DialogueFace struct {
	Shown   bool
	Picture int
	// W and H are its size, X and Y the place of its top left corner from that of the side's still portrait,
	// whose size is BaseW by BaseH. The screenpack places the still one, and the others move from there.
	X, Y, W, H   float32
	BaseW, BaseH float32
}

// Dialogue adds the dialogue to dst: background, the portraits, the names, the texts, foreground.
func (l *Layout) Dialogue(dst *DrawList, view View, s DialogueState) {
	d := l.pack.resolved.Screens.Dialogue
	screen, from := view.rect(), len(dst.Ops)
	l.side = s.Side.name()
	defer func() { l.side = "" }()
	l.elements(dst, view, l.tagged(dst, "dialogue", "", "background"), d.Background, screen, s.ElapsedMs)
	if s.Started {
		for side := range s.Lines {
			l.dialogueSide(dst, view, d, side, &s.Lines[side])
		}
	}
	l.elements(dst, view, l.tagged(dst, "dialogue", "", "foreground"), d.Foreground, screen, s.ElapsedMs)
	fadeIn(dst, from, &d.Screen, s.ElapsedMs)
}

// dialogueSide draws the portrait, the name and the text of a side.
func (l *Layout) dialogueSide(dst *DrawList, view View, d *screenpack.Dialogue, side int, line *DialogueLine) {
	screen := view.rect()
	if d.Portrait != nil && line.Face.Shown {
		if dst.Marking {
			l.mark(dst, "dialogue/portrait/"+sideKey(side))
		}
		lay, mirror := d.Portrait.P1, false
		if side == 1 {
			lay, mirror = d.Portrait.P2, d.Portrait.MirrorP2 == nil || *d.Portrait.MirrorP2
		}
		dialogueFace(dst, view, lay, &line.Face, mirror, screen)
	}
	if name := sideOf(d.Name, side); name != nil {
		l.text(dst, view, l.tagged(dst, "dialogue", "name", "name/"+sideKey(side)), &name.Layout, name.Style, line.Name, screen, 1, "")
	}
	if text := sideOf(d.Text, side); text != nil {
		l.typedText(dst, view, l.tagged(dst, "dialogue", "text", "text/"+sideKey(side)), text, line, screen)
	}
}

// sideOf is a side's part, nil without one.
func sideOf[T any](parts *screenpack.Sides[T], side int) *T {
	if parts == nil {
		return nil
	}
	if side == 1 {
		return parts.P2
	}
	return parts.P1
}

// dialogueFace places the still portrait, then the picture shown from it, mirrored inside its box.
func dialogueFace(dst *DrawList, view View, lay *screenpack.Layout, face *DialogueFace, mirror bool, screen rect) {
	if lay == nil || face.BaseW <= 0 || face.BaseH <= 0 {
		return
	}
	w, h := boxSize(lay.Size, face.BaseW, face.BaseH, view)
	box := place(screen, lay, w, h, view.unit())
	scaleX, scaleY := w/face.BaseW, h/face.BaseH
	op := Op{
		Kind: OpPicture, Picture: face.Picture, Color: Color{1, 1, 1, 1}, U1: 1, V1: 1,
		X: box.x + face.X*scaleX, Y: box.y + face.Y*scaleY, W: face.W * scaleX, H: face.H * scaleY,
	}
	if mirror {
		op.X = box.x + box.w - face.X*scaleX - op.W
		op.U0, op.U1 = 1, 0
	}
	dst.Ops = append(dst.Ops, op)
}

// typedText draws the typed part of a line, wrapped whole inside the part's width.
func (l *Layout) typedText(dst *DrawList, view View, sc scope, part *screenpack.DialogueText, line *DialogueLine, screen rect) {
	style, ok := l.styled(sc, part.Style, view)
	if !ok || line.Typed <= 0 {
		return
	}
	unit := view.unit()
	width := float32(part.Width) * unit
	lineH := float32(part.LineSpacing) * unit
	if lineH <= 0 {
		lineH = float32(style.style.Size) * unit * errorLineSpacing
	}
	lines := l.dialogueLines(style, line.Text, width)
	box := place(screen, &part.Layout, width, lineH*float32(len(lines)), unit)
	factor := alignFactor(style.style.Align)
	typed := typedBytes(line.Text, line.Typed)
	for i, span := range lines {
		text := line.Text[span[0]:span[1]]
		shown := min(typed-span[0], len(text))
		if shown <= 0 {
			continue
		}
		left := box.x + (width-style.width(text))*factor
		style.emit(dst, text[:shown], left, box.y+(float32(i)+0.5)*lineH, 1)
	}
}

// dialogueLines is where each line of the screen starts and ends in text: every newline ends one, so two make a blank
// line, and the spaces that begin a line stay (wrapText, Ikemen GO v1.0.0, font.go:1039-1240).
func (l *Layout) dialogueLines(style styled, text string, width float32) [][2]int {
	l.spans = l.spans[:0]
	for start := 0; start <= len(text); {
		end := len(text)
		if i := strings.IndexByte(text[start:], '\n'); i >= 0 {
			end = start + i
		}
		l.wrapParagraph(style, text, start, end, width)
		start = end + 1
	}
	return l.spans
}

// wrapParagraph adds the lines of text[start:end], which has no newline.
func (l *Layout) wrapParagraph(style styled, text string, start, end int, width float32) {
	at, from := start, start
	for _, line := range l.wrap(style, text[start:end], width) {
		for text[at] == ' ' {
			at++ // wrap leaves out the spaces between two lines, and before the first
		}
		if from != start {
			from = at
		}
		at += len(line)
		l.spans = append(l.spans, [2]int{from, at})
		from = at
	}
	if from == start {
		l.spans = append(l.spans, [2]int{start, start})
	}
}

// typedBytes is how many bytes the first n characters of text take.
func typedBytes(text string, n int) int {
	bytes := 0
	for range n {
		if bytes >= len(text) {
			break
		}
		_, size := utf8.DecodeRuneInString(text[bytes:])
		bytes += size
	}
	return bytes
}
