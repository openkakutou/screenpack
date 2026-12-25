package screenpack

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
)

// memoryPack copies a screenpack folder into memory, the JSON files passed through edit.
func memoryPack(t *testing.T, fsys fs.FS, edit func(name string, data []byte) []byte) fstest.MapFS {
	t.Helper()
	out := fstest.MapFS{}
	err := fs.WalkDir(fsys, ".", func(name string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		data, err := fs.ReadFile(fsys, name)
		if err != nil {
			return err
		}
		if strings.HasSuffix(name, ".json") && edit != nil {
			data = edit(name, data)
		}
		out[name] = &fstest.MapFile{Data: data}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// withComments puts a line comment after every line of a JSON file that ends
// with a comma or an opening bracket, "// note N" numbered in the file, so that
// a comment that is lost shows.
func withComments(name string, data []byte) []byte {
	var out []string
	n := 0
	for _, line := range strings.Split(string(data), "\n") {
		out = append(out, line)
		trimmed := strings.TrimRight(line, " \r")
		if strings.HasPrefix(line, "  ") && (strings.HasSuffix(trimmed, ",") || strings.HasSuffix(trimmed, "{") || strings.HasSuffix(trimmed, "[")) {
			n++
			out = append(out, fmt.Sprintf("  // note %s %d", name, n))
		}
	}
	return []byte(strings.Join(out, "\n"))
}

func jsonFiles(fsys fs.FS) map[string][]byte {
	out := map[string][]byte{}
	_ = fs.WalkDir(fsys, ".", func(name string, entry fs.DirEntry, err error) error {
		if err == nil && !entry.IsDir() && strings.HasSuffix(name, ".json") {
			out[name], _ = fs.ReadFile(fsys, name)
		}
		return nil
	})
	return out
}

// fixtures are the screenpacks the tests read: the default one, the same
// with comments, trailing commas and CRLF line ends, and the screenpacks of
// the game when its folder is next to this one (SCREENPACK_GAME_DIR, or ../game).
func fixtures(t *testing.T) map[string]fs.FS {
	t.Helper()
	out := map[string]fs.FS{"default": DefaultFS()}
	out["default with comments"] = memoryPack(t, DefaultFS(), withComments)
	out["default with CRLF"] = memoryPack(t, DefaultFS(), func(_ string, data []byte) []byte {
		return bytes.ReplaceAll(data, []byte("\n"), []byte("\r\n"))
	})
	gameDir := os.Getenv("SCREENPACK_GAME_DIR")
	if gameDir == "" {
		gameDir = "../game"
	}
	_ = filepath.WalkDir(gameDir, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if entry.IsDir() && (entry.Name() == "node_modules" || entry.Name() == ".git") {
			return filepath.SkipDir
		}
		if entry.IsDir() || entry.Name() != RootFile {
			return nil
		}
		dir := os.DirFS(filepath.Dir(path))
		if _, err := Load(dir); err == nil {
			out["game: "+filepath.Dir(path)] = dir
		}
		return nil
	})
	return out
}

func TestDocument_Save_WritesTheFilesAsReadWhenNothingChanged(t *testing.T) {
	for name, fsys := range fixtures(t) {
		t.Run(name, func(t *testing.T) {
			doc, err := LoadDocument(fsys)
			if err != nil {
				t.Fatal(err)
			}

			out, err := doc.Save()

			if err != nil {
				t.Fatal(err)
			}
			if len(out.Changed) != 0 || len(out.Removed) != 0 {
				t.Errorf("changed %v, removed %v, want nothing", out.Changed, out.Removed)
			}
			for file, data := range out.Files {
				want, _ := fs.ReadFile(fsys, file)
				if !bytes.Equal(data, want) {
					t.Errorf("%s written back differently", file)
				}
			}
			if len(out.Files) < 2 {
				t.Errorf("%d files", len(out.Files))
			}
		})
	}
}

const patchedRoot = `// root, with a comment
{
	"$schema": "https://raw.githubusercontent.com/openkakutou/screenpack/main/schema/v1/screenpack.schema.json", // schema
	"formatVersion": 1,
	"name":   "Mine",      // the name
	"author": "Me",
	"version": "1.0.0",
	"fonts": { "body": "fonts/NotoSans-Regular.ttf", },
	"sounds": { "move": "sounds/move.ogg", "confirm": "sounds/confirm.ogg", "cancel": "sounds/cancel.ogg", "error": "sounds/error.ogg" },
	"textStyles": {
		"default": { "font": "body", "size": 3.5, "color": "#f0ece4" }, // plain
		/* heading */
		"heading": { "font": "body", "size": 6, "color": "#ffffff" },
	},
}
`

// Only the lines of what changed are written: the value in place, the
// comments and the spacing around it kept, a member added after the last one
// in the layout of the others, one removed with the comments before it kept.
func TestDocument_Save_ChangesOnlyTheLinesOfTheEdit(t *testing.T) {
	pack := fstest.MapFS{RootFile: {Data: []byte(patchedRoot)}, "fonts/NotoSans-Regular.ttf": {Data: []byte("font")}}
	for _, name := range []string{"move", "confirm", "cancel", "error"} {
		pack["sounds/"+name+".ogg"] = &fstest.MapFile{Data: []byte("sound")}
	}
	doc, err := LoadDocument(pack)
	if err != nil {
		t.Fatal(err)
	}
	doc.Screenpack.Name = "Renamed"
	doc.Screenpack.Version = "1.0.1"
	doc.Screenpack.WarningColor = "#112233"
	style := doc.Screenpack.TextStyles["default"]
	style.Size = 4
	doc.Screenpack.TextStyles["default"] = style
	delete(doc.Screenpack.TextStyles, "heading")

	out, err := doc.Save()

	if err != nil {
		t.Fatal(err)
	}
	want := `// root, with a comment
{
	"$schema": "https://raw.githubusercontent.com/openkakutou/screenpack/main/schema/v1/screenpack.schema.json", // schema
	"formatVersion": 1,
	"name":   "Renamed",      // the name
	"author": "Me",
	"version": "1.0.1",
	"fonts": { "body": "fonts/NotoSans-Regular.ttf", },
	"sounds": { "move": "sounds/move.ogg", "confirm": "sounds/confirm.ogg", "cancel": "sounds/cancel.ogg", "error": "sounds/error.ogg" },
	"textStyles": {
		"default": { "font": "body", "size": 4, "color": "#f0ece4" }, // plain
		/* heading */
	},
	"warningColor": "#112233",
}
`
	if got := string(out.Files[RootFile]); got != want {
		t.Errorf("written\n%s\nwant\n%s", got, want)
	}
	if !slices.Equal(out.Changed, []string{RootFile}) {
		t.Errorf("changed %v, want only the root file", out.Changed)
	}
}

const patchedTitle = `{
  "formatVersion": 1,
  "background": [ // from the back to the front
    { "type": "rect", "color": "#000001" }, // ground
    // the grid is ours
    { "type": "rect", "color": "#000002", "opacity": 0.7 },
    { "type": "rect", "color": "#000003" }, // left band
    { "type": "rect", "color": "#000004" } // right band
  ],
  "version": { "style": "default" }
}
`

// An element taken out, put in or moved among the others changes its own line only: the others keep
// their text and the comments beside them.
func TestDocument_Save_KeepsTheOtherElementsOfAListAsWritten(t *testing.T) {
	ground := `    { "type": "rect", "color": "#000001" }, // ground` + "\n"
	grid := `    // the grid is ours` + "\n" + `    { "type": "rect", "color": "#000002", "opacity": 0.7 },` + "\n"
	left := `    { "type": "rect", "color": "#000003" }, // left band` + "\n"
	cases := []struct {
		name string
		edit func(list []Element) []Element
		want string
	}{
		{"the second moved to the front", func(l []Element) []Element { return []Element{l[1], l[0], l[2], l[3]} },
			grid + ground + left + `    { "type": "rect", "color": "#000004" } // right band` + "\n"},
		{"the third taken out, its comment kept", func(l []Element) []Element { return []Element{l[0], l[1], l[3]} },
			ground + grid + `    // left band` + "\n" + `    { "type": "rect", "color": "#000004" } // right band` + "\n"},
		{"the last taken out, its comment kept", func(l []Element) []Element { return l[:3] },
			ground + grid + `    { "type": "rect", "color": "#000003" } // left band` + "\n" + `    // right band` + "\n"},
		{"one put before the others", func(l []Element) []Element {
			return append([]Element{{Type: "rect", Color: "#0000ff"}}, l...)
		}, `    { "offset": [0, 0], "type": "rect", "color": "#0000ff" },` + "\n" + ground + grid + left + `    { "type": "rect", "color": "#000004" } // right band` + "\n"},
		{"the first taken out and the last changed", func(l []Element) []Element {
			l[3].Color = "#00000f"
			return l[1:]
		}, `    // ground` + "\n" + grid + left + `    { "type": "rect", "color": "#00000f" } // right band` + "\n"},
	}
	for _, c := range cases {
		for _, ends := range []string{"\n", "\r\n"} {
			t.Run(c.name+fmt.Sprintf(" %q", ends), func(t *testing.T) {
				pack := memoryPack(t, DefaultFS(), nil)
				pack["screens/title.json"] = &fstest.MapFile{Data: []byte(strings.ReplaceAll(patchedTitle, "\n", ends))}
				doc, err := LoadDocument(pack)
				if err != nil {
					t.Fatal(err)
				}
				title := doc.Screenpack.Screens.Title
				title.Background = c.edit(slices.Clone(title.Background))

				out, err := doc.Save()

				if err != nil {
					t.Fatal(err)
				}
				head, rest, _ := strings.Cut(patchedTitle, ground)
				_, foot, _ := strings.Cut(rest, "// right band\n")
				want := strings.ReplaceAll(head+c.want+foot, "\n", ends)
				if got := string(out.Files["screens/title.json"]); got != want {
					t.Errorf("written\n%s\nwant\n%s", got, want)
				}
			})
		}
	}
}

// A field the file leaves out (an offset of [0, 0]) stays out when another one changes.
func TestDocument_Save_AddsNoFieldTheEditDidNotTouch(t *testing.T) {
	pack := memoryPack(t, DefaultFS(), nil)
	pack["screens/title.json"] = &fstest.MapFile{Data: []byte(patchedTitle)}
	doc, err := LoadDocument(pack)
	if err != nil {
		t.Fatal(err)
	}
	doc.Screenpack.Screens.Title.Background[1].Color = "#00ff00"

	out, err := doc.Save()

	if err != nil {
		t.Fatal(err)
	}
	want := strings.Replace(patchedTitle, "#000002", "#00ff00", 1)
	if got := string(out.Files["screens/title.json"]); got != want {
		t.Errorf("written\n%s\nwant\n%s", got, want)
	}
}

func TestDocument_Save_KeepsTheLineEndsOfTheFile(t *testing.T) {
	pack := memoryPack(t, DefaultFS(), func(_ string, data []byte) []byte {
		return bytes.ReplaceAll(data, []byte("\n"), []byte("\r\n"))
	})
	doc, err := LoadDocument(pack)
	if err != nil {
		t.Fatal(err)
	}
	doc.Screenpack.Screens.Title.Menu.Spacing = 9
	doc.Screenpack.Screens.Title.Demo = &Demo{Enabled: true, IdleMs: 1000, FightMs: 2000}

	out, err := doc.Save()

	if err != nil {
		t.Fatal(err)
	}
	data := out.Files["screens/title.json"]
	if bytes.Count(data, []byte("\n")) != bytes.Count(data, []byte("\r\n")) {
		t.Error("a line break of the written file is not CRLF")
	}
	if !strings.Contains(string(data), `"demo": { "enabled": true, "idleMs": 1000, "fightMs": 2000, "lifebar": false }`) {
		t.Errorf("the demo part was not added in the layout of the file:\n%s", data)
	}
}

// A music turned off ("music": null) is written back as it is, and a screen that is silent can be made
// to play music again and back.
func TestDocument_Save_WritesMusicOffAsNull(t *testing.T) {
	pack := memoryPack(t, DefaultFS(), nil)
	doc, err := LoadDocument(pack)
	if err != nil {
		t.Fatal(err)
	}
	doc.Screenpack.Screens.Pause.Silent = true

	out, err := doc.Save()

	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(out.Files["screens/pause.json"]), `"music": null`) {
		t.Error(`no "music": null`)
	}
	reloaded, err := Load(overlayFS{base: pack, files: out.Files})
	if err != nil {
		t.Fatal(err)
	}
	if !reloaded.Screens.Pause.Silent {
		t.Error("the screen reads back with music")
	}
}

func TestDocument_Save_WritesANewScreenAndDropsARemovedOne(t *testing.T) {
	pack := memoryPack(t, DefaultFS(), nil)
	doc, err := LoadDocument(pack)
	if err != nil {
		t.Fatal(err)
	}
	pause := doc.Screenpack.Screens.Pause
	doc.Screenpack.Screens.Pause = nil
	doc.Screenpack.Screens.Victory.Message = pause.Title

	out, err := doc.Save()

	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(out.Removed, []string{"screens/pause.json"}) {
		t.Errorf("removed %v", out.Removed)
	}
	if _, kept := out.Files["screens/pause.json"]; kept {
		t.Error("the removed screen is still in Files")
	}
}

// The errors say where: the file, the JSON Pointer and the line of the bytes that would have been written.
func TestDocument_Save_NamesTheFileAndLineOfWhatIsWrong(t *testing.T) {
	cases := []struct {
		name, pointer, mark string
		edit                func(*Screenpack)
	}{
		{"a value the schema refuses", "/menu/anchor", "menu", func(sp *Screenpack) { sp.Screens.Title.Menu.Anchor = "nowhere" }},
		{"a file that is not there", "/logo/image", "logo", func(sp *Screenpack) { sp.Screens.Title.Logo.Image = "images/missing.png" }},
		{"a style that is not defined", "/pressStart/style", "pressStart", func(sp *Screenpack) { sp.Screens.Title.PressStart.Style = "nope" }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			pack := memoryPack(t, DefaultFS(), nil)
			doc, err := LoadDocument(pack)
			if err != nil {
				t.Fatal(err)
			}
			tc.edit(doc.Screenpack)

			_, err = doc.Save()

			var problems Problems
			if !errors.As(err, &problems) {
				t.Fatalf("error = %v, want problems", err)
			}
			found := false
			for _, p := range problems {
				if p.Path != tc.pointer {
					continue
				}
				found = true
				if p.File != "screens/title.json" || p.Line == 0 {
					t.Errorf("problem %+v: want the title file and a line", p)
					continue
				}
				written := strings.Split(string(pack["screens/title.json"].Data), "\n")[p.Line-1]
				if !strings.Contains(written, tc.mark) {
					t.Errorf("problem %+v points at line %d: %q, want one with %q", p, p.Line, written, tc.mark)
				}
			}
			if !found {
				t.Errorf("no problem at %s in %v", tc.pointer, problems)
			}
			if !strings.Contains(problems.Error(), "screens/title.json:") {
				t.Errorf("the message does not give the line: %s", problems.Error())
			}
		})
	}
}

func TestLoad_ProblemsSayTheLine(t *testing.T) {
	pack := memoryPack(t, DefaultFS(), func(name string, data []byte) []byte {
		if name == "screens/pause.json" {
			return bytes.Replace(data, []byte(`"fade"`), []byte(`"wobble"`), 1)
		}
		if name == "screens/error.json" {
			return append([]byte("{\n  \"formatVersion\": 1,\n  \"title\": ,\n}"), 0)
		}
		return data
	})

	_, err := Load(pack)

	var problems Problems
	if !errors.As(err, &problems) {
		t.Fatalf("error = %v", err)
	}
	lines := map[string]int{}
	for _, p := range problems {
		lines[p.File] = p.Line
	}
	if lines["screens/pause.json"] == 0 || lines["screens/error.json"] != 3 {
		t.Errorf("lines %v, want a line for the pause problem and 3 for the syntax error", lines)
	}
}

// --- every field of the model, edited once ----------------------------------------------------

// richPack is the default screenpack with comments, and with the parts and fields it leaves out added to
// a few files (a screen's music and text styles, an element's visibility and scroll, an effect's delay and
// easing, a menu's flagged style, order and hidden entries, an animation's loop and a second animation), so
// that every field of the model has an instance to edit.
func richPack(t *testing.T) fstest.MapFS {
	t.Helper()
	insert := func(name, data, from, to string) string {
		if !strings.Contains(data, from) {
			t.Fatalf("%s: %q not found", name, from)
		}
		return strings.Replace(data, from, to, 1)
	}
	return memoryPack(t, DefaultFS(), func(name string, data []byte) []byte {
		text := string(data)
		switch name {
		case "screens/title.json":
			text = insert(name, text, `"formatVersion": 1,`, `"formatVersion": 1,
  "music": { "file": "sounds/theme.ogg", "volume": 0.5, "loopStartMs": 100 },
  "textStyles": { "local": { "font": "body", "size": 3, "color": "#ffffff" } },`)
			text = insert(name, text, `"anchor": "topLeft", "size": [400, 100] },`, `"anchor": "topLeft", "size": [400, 100], "visible": true, "scroll": [0.1, 0] },`)
			text = insert(name, text, `{ "kind": "fade", "ms": 250 }`, `{ "kind": "fade", "ms": 250, "delayMs": 50, "easing": "linear" }`)
			text = insert(name, text, `"disabledStyle": "disabled",`, `"disabledStyle": "disabled", "flaggedStyle": "small", "order": ["a", "b"], "hidden": ["c", "d"],`)
		case "images/cursor.json":
			text = insert(name, text, `"pulse": {`, `"alt": { "frames": [ { "frame": "off", "ms": 100 } ], "loop": true },
    "pulse": {
      "loop": false,`)
		}
		return withComments(name, []byte(text))
	})
}

// A field of a type of the model: the table of the test.
type fieldCase struct {
	typ   reflect.Type
	index int
}

func (c fieldCase) name() string { return c.typ.Name() + "." + c.typ.Field(c.index).Name }

func modelFields() []fieldCase {
	seen := map[reflect.Type]bool{}
	var out []fieldCase
	var walk func(t reflect.Type)
	walk = func(t reflect.Type) {
		for t.Kind() == reflect.Pointer || t.Kind() == reflect.Slice || t.Kind() == reflect.Array || t.Kind() == reflect.Map {
			t = t.Elem()
		}
		if t.Kind() != reflect.Struct || seen[t] || t.PkgPath() != reflect.TypeFor[Screenpack]().PkgPath() {
			return
		}
		seen[t] = true
		for i := range t.NumField() {
			f := t.Field(i)
			if !f.IsExported() || f.Tag.Get("json") == "-" {
				continue
			}
			if !f.Anonymous && f.Name != "Screens" && f.Name != "Sheets" && f.Name != "Warnings" {
				out = append(out, fieldCase{t, i})
			}
			walk(f.Type)
		}
	}
	walk(reflect.TypeFor[Screenpack]())
	return out
}

// find walks a value for the first struct of type typ whose field index has something to edit, and gives it.
func find(v reflect.Value, typ reflect.Type, index int) (reflect.Value, bool) {
	switch v.Kind() {
	case reflect.Pointer:
		if !v.IsNil() {
			return find(v.Elem(), typ, index)
		}
	case reflect.Slice, reflect.Array:
		for i := range v.Len() {
			if got, ok := find(v.Index(i), typ, index); ok {
				return got, true
			}
		}
	case reflect.Map:
		keys := v.MapKeys()
		slices.SortFunc(keys, func(a, b reflect.Value) int { return strings.Compare(a.String(), b.String()) })
		for _, k := range keys {
			// a map's element cannot be edited in place: edit a copy and put it back (flush)
			elem := reflect.New(v.Type().Elem()).Elem()
			elem.Set(v.MapIndex(k))
			if got, ok := find(elem, typ, index); ok {
				pendingWrites = append(pendingWrites, func() { v.SetMapIndex(k, elem) })
				return got, true
			}
		}
	case reflect.Struct:
		if v.Type() == typ && (!v.Field(index).IsZero() || v.Field(index).Kind() == reflect.Bool) {
			return v, true
		}
		for i := range v.NumField() {
			if !v.Type().Field(i).IsExported() {
				continue
			}
			if got, ok := find(v.Field(i), typ, index); ok {
				return got, true
			}
		}
	}
	return reflect.Value{}, false
}

// pendingWrites puts the copies of map elements find edited back.
var pendingWrites []func()

func flush() {
	for _, w := range slices.Backward(pendingWrites) {
		w()
	}
	pendingWrites = nil
}

var enums = map[string][]string{
	"Anchor":    {"topLeft", "top", "topRight", "left", "center", "right", "bottomLeft", "bottom", "bottomRight"},
	"Pivot":     {"topLeft", "top", "topRight", "left", "center", "right", "bottomLeft", "bottom", "bottomRight"},
	"Align":     {"left", "center", "right"},
	"Kind":      {"none", "fade", "slide", "scale"},
	"Easing":    {"linear", "easeIn", "easeOut", "easeInOut"},
	"Tile":      {"none", "x", "y", "both"},
	"Type":      {"image", "rect"},
	"Direction": {"vertical", "horizontal"},
	"By":        {"folder", "displayName", "author"},
	"Side":      {"p1", "p2"},
}

var freeText = map[string]string{
	"Color": "#123456", "WarningColor": "#123456", "Name": "Edited", "Author": "Edited", "Version": "9.9.9",
	"Text": "Edited text",
}

// pathAlternative is another file of the default screenpack of the same kind.
func pathAlternative(current string) string {
	choices := map[string][]string{
		".png":  {"images/grid.png", "images/logo.png"},
		".ogg":  {"sounds/tick.ogg", "sounds/theme.ogg"},
		".ttf":  {"fonts/NotoSans-Regular.ttf", "fonts/NotoSans-Bold.ttf"},
		".json": {"images/buttons.json", "images/cursor.json"},
	}
	for _, alt := range choices[filepath.Ext(current)] {
		if alt != current {
			return alt
		}
	}
	return current + "x"
}

// frameAlternative is another frame (or animation) id of the sheet the field is about.
func frameAlternative(current string, sheets ...string) string {
	for _, sheet := range sheets {
		var ids []string
		for id := range richSheet(sheet).Frames {
			ids = append(ids, id)
		}
		for id := range richSheet(sheet).Animations {
			ids = append(ids, id)
		}
		slices.Sort(ids)
		if slices.Contains(ids, current) {
			for _, id := range ids {
				if id != current && (richSheet(sheet).Animations[id].Frames == nil) == (richSheet(sheet).Animations[current].Frames == nil) {
					return id
				}
			}
		}
	}
	return current
}

// richSheet is a sheet of the rich pack.
func richSheet(path string) *SpriteSheet {
	sp, err := Load(richPackForSheets)
	if err != nil {
		panic(err)
	}
	return sp.Sheets[Path(path)]
}

var richPackForSheets fs.FS

type mutation struct {
	t       *testing.T
	name    string // Type.Field
	holder  reflect.Value
	byValue bool
}

// mutate changes a value in a way the format allows, and says whether it did.
func (m mutation) mutate(v reflect.Value) bool {
	switch v.Kind() {
	case reflect.Bool:
		v.SetBool(!v.Bool())
	case reflect.Int:
		v.SetInt(v.Int() + 1)
	case reflect.Float64:
		if v.Float() > 0.5 && v.Float() <= 1 {
			v.SetFloat(v.Float() - 0.25)
		} else {
			v.SetFloat(v.Float() + 1)
		}
	case reflect.String:
		return m.mutateString(v)
	case reflect.Pointer:
		if v.IsNil() {
			return false
		}
		if v.Elem().Kind() == reflect.Struct {
			v.Set(reflect.Zero(v.Type())) // the part is taken out
			return true
		}
		return m.mutate(v.Elem())
	case reflect.Array:
		return m.mutate(v.Index(0))
	case reflect.Slice:
		return m.mutateSlice(v)
	case reflect.Map:
		return m.mutateMap(v)
	case reflect.Interface:
		if v.IsNil() {
			return false
		}
		v.Set(reflect.ValueOf(0.9))
	case reflect.Struct:
		for i := range v.NumField() {
			if !v.Type().Field(i).IsExported() {
				continue
			}
			inner := m
			inner.name = v.Type().Name() + "." + v.Type().Field(i).Name
			if inner.mutate(v.Field(i)) {
				return true
			}
		}
		return false
	default:
		return false
	}
	return true
}

func (m mutation) mutateMap(v reflect.Value) bool {
	if v.Len() == 0 {
		return false
	}
	keys := v.MapKeys()
	slices.SortFunc(keys, func(a, b reflect.Value) int { return strings.Compare(a.String(), b.String()) })
	if !m.byValue {
		v.SetMapIndex(reflect.ValueOf("extra").Convert(v.Type().Key()), v.MapIndex(keys[0]))
		return true
	}
	first := v.MapIndex(keys[0])
	changed := reflect.New(first.Type()).Elem()
	changed.Set(first)
	if !m.mutateElement(changed, keys[0].String()) {
		return false
	}
	v.SetMapIndex(keys[0], changed)
	return true
}

// mutateElement edits an element of a collection by its value.
func (m mutation) mutateElement(v reflect.Value, key string) bool {
	if v.Kind() == reflect.String && m.name == "ButtonIcons.Frames" {
		v.SetString(frameAlternative(v.String(), "images/buttons.json"))
		return true
	}
	return m.mutate(v)
}

func (m mutation) mutateSlice(v reflect.Value) bool {
	if v.Len() == 0 {
		return false
	}
	if v.Type().Elem().Kind() == reflect.String {
		if v.Len() > 1 {
			a, b := v.Index(0).String(), v.Index(1).String()
			v.Index(0).SetString(b)
			v.Index(1).SetString(a)
			return true
		}
		return false
	}
	if m.byValue {
		return m.mutate(v.Index(0))
	}
	v.Set(reflect.Append(v, v.Index(v.Len()-1)))
	return true
}

func (m mutation) mutateString(v reflect.Value) bool {
	typeName, field, _ := strings.Cut(m.name, ".")
	current := v.String()
	var alt string
	switch {
	case typeName == "SpriteSheet" && field == "Image":
		alt = "grid.png"
		if current == alt {
			alt = "logo.png"
		}
	case v.Type() == pathType:
		alt = pathAlternative(current)
	case v.Type() == styleType:
		alt = "small"
		if current == alt {
			alt = "hint"
		}
	case v.Type() == fontType:
		alt = "display"
		if current == alt {
			alt = "body"
		}
	case typeName == "Element" && field == "Frame":
		alt = frameAlternative(current, string(m.holder.FieldByName("Sheet").String()))
	case typeName == "Element" && field == "Animation":
		alt = frameAlternative(current, string(m.holder.FieldByName("Sheet").String()))
	case typeName == "AnimationFrame":
		alt = frameAlternative(current, "images/cursor.json")
	case enums[field] != nil:
		list := enums[field]
		alt = list[(slices.Index(list, current)+1)%len(list)]
	case freeText[field] != "":
		alt = freeText[field]
		if alt == current {
			alt += "x"
		}
	default:
		alt = current + "x"
	}
	if alt == current {
		return false
	}
	v.SetString(alt)
	return true
}

// siblings keeps a reference between two fields true when one is edited: another sheet has other frames and
// animations, a rectangle has no image and needs a colour.
func siblings(holder reflect.Value, c fieldCase) {
	switch x := holder.Addr().Interface().(type) {
	case *Element:
		switch c.typ.Field(c.index).Name {
		case "Type":
			x.Image, x.Color, x.Scroll, x.Tile = "", "#101010", nil, ""
		case "Sheet":
			x.Animation, x.Frame = "", firstKey(richSheet(string(x.Sheet)).Frames)
		}
	case *Screen:
		if x.Silent {
			x.Music = nil
		}
	case *ButtonIcons:
		if c.typ.Field(c.index).Name == "Sheet" {
			frame := firstKey(richSheet(string(x.Sheet)).Frames)
			for k := range x.Frames {
				x.Frames[k] = frame
			}
		}
	}
}

func firstKey[V any](m map[string]V) string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	return keys[0]
}

// The model has a field for everything a file says: each field of each type
// of the model is edited once, in an instance the rich screenpack has, the
// result is written, checked and read back equal to the edited model, only
// the file the field is in is written again, in a few lines, and its comments
// are still there (a part taken out takes its own away).
func TestDocument_Save_WritesEveryFieldOfTheModelEditedOnce(t *testing.T) {
	rich := richPack(t)
	richPackForSheets = rich
	covered, notCovered := 0, []string{}
	for _, c := range modelFields() {
		t.Run(c.name(), func(t *testing.T) {
			edit := func(byValue bool) (*Document, *Output, error, bool) {
				doc, err := LoadDocument(rich)
				if err != nil {
					t.Fatal(err)
				}
				pendingWrites = nil
				holder, found := find(reflect.ValueOf(doc.Screenpack), c.typ, c.index)
				if !found {
					return nil, nil, nil, false
				}
				m := mutation{t: t, name: c.name(), holder: holder, byValue: byValue}
				if !m.mutate(holder.Field(c.index)) {
					return nil, nil, nil, false
				}
				siblings(holder, c)
				flush()
				out, err := doc.Save()
				return doc, out, err, true
			}
			doc, out, err, edited := edit(false)
			if !edited {
				notCovered = append(notCovered, c.name())
				t.Skip("no instance with something to edit in the rich screenpack")
			}
			if err != nil {
				// the format takes no new key or element here: edit one that is there
				doc, out, err, edited = edit(true)
			}
			if err != nil || !edited {
				t.Fatalf("Save: %v", err)
			}
			covered++
			before := jsonFiles(rich)
			if len(out.Changed)+len(out.Removed) != 1 {
				t.Errorf("changed %v, removed %v, want one file", out.Changed, out.Removed)
			}
			for file, data := range before {
				if !slices.Contains(out.Changed, file) && !slices.Contains(out.Removed, file) && !bytes.Equal(out.Files[file], data) {
					t.Errorf("%s changed and is not in Changed", file)
				}
			}
			reloaded, err := Load(overlayFS{base: rich, files: out.Files, removed: out.Removed})
			if err != nil {
				t.Fatalf("the written screenpack does not load: %v", err)
			}
			// the sheets of the model are those of the files that are there: a screen taken out leaves its sheets unused
			reloaded.Sheets, reloaded.Warnings = doc.Screenpack.Sheets, doc.Screenpack.Warnings
			if !reflect.DeepEqual(reloaded, doc.Screenpack) {
				t.Errorf("read back differently from the edited model")
			}
			if len(out.Removed) == 0 && !tookAPartOut(c, doc) {
				assertEditIsLocal(t, before, out)
			}
		})
	}
	t.Logf("%d fields edited; %d without an instance in the rich screenpack: %v", covered, len(notCovered), notCovered)
	if len(notCovered) > 0 {
		t.Errorf("fields with no instance to edit: %v", notCovered)
	}
}

// tookAPartOut says the edit of the field removed a part of its file.
func tookAPartOut(c fieldCase, doc *Document) bool {
	return c.typ.Field(c.index).Type.Kind() == reflect.Pointer && c.typ.Field(c.index).Type.Elem().Kind() == reflect.Struct
}

// assertEditIsLocal says that the file written again differs from the one read in a few lines only, and that no
// comment of the file was lost.
func assertEditIsLocal(t *testing.T, before map[string][]byte, out *Output) {
	t.Helper()
	for _, file := range out.Changed {
		oldLines := strings.Split(string(before[file]), "\n")
		newLines := strings.Split(string(out.Files[file]), "\n")
		counts := map[string]int{}
		for _, l := range oldLines {
			counts[l]++
		}
		for _, l := range newLines {
			counts[l]--
		}
		changed := 0
		for _, n := range counts {
			changed += max(n, -n)
		}
		if changed > 16 {
			t.Errorf("%s: %d lines differ, want a few", file, changed)
		}
		for _, l := range oldLines {
			if strings.Contains(l, "// note") && !slices.Contains(newLines, l) {
				t.Errorf("%s: the comment line %q was lost", file, l)
			}
		}
	}
}

// A screenpack with no file yet is written with the format's two lines first, its members in the order of
// the model (the entries of a map by name), two spaces of indent, an object that fits in 90 columns on one line
// and the others over several.
func TestNew_WritesAFormattedScreenpackFile(t *testing.T) {
	sp := &Screenpack{
		Name: "Mine", Author: "Me", Version: "1.0.0",
		Fonts:      map[FontID]Path{"body": "fonts/a.ttf"},
		TextStyles: map[StyleID]TextStyle{"default": {Font: "body", Size: 3.5, Color: "#ffffff", Outline: &Outline{Color: "#000000", Width: 0.2}}},
		Sounds:     Sounds{"move": "sounds/m.ogg", "confirm": "sounds/c.ogg", "cancel": "sounds/x.ogg", "error": "sounds/e.ogg"},
	}

	out, err := New(sp)

	if err != nil {
		t.Fatal(err)
	}
	want := `{
  "$schema": "https://raw.githubusercontent.com/openkakutou/screenpack/main/schema/v1/screenpack.schema.json",
  "formatVersion": 1,
  "name": "Mine",
  "author": "Me",
  "version": "1.0.0",
  "fonts": { "body": "fonts/a.ttf" },
  "textStyles": {
    "default": {
      "font": "body",
      "size": 3.5,
      "color": "#ffffff",
      "outline": { "color": "#000000", "width": 0.2 }
    }
  },
  "sounds": {
    "cancel": "sounds/x.ogg",
    "confirm": "sounds/c.ogg",
    "error": "sounds/e.ogg",
    "move": "sounds/m.ogg"
  }
}
`
	if got := string(out.Files[RootFile]); got != want {
		t.Errorf("written\n%s\nwant\n%s", got, want)
	}
	if !slices.Equal(out.Changed, []string{RootFile}) {
		t.Errorf("changed %v", out.Changed)
	}
}

// The default screenpack's model written as a new screenpack is valid, and reads back as the same model.
func TestNew_WritesAScreenpackThatReadsBackEqual(t *testing.T) {
	sp, err := Load(DefaultFS())
	if err != nil {
		t.Fatal(err)
	}

	out, err := New(sp)

	if err != nil {
		t.Fatal(err)
	}
	pack := memoryPack(t, DefaultFS(), func(name string, _ []byte) []byte { return out.Files[name] })
	reloaded, err := Load(pack)
	if err != nil {
		t.Fatalf("the new screenpack does not load: %v", err)
	}
	if !reflect.DeepEqual(reloaded, sp) {
		t.Error("read back differently")
	}
	for file, data := range out.Files {
		if !bytes.HasPrefix(data, []byte("{\n")) || !bytes.HasSuffix(data, []byte("}\n")) {
			t.Errorf("%s is not laid out as a formatted object", file)
		}
		if bytes.Contains(data, []byte("\t")) {
			t.Errorf("%s has a tab", file)
		}
	}
}

func TestNew_NamesTheFileAndLineOfWhatIsMissing(t *testing.T) {
	_, err := New(&Screenpack{Name: "Only a name"})

	var problems Problems
	if !errors.As(err, &problems) {
		t.Fatalf("error = %v, want problems", err)
	}
	if problems[0].File != RootFile || problems[0].Line == 0 {
		t.Errorf("problem %+v, want the root file and a line", problems[0])
	}
}

// A `tabs` part of an options.json is kept as it is by a save, whether the file changed or not.
func TestDocument_Save_KeepsAnOptionsTabsPart(t *testing.T) {
	old, err := os.ReadFile("testdata/options-v0.16.0.json")
	if err != nil {
		t.Fatal(err)
	}
	fsys := memoryPack(t, DefaultFS(), func(name string, data []byte) []byte {
		if name == "screens/options.json" {
			return old
		}
		return data
	})
	doc, err := LoadDocument(fsys)
	if err != nil {
		t.Fatal(err)
	}
	out, err := doc.Save()
	if err != nil {
		t.Fatal(err)
	}
	if len(out.Changed) != 0 {
		t.Errorf("an unedited save changed %v", out.Changed)
	}
	doc.Screenpack.Screens.Options.Menu.Spacing = 7
	out, err = doc.Save()
	if err != nil {
		t.Fatal(err)
	}
	saved := string(out.Files["screens/options.json"])
	if !strings.Contains(saved, `"tabs": { "anchor": "top", "offset": [0, 14]`) || !strings.Contains(saved, `"spacing": 7`) {
		t.Errorf("an edit of the menu lost the tabs part or the spacing:\n%s", saved)
	}
}
