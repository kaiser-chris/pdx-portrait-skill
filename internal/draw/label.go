package draw

import (
	"image"
	"image/color"
	stddraw "image/draw"
	"strings"

	"golang.org/x/image/font"
	"golang.org/x/image/font/basicfont"
	"golang.org/x/image/math/fixed"
)

// The label of a picture is written below it, never over it: a line of a
// fixed height for each line of its text.
const (
	lineHeight = 15
	labelInset = 4
)

// face is what labels are written in.
var face = basicfont.Face7x13

// LabelLines are the lines a label takes below a picture of a width: its
// own, with those too long for it carried on in the next, so that a key can
// always be read and copied whole.
func LabelLines(label string, width int) []string {
	fits := max((width-2*labelInset)/face.Advance, 1)

	var lines []string

	for _, line := range strings.Split(label, "\n") {
		for len(line) > fits {
			lines = append(lines, line[:fits])
			line = line[fits:]
		}

		lines = append(lines, line)
	}

	return lines
}

// Labelled is a picture with a label below it, on a strip of its own that
// has room for some lines, or for as many as the label takes. The pictures
// of a sheet are given the same room, as Sheet scales them to one height.
func Labelled(picture image.Image, label string, room int) *image.RGBA {
	bounds := picture.Bounds()
	lines := LabelLines(label, bounds.Dx())
	room = max(room, len(lines))

	labelled := image.NewRGBA(image.Rect(0, 0, bounds.Dx(), bounds.Dy()+room*lineHeight+labelInset))
	stddraw.Draw(labelled, labelled.Bounds(), &image.Uniform{C: color.RGBA{R: 32, G: 32, B: 34, A: 255}}, image.Point{}, stddraw.Src)
	stddraw.Draw(labelled, image.Rect(0, 0, bounds.Dx(), bounds.Dy()), picture, bounds.Min, stddraw.Src)

	for index, line := range lines {
		drawer := font.Drawer{
			Dst:  labelled,
			Src:  image.White,
			Face: face,
			Dot:  fixed.P(labelInset, bounds.Dy()+index*lineHeight+face.Ascent+labelInset/2),
		}
		drawer.DrawString(line)
	}

	return labelled
}
