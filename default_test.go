package screenpack

import (
	"encoding/json"
	"io/fs"
	"os"
	"reflect"
	"strings"
	"testing"
)

const defaultDir = "default"

func TestDefault_LoadsWithoutProblemsAndCoversEveryScreen(t *testing.T) {
	sp, err := Load(os.DirFS(defaultDir))
	if err != nil {
		t.Fatal(err)
	}
	if len(sp.Warnings) != 0 {
		t.Errorf("warnings: %v", sp.Warnings)
	}
	screens := reflect.ValueOf(sp.Screens)
	for i := range screens.NumField() {
		if screens.Field(i).IsNil() {
			t.Errorf("default screenpack has no %s screen", screens.Type().Field(i).Name)
		}
	}
}

// Every asset of the default screenpack has its license recorded in
// ASSETS.md, and every file ASSETS.md names exists.
func TestDefault_RecordsTheLicenseOfEveryAsset(t *testing.T) {
	record, err := os.ReadFile(defaultDir + "/ASSETS.md")
	if err != nil {
		t.Fatal(err)
	}
	listed := map[string]bool{}
	for _, line := range strings.Split(string(record), "\n") {
		cells := strings.Split(line, "|")
		if len(cells) < 4 || !strings.HasPrefix(strings.TrimSpace(cells[1]), "`") {
			continue
		}
		name := strings.Trim(strings.TrimSpace(cells[1]), "`")
		if strings.TrimSpace(cells[2]) == "" {
			t.Errorf("%s: no license", name)
		}
		listed[name] = true
	}
	assets := fs.FS(os.DirFS(defaultDir))
	err = fs.WalkDir(assets, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !isAsset(p) {
			return err
		}
		if !listed[p] {
			t.Errorf("%s: license not recorded in ASSETS.md", p)
		}
		delete(listed, p)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	for name := range listed {
		t.Errorf("ASSETS.md names %s, which does not exist", name)
	}
}

func isAsset(p string) bool {
	for _, dir := range []string{"images/", "sounds/", "fonts/"} {
		if strings.HasPrefix(p, dir) && !strings.HasSuffix(p, ".json") && !strings.HasSuffix(p, ".txt") {
			return true
		}
	}
	return false
}

func TestDefault_HasAnErrorScreenAndKeepsOptionValuesInsideTheCursor(t *testing.T) {
	sp, err := Load(os.DirFS(defaultDir))
	if err != nil {
		t.Fatal(err)
	}
	e := sp.Screens.Error
	if e == nil || e.Title == nil || e.Message == nil || e.Hint == nil {
		t.Fatalf("error screen = %+v", e)
	}
	if e.Message.Width != 110 {
		t.Errorf("message width = %v, want 110", e.Message.Width)
	}
	if sp.WarningColor != "#dc3c3c" {
		t.Errorf("warning color = %q", sp.WarningColor)
	}
	want := [][2]float64{{30, 0}, {50, 0}}
	if got := sp.Screens.Options.Menu.ValueOffsets; !reflect.DeepEqual(got, want) {
		t.Errorf("value offsets = %v, want %v", got, want)
	}
}

func TestDefault_OffersEveryTeamModeAndLaysOutFourMembers(t *testing.T) {
	sp, err := Load(os.DirFS(defaultDir))
	if err != nil {
		t.Fatal(err)
	}
	cs, vs := sp.Screens.CharacterSelect, sp.Screens.Versus
	for _, menu := range []*TeamMenu{cs.TeamMenu.P1, cs.TeamMenu.P2} {
		if menu == nil || menu.Count == nil || menu.Title == nil || menu.EnemyTitle == nil {
			t.Fatalf("team menu = %+v", menu)
		}
		if hidesEveryTeamMode(menu.Hidden) || len(menu.Hidden) != 0 {
			t.Errorf("hidden = %v, want every mode offered", menu.Hidden)
		}
	}
	for name, sides := range map[string]*Sides[[]Layout]{"select": cs.TeamPortraits, "versus": vs.TeamPortraits} {
		if len(*sides.P1) != 4 || len(*sides.P2) != 4 {
			t.Errorf("%s team portraits = %d and %d layouts, want 4 each", name, len(*sides.P1), len(*sides.P2))
		}
	}
}

// The format's mode ids are written in the spec and checked by the loader.
func TestFormat_ListsTheTeamModeIDsTheLoaderKnows(t *testing.T) {
	spec, err := os.ReadFile("docs/format.md")
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range teamModes {
		if !strings.Contains(string(spec), "`"+id+"`") {
			t.Errorf("docs/format.md does not name the team mode `%s`", id)
		}
	}
	if len(teamModes) != 4 {
		t.Errorf("teamModes = %v, want single, simul, turns, tag", teamModes)
	}
}

func TestDefault_SetsIkemenGODemoSettings(t *testing.T) {
	sp, err := Load(os.DirFS(defaultDir))
	if err != nil {
		t.Fatal(err)
	}
	want := Demo{Enabled: true, IdleMs: 10000, FightMs: 25000, Lifebar: false}
	if got := sp.Screens.Title.Demo; got == nil || *got != want {
		t.Errorf("demo = %+v, want %+v", got, want)
	}
}

func TestScreenpack_JSONKeepsSilentScreensApartFromMusiclessOnes(t *testing.T) {
	sp, err := Load(DefaultFS())
	if err != nil {
		t.Fatal(err)
	}
	data, err := json.Marshal(sp)
	if err != nil {
		t.Fatal(err)
	}
	var decoded struct {
		Screens map[string]map[string]any `json:"screens"`
	}
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatal(err)
	}
	if decoded.Screens["pause"]["silent"] != true {
		t.Errorf("pause silent = %v, want true", decoded.Screens["pause"]["silent"])
	}
	if _, has := decoded.Screens["title"]["silent"]; has {
		t.Error("title has music left out, not silent: the key must be absent")
	}
}

// The default screenpack wears the winner's colour on the three screens that have a winner, and keeps the
// names inside their plates.
func TestDefault_UsesTheWinnerSideAndFitsTheNames(t *testing.T) {
	sp, err := Load(DefaultFS())
	if err != nil {
		t.Fatal(err)
	}
	sides := func(list []Element) (p1, p2 bool) {
		for _, e := range list {
			p1 = p1 || e.Side == "p1"
			p2 = p2 || e.Side == "p2"
		}
		return p1, p2
	}
	for name, list := range map[string][]Element{
		"results": sp.Screens.Results.Background, "continue": sp.Screens.Continue.Background, "victory": sp.Screens.Victory.Background,
	} {
		if p1, p2 := sides(list); !p1 || !p2 {
			t.Errorf("%s: an element for player 1 %v, for player 2 %v, want both", name, p1, p2)
		}
	}
	if fit := sp.TextStyles["name"].Fit; fit == nil || fit.Width <= 0 || fit.MinSize <= 0 || fit.MinSize >= sp.TextStyles["name"].Size {
		t.Errorf("the name style's fit = %+v, want a width and a floor under its size", fit)
	}
}
