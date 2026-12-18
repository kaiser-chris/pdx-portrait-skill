// Package work reads and writes a character's working file, the JSON file a
// character is made in, and the changes made to it.
//
// The working file holds every gene of the character as the catalogue names
// it, so that what the character is can be read and compared without the
// game: a morph or accessory gene as its template and value, a colour gene as
// its place in the palette. It is changed only by the tool, which checks
// every change against the game's files first.
package work

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"

	"github.com/kaiser-chris/pdx-parser-go/script"
)

// Format is the version of the working file this tool writes.
const Format = 1

// File is a character's working file.
type File struct {
	Format int `json:"format"`

	// Game is the game the character was made for, as the folders were told
	// apart, and Origin what it was made from: scratch, an ethnicity, a
	// character of the game or a DNA string.
	Game   string `json:"game,omitempty"`
	Origin string `json:"origin,omitempty"`

	// Notes are what the character is meant to be, in the words of whoever
	// makes it, kept with it for the next session.
	Notes string `json:"notes,omitempty"`

	Sex string `json:"sex"`
	Age int    `json:"age"`

	// Genes are the genes, by their keys.
	Genes map[string]Value `json:"genes"`

	// Looks are the portrait modifier picked of each group, by the group's
	// key; an empty one picks nothing of the group.
	Looks map[string]string `json:"looks,omitempty"`
}

// Value is what a gene is set to: the template and the value, from 0 to 255,
// of a morph or an accessory gene, written ["template", 127], or the place in
// the palette of a colour gene, across and down from 0 to 255, written
// [x, y].
type Value struct {
	Template string
	Value    int
	Place    [2]int
	Colour   bool
}

func (v Value) MarshalJSON() ([]byte, error) {
	if v.Colour {
		return json.Marshal(v.Place)
	}

	return json.Marshal([]any{v.Template, v.Value})
}

func (v *Value) UnmarshalJSON(data []byte) error {
	var pair []json.RawMessage
	if err := json.Unmarshal(data, &pair); err != nil || len(pair) != 2 {
		return fmt.Errorf("a gene is written [\"template\", value] or [x, y], not %s", data)
	}

	if err := json.Unmarshal(pair[0], &v.Template); err == nil {
		return json.Unmarshal(pair[1], &v.Value)
	}

	v.Colour = true

	return json.Unmarshal(data, &v.Place)
}

// Read reads a working file.
func Read(path string) (*File, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	file := &File{}
	if err := json.Unmarshal(data, file); err != nil {
		return nil, fmt.Errorf("%s is not a working file: %w", path, err)
	}

	if file.Format > Format {
		return nil, fmt.Errorf("%s is written by a newer version of the tool, format %d", path, file.Format)
	}

	return file, nil
}

// Write writes a working file, never half.
func (f *File) Write(path string) error {
	f.Format = Format

	data, err := json.MarshalIndent(f, "", "  ")
	if err != nil {
		return err
	}

	return script.WriteFile(path, append(data, '\n'))
}

// Changes are changes to a character, as the set command takes them. Any of
// them may be left out.
type Changes struct {
	Sex   *string `json:"sex"`
	Age   *int    `json:"age"`
	Notes *string `json:"notes"`

	// Genes are changes of genes, by their keys; see GeneChange.
	Genes map[string]GeneChange `json:"genes"`

	// Looks pick a portrait modifier of a group, by the group's key; an
	// empty name picks nothing of it, and null has it drawn as the game
	// draws it on its own again.
	Looks map[string]*string `json:"looks"`
}

// GeneChange is a change of one gene: 180 changes the value and keeps the
// template, "template" the template and keeps the value, ["template", 180]
// or {"template": "template", "value": 180} both, and [x, y] the place of a
// colour gene in its palette.
type GeneChange struct {
	Template *string
	Value    *int
	Place    *[2]int
}

func (g *GeneChange) UnmarshalJSON(data []byte) error {
	var value int
	if err := json.Unmarshal(data, &value); err == nil {
		g.Value = &value

		return nil
	}

	var template string
	if err := json.Unmarshal(data, &template); err == nil {
		g.Template = &template

		return nil
	}

	var place [2]int
	if err := json.Unmarshal(data, &place); err == nil {
		g.Place = &place

		return nil
	}

	var pair Value
	if err := pair.UnmarshalJSON(data); err == nil && !pair.Colour {
		g.Template, g.Value = &pair.Template, &pair.Value

		return nil
	}

	var object struct {
		Template *string `json:"template"`
		Value    *int    `json:"value"`
	}

	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&object); err == nil && (object.Template != nil || object.Value != nil) {
		g.Template, g.Value = object.Template, object.Value

		return nil
	}

	return fmt.Errorf("a gene change is a value, a \"template\", [\"template\", value], {\"template\": …, \"value\": …} or a colour's [x, y], not %s", data)
}

// ReadChanges reads changes, refusing a field it does not know, which would
// otherwise be a change silently not made.
func ReadChanges(data []byte) (*Changes, error) {
	changes := &Changes{}

	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(changes); err != nil {
		return nil, fmt.Errorf("the changes are not understood: %w", err)
	}

	if changes.Sex == nil && changes.Age == nil && changes.Notes == nil && len(changes.Genes) == 0 && len(changes.Looks) == 0 {
		return nil, errors.New("the changes change nothing")
	}

	return changes, nil
}
