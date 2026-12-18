package draw

import (
	"image"
	"testing"
)

// A line too long for a picture is carried on, and nothing of it is lost; a
// label with room for more lines than it has makes a picture as high as one
// that has them.
func TestLabelLines(t *testing.T) {
	const key = "historical_mustache_clemenceau 127"

	lines := LabelLines("mustaches\n"+key, 200)
	if len(lines) != 3 || lines[0] != "mustaches" || lines[1]+lines[2] != key {
		t.Errorf("split into %q", lines)
	}

	picture := image.NewRGBA(image.Rect(0, 0, 200, 200))
	if short, long := Labelled(picture, "a", 3), Labelled(picture, "mustaches\n"+key, 3); short.Bounds() != long.Bounds() {
		t.Errorf("labelled to %v and %v", short.Bounds(), long.Bounds())
	}
}

// A label takes a strip of its own, leaves the picture as it is, and shows.
func TestLabelled(t *testing.T) {
	picture := image.NewRGBA(image.Rect(0, 0, 100, 50))
	one, two := Labelled(picture, "a", 0), Labelled(picture, "a key too long for the picture\n127", 0)

	if one.Bounds().Dx() != 100 || one.Bounds().Dy() <= 50 || two.Bounds().Dy() <= one.Bounds().Dy() {
		t.Errorf("labelled to %v and %v", one.Bounds(), two.Bounds())
	}

	written := false

	for y := range two.Bounds().Dy() {
		for x := range 100 {
			white := two.RGBAAt(x, y).R == 255
			written = written || white

			if white && y < 50 {
				t.Fatal("the label is written over the picture")
			}
		}
	}

	if !written {
		t.Error("nothing is written")
	}
}
