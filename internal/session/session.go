// Package session reads what portraits are made from out of the folders of
// the settings, and turns a working file into a character of the game and
// back, checking every change made to it against the game's files.
package session

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/kaiser-chris/pdx-parser-go/character"
	"github.com/kaiser-chris/pdx-parser-go/folders"
	"github.com/kaiser-chris/pdx-parser-go/genes"

	"github.com/kaiser-chris/pdx-asset-go/portrait"

	"github.com/kaiser-chris/pdx-portrait-skill/internal/config"
	"github.com/kaiser-chris/pdx-portrait-skill/internal/work"
)

// ErrNoGame is returned where the settings name no game folder.
var ErrNoGame = errors.New("no game folder is set; set it with: pdx-portrait settings --game <game folder>")

// Session is what portraits are made from, read from the folders of the
// settings.
type Session struct {
	Settings *config.Settings
	Data     *portrait.Data
}

// Open reads everything portraits are made from out of the folders of the
// settings.
func Open() (*Session, error) {
	settings, _, err := config.Load()
	if err != nil {
		return nil, err
	}

	if len(settings.Folders) == 0 {
		return nil, ErrNoGame
	}

	var sources []folders.Source
	for _, folder := range settings.Folders {
		sources = append(sources, folders.Source{Name: folder.Name, Path: folder.Path})
	}

	data := portrait.Read(folders.Open(sources))
	if data.Genes.MorphGenes.Len() == 0 {
		return nil, fmt.Errorf("no genes were found in %s; is it the game's folder?", settings.Folders[0].Path)
	}

	return &Session{Settings: settings, Data: data}, nil
}

// SexOf is the sex written under a key.
func SexOf(key string) (genes.Sex, error) {
	for _, sex := range genes.Sexes {
		if sex.String() == key {
			return sex, nil
		}
	}

	return genes.Male, fmt.Errorf("the sex %q is none of male, female, boy and girl", key)
}

// Character is the character of a working file, dressed in its looks, and
// what of the file the game does not know.
func (s *Session) Character(file *work.File) (*character.Character, []string, error) {
	sex, err := SexOf(file.Sex)
	if err != nil {
		return nil, nil, err
	}

	var unknown []string

	dna := &genes.DNA{Enabled: true}

	for _, key := range sortedKeys(file.Genes) {
		value := file.Genes[key]
		allele := genes.Allele{Template: value.Template, Value: value.Value}

		if value.Colour {
			allele = genes.Allele{Value: value.Place[0], Second: value.Place[1]}
		}

		if !s.known(key) {
			unknown = append(unknown, "gene "+key)
		}

		dna.Genes = append(dna.Genes, genes.GeneValue{Gene: key, Dominant: allele, Recessive: allele})
	}

	c := character.New(s.Data.Genes, sex, dna)
	c.Age = min(max(file.Age, 0), character.MaxAge)
	c.Looks = character.Looks{Groups: character.GroupsOf(s.Data.Modifiers), Dressed: true}

	for _, group := range sortedKeys(file.Looks) {
		if _, ok := c.Looks.Group(group); !ok {
			unknown = append(unknown, "portrait modifier group "+group)

			continue
		}

		c.Looks.Pick(group, file.Looks[group])
	}

	return c, unknown, nil
}

func (s *Session) known(key string) bool {
	all := s.Data.Genes

	return all.MorphGenes.Has(key) || all.AccessoryGenes.Has(key) || all.ColorGenes.Has(key)
}

// File is a character as a working file, keeping what of the file it was
// made from it does not change.
func (s *Session) File(c *character.Character, kept *work.File) *work.File {
	file := &work.File{Game: s.Data.Game.String(), Sex: c.Sex.String(), Age: c.Age, Genes: map[string]work.Value{}}

	if kept != nil {
		file.Origin, file.Notes, file.Looks = kept.Origin, kept.Notes, kept.Looks
	}

	for _, gene := range c.DNA().Genes {
		if s.Data.Genes.ColorGenes.Has(gene.Gene) {
			file.Genes[gene.Gene] = work.Value{Place: [2]int{gene.Dominant.Value, gene.Dominant.Second}, Colour: true}

			continue
		}

		file.Genes[gene.Gene] = work.Value{Template: gene.Dominant.Template, Value: gene.Dominant.Value}
	}

	return file
}

// Apply makes changes to a character's working file, all of them or, where
// any is wrong, none, and says what is wrong with each. Warnings are changes
// made that may not do what they are meant to.
func (s *Session) Apply(file *work.File, changes *work.Changes) (changed *work.File, warnings []string, problems []string) {
	c, _, err := s.Character(file)
	if err != nil {
		return nil, nil, []string{err.Error()}
	}

	if changes.Sex != nil {
		sex, err := SexOf(*changes.Sex)
		if err != nil {
			problems = append(problems, err.Error())
		}

		c.Sex = sex
	}

	if changes.Age != nil {
		if *changes.Age < 0 || *changes.Age > character.MaxAge {
			problems = append(problems, fmt.Sprintf("age %d is not from 0 to %d", *changes.Age, character.MaxAge))
		}

		c.Age = *changes.Age
	}

	for _, key := range sortedKeys(changes.Genes) {
		warned, problem := s.change(c, key, changes.Genes[key])
		warnings = append(warnings, warned...)

		if problem != "" {
			problems = append(problems, key+": "+problem)
		}
	}

	looks := map[string]string{}
	if file.Looks != nil {
		looks = maps.Clone(file.Looks)
	}

	for _, group := range sortedKeys(changes.Looks) {
		picked := changes.Looks[group]

		if picked == nil {
			delete(looks, group)

			continue
		}

		if problem := s.pick(group, *picked); problem != "" {
			problems = append(problems, "looks "+group+": "+problem)

			continue
		}

		looks[group] = *picked
	}

	if len(problems) > 0 {
		return nil, warnings, problems
	}

	changed = s.File(c, file)
	changed.Looks = looks

	if len(looks) == 0 {
		changed.Looks = nil
	}

	if changes.Notes != nil {
		changed.Notes = *changes.Notes
	}

	return changed, warnings, nil
}

// change makes a change of one gene.
func (s *Session) change(c *character.Character, key string, change work.GeneChange) (warnings []string, problem string) {
	inRange := func(value int) bool { return value >= 0 && value <= character.MaxValue }

	for index := range c.Colours {
		colour := &c.Colours[index]
		if colour.Gene.Key != key {
			continue
		}

		if change.Place == nil {
			return nil, "a colour is set as its place in the palette, [x, y]"
		}

		if !inRange(change.Place[0]) || !inRange(change.Place[1]) {
			return nil, fmt.Sprintf("[%d, %d] is not within [0..255, 0..255]", change.Place[0], change.Place[1])
		}

		colour.Value = *change.Place

		return nil, ""
	}

	if change.Place != nil {
		return nil, "[x, y] sets a colour, and this is no colour gene"
	}

	if change.Value != nil && !inRange(*change.Value) {
		return nil, fmt.Sprintf("value %d is not from 0 to 255", *change.Value)
	}

	for index := range c.Morphs {
		morph := &c.Morphs[index]
		if morph.Gene.Key != key {
			continue
		}

		if change.Template != nil {
			position := slices.IndexFunc(morph.Gene.Templates, func(t genes.MorphTemplate) bool { return t.Name == *change.Template })
			if position < 0 {
				return nil, fmt.Sprintf("no template %q; it has %s", *change.Template, morphTemplates(morph.Gene))
			}

			morph.Template = position
		}

		if change.Value != nil {
			morph.Value = *change.Value
		}

		return nil, ""
	}

	for index := range c.Accessories {
		accessory := &c.Accessories[index]
		if accessory.Gene.Key != key {
			continue
		}

		if change.Template != nil {
			position := slices.IndexFunc(accessory.Templates, func(t genes.AccessoryTemplate) bool { return t.Name == *change.Template })
			if position < 0 {
				return nil, fmt.Sprintf("no template %q; see: pdx-portrait genes --gene %s", *change.Template, key)
			}

			accessory.Template = position
		}

		if change.Value != nil {
			accessory.Value = *change.Value
		}

		accessory.Absent = false

		if accessory.Hidden {
			warnings = append(warnings, key+": the game sets this gene itself, so the change may not show; dress the character with looks instead")
		}

		if template := accessory.Templates[accessory.Template]; len(template.For(c.Sex).Choices) == 0 && template.For(c.Sex).SameAs == "" {
			warnings = append(warnings, fmt.Sprintf("%s: template %s has nothing for a %s", key, template.Name, c.Sex))
		}

		return warnings, ""
	}

	return nil, "the game has no such gene that a character is made with; see: pdx-portrait genes"
}

// pick checks a portrait modifier picked of a group.
func (s *Session) pick(group, modifier string) string {
	found, ok := s.Data.Modifiers.Get(group)
	if !ok {
		return "no such group; see: pdx-portrait looks"
	}

	if modifier == "" {
		return ""
	}

	for _, candidate := range found.Modifiers {
		if candidate.Name == modifier {
			return ""
		}
	}

	return fmt.Sprintf("no modifier %q; see: pdx-portrait looks --group %s", modifier, group)
}

func morphTemplates(gene *genes.MorphGene) string {
	var names []string
	for _, template := range gene.Templates {
		names = append(names, template.Name)
	}

	return strings.Join(names, ", ")
}

func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for key := range m {
		keys = append(keys, key)
	}

	slices.Sort(keys)

	return keys
}
