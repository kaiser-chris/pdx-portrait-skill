package main

import (
	"image"
	"image/color"
	"slices"
	"testing"

	"github.com/kaiser-chris/pdx-parser-go/character"
	"github.com/kaiser-chris/pdx-parser-go/genes"
)

// Every accessory is drawn once, at a value that picks it, also where two
// templates share one and the weights differ.
func TestStylesOf(t *testing.T) {
	templates := make([]genes.AccessoryTemplate, 2)
	templates[0].Name, templates[1].Name = "first", "second"
	templates[0].Sexes[genes.Male].Choices = []genes.Choice{{Weight: 1, Accessory: "a"}, {Weight: 9, Accessory: "b"}, {Weight: 0, Accessory: "never"}}
	templates[1].Sexes[genes.Male].Choices = []genes.Choice{{Weight: 1, Accessory: "b"}, {Weight: 1, Accessory: "c"}, {Weight: 1, Accessory: "c", With: "d"}}

	styles := stylesOf(templates, []string{"first", "second"}, genes.Male)

	var drawn []string

	for _, style := range styles {
		index := slices.IndexFunc(templates, func(t genes.AccessoryTemplate) bool { return t.Name == style.template })
		choice, _ := templates[index].For(genes.Male).Pick(float64(style.value) / character.MaxValue)
		drawn = append(drawn, choice.Accessory+choice.With)
	}

	if !slices.Equal(drawn, []string{"a", "b", "c", "cd"}) {
		t.Errorf("drew %v at %v", drawn, styles)
	}

	if got := stylesOf(templates, []string{"first"}, genes.Female); len(got) != 0 {
		t.Errorf("a sex with nothing to pick from gets %v", got)
	}
}

func TestPickTemplates(t *testing.T) {
	names := []string{"a", "b", "c"}

	for _, test := range []struct{ wanted, picked []string }{{nil, []string{"b"}}, {[]string{"all"}, names}, {[]string{"c", "a"}, []string{"c", "a"}}} {
		if picked, err := pickTemplates(names, "b", test.wanted); err != nil || !slices.Equal(picked, test.picked) {
			t.Errorf("%v picks %v, %v", test.wanted, picked, err)
		}
	}

	if _, err := pickTemplates(names, "b", []string{"a", "d"}); err == nil {
		t.Error("a template the gene lacks is picked")
	}
}

// A reference is cut to the shares asked for and mirrored after, whatever
// corner its own bounds start at.
func TestCut(t *testing.T) {
	picture := image.NewGray(image.Rect(10, 20, 20, 30))
	for y := range 10 {
		for x := range 10 {
			picture.SetGray(10+x, 20+y, color.Gray{Y: uint8(10*y + x)})
		}
	}

	part, err := cropOf("0.2, 0.5, 0.6, 1")
	if err != nil {
		t.Fatal(err)
	}

	for mirror, want := range map[bool][2]uint32{false: {52, 55}, true: {55, 52}} {
		got, err := cut(picture, part, mirror)
		if err != nil {
			t.Fatal(err)
		}

		if got.Bounds().Size() != image.Pt(4, 5) {
			t.Fatalf("cut to %v", got.Bounds())
		}

		first, _, _, _ := got.At(0, 0).RGBA()
		last, _, _, _ := got.At(3, 0).RGBA()

		if first>>8 != want[0] || last>>8 != want[1] {
			t.Errorf("mirrored %v: the first row runs from %d to %d, want %v", mirror, first>>8, last>>8, want)
		}
	}

	for _, bad := range []string{"1,2", "0,0,100,100", "0.5,0,0.5,1", "a,0,1,1", "NaN,0,1,1"} {
		if _, err := cropOf(bad); err == nil {
			t.Errorf("--crop %q is read", bad)
		}
	}
}
