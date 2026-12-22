package draw

import (
	"errors"
	"image"
	"math"
	"os"
	"runtime"
	"slices"
	"testing"

	"github.com/kaiser-chris/pdx-parser-go/character"
	"github.com/kaiser-chris/pdx-parser-go/folders"
	"github.com/kaiser-chris/pdx-parser-go/genes"

	"github.com/kaiser-chris/pdx-asset-go/portrait"
)

// Only the pixels that change with the hair colour count as hair, and its
// colour is that of the lit ones.
func TestChanging(t *testing.T) {
	picture := func(reds ...uint8) *image.RGBA {
		drawn := image.NewRGBA(image.Rect(0, 0, len(reds), 1))
		for index, red := range reds {
			drawn.Pix[index*4] = red
		}

		return drawn
	}

	first, second := picture(10, 10, 20, 90, 10), picture(12, 200, 220, 255, 10)

	hair := changing([]*image.RGBA{first, second}, 48)
	if !slices.Equal(hair, []int{4, 8, 12}) {
		t.Fatalf("the pixels at %v change", hair)
	}

	if got := lit(first, hair); got != [3]int{90, 0, 0} {
		t.Errorf("the lit colour is %v", got)
	}
}

// The hair is drawn near the colour a place is found for, and hair that age
// has greyed has none. It reads a real installation of Victoria 3, named by
// PDX_GAME_DIR, and needs a display.
func TestHairPlaces(t *testing.T) {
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

	c := character.New(drawer.data.Genes, genes.Female, nil)
	c.Age = 30

	for index := range c.Accessories {
		if c.Accessories[index].Gene.Key != "hairstyles" {
			continue
		}

		c.Accessories[index].Absent = false
		c.Accessories[index].Template = slices.IndexFunc(c.Accessories[index].Templates, func(template genes.AccessoryTemplate) bool {
			return template.Name == "european_hairstyles"
		})
	}

	distance := func(got [3]int) float64 {
		return math.Hypot(math.Hypot(float64(got[0]-0x5a), float64(got[1]-0x3a)), float64(got[2]-0x20))
	}

	before := slices.Clone(c.Colours)

	places, err := drawer.HairPlaces(c, distance)
	if err != nil {
		t.Fatal(err)
	}

	if far := distance(places[0].Colour); far > 20 {
		t.Errorf("the nearest brown is %v, %.0f away", places[0], far)
	}

	for index, colour := range c.Colours {
		if colour.Value != before[index].Value {
			t.Errorf("%s was changed to %v", colour.Gene.Key, colour.Value)
		}
	}

	// Victoria 3 greys all hair from sixty on.
	c.Age = 62
	if _, err := drawer.HairPlaces(c, distance); !errors.Is(err, ErrNoHair) {
		t.Errorf("hair greyed by age: %v", err)
	}
}
