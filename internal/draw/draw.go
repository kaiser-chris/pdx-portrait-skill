// Package draw draws a character's face into pictures, in a hidden window:
// from the front, three quarters and the side, and puts pictures side by side
// into one sheet, beside a reference picture, for whoever makes the character
// to compare.
//
// Only the head is ever drawn, never the body. The face is what the genes are
// judged by, and the games' bodies are naked under clothes that a character
// may lack, which is no picture to hand to a language model: its safeguards
// may stop the whole conversation over one. Leaving the body out, rather than
// pointing the camera past it, holds for every game, sex and set of clothes.
//
// raylib is single threaded: everything here runs on the goroutine that
// opened the drawer, which main locks to its thread.
package draw

import (
	"errors"
	"fmt"
	"image"
	"image/color"
	"math"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/kaiser-chris/pdx-parser-go/character"
	"github.com/kaiser-chris/pdx-parser-go/genes"
	"github.com/kaiser-chris/pdx-parser-go/report"

	"github.com/kaiser-chris/pdx-asset-go/portrait"
	"github.com/kaiser-chris/pdx-asset-go/render"
	"github.com/kaiser-chris/pdx-asset-go/studio"
)

// The views a character is drawn in.
const (
	ViewFace         = "face"
	ViewThreeQuarter = "three-quarter"
	ViewProfile      = "profile"
)

// Views are the views, in the order a sheet shows them.
var Views = []string{ViewFace, ViewThreeQuarter, ViewProfile}

// yaws are how far the camera is turned around the head for each view.
var yaws = map[string]float64{ViewFace: 0, ViewThreeQuarter: math.Pi / 4, ViewProfile: math.Pi / 2}

// Background is behind the character: a grey that neither skin nor hair
// is, so that the outline of both shows.
var Background = color.RGBA{R: 72, G: 72, B: 76, A: 255}

// Drawer draws portraits in a hidden window.
type Drawer struct {
	studio *studio.Studio
	data   *portrait.Data
	sex    genes.Sex
	parts  string
}

// Open opens the hidden window and the studio that draws in it.
func Open(data *portrait.Data) (*Drawer, error) {
	rl.SetTraceLogLevel(rl.LogNone)
	rl.SetConfigFlags(rl.FlagWindowHidden)
	rl.InitWindow(64, 64, "pdx-portrait")

	if !rl.IsWindowReady() {
		return nil, errors.New("no window could be opened to draw in; drawing needs a display")
	}

	s, err := studio.New()
	if err != nil {
		rl.CloseWindow()

		return nil, err
	}

	s.Blocking = true

	// The game's idle animations turn the head, move the eyes and pull faces,
	// and start at another moment every time. Playing none keeps the head
	// straight and the face at rest, so that pictures differ only by what was
	// changed.
	s.Animation.None = true

	return &Drawer{studio: s, data: data}, nil
}

// Close closes the window.
func (d *Drawer) Close() {
	d.studio.Unload()
	rl.CloseWindow()
}

// Load builds the portrait of a character and dresses, colours and morphs
// it, its face at rest. It is built again only where the sex has
// changed since; what it is dressed in, Update dresses anew.
func (d *Drawer) Load(c *character.Character) (report.Diagnostics, error) {
	if !d.studio.Loaded() || d.sex != c.Sex {
		figure, diagnostics, err := d.data.Build(c.Sex, d.data.Genes.ApplyModifiers(c.DNA(), c.Sex))
		if err != nil {
			return diagnostics, fmt.Errorf("the portrait could not be built: %w", err)
		}

		if err := d.studio.Load(d.data, c.Sex, figure); err != nil {
			return diagnostics, err
		}

		d.sex = c.Sex
		c.SetDrawable(d.studio.Attributes())
	}

	diagnostics, err := d.studio.Update(c)
	if err != nil {
		return diagnostics, err
	}

	d.studio.Animation.Restart(c.Sex)
	d.studio.Pose(0)

	return diagnostics, nil
}

// Problems are what could not be drawn as it should.
func (d *Drawer) Problems() []error {
	return d.studio.Problems()
}

// models are the models a picture shows: the head, which the hair, the beard
// and what is worn on the head are parts of, and the props held at it, such
// as glasses. The body, and what hangs elsewhere from it, is left out; see
// the package.
func (d *Drawer) models() []*render.Model {
	s := d.studio
	face := s.Face()
	drawn := []*render.Model{s.Head}

	for _, prop := range s.Props {
		if prop.Model.Hanging() && within(s.Bone(prop.Joint), face) {
			drawn = append(drawn, prop.Model)
		}
	}

	return drawn
}

// within reports whether a place lies in a box.
func within(place [3]float32, box [2][3]float32) bool {
	for axis := range 3 {
		if place[axis] < box[0][axis] || place[axis] > box[1][axis] {
			return false
		}
	}

	return true
}

// Picture draws the face of the character loaded in a view, into a square
// picture.
func (d *Drawer) Picture(view string, size int32) (*image.RGBA, error) {
	yaw, ok := yaws[view]
	if !ok {
		return nil, fmt.Errorf("no view %q; the views are %s", view, strings.Join(Views, ", "))
	}

	s := d.studio

	s.FrameFace()
	s.Viewer.Yaw = yaw
	s.Viewer.Resize(size, size)
	s.Viewer.Background = Background
	s.Viewer.Look.Lighting = s.Lighting()

	rl.BeginDrawing()
	defer rl.EndDrawing()

	s.Viewer.Draw(d.models()...)

	return s.Viewer.Image(), nil
}
