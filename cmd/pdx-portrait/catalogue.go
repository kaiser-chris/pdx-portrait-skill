package main

import (
	"flag"
	"fmt"
	"slices"
	"strings"

	"github.com/kaiser-chris/pdx-parser-go/character"
	"github.com/kaiser-chris/pdx-parser-go/genes"

	"github.com/kaiser-chris/pdx-portrait-skill/internal/session"
)

func runGenes(args []string) int {
	flags := flag.NewFlagSet("genes", flag.ExitOnError)
	category := flags.String("category", "", "only the genes of this category, by its id or name")
	search := flags.String("search", "", "only the genes whose key or name holds this")
	gene := flags.String("gene", "", "one gene in full: its templates and what each is for")
	flags.Parse(args)

	s, err := session.Open()
	if err != nil {
		return fail("%v", err)
	}

	c := character.New(s.Data.Genes, genes.Male, nil)

	if *gene != "" {
		return showGene(c, *gene)
	}

	type entry struct{ key, name, kind, templates string }

	entries := map[int][]entry{}

	for _, colour := range c.Colours {
		entries[colour.Category] = append(entries[colour.Category], entry{colour.Gene.Key, colour.Name, "colour", "[x, y] in the " + colourOf(colour.Gene.Key) + " palette"})
	}

	for _, morph := range c.Morphs {
		var names []string
		for _, template := range morph.Gene.Templates {
			names = append(names, template.Name)
		}

		entries[morph.Category] = append(entries[morph.Category], entry{morph.Gene.Key, morph.Name, "morph", strings.Join(names, ", ")})
	}

	for _, accessory := range c.Accessories {
		if accessory.Hidden {
			continue
		}

		entries[accessory.Category] = append(entries[accessory.Category], entry{accessory.Gene.Key, accessory.Name, "accessory", fmt.Sprintf("%d templates; see --gene %s", len(accessory.Templates), accessory.Gene.Key)})
	}

	query := strings.ToLower(*search)

	for index, cat := range character.Categories() {
		if *category != "" && !strings.EqualFold(*category, cat.ID) && !strings.EqualFold(*category, cat.Name) {
			continue
		}

		var lines []string

		for _, e := range entries[index] {
			if query != "" && !strings.Contains(strings.ToLower(e.key+" "+e.name), query) {
				continue
			}

			lines = append(lines, fmt.Sprintf("  %s (%s) %s: %s", e.key, e.name, e.kind, e.templates))
		}

		if len(lines) > 0 {
			fmt.Printf("[%s] (%s)\n%s\n", cat.Name, cat.ID, strings.Join(lines, "\n"))
		}
	}

	fmt.Println("values run from 0 to 255; 127 is neutral, and a morph gene's template says which way it goes")

	return 0
}

// colourOf is what a colour gene colours, as the palettes are named.
func colourOf(key string) string {
	for _, what := range []string{"skin", "hair", "eye"} {
		if strings.Contains(key, what) {
			return what
		}
	}

	return key
}

// showGene shows one gene in full.
func showGene(c *character.Character, key string) int {
	for _, morph := range c.Morphs {
		if morph.Gene.Key != key {
			continue
		}

		fmt.Printf("%s (%s), morph gene; a value of 127 is neutral\n", key, morph.Name)

		for _, template := range morph.Gene.Templates {
			var sexes []string
			for _, sex := range genes.Sexes {
				m := template.For(sex)
				if len(m.Settings) > 0 || len(m.Decals) > 0 || len(m.TextureOverrides) > 0 || len(m.HSVShifts) > 0 {
					sexes = append(sexes, sex.String())
				}
			}

			var attributes []string
			for _, setting := range template.For(genes.Male).Settings {
				attributes = append(attributes, setting.Attribute)
			}

			slices.Sort(attributes)
			attributes = slices.Compact(attributes)

			fmt.Printf("  %s: for %s; sets %s\n", template.Name, orNone(sexes), orNone(attributes))
		}

		return 0
	}

	for _, accessory := range c.Accessories {
		if accessory.Gene.Key != key {
			continue
		}

		fmt.Printf("%s (%s), accessory gene; the value picks among the accessories of a template\n", key, accessory.Name)

		for _, template := range accessory.Templates {
			var counts []string
			for _, sex := range genes.Sexes {
				for_ := template.For(sex)
				if len(for_.Choices) > 0 {
					counts = append(counts, fmt.Sprintf("%s %d", sex, len(for_.Choices)))
				} else if for_.SameAs != "" {
					counts = append(counts, fmt.Sprintf("%s as %s", sex, for_.SameAs))
				}
			}

			fmt.Printf("  %s: %s\n", template.Name, orNone(counts))
		}

		return 0
	}

	for _, colour := range c.Colours {
		if colour.Gene.Key == key {
			fmt.Printf("%s (%s), colour gene: [x, y] from 0 to 255 in the %s palette; find one with: pdx-portrait colour --what %s --rgb <#rrggbb>\n", key, colour.Name, colourOf(key), colourOf(key))

			return 0
		}
	}

	return fail("the game has no gene %s that a character is made with", key)
}

func orNone(list []string) string {
	if len(list) == 0 {
		return "nothing"
	}

	return strings.Join(list, ", ")
}

func runEthnicities(args []string) int {
	flags := flag.NewFlagSet("ethnicities", flag.ExitOnError)
	all := flags.Bool("all", false, "also those the game only builds others on")
	search := flags.String("search", "", "only those whose key holds this")
	flags.Parse(args)

	s, err := session.Open()
	if err != nil {
		return fail("%v", err)
	}

	count := 0

	for key, ethnicity := range s.Data.Ethnicities.All() {
		if (!ethnicity.Visible && !*all) || !strings.Contains(key, strings.ToLower(*search)) {
			continue
		}

		line := key
		if ethnicity.Template != "" {
			line += " (builds on " + ethnicity.Template + ")"
		}

		fmt.Println(line)
		count++
	}

	fmt.Printf("%d ethnicities; start from one with: pdx-portrait new <file> --from ethnicity:<key>\n", count)

	return 0
}

func runLooks(args []string) int {
	flags := flag.NewFlagSet("looks", flag.ExitOnError)
	group := flags.String("group", "", "the modifiers of one group")
	all := flags.Bool("all", false, "also the groups the game only uses where something names them")
	flags.Parse(args)

	s, err := session.Open()
	if err != nil {
		return fail("%v", err)
	}

	for key, found := range s.Data.Modifiers.All() {
		if *group != "" && key != *group {
			continue
		}

		if *group == "" && found.Usage != character.UsageGame && !*all {
			continue
		}

		if *group == "" {
			fmt.Printf("%s: %d modifiers\n", key, len(found.Modifiers))

			continue
		}

		fmt.Printf("%s (usage %s):\n", key, orNone([]string{found.Usage}))

		for _, modifier := range found.Modifiers {
			fmt.Printf("  %s\n", modifier.Name)
		}
	}

	if *group == "" {
		fmt.Println("pick one with set: {\"looks\": {\"<group>\": \"<modifier>\"}}; --group <group> lists its modifiers")
	}

	return 0
}
