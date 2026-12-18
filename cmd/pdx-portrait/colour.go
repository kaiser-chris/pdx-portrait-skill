package main

import (
	"flag"
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"

	"github.com/kaiser-chris/pdx-parser-go/character"

	"github.com/kaiser-chris/pdx-asset-go/studio"

	"github.com/kaiser-chris/pdx-portrait-skill/internal/session"
)

// colourSteps is how finely the palette is searched, in steps of the 0 to
// 255 a place is given in.
const colourSteps = 4

func runColour(args []string) int {
	flags := flag.NewFlagSet("colour", flag.ExitOnError)
	what := flags.String("what", "", "skin, hair or eye")
	rgb := flags.String("rgb", "", "the colour wanted, #rrggbb")
	top := flags.Int("top", 3, "how many of the nearest places to show")
	flags.Parse(args)

	wanted, err := parseRGB(*rgb)
	if err != nil {
		return fail("%v", err)
	}

	s, err := session.Open()
	if err != nil {
		return fail("%v", err)
	}

	palette, ok := s.Data.Palettes[*what]
	if !ok {
		return fail("no %q palette; the game has palettes for %s", *what, paletteNames(s))
	}

	type place struct {
		x, y     int
		colour   [3]int
		distance float64
	}

	var places []place

	// The game reads the hair palette otherwise than it is stored, as the
	// portrait is drawn; see pdx-asset-go's studio.Grading.HairColour.
	lookUp := palette.Sample
	if *what == "hair" {
		lookUp = func(across, down float64) ([4]byte, bool) {
			return studio.GradingOf(s.Data.Game).HairColour(palette, across, down)
		}
	}

	for y := 0; y <= character.MaxValue; y += colourSteps {
		for x := 0; x <= character.MaxValue; x += colourSteps {
			sampled, ok := lookUp(float64(x)/character.MaxValue, float64(y)/character.MaxValue)
			if !ok {
				continue
			}

			got := [3]int{int(sampled[0]), int(sampled[1]), int(sampled[2])}
			places = append(places, place{x, y, got, distance(wanted, got)})
		}
	}

	sort.SliceStable(places, func(i, j int) bool { return places[i].distance < places[j].distance })

	for index := 0; index < *top && index < len(places); index++ {
		p := places[index]
		fmt.Printf("[%d, %d]: #%02x%02x%02x, distance %.0f\n", p.x, p.y, p.colour[0], p.colour[1], p.colour[2], p.distance)
	}

	fmt.Println("the colour of the palette before lighting; check it with render")

	return 0
}

func parseRGB(text string) ([3]int, error) {
	hex := strings.TrimPrefix(text, "#")
	if len(hex) != 6 {
		return [3]int{}, fmt.Errorf("--rgb %q is not #rrggbb", text)
	}

	value, err := strconv.ParseUint(hex, 16, 32)
	if err != nil {
		return [3]int{}, fmt.Errorf("--rgb %q is not #rrggbb", text)
	}

	return [3]int{int(value >> 16 & 0xff), int(value >> 8 & 0xff), int(value & 0xff)}, nil
}

// distance is how far apart two colours look, a weighted distance of their
// channels that is close enough to what the eye sees for picking one.
func distance(a, b [3]int) float64 {
	mean := float64(a[0]+b[0]) / 2
	dr, dg, db := float64(a[0]-b[0]), float64(a[1]-b[1]), float64(a[2]-b[2])

	return math.Sqrt((2+mean/256)*dr*dr + 4*dg*dg + (2+(255-mean)/256)*db*db)
}

func paletteNames(s *session.Session) string {
	var names []string
	for name := range s.Data.Palettes {
		names = append(names, name)
	}

	sort.Strings(names)

	return strings.Join(names, ", ")
}
