package screenpack

import (
	"encoding/json"
	"errors"
	"os"
	"strings"
	"testing"
	"testing/fstest"
)

const root = `{
	"formatVersion": 1, // JSONC
	"name": "Neon", "author": "Jane Doe", "version": "1.0.0",
	"fonts": { "body": "fonts/Inter.woff2" },
	"textStyles": {
		"default": { "font": "body", "size": 4, "color": "#e8e8ff" },
		"active": { "font": "body", "size": 5, "color": "#ffffff", "align": "center" },
	},
	"sounds": { "move": "sounds/move.ogg", "confirm": "sounds/confirm.ogg",
	            "cancel": "sounds/cancel.ogg", "error": "sounds/error.ogg" }
}`

const cursorSheet = `{
	"image": "cursor.png",
	"frames": { "c0": [0, 0, 32, 32], "c1": [32, 0, 32, 32] },
	"animations": { "blink": { "frames": [{ "frame": "c0", "ms": 300 }, { "frame": "c1", "ms": 300 }] } }
}`

func file(s string) *fstest.MapFile { return &fstest.MapFile{Data: []byte(s)} }

// valid is a small screenpack that uses every kind of cross-file reference.
func valid() fstest.MapFS {
	return fstest.MapFS{
		"screenpack.json":    file(root),
		"fonts/Inter.woff2":  file(""),
		"sounds/move.ogg":    file(""),
		"sounds/confirm.ogg": file(""),
		"sounds/cancel.ogg":  file(""),
		"sounds/error.ogg":   file(""),
		"sounds/title.ogg":   file(""),
		"images/cursor.json": file(cursorSheet),
		"images/cursor.png":  file(""),
		"images/logo.webp":   file(""),
		"screens/title.json": file(`{
			"formatVersion": 1,
			"music": { "file": "sounds/title.ogg", "loopStartMs": 4200 },
			"textStyles": { "big": { "font": "body", "size": 9, "color": "#ff3cac" } },
			"logo": { "type": "image", "image": "images/logo.webp", "anchor": "top", "size": [90, null] },
			"menu": { "style": "big", "activeStyle": "active", "order": ["versus", "options"],
			          "cursor": { "type": "image", "sheet": "images/cursor.json", "animation": "blink" } }
		}`),
		"screens/pause.json": file(`{ "formatVersion": 1, "music": null,
			"title": { "style": "default", "offset": [0, -20] } }`),
	}
}

func TestLoad_ReturnsTheTypedModel(t *testing.T) {
	sp, err := Load(valid())
	if err != nil {
		t.Fatal(err)
	}
	if sp.Name != "Neon" || sp.Fonts["body"] != "fonts/Inter.woff2" || sp.TextStyles["active"].Align != "center" {
		t.Errorf("root = %+v", sp)
	}
	title := sp.Screens.Title
	if title == nil || title.Music == nil || title.Music.LoopStartMs != 4200 || title.Silent {
		t.Fatalf("title = %+v", title)
	}
	if title.Logo.Image != "images/logo.webp" || title.Logo.Size[1] != nil || *title.Logo.Size[0] != 90 {
		t.Errorf("logo = %+v", title.Logo)
	}
	if strings.Join(title.Menu.Order, ",") != "versus,options" || title.Menu.Cursor.Animation != "blink" {
		t.Errorf("menu = %+v", title.Menu)
	}
	if title.TextStyles["big"].Size != 9 {
		t.Errorf("screen text styles = %+v", title.TextStyles)
	}
	if sp.Screens.Pause == nil || !sp.Screens.Pause.Silent || sp.Screens.Pause.Title.Style != "default" {
		t.Errorf("pause = %+v", sp.Screens.Pause)
	}
	if sp.Screens.Versus != nil || sp.Screens.CharacterSelect != nil {
		t.Error("screens the pack does not have must stay nil (fallback to default)")
	}
	sheet := sp.Sheets["images/cursor.json"]
	if sheet == nil || sheet.Frames["c1"] != [4]int{32, 0, 32, 32} || len(sheet.Animations["blink"].Frames) != 2 {
		t.Errorf("sheet = %+v", sheet)
	}
	if len(sp.Warnings) != 0 {
		t.Errorf("warnings = %v", sp.Warnings)
	}
}

func TestLoad_RootFileAlone(t *testing.T) {
	fsys := valid()
	for name := range fsys {
		if strings.HasPrefix(name, "screens/") || strings.HasPrefix(name, "images/") {
			delete(fsys, name)
		}
	}
	sp, err := Load(fsys)
	if err != nil {
		t.Fatal(err)
	}
	if sp.Screens.Title != nil || len(sp.Sheets) != 0 {
		t.Errorf("screens = %+v sheets = %v", sp.Screens, sp.Sheets)
	}
}

func TestLoad_ReportsUnknownScreenFilesWithoutFailing(t *testing.T) {
	fsys := valid()
	fsys["screens/credits.json"] = file(`{}`)
	fsys["screens/notes.txt"] = file("x")
	sp, err := Load(fsys)
	if err != nil {
		t.Fatal(err)
	}
	if len(sp.Warnings) != 2 || sp.Warnings[0].File != "screens/credits.json" || sp.Warnings[1].File != "screens/notes.txt" {
		t.Fatalf("warnings = %v", sp.Warnings)
	}
	if !strings.Contains(sp.Warnings[0].Reason, "unknown screen") {
		t.Errorf("reason = %q", sp.Warnings[0].Reason)
	}
}

// problems loads fsys, which must fail, and returns its problems keyed by
// "file path".
func problems(t *testing.T, fsys fstest.MapFS) map[string]string {
	t.Helper()
	sp, err := Load(fsys)
	if err == nil {
		t.Fatalf("loaded %+v, want problems", sp)
	}
	var ps Problems
	if !errors.As(err, &ps) {
		t.Fatalf("got %T %v, want Problems", err, err)
	}
	out := map[string]string{}
	for _, p := range ps {
		out[p.File+" "+p.Path] = p.Reason
	}
	return out
}

func TestLoad_ReportsEveryProblemAcrossFiles(t *testing.T) {
	fsys := valid()
	delete(fsys, "fonts/Inter.woff2")
	delete(fsys, "images/cursor.png")
	fsys["screens/pause.json"] = file(`{ "formatVersion": 1, "title": { "style": "huge" } }`)
	fsys["screens/versus.json"] = file(`{ "formatVersion": 1, "durationMs": -1 }`)
	fsys["screens/title.json"] = file(`{ "formatVersion": 1,
		"textStyles": { "big": { "font": "serif", "size": 9, "color": "#ffffff" } },
		"menu": { "cursor": { "type": "image", "sheet": "images/cursor.json", "animation": "spin" } } }`)
	got := problems(t, fsys)
	want := map[string]string{
		"screenpack.json /fonts/body":               "missing file fonts/Inter.woff2",
		"images/cursor.json /image":                 "missing file images/cursor.png",
		"screens/pause.json /title/style":           `unknown text style "huge"`,
		"screens/versus.json /durationMs":           "",
		"screens/title.json /textStyles/big/font":   `unknown font "serif"`,
		"screens/title.json /menu/cursor/animation": `unknown animation "spin" in images/cursor.json`,
	}
	for key, reason := range want {
		r, ok := got[key]
		if !ok {
			t.Errorf("no problem at %s; got %v", key, got)
			continue
		}
		if reason != "" && r != reason {
			t.Errorf("%s: %q, want %q", key, r, reason)
		}
	}
	if len(got) != len(want) {
		t.Errorf("got %d problems, want %d: %v", len(got), len(want), got)
	}
}

func TestLoad_ReportsBrokenFiles(t *testing.T) {
	fsys := valid()
	fsys["screens/pause.json"] = file(`{ "formatVersion": 1,`)
	fsys["images/cursor.json"] = file(`{ "image": "cursor.png", "frames": {} }`)
	got := problems(t, fsys)
	if _, ok := got["screens/pause.json "]; !ok {
		t.Errorf("JSONC syntax error not reported against the file: %v", got)
	}
	if _, ok := got["images/cursor.json /frames"]; !ok {
		t.Errorf("sprite sheet schema error not reported: %v", got)
	}
	if _, ok := got["screens/title.json /menu/cursor/animation"]; ok {
		t.Errorf("a broken sheet must not also report every reference into it: %v", got)
	}
}

func TestLoad_FailsWithoutRootFile(t *testing.T) {
	fsys := valid()
	delete(fsys, "screenpack.json")
	got := problems(t, fsys)
	if !strings.Contains(got["screenpack.json "], "missing") {
		t.Errorf("problems = %v", got)
	}
}

func TestLoad_FrameAndButtonIconReferences(t *testing.T) {
	fsys := valid()
	fsys["screens/moveList.json"] = file(`{ "formatVersion": 1,
		"buttons": { "sheet": "images/cursor.json", "frames": { "a": "c0", "b": "c9" } },
		"scrollbar": { "thumb": { "type": "image", "sheet": "images/cursor.json", "frame": "c7" } } }`)
	got := problems(t, fsys)
	if got["screens/moveList.json /buttons/frames/b"] != `unknown frame "c9" in images/cursor.json` {
		t.Errorf("button icon: %v", got)
	}
	if got["screens/moveList.json /scrollbar/thumb/frame"] != `unknown frame "c7" in images/cursor.json` {
		t.Errorf("element frame: %v", got)
	}
	if len(got) != 2 {
		t.Errorf("problems = %v", got)
	}
}

func TestLoad_AnimationFramesMustExistInTheirSheet(t *testing.T) {
	fsys := valid()
	fsys["images/cursor.json"] = file(`{ "image": "cursor.png", "frames": { "c0": [0, 0, 1, 1] },
		"animations": { "blink": { "frames": [{ "frame": "c0", "ms": 1 }, { "frame": "cX", "ms": 1 }] } } }`)
	got := problems(t, fsys)
	if got["images/cursor.json /animations/blink/frames/1/frame"] != `unknown frame "cX"` {
		t.Errorf("problems = %v", got)
	}
}

func TestProblems_ErrorListsEachOne(t *testing.T) {
	err := Problems{{File: "a.json", Path: "/x", Reason: "bad"}, {File: "b.json", Reason: "missing"}}
	if err.Error() != "a.json: /x: bad\nb.json: missing" {
		t.Errorf("Error() = %q", err.Error())
	}
}

func TestLoad_ReadsWarningColorAndChecksFlaggedStyle(t *testing.T) {
	fsys := valid()
	fsys["screenpack.json"] = file(strings.Replace(root, `"sounds"`, `"warningColor": "#aa0000", "sounds"`, 1))
	fsys["screens/pause.json"] = file(`{ "formatVersion": 1, "menu": { "flaggedStyle": "active" } }`)
	fsys["screens/error.json"] = file(`{ "formatVersion": 1, "message": { "style": "default", "width": 110 } }`)
	sp, err := Load(fsys)
	if err != nil {
		t.Fatal(err)
	}
	if sp.WarningColor != "#aa0000" {
		t.Errorf("warning color = %q", sp.WarningColor)
	}
	if sp.Screens.Pause.Menu.FlaggedStyle != "active" {
		t.Errorf("flagged style = %q", sp.Screens.Pause.Menu.FlaggedStyle)
	}
	if sp.Screens.Error == nil || sp.Screens.Error.Message.Width != 110 {
		t.Errorf("error screen = %+v", sp.Screens.Error)
	}
}

func TestLoad_ReportsUnknownFlaggedStyle(t *testing.T) {
	fsys := valid()
	fsys["screens/pause.json"] = file(`{ "formatVersion": 1, "menu": { "flaggedStyle": "nope" } }`)
	got := problems(t, fsys)
	if got["screens/pause.json /menu/flaggedStyle"] == "" {
		t.Errorf("problems = %v", got)
	}
}

const teamSelect = `{ "formatVersion": 1,
	"teamMenu": {
		"p1": { "anchor": "left", "style": "default", "activeStyle": "active", "spacing": 5,
		        "order": ["tag", "single", "ratio"], "hidden": ["turns", "ratio"],
		        "sounds": { "value": "sounds/move.ogg" },
		        "count": { "offset": [0, 20], "spacing": [3, 0],
		                   "icon": { "type": "rect", "color": "#ffffff", "size": [2, 2] },
		                   "emptyIcon": { "type": "rect", "color": "#444444", "size": [2, 2] } },
		        "title": { "style": "active", "anchor": "top" },
		        "enemyTitle": { "style": "default", "anchor": "top" } }
	},
	"teamPortraits": {
		"p1": [ { "anchor": "left", "size": [null, 20] }, { "anchor": "left", "offset": [12, 0] } ],
		"p2": [ { "anchor": "right" } ]
	} }`

func TestLoad_ReadsTeamMenuAndTeamPortraits(t *testing.T) {
	fsys := valid()
	fsys["screens/characterSelect.json"] = file(teamSelect)
	sp, err := Load(fsys)
	if err != nil {
		t.Fatal(err)
	}
	cs := sp.Screens.CharacterSelect
	menu := cs.TeamMenu.P1
	if menu.Spacing != 5 || menu.ActiveStyle != "active" || menu.Anchor != "left" {
		t.Errorf("menu fields = %+v", menu.Menu)
	}
	if strings.Join(menu.Order, ",") != "tag,single,ratio" || strings.Join(menu.Hidden, ",") != "turns,ratio" {
		t.Errorf("order %v hidden %v", menu.Order, menu.Hidden)
	}
	if menu.Sounds["value"] != "sounds/move.ogg" {
		t.Errorf("sounds = %v", menu.Sounds)
	}
	if menu.Count.Spacing[0] != 3 || menu.Count.Icon.Color != "#ffffff" || menu.Count.EmptyIcon.Color != "#444444" {
		t.Errorf("count = %+v", menu.Count)
	}
	if menu.Title.Style != "active" || menu.EnemyTitle.Style != "default" {
		t.Errorf("titles = %+v %+v", menu.Title, menu.EnemyTitle)
	}
	if cs.TeamMenu.P2 != nil {
		t.Error("a side left out stays nil")
	}
	p1, p2 := *cs.TeamPortraits.P1, *cs.TeamPortraits.P2
	if len(p1) != 2 || p1[1].Offset != [2]float64{12, 0} || *p1[0].Size[1] != 20 {
		t.Errorf("p1 portraits = %+v", p1)
	}
	if len(p2) != 1 || p2[0].Anchor != "right" {
		t.Errorf("p2 portraits = %+v", p2)
	}
}

func TestLoad_RefusesATeamMenuHidingEveryMode(t *testing.T) {
	fsys := valid()
	fsys["screens/characterSelect.json"] = file(`{ "formatVersion": 1, "teamMenu": {
		"p1": { "hidden": ["single", "simul", "turns", "tag"] },
		"p2": { "hidden": ["single", "simul", "turns"] } } }`)
	got := problems(t, fsys)
	if got["screens/characterSelect.json /teamMenu/p1/hidden"] == "" {
		t.Errorf("problems = %v", got)
	}
	if len(got) != 1 {
		t.Errorf("a side that offers one mode is valid: %v", got)
	}
}

func TestLoad_RefusesFiveTeamPortraitLayouts(t *testing.T) {
	fsys := valid()
	fsys["screens/versus.json"] = file(`{ "formatVersion": 1, "teamPortraits": {
		"p1": [{}, {}, {}, {}, {}] } }`)
	got := problems(t, fsys)
	if _, ok := got["screens/versus.json /teamPortraits/p1"]; !ok {
		t.Errorf("problems = %v", got)
	}
}

func TestLoad_RefusesAnEmptyTeamPortraitSide(t *testing.T) {
	fsys := valid()
	fsys["screens/characterSelect.json"] = file(`{ "formatVersion": 1, "teamPortraits": { "p1": [] } }`)
	got := problems(t, fsys)
	if _, ok := got["screens/characterSelect.json /teamPortraits/p1"]; !ok {
		t.Errorf("problems = %v", got)
	}
}

func TestLoad_RefusesAnUnknownFieldInTeamMenu(t *testing.T) {
	fsys := valid()
	fsys["screens/characterSelect.json"] = file(`{ "formatVersion": 1, "teamMenu": { "p1": { "labels": {} } } }`)
	got := problems(t, fsys)
	if _, ok := got["screens/characterSelect.json /teamMenu/p1/labels"]; !ok {
		t.Errorf("problems = %v", got)
	}
}

func TestLoad_ReportsUnknownTextStyleInTeamMenu(t *testing.T) {
	fsys := valid()
	fsys["screens/characterSelect.json"] = file(`{ "formatVersion": 1, "teamMenu": { "p1": { "style": "nope" } } }`)
	got := problems(t, fsys)
	if got["screens/characterSelect.json /teamMenu/p1/style"] != `unknown text style "nope"` {
		t.Errorf("problems = %v", got)
	}
}

func TestLoad_ReadsTheTitleDemo(t *testing.T) {
	fsys := valid()
	fsys["screens/title.json"] = file(`{ "formatVersion": 1,
		"demo": { "enabled": false, "idleMs": 0, "fightMs": 5000, "lifebar": true } }`)
	sp, err := Load(fsys)
	if err != nil {
		t.Fatal(err)
	}
	want := &Demo{Enabled: false, IdleMs: 0, FightMs: 5000, Lifebar: true}
	if got := sp.Screens.Title.Demo; got == nil || *got != *want {
		t.Errorf("demo = %+v, want %+v", got, want)
	}
}

func TestLoad_RefusesInvalidTitleDemoValues(t *testing.T) {
	for name, demo := range map[string]string{
		"idleMs":  `{ "enabled": true, "idleMs": -1, "fightMs": 1000, "lifebar": false }`,
		"fightMs": `{ "enabled": true, "idleMs": 0, "fightMs": 0, "lifebar": false }`,
		"labels":  `{ "enabled": true, "idleMs": 0, "fightMs": 1000, "lifebar": false, "labels": 1 }`,
	} {
		fsys := valid()
		fsys["screens/title.json"] = file(`{ "formatVersion": 1, "demo": ` + demo + ` }`)
		got := problems(t, fsys)
		if _, ok := got["screens/title.json /demo/"+name]; !ok {
			t.Errorf("%s: problems = %v", name, got)
		}
	}
}

func TestLoad_RefusesATitleDemoMissingAField(t *testing.T) {
	fsys := valid()
	fsys["screens/title.json"] = file(`{ "formatVersion": 1, "demo": { "enabled": true } }`)
	got := problems(t, fsys)
	if _, ok := got["screens/title.json /demo"]; !ok {
		t.Errorf("problems = %v", got)
	}
}

func TestProblem_JSONNamesItsFields(t *testing.T) {
	data, err := json.Marshal(Problem{File: "screens/title.json", Path: "/menu", Reason: "bad"})
	if err != nil {
		t.Fatal(err)
	}
	want := `{"file":"screens/title.json","path":"/menu","reason":"bad"}`
	if string(data) != want {
		t.Errorf("got %s, want %s", data, want)
	}
}

func TestLoad_ReadsAnElementSideAndATextStyleFit(t *testing.T) {
	fsys := valid()
	fsys["screens/results.json"] = file(`{ "formatVersion": 1, "background": [ { "type": "rect", "color": "#ff0000", "side": "p2" } ] }`)
	fsys["screenpack.json"] = file(strings.Replace(string(fsys["screenpack.json"].Data), `"default": {`, `"default": { "fit": { "width": 40, "minSize": 2 },`, 1))
	sp, err := Load(fsys)
	if err != nil {
		t.Fatal(err)
	}
	if got := sp.Screens.Results.Background[0].Side; got != "p2" {
		t.Errorf("side = %q, want p2", got)
	}
	if got := sp.TextStyles["default"].Fit; got == nil || got.Width != 40 || got.MinSize != 2 {
		t.Errorf("fit = %+v, want 40 and 2", got)
	}
}

func TestLoad_RefusesABadElementSideAndAnIncompleteFit(t *testing.T) {
	fsys := valid()
	fsys["screens/results.json"] = file(`{ "formatVersion": 1, "background": [ { "type": "rect", "color": "#ff0000", "side": "p3" } ] }`)
	fsys["screenpack.json"] = file(strings.Replace(string(fsys["screenpack.json"].Data), `"default": {`, `"default": { "fit": { "width": 40 },`, 1))
	got := problems(t, fsys)
	if _, ok := got["screens/results.json /background/0/side"]; !ok {
		t.Errorf("no problem on the side: %v", got)
	}
	if _, ok := got["screenpack.json /textStyles/default/fit"]; !ok {
		t.Errorf("no problem on the fit: %v", got)
	}
}

// v0.16.0's default options.json, which every screenpack started from it still carries, has a `tabs` part that
// nothing ever drew: it loads, with a notice, and is ignored.
func TestLoad_ReadsAndIgnoresAnOptionsTabsPart(t *testing.T) {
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
	sp, err := Load(fsys)
	if err != nil {
		t.Fatalf("a screenpack with a tabs part is refused: %v", err)
	}
	var notice *Problem
	for i, w := range sp.Warnings {
		if w.File == "screens/options.json" && w.Path == "/tabs" {
			notice = &sp.Warnings[i]
		}
	}
	if notice == nil || !strings.Contains(notice.Reason, "no longer used") || notice.Line != 13 {
		t.Errorf("warnings = %+v, want a notice on /tabs, line 13, saying it is no longer used", sp.Warnings)
	}
}
