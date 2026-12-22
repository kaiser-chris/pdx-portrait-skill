package draw

import (
	"cmp"
	"errors"
	"image"
	"slices"

	"github.com/kaiser-chris/pdx-parser-go/character"
)

// Hair is drawn far from the colour its palette holds: the texture of the
// style, the light and the tonemapping all change it, mostly to a lighter one.
// So the place for a colour is found by drawing the character's own hair.

// ErrNoHair is returned for a character whose picture does not change with
// the colour of its hair.
var ErrNoHair = errors.New("the hair colour does not show on this character: it has no hair, its headgear hides it, or its age has greyed it")

const (
	// hairSize is the size of the pictures the hair is measured in.
	hairSize = 128

	// hairSteps is how many places across and down are tried first, and
	// hairFinest the smallest step, of the 0 to 255 a place is given in,
	// the search may take after.
	hairSteps  = 9
	hairFinest = 4

	// hairChange is how much a channel of a pixel changes at least between
	// the colours tried where the pixel shows hair, and hairLeast how many
	// such pixels there are at least.
	hairChange = 48
	hairLeast  = 40
)

// Place is a place in the hair palette and the colour the hair is drawn in
// with it, where it is lit, seen from the front.
type Place struct {
	At     [2]int
	Colour [3]int
}

// HairPlaces draws a character's hair in colours of the palette, closer and
// closer to the one that distance is smallest for, and returns the places
// tried, the nearest first. The character is left as it was.
func (d *Drawer) HairPlaces(c *character.Character, distance func([3]int) float64) ([]Place, error) {
	gene, ok := c.Colour("hair")
	index := slices.IndexFunc(c.Colours, func(colour character.Colour) bool {
		return ok && gene.Gene.Key == colour.Gene.Key
	})

	if index < 0 {
		return nil, errors.New("the game has no gene for the hair colour")
	}

	kept := c.Colours[index].Value
	defer func() { c.Colours[index].Value = kept }()

	picture := func(at [2]int) (*image.RGBA, error) {
		c.Colours[index].Value = at

		if _, err := d.Load(c); err != nil {
			return nil, err
		}

		return d.Picture(ViewFace, hairSize)
	}

	var (
		tried    [][2]int
		pictures []*image.RGBA
	)

	for y := range hairSteps {
		for x := range hairSteps {
			at := [2]int{x * character.MaxValue / (hairSteps - 1), y * character.MaxValue / (hairSteps - 1)}

			drawn, err := picture(at)
			if err != nil {
				return nil, err
			}

			tried, pictures = append(tried, at), append(pictures, drawn)
		}
	}

	hair := changing(pictures, hairChange)
	if len(hair) < hairLeast {
		return nil, ErrNoHair
	}

	var places []Place
	for index, at := range tried {
		places = append(places, Place{at, lit(pictures[index], hair)})
	}

	nearestFirst := func() {
		slices.SortStableFunc(places, func(a, b Place) int {
			return cmp.Compare(distance(a.Colour), distance(b.Colour))
		})
	}

	nearestFirst()

	for step := character.MaxValue / (hairSteps - 1) / 2; step >= hairFinest; step /= 2 {
		// Two places are followed, as the palette has the same colour in
		// more than one and the nearest of the coarse ones may mislead.
		for _, from := range slices.Clone(places[:2]) {
			for _, move := range [][2]int{{-1, -1}, {0, -1}, {1, -1}, {-1, 0}, {1, 0}, {-1, 1}, {0, 1}, {1, 1}} {
				at := [2]int{from.At[0] + move[0]*step, from.At[1] + move[1]*step}

				if min(at[0], at[1]) < 0 || max(at[0], at[1]) > character.MaxValue || slices.Contains(tried, at) {
					continue
				}

				drawn, err := picture(at)
				if err != nil {
					return nil, err
				}

				tried = append(tried, at)
				places = append(places, Place{at, lit(drawn, hair)})
			}
		}

		nearestFirst()
	}

	return places, nil
}

// changing are the offsets of the pixels that differ between pictures of the
// same size by at least so much in a channel.
func changing(pictures []*image.RGBA, least uint8) []int {
	var found []int

	for at := 0; at < len(pictures[0].Pix); at += 4 {
		for channel := range 3 {
			lowest, highest := uint8(255), uint8(0)

			for _, picture := range pictures {
				value := picture.Pix[at+channel]
				lowest, highest = min(lowest, value), max(highest, value)
			}

			if highest-lowest >= least {
				found = append(found, at)

				break
			}
		}
	}

	return found
}

// lit is the colour of the pixels at offsets where the light falls on them:
// the upper quartile of each channel. Half of the hair or so is in shadow, and
// a colour is taken from a picture where it is not.
func lit(picture *image.RGBA, offsets []int) [3]int {
	var colour [3]int

	for channel := range colour {
		values := make([]int, 0, len(offsets))
		for _, at := range offsets {
			values = append(values, int(picture.Pix[at+channel]))
		}

		slices.Sort(values)
		colour[channel] = values[len(values)*3/4]
	}

	return colour
}
