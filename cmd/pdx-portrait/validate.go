package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/kaiser-chris/pdx-parser-go/character"
	"github.com/kaiser-chris/pdx-parser-go/report"

	"github.com/kaiser-chris/pdx-portrait-skill/internal/draw"
	"github.com/kaiser-chris/pdx-portrait-skill/internal/session"
	"github.com/kaiser-chris/pdx-portrait-skill/internal/work"
)

func runValidate(args []string) int {
	flags := flag.NewFlagSet("validate", flag.ExitOnError)
	path, ok := oneFile("validate", parseInterspersed(flags, args))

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

	if file.Game != "" && file.Game != s.Data.Game.String() {
		fmt.Printf("warning: the character was made for %s, and the folders set are %s\n", file.Game, s.Data.Game)
	}

	errors, warnings := 0, 0

	for _, what := range unknown {
		fmt.Printf("error: %s is unknown to the game, and is left out\n", what)
		errors++
	}

	// What the morph genes do depends on the attributes of the models drawn,
	// which only building the portrait says.
	drawer, err := draw.Open(s.Data)
	if err != nil {
		return fail("%v", err)
	}

	defer drawer.Close()

	diagnostics, err := drawer.Load(c)
	if err != nil {
		fmt.Printf("error: %v\n", err)
		errors++
	}

	for _, diagnostic := range diagnostics.Filter(report.SeverityWarning) {
		fmt.Printf("warning: %s\n", diagnostic)
		warnings++
	}

	for _, problem := range drawer.Problems() {
		fmt.Printf("warning: %v\n", problem)
		warnings++
	}

	c.RefreshIdle()

	for _, morph := range c.Morphs {
		if morph.Idle == "" || (morph.Template == 0 && morph.Value == character.NeutralValue) {
			continue
		}

		fmt.Printf("warning: %s is set but changes nothing: %s\n", morph.Gene.Key, morph.Idle)
		warnings++
	}

	for _, accessory := range c.Accessories {
		// The first template at zero is what a character starts with, which
		// nobody picked.
		if accessory.Absent || (accessory.Template == 0 && accessory.Value == 0) {
			continue
		}

		template := accessory.Templates[accessory.Template]
		if picks := template.For(c.Sex); len(picks.Choices) == 0 && picks.SameAs == "" && !accessory.Hidden {
			fmt.Printf("warning: %s is %s, which has nothing for a %s\n", accessory.Gene.Key, template.Name, c.Sex)
			warnings++
		}
	}

	fmt.Printf("%d errors, %d warnings\n", errors, warnings)

	if errors > 0 {
		os.Exit(1)
	}

	return 0
}
