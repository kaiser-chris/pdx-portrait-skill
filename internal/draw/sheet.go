package draw

import (
	"image"
	"image/color"
	stddraw "image/draw"

	xdraw "golang.org/x/image/draw"
)

// gap is the space between the pictures of a sheet.
const gap = 8

// Sheet puts pictures side by side in a row, each scaled to the height of
// the tallest, over the background.
func Sheet(pictures ...image.Image) *image.RGBA {
	height := 0
	for _, picture := range pictures {
		height = max(height, picture.Bounds().Dy())
	}

	width := gap
	scaled := make([]image.Rectangle, len(pictures))

	for index, picture := range pictures {
		bounds := picture.Bounds()
		w := bounds.Dx() * height / max(bounds.Dy(), 1)
		scaled[index] = image.Rect(width, gap, width+w, gap+height)
		width += w + gap
	}

	sheet := image.NewRGBA(image.Rect(0, 0, width, height+2*gap))
	stddraw.Draw(sheet, sheet.Bounds(), &image.Uniform{C: color.RGBA{R: 32, G: 32, B: 34, A: 255}}, image.Point{}, stddraw.Src)

	for index, picture := range pictures {
		xdraw.CatmullRom.Scale(sheet, scaled[index], picture, picture.Bounds(), xdraw.Over, nil)
	}

	return sheet
}

// Grid puts rows of pictures under each other, as Sheet puts each row.
func Grid(rows ...[]image.Image) *image.RGBA {
	sheets := make([]*image.RGBA, len(rows))
	width, height := 0, 0

	for index, row := range rows {
		sheets[index] = Sheet(row...)
		width = max(width, sheets[index].Bounds().Dx())
		height += sheets[index].Bounds().Dy()
	}

	grid := image.NewRGBA(image.Rect(0, 0, width, height))
	stddraw.Draw(grid, grid.Bounds(), &image.Uniform{C: color.RGBA{R: 32, G: 32, B: 34, A: 255}}, image.Point{}, stddraw.Src)

	top := 0
	for _, sheet := range sheets {
		stddraw.Draw(grid, sheet.Bounds().Add(image.Pt(0, top)), sheet, image.Point{}, stddraw.Src)
		top += sheet.Bounds().Dy()
	}

	return grid
}
