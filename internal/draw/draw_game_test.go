package draw

import (
	"bytes"
	"image"
	"os"
	"runtime"
	"slices"
	"testing"

	"github.com/kaiser-chris/pdx-parser-go/character"
	"github.com/kaiser-chris/pdx-parser-go/folders"
	"github.com/kaiser-chris/pdx-parser-go/genes"

	"github.com/kaiser-chris/pdx-asset-go/portrait"
)

// The body is never among what is drawn, for any sex and with nothing picked
// to wear, and every view still shows something. It reads a real
// installation, named by PDX_GAME_DIR, and needs a display.
func TestOnlyTheHeadIsDrawn(t *testing.T) {
	dir := os.Getenv("PDX_GAME_DIR")
	if dir == "" {
		t.Skip("PDX_GAME_DIR names no game folder")
	}

	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	drawer, err := Open(portrait.Read(folders.Open([]folders.Source{{Name: "game", Path: dir}})))
	if err != nil {
		t.Fatal(err)
	}
	defer drawer.Close()

	for _, sex := range genes.Sexes {
		c := character.New(drawer.data.Genes, sex, nil)
		if _, err := drawer.Load(c); err != nil {
			t.Fatalf("%s: %v", sex, err)
		}

		models := drawer.models()
		if models[0] != drawer.studio.Head || slices.Contains(models, drawer.studio.Body) {
			t.Errorf("%s: drawn with something other than the head", sex)
		}

		face, figure := drawer.studio.Face(), drawer.studio.FigureBox()
		t.Logf("%s: the head is %.1f high of a figure of %.1f", sex, face[1][1]-face[0][1], figure[1][1]-figure[0][1])

		// A head reaching far down would show what leaving the body out is
		// meant to keep from the picture.
		if head, whole := face[1][1]-face[0][1], figure[1][1]-figure[0][1]; head > whole*0.35 {
			t.Errorf("%s: the head is %.1f high of a figure of %.1f", sex, head, whole)
		}

		for _, view := range Views {
			picture, err := drawer.Picture(view, 128)
			if err != nil {
				t.Fatal(err)
			}

			drawn := 0
			for at := 0; at < len(picture.Pix); at += 4 {
				if picture.Pix[at] != Background.R || picture.Pix[at+1] != Background.G || picture.Pix[at+2] != Background.B {
					drawn++
				}
			}

			if share := float64(drawn) / (128 * 128); share < 0.1 || share > 0.95 {
				t.Errorf("%s, %s: %.0f%% of the picture is drawn on", sex, view, share*100)
			}
		}
	}

	// The same character gives the same picture however often it is loaded.
	var pictures [2]*image.RGBA

	for index := range pictures {
		if _, err := drawer.Load(character.New(drawer.data.Genes, genes.Male, nil)); err != nil {
			t.Fatal(err)
		}

		if pictures[index], err = drawer.Picture(ViewFace, 128); err != nil {
			t.Fatal(err)
		}
	}

	if !bytes.Equal(pictures[0].Pix, pictures[1].Pix) {
		t.Error("the same character gives two different pictures")
	}

	if _, err := drawer.Picture("figure", 128); err == nil {
		t.Error("the whole figure is still a view")
	}
}

// What hangs outside the head's box, such as a sword, is told from what is
// worn at the head.
func TestWithin(t *testing.T) {
	box := [2][3]float32{{-1, 10, -1}, {1, 12, 1}}

	if !within([3]float32{0, 11, 0}, box) || within([3]float32{0, 5, 0}, box) {
		t.Error("the box does not tell the head from below it")
	}

}
