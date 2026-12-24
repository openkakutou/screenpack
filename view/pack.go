// Package view draws a screenpack screen as a flat list of rects, images and
// text runs, the way the game does (units, anchors, pivots, offsets, sizes,
// menus, transitions), so that a tool shows a screen without a second
// renderer. It draws nothing itself: the caller paints the list.
package view

import (
	"fmt"
	"image"
	"io/fs"
	"path"

	"github.com/openkakutou/screenpack"
	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/font/sfnt"
	_ "golang.org/x/image/webp" // registers WebP for image.DecodeConfig
	_ "image/png"
)

type faceKey struct {
	font FontRef
	px   int
}

type scopeKey struct{ screen, part string }

// Pack is a resolved screenpack with what layout needs from its files: the
// parsed fonts, the image sizes and the cached font faces.
type Pack struct {
	resolved *screenpack.Resolved
	// fsys holds the files of the pack and of the built-in default, by Source.
	fsys        [2]fs.FS
	fonts       map[FontRef]*sfnt.Font
	faces       map[faceKey]font.Face
	sizes       map[Asset][2]int
	scopes      map[scopeKey]scope
	sheetImages map[Asset]string
}

// NewPack resolves own against def and parses both packs' fonts. ownFS and
// defFS hold the files of each.
func NewPack(own, def *screenpack.Screenpack, ownFS, defFS fs.FS) (*Pack, error) {
	resolved, err := screenpack.Resolve(own, def)
	if err != nil {
		return nil, err
	}
	p := &Pack{
		resolved:    resolved,
		fsys:        [2]fs.FS{ownFS, defFS},
		fonts:       map[FontRef]*sfnt.Font{},
		faces:       map[faceKey]font.Face{},
		sizes:       map[Asset][2]int{},
		scopes:      map[scopeKey]scope{},
		sheetImages: map[Asset]string{},
	}
	for src, sp := range [2]*screenpack.Screenpack{own, def} {
		for id, file := range sp.Fonts {
			data, err := fs.ReadFile(p.fsys[src], string(file))
			if err != nil {
				return nil, fmt.Errorf("font %s: %w", file, err)
			}
			parsed, err := opentype.Parse(data)
			if err != nil {
				return nil, fmt.Errorf("font %s: %w", file, err)
			}
			p.fonts[FontRef{screenpack.Source(src), id}] = parsed
		}
	}
	return p, nil
}

// Resolved is the pack's own screens and the default's, filled in.
func (p *Pack) Resolved() *screenpack.Resolved { return p.resolved }

// Face returns the font at a pixel size, created once. It is nil when the
// font is unknown.
func (p *Pack) Face(f FontRef, px int) font.Face {
	key := faceKey{f, px}
	if face, ok := p.faces[key]; ok {
		return face
	}
	parsed, ok := p.fonts[f]
	if !ok {
		return nil
	}
	face, err := opentype.NewFace(parsed, &opentype.FaceOptions{Size: float64(px), DPI: 72, Hinting: font.HintingNone})
	if err != nil {
		return nil // only a non-positive size fails, and layout asks for at least 1 px
	}
	p.faces[key] = face
	return face
}

// imageSize reads an image's size once, from its header only; ok is false
// when the file cannot be read as an image.
func (p *Pack) imageSize(a Asset) (w, h int, ok bool) {
	if size, seen := p.sizes[a]; seen {
		return size[0], size[1], size[0] > 0
	}
	var size [2]int
	if file, err := p.fsys[a.Source].Open(a.Path); err == nil {
		cfg, _, err := image.DecodeConfig(file)
		file.Close()
		if err == nil {
			size = [2]int{cfg.Width, cfg.Height}
		}
	}
	p.sizes[a] = size
	return size[0], size[1], size[0] > 0
}

// screenpack is the pack a Source names.
func (p *Pack) screenpack(src screenpack.Source) *screenpack.Screenpack {
	if src == screenpack.FromDefault {
		return p.resolved.Default
	}
	return p.resolved.Pack
}

// sheetImage is the image path, relative to its pack, of a sprite sheet, and
// the sheet.
func (p *Pack) sheetImage(src screenpack.Source, sheet screenpack.Path) (string, *screenpack.SpriteSheet) {
	spec := p.screenpack(src).Sheets[sheet]
	if spec == nil {
		return "", nil
	}
	key := Asset{src, string(sheet)}
	file, ok := p.sheetImages[key]
	if !ok {
		file = path.Join(path.Dir(string(sheet)), string(spec.Image))
		p.sheetImages[key] = file
	}
	return file, spec
}

// scope is where a part's names are looked up: its pack's assets and fonts,
// and text styles from the screen's own then the pack's root.
type scope struct {
	src    screenpack.Source
	styles map[screenpack.StyleID]screenpack.TextStyle
}

// scope returns the scope of a screen part ("" for the screen's own
// background and foreground). A part the pack leaves out comes from the
// default pack and keeps using its styles and assets.
func (p *Pack) scope(screen, part string) scope {
	key := scopeKey{screen, part}
	if sc, ok := p.scopes[key]; ok {
		return sc
	}
	src := p.resolved.Source(screen, part)
	sc := scope{src: src, styles: screenStyles(&p.screenpack(src).Screens, screen)}
	p.scopes[key] = sc
	return sc
}

// screenBase is the fields every screen file has, of the named screen; nil
// for an unknown name.
func screenBase(s *screenpack.Screens, screen string) *screenpack.Screen {
	switch screen {
	case "title":
		return &s.Title.Screen
	case "options":
		return &s.Options.Screen
	case "pause":
		return &s.Pause.Screen
	case "moveList":
		return &s.MoveList.Screen
	case "matchSetup":
		return &s.MatchSetup.Screen
	case "versus":
		return &s.Versus.Screen
	case "results":
		return &s.Results.Screen
	case "characterSelect":
		return &s.CharacterSelect.Screen
	case "stageSelect":
		return &s.StageSelect.Screen
	case "continue":
		return &s.Continue.Screen
	case "victory":
		return &s.Victory.Screen
	case "error":
		return &s.Error.Screen
	}
	return nil
}

// screenStyles are a screen's own text styles.
func screenStyles(s *screenpack.Screens, screen string) map[screenpack.StyleID]screenpack.TextStyle {
	if base := screenBase(s, screen); base != nil {
		return base.TextStyles
	}
	return nil
}

// style finds a text style: the screen's first, then the pack's root.
func (p *Pack) style(sc scope, id screenpack.StyleID) screenpack.TextStyle {
	if st, ok := sc.styles[id]; ok {
		return st
	}
	return p.screenpack(sc.src).TextStyles[id]
}

// defaultWarningColor is the format's own default for the root file's
// warningColor, which the library leaves empty when the file omits it.
const defaultWarningColor = "#dc3c3c"

// warning is the color that tints what the game flags as a problem, from the
// root file of the pack a part comes from.
func (p *Pack) warning(sc scope) string {
	if color := p.screenpack(sc.src).WarningColor; color != "" {
		return color
	}
	return defaultWarningColor
}
