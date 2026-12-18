package main

import (
	"flag"
	"fmt"
	"slices"
	"strings"

	"github.com/kaiser-chris/pdx-parser-go/character"

	"github.com/kaiser-chris/pdx-portrait-skill/internal/session"
	"github.com/kaiser-chris/pdx-portrait-skill/internal/work"
)

func runShow(args []string) int {
	flags := flag.NewFlagSet("show", flag.ExitOnError)
	all := flags.Bool("all", false, "list every gene, also those left neutral")
	path, ok := oneFile("show", parseInterspersed(flags, args))

	if !ok {
		return 2
	}

	file, err := work.Read(path)
	if err != nil {
		return fail("%v", err)
	}

	s, err := session.Open()
	if err != nil {
		return fail("%v", err)
	}

	c, unknown, err := s.Character(file)
	if err != nil {
		return fail("%v", err)
	}

	fmt.Printf("%s, %d years, %s, from %s\n", c.Sex, c.Age, s.Data.Game, file.Origin)

	if file.Notes != "" {
		fmt.Printf("notes: %s\n", file.Notes)
	}

	showGenes(c, *all)

	if len(file.Looks) > 0 {
		var picks []string
		for group, modifier := range file.Looks {
			if modifier == "" {
				modifier = "(nothing)"
			}

			picks = append(picks, group+" = "+modifier)
		}

		slices.Sort(picks)
		fmt.Printf("looks: %s\n", strings.Join(picks, ", "))
	}

	for _, what := range unknown {
		fmt.Printf("unknown to the game: %s\n", what)
	}

	if !*all {
		fmt.Println("(morph genes at their first template and 127 are left out; --all lists them)")
	}

	return 0
}

// showGenes lists the genes of a character by the catalogue's categories:
// its colours and accessories always, its morphs where they are not neutral.
func showGenes(c *character.Character, all bool) {
	lines := map[int][]string{}

	for _, colour := range c.Colours {
		lines[colour.Category] = append(lines[colour.Category], fmt.Sprintf("  %s (%s): [%d, %d]", colour.Gene.Key, colour.Name, colour.Value[0], colour.Value[1]))
	}

	for _, accessory := range c.Accessories {
		if accessory.Hidden && !all {
			continue
		}

		template := accessory.Templates[accessory.Template].Name
		if accessory.Absent {
			template = "(none)"
		}

		lines[accessory.Category] = append(lines[accessory.Category], fmt.Sprintf("  %s (%s): %s %d", accessory.Gene.Key, accessory.Name, template, accessory.Value))
	}

	for _, morph := range c.Morphs {
		if !all && morph.Template == 0 && morph.Value == character.NeutralValue {
			continue
		}

		lines[morph.Category] = append(lines[morph.Category], fmt.Sprintf("  %s (%s): %s %d", morph.Gene.Key, morph.Name, morph.Gene.Templates[morph.Template].Name, morph.Value))
	}

	for index, category := range character.Categories() {
		if len(lines[index]) == 0 {
			continue
		}

		fmt.Printf("[%s]\n%s\n", category.Name, strings.Join(lines[index], "\n"))
	}
}
