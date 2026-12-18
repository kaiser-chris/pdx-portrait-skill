package main

import (
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	"os"
	"strconv"
	"strings"

	_ "golang.org/x/image/webp"
)

// readReference reads a picture to compare a character with, and cuts it to
// the part wanted and mirrors it: a face is compared best as large as the one
// drawn and looking the same way.
func readReference(path, crop string, mirror bool) (image.Image, error) {
	part, err := cropOf(crop)
	if err != nil {
		return nil, err
	}

	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}

	defer f.Close()

	picture, _, err := image.Decode(f)
	if err != nil {
		return nil, fmt.Errorf("%s is no picture that can be read (PNG, JPEG, GIF or WebP): %w", path, err)
	}

	return cut(picture, part, mirror)
}

// cropOf reads the part of a picture to show, as shares of its width and
// height: left, top, right and bottom. Nothing is the whole of it.
func cropOf(text string) ([4]float64, error) {
	part := [4]float64{0, 0, 1, 1}
	if text == "" {
		return part, nil
	}

	sides := strings.Split(text, ",")
	if len(sides) != len(part) {
		return part, fmt.Errorf("--crop %q is not left,top,right,bottom", text)
	}

	for index, side := range sides {
		share, err := strconv.ParseFloat(strings.TrimSpace(side), 64)
		if err != nil || !(share >= 0 && share <= 1) {
			return part, fmt.Errorf("--crop: %q is no share of the picture from 0 to 1", side)
		}

		part[index] = share
	}

	if part[0] >= part[2] || part[1] >= part[3] {
		return part, fmt.Errorf("--crop %q ends before it starts; it is left,top,right,bottom", text)
	}

	return part, nil
}

// cut copies a part of a picture, mirrored or not.
func cut(picture image.Image, part [4]float64, mirror bool) (image.Image, error) {
	bounds := picture.Bounds()
	width, height := float64(bounds.Dx()), float64(bounds.Dy())

	left, top := int(part[0]*width+0.5), int(part[1]*height+0.5)
	size := image.Pt(int(part[2]*width+0.5)-left, int(part[3]*height+0.5)-top)

	if size.X < 1 || size.Y < 1 {
		return nil, fmt.Errorf("--crop leaves nothing of a picture of %d by %d pixels", bounds.Dx(), bounds.Dy())
	}

	copied := image.NewRGBA(image.Rectangle{Max: size})

	for y := range size.Y {
		for x := range size.X {
			from := x
			if mirror {
				from = size.X - 1 - x
			}

			copied.Set(x, y, picture.At(bounds.Min.X+left+from, bounds.Min.Y+top+y))
		}
	}

	return copied, nil
}
