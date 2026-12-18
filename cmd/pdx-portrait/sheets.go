package main

import (
	"fmt"
	"image"
	"slices"
	"strconv"
	"strings"

	"github.com/kaiser-chris/pdx-parser-go/character"
	"github.com/kaiser-chris/pdx-parser-go/genes"

	"github.com/kaiser-chris/pdx-portrait-skill/internal/draw"
	"github.com/kaiser-chris/pdx-portrait-skill/internal/session"
	"github.com/kaiser-chris/pdx-portrait-skill/internal/work"
)

// A sheet shows what could be picked side by side, each picture labelled
// with what to write to pick it. Its pictures come in groups, each starting
// a row of its own: a morph gene is a group, so that its values run across,
// and all the styles of an accessory gene are one, which fills as many rows
// as it needs.

// cell is one picture of a sheet: a character, and what to call it.
type cell struct {
	label     string
	character *character.Character
}

// morphSteps are the values a morph gene is drawn at where none are given.
const morphSteps = "0,64,127,191,255"

// allOf picks every template of a gene, or every ethnicity.
const allOf = "all"

// cellSheet draws the groups of a sheet, each once per view, after the
// reference. A character is loaded once for all its views.
func cellSheet(drawer *draw.Drawer, groups [][]cell, views []string, size int32, columns int, reference image.Image) (image.Image, error) {
	var rows [][]image.Image

	room := 0

	for _, group := range groups {
		for _, cell := range group {
			room = max(room, len(draw.LabelLines(cell.label, int(size))))
		}
	}

	for _, group := range groups {
		drawn := make([][]image.Image, len(views))

		for _, cell := range group {
			if _, err := drawer.Load(cell.character); err != nil {
				return nil, fmt.Errorf("%s: %w", cell.label, err)
			}

			for index, view := range views {
				picture, err := drawer.Picture(view, size)
				if err != nil {
					return nil, err
				}

				drawn[index] = append(drawn[index], draw.Labelled(picture, cell.label, room))
			}
		}

		for _, pictures := range drawn {
			rows = slices.AppendSeq(rows, slices.Chunk(pictures, columns))
		}
	}

	if reference != nil && len(rows) > 0 {
		rows[0] = append([]image.Image{reference}, rows[0]...)
	}

	return draw.Grid(rows...), nil
}

// geneCells are the pictures of a sheet of genes, named by their keys and
// separated by commas, with the rest of the character as it is.
func geneCells(s *session.Session, c *character.Character, file *work.File, list, templates, values string) ([][]cell, error) {
	steps, err := stepsOf(values)
	if err != nil {
		return nil, err
	}

	var groups [][]cell

	for _, key := range split(list) {
		settings, err := settingsOf(c, key, split(templates), steps)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", key, err)
		}

		for _, group := range settings {
			var cells []cell

			for _, set := range group {
				changed, _, problems := s.Apply(file, &work.Changes{Genes: map[string]work.GeneChange{key: {Template: &set.template, Value: &set.value}}})
				if len(problems) > 0 {
					return nil, fmt.Errorf("%s", strings.Join(problems, "; "))
				}

				made, _, err := s.Character(changed)
				if err != nil {
					return nil, err
				}

				cells = append(cells, cell{label: key + "\n" + set.template + " " + strconv.Itoa(set.value), character: made})
			}

			groups = append(groups, cells)
		}
	}

	return groups, nil
}

// setting is what a gene is set to for a picture.
type setting struct {
	template string
	value    int
}

// settingsOf are the settings of a gene a sheet draws, in groups: each
// template of a morph gene at the steps, or the styles of an accessory gene.
func settingsOf(c *character.Character, key string, templates []string, steps []int) ([][]setting, error) {
	for _, morph := range c.Morphs {
		if morph.Gene.Key != key {
			continue
		}

		var names []string
		for _, template := range morph.Gene.Templates {
			names = append(names, template.Name)
		}

		picked, err := pickTemplates(names, morph.Gene.Templates[morph.Template].Name, templates)
		if err != nil {
			return nil, err
		}

		if steps == nil {
			steps, _ = stepsOf(morphSteps)
		}

		var groups [][]setting
		for _, name := range picked {
			groups = append(groups, atSteps(name, steps))
		}

		return groups, nil
	}

	for _, accessory := range c.Accessories {
		if accessory.Gene.Key != key {
			continue
		}

		var names []string
		for _, template := range accessory.Templates {
			names = append(names, template.Name)
		}

		picked, err := pickTemplates(names, accessory.Templates[accessory.Template].Name, templates)
		if err != nil {
			return nil, err
		}

		var group []setting

		if steps != nil {
			for _, name := range picked {
				group = append(group, atSteps(name, steps)...)
			}
		} else {
			group = stylesOf(accessory.Templates, picked, c.Sex)
		}

		if len(group) == 0 {
			return nil, fmt.Errorf("%s has nothing for a %s", strings.Join(picked, ", "), c.Sex)
		}

		return [][]setting{group}, nil
	}

	return nil, fmt.Errorf("the game has no morph or accessory gene of this key that a character is made with; see: pdx-portrait genes")
}

// pickTemplates are the templates of a gene asked for, of those it has: its
// own for none, and every one for all.
func pickTemplates(names []string, own string, wanted []string) ([]string, error) {
	if len(wanted) == 0 {
		return []string{own}, nil
	}

	if slices.Equal(wanted, []string{allOf}) {
		return names, nil
	}

	for _, name := range wanted {
		if !slices.Contains(names, name) {
			return nil, fmt.Errorf("no template %q; it has %s", name, strings.Join(names, ", "))
		}
	}

	return wanted, nil
}

// stylesOf are the settings that pick each accessory of some templates once,
// at the middle of the values that pick it. The templates of the games share
// many of their accessories, and one is drawn only for the first that has
// it. One so rare that no value falls on it cannot be picked, and is left
// out.
func stylesOf(templates []genes.AccessoryTemplate, names []string, sex genes.Sex) []setting {
	var styles []setting

	seen := map[string]bool{}

	for _, name := range names {
		index := slices.IndexFunc(templates, func(t genes.AccessoryTemplate) bool { return t.Name == name })
		accessories := templates[index].For(sex)

		for _, picked := range accessories.Picks(genes.Range{Min: 0, Max: 1}) {
			drawn := strings.Join(picked.Accessories(), " ")
			if seen[drawn] {
				continue
			}

			value := int((picked.Min + picked.Max) / 2 * character.MaxValue)

			got, ok := accessories.Pick(float64(value) / character.MaxValue)
			if !ok || got != picked.Choice {
				continue
			}

			seen[drawn] = true
			styles = append(styles, setting{template: name, value: value})
		}
	}

	return styles
}

func atSteps(template string, steps []int) []setting {
	var settings []setting
	for _, step := range steps {
		settings = append(settings, setting{template: template, value: step})
	}

	return settings
}

// stepsOf reads the values a gene is drawn at, nil for none.
func stepsOf(values string) ([]int, error) {
	var steps []int

	for _, value := range split(values) {
		step, err := strconv.Atoi(value)
		if err != nil || step < 0 || step > character.MaxValue {
			return nil, fmt.Errorf("--values: %q is not from 0 to %d", value, character.MaxValue)
		}

		steps = append(steps, step)
	}

	return steps, nil
}

// split reads a list separated by commas, nil for none.
func split(list string) []string {
	if strings.TrimSpace(list) == "" {
		return nil
	}

	items := strings.Split(list, ",")
	for index := range items {
		items[index] = strings.TrimSpace(items[index])
	}

	return items
}

// ethnicityCells are ethnicities as they are likeliest to look, at the sex
// and age of the working file, to pick one to start from: those named, or all
// the game lets a character have.
func ethnicityCells(s *session.Session, file *work.File, list string) ([][]cell, error) {
	sex, err := session.SexOf(file.Sex)
	if err != nil {
		return nil, err
	}

	keys := split(list)

	if list == allOf {
		keys = nil

		for key, ethnicity := range s.Data.Ethnicities.All() {
			if ethnicity.Visible {
				keys = append(keys, key)
			}
		}
	}

	var cells []cell

	for _, key := range keys {
		dna, _, err := startingDNA(s, "ethnicity:"+key)
		if err != nil {
			return nil, err
		}

		c := character.New(s.Data.Genes, sex, dna)
		c.Age = file.Age
		cells = append(cells, cell{label: key, character: c})
	}

	return [][]cell{cells}, nil
}
