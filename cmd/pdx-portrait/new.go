package main

import (
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/kaiser-chris/pdx-parser-go/character"
	"github.com/kaiser-chris/pdx-parser-go/genes"

	"github.com/kaiser-chris/pdx-portrait-skill/internal/session"
	"github.com/kaiser-chris/pdx-portrait-skill/internal/work"
)

func runNew(args []string) int {
	flags := flag.NewFlagSet("new", flag.ExitOnError)
	from := flags.String("from", "scratch", "scratch, ethnicity:<key>, character:<key> or dna:<DNA string>")
	sex := flags.String("sex", "", "male, female, boy or girl; a character of the game keeps its own, otherwise male")
	age := flags.Int("age", -1, "age in years; a character of the game keeps its own, otherwise 25")
	notes := flags.String("notes", "", "what the character is meant to be, kept in the file")
	force := flags.Bool("force", false, "replace a working file that is there already")
	path, ok := oneFile("new", parseInterspersed(flags, args))

	if !ok {
		return 2
	}

	if _, err := os.Stat(path); err == nil && !*force {
		return fail("%s is there already; pass --force to start it anew", path)
	}

	s, err := session.Open()
	if err != nil {
		return fail("%v", err)
	}

	dna, origin, err := startingDNA(s, *from)
	if err != nil {
		return fail("%v", err)
	}

	picked := genes.Male
	if given, err := session.SexOf(dna.Sex); dna.Sex != "" && err == nil {
		picked = given
	}

	if *sex != "" {
		if picked, err = session.SexOf(*sex); err != nil {
			return fail("%v", err)
		}
	}

	c := character.New(s.Data.Genes, picked, dna)

	if given, ok := dna.Age.Get(); ok {
		c.Age = character.AgeOf(given)
	}

	if *age >= 0 {
		c.Age = min(*age, character.MaxAge)
	}

	file := s.File(c, &work.File{Origin: origin, Notes: *notes})
	dressed := dress(s, file)

	if err := file.Write(path); err != nil {
		return fail("%v", err)
	}

	fmt.Printf("%s: a %s of %d, from %s, in %s; %s\n", path, c.Sex, c.Age, origin, s.Data.Game, dressed)

	return 0
}

// startingDNA is the DNA a character starts from, and what to call where it
// came from.
func startingDNA(s *session.Session, from string) (*genes.DNA, string, error) {
	kind, key, _ := strings.Cut(from, ":")

	switch kind {
	case "scratch":
		dna, _, _ := s.Data.Scratch()

		return dna, "scratch", nil

	case "ethnicity":
		ethnicity, err := genes.Flatten(s.Data.Ethnicities, key)
		if err != nil {
			return nil, "", fmt.Errorf("ethnicity %s: %v; see: pdx-portrait ethnicities", key, err)
		}

		return s.Data.Genes.Preview(ethnicity, genes.PreviewLikeliest), from, nil

	case "character":
		dna, ok := s.Data.Characters.Get(key)
		if !ok {
			return nil, "", fmt.Errorf("the game has no character DNA %s", key)
		}

		return dna, from, nil

	case "dna":
		dna, diagnostics := s.Data.Genes.ReadString(key)
		for _, problem := range diagnostics {
			fmt.Fprintln(os.Stderr, "note: "+problem.String())
		}

		return dna, "DNA string", nil
	}

	return nil, "", fmt.Errorf("--from %q is none of scratch, ethnicity:<key>, character:<key> and dna:<DNA string>", from)
}

// clothesGroup is the group of portrait modifiers every game dresses its
// characters in.
const clothesGroup = "clothes"

// dress picks for a new character the clothes the game falls back to where
// it picks none, as the game would dress it; a game that names none leaves it
// to be picked. The pictures show only the head either way.
func dress(s *session.Session, file *work.File) string {
	group, ok := s.Data.Modifiers.Get(clothesGroup)
	if !ok || group.Fallback == "" {
		return "no clothes are picked; pick some with: pdx-portrait looks --group " + clothesGroup
	}

	file.Looks = map[string]string{clothesGroup: group.Fallback}

	return "dressed in " + group.Fallback
}
