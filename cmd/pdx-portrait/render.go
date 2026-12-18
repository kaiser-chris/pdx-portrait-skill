package main

import (
	"flag"
	"fmt"
	"image"
	"image/png"
	"os"
	"slices"
	"strings"

	"github.com/kaiser-chris/pdx-parser-go/character"

	"github.com/kaiser-chris/pdx-portrait-skill/internal/draw"
	"github.com/kaiser-chris/pdx-portrait-skill/internal/session"
	"github.com/kaiser-chris/pdx-portrait-skill/internal/work"
)

// The size of each picture where none is given: large for the character, to
// compare with a reference, and smaller in a sheet of many.
const (
	viewSize  = 512
	sheetSize = 256
)

func runRender(args []string) int {
	flags := flag.NewFlagSet("render", flag.ExitOnError)
	views := flags.String("views", "", "the views, in order: "+strings.Join(draw.Views, ", ")+"; all of them by default, and the face for a sheet")
	size := flags.Int("size", 0, fmt.Sprintf("the size of each picture, in pixels; %d by default, and %d in a sheet", viewSize, sheetSize))
	reference := flags.String("reference", "", "a picture to put first, to compare with")
	crop := flags.String("crop", "", "the part of --reference to show, as left,top,right,bottom in shares of it from 0 to 1, such as 0.2,0,0.8,0.5")
	mirror := flags.Bool("mirror", false, "mirror --reference, for a face that looks to the left; the views look to the right")
	out := flags.String("out", "", "the PNG to write; the working file's name with .png by default")
	gene := flags.String("gene", "", "draw a sheet of these genes, separated by commas")
	values := flags.String("values", "", "the values of --gene to draw; by default "+morphSteps+" for a morph gene, and every style once for an accessory gene")
	template := flags.String("template", "", "the templates of --gene to draw, separated by commas, or all; the character's own by default")
	columns := flags.Int("columns", 6, "how many pictures a row of a sheet of styles or ethnicities holds")
	ethnicities := flags.String("ethnicities", "", "draw a sheet of these ethnicities, or of all, at the file's sex and age")
	path, ok := oneFile("render", parseInterspersed(flags, args))

	if !ok {
		return 2
	}

	isSheet := *gene != "" || *ethnicities != ""

	if *size == 0 {
		*size = viewSize
		if isSheet {
			*size = sheetSize
		}
	}

	if *views == "" {
		*views = strings.Join(draw.Views, ",")
		if isSheet {
			*views = draw.ViewFace
		}
	}

	switch {
	case *size < 64 || *size > 2048:
		return fail("--size %d is not from 64 to 2048", *size)
	case *columns < 1:
		return fail("--columns %d is not at least 1", *columns)
	case *gene != "" && *ethnicities != "":
		return fail("give one of --gene and --ethnicities")
	case *gene == "" && (*values != "" || *template != ""):
		return fail("--values and --template are of a sheet; name its genes with --gene")
	case *reference == "" && (*crop != "" || *mirror):
		return fail("--crop and --mirror change the --reference, and none is given")
	}

	file, err := work.Read(path)
	if err != nil {
		return fail("%v", err)
	}

	shown, err := viewsOf(*views)
	if err != nil {
		return fail("%v", err)
	}

	var compared image.Image
	if *reference != "" {
		if compared, err = readReference(*reference, *crop, *mirror); err != nil {
			return fail("%v", err)
		}
	}

	s, err := session.Open()
	if err != nil {
		return fail("%v", err)
	}

	c, _, err := s.Character(file)
	if err != nil {
		return fail("%v", err)
	}

	// What a sheet shows is worked out before the window opens, so that a
	// mistyped gene is told at once.
	var groups [][]cell

	switch {
	case *ethnicities != "":
		groups, err = ethnicityCells(s, file, *ethnicities)
	case *gene != "":
		groups, err = geneCells(s, c, file, *gene, *template, *values)
	}

	if err != nil {
		return fail("%v", err)
	}

	drawer, err := draw.Open(s.Data)
	if err != nil {
		return fail("%v", err)
	}

	defer drawer.Close()

	var sheet image.Image

	if isSheet {
		sheet, err = cellSheet(drawer, groups, shown, int32(*size), *columns, compared)
	} else {
		sheet, err = viewSheet(drawer, c, shown, int32(*size), compared)
	}

	if err != nil {
		return fail("%v", err)
	}

	for _, problem := range drawer.Problems() {
		fmt.Fprintln(os.Stderr, "note: "+problem.Error())
	}

	if *out == "" {
		*out = strings.TrimSuffix(path, ".json")

		switch {
		case *ethnicities != "":
			*out += ".ethnicities"
		case *gene != "" && !strings.Contains(*gene, ","):
			*out += "." + *gene
		case *gene != "":
			*out += ".genes"
		}

		*out += ".png"
	}

	if err := writePNG(*out, sheet); err != nil {
		return fail("%v", err)
	}

	fmt.Println(*out)

	return 0
}

// viewsOf reads the views asked for, before anything slow is done for them.
func viewsOf(list string) ([]string, error) {
	var views []string

	for _, view := range strings.Split(list, ",") {
		view = strings.TrimSpace(view)
		if !slices.Contains(draw.Views, view) {
			return nil, fmt.Errorf("no view %q; the views are %s", view, strings.Join(draw.Views, ", "))
		}

		views = append(views, view)
	}

	return views, nil
}

// viewSheet draws a character in views side by side, after the reference.
func viewSheet(drawer *draw.Drawer, c *character.Character, views []string, size int32, reference image.Image) (image.Image, error) {
	if _, err := drawer.Load(c); err != nil {
		return nil, err
	}

	var pictures []image.Image
	if reference != nil {
		pictures = append(pictures, reference)
	}

	for _, view := range views {
		picture, err := drawer.Picture(view, size)
		if err != nil {
			return nil, err
		}

		pictures = append(pictures, picture)
	}

	return draw.Sheet(pictures...), nil
}

func writePNG(path string, picture image.Image) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}

	if err := png.Encode(f, picture); err != nil {
		f.Close()

		return err
	}

	return f.Close()
}
