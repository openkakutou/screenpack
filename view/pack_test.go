package view

import (
	"testing"

	"github.com/openkakutou/screenpack"
)

// A menu sound is the menu's, else the screen's, else the root file's, else the default pack's; no screen means the
// root files only.
func TestPack_Sound_ComesFromTheMenuThenTheScreenThenTheRootFile(t *testing.T) {
	pack := defaultPack(t, func(sp *screenpack.Screenpack) {
		sp.Sounds = screenpack.Sounds{"move": "sounds/root-move.ogg", "confirm": "sounds/root-confirm.ogg"}
		sp.Screens.Title.Sounds = screenpack.Sounds{"move": "sounds/screen-move.ogg"}
		sp.Screens.Title.Menu.Sounds = screenpack.Sounds{"confirm": "sounds/menu-confirm.ogg"}
	})
	cases := []struct{ screen, name, want string }{
		{"title", "confirm", "sounds/menu-confirm.ogg"},
		{"title", "move", "sounds/screen-move.ogg"},
		{"pause", "move", "sounds/root-move.ogg"},
		{"", "confirm", "sounds/root-confirm.ogg"},
	}
	for _, c := range cases {
		got, ok := pack.Sound(c.screen, c.name)
		if !ok || got.Path != c.want {
			t.Errorf("Sound(%q, %q) = %+v, %v, want %q", c.screen, c.name, got, ok, c.want)
		}
	}
	if _, ok := pack.Sound("title", "error"); ok {
		t.Error("an unknown sound has a file")
	}
}

// Only the named side's team menu names a sound for it.
func TestPack_TeamMenuSound_IsTheSidesOwn(t *testing.T) {
	pack := defaultPack(t, nil)
	got, ok := pack.TeamMenuSound(0, "value")
	if !ok || got.Path != "sounds/tick.ogg" {
		t.Errorf("player 1's value sound = %+v, %v, want sounds/tick.ogg", got, ok)
	}
	if _, ok := pack.TeamMenuSound(0, "confirm"); ok {
		t.Error("the team menu names a sound it does not have")
	}
	if _, ok := pack.TeamMenuSound(2, "value"); ok {
		t.Error("a third side has a sound")
	}
}

// A screen's music is its own, else the root's; null is silence; two screens naming one file have equal assets.
func TestPack_Music_IsTheScreensThenTheRootsAndNullIsSilence(t *testing.T) {
	volume := 0.5
	pack := defaultPack(t, func(sp *screenpack.Screenpack) {
		sp.Music = &screenpack.Music{File: "sounds/root.ogg", Volume: &volume, LoopStartMs: 1200}
		sp.Screens.Pause.Music, sp.Screens.Pause.Silent = nil, true
		sp.Screens.Options.Music = &screenpack.Music{File: "sounds/options.ogg"}
	})
	title, ok := pack.Music("title")
	if !ok || title.Asset.Path != "sounds/root.ogg" || title.Volume != 0.5 || title.LoopStartMs != 1200 {
		t.Errorf("title music = %+v, %v", title, ok)
	}
	if m, ok := pack.Music("pause"); ok {
		t.Errorf("a silent screen plays %+v", m)
	}
	options, ok := pack.Music("options")
	if !ok || options.Asset.Path != "sounds/options.ogg" || options.Volume != 1 {
		t.Errorf("options music = %+v, %v", options, ok)
	}
	other, _ := pack.Music("matchSetup")
	if other.Asset != title.Asset {
		t.Errorf("two screens on the root music have assets %+v and %+v", other.Asset, title.Asset)
	}
}

// An asset opens from the pack it names, and a font's file is found in its own pack.
func TestPack_OpenAndFontFile_FollowTheAssetsPack(t *testing.T) {
	pack := defaultPack(t, nil)
	f, err := pack.Open(Asset{Source: screenpack.FromDefault, Path: "images/grid.png"})
	if err != nil {
		t.Fatal(err)
	}
	f.Close()
	if file, ok := pack.FontFile(FontRef{Source: screenpack.FromPack, ID: "body"}); !ok || file != "fonts/NotoSans-Regular.ttf" {
		t.Errorf("font file = %q, %v", file, ok)
	}
	if _, ok := pack.FontFile(FontRef{Source: screenpack.FromPack, ID: "nope"}); ok {
		t.Error("an unknown font has a file")
	}
}
