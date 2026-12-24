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
