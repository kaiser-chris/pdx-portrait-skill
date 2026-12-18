package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/kaiser-chris/pdx-parser-go/character"
	"github.com/kaiser-chris/pdx-parser-go/folders"
	"github.com/kaiser-chris/pdx-parser-go/genes"
	"github.com/kaiser-chris/pdx-parser-go/script"

	"github.com/kaiser-chris/pdx-portrait-skill/internal/session"
	"github.com/kaiser-chris/pdx-portrait-skill/internal/work"
)

// defaultInto is the file of a mod's characters a character is written into
// where none is named.
const defaultInto = "pdx_portrait_characters.txt"

func runExport(args []string) int {
	flags := flag.NewFlagSet("export", flag.ExitOnError)
	dnaString := flags.Bool("dna-string", false, "print the DNA string, to paste into the game's portrait editor")
	persistent := flags.Bool("persistent", false, "print the DNA as the game writes it out, with sex and age")
	mod := flags.String("mod", "", "write the DNA into this mod's character folder")
	key := flags.String("key", "", "the key the DNA is written under")
	into := flags.String("into", defaultInto, "the file of the character folder to write into")
	replace := flags.String("replace", "", "the key of a DNA in the file to replace and rename; --key by default")
	path, ok := oneFile("export", parseInterspersed(flags, args))

	if !ok {
		return 2
	}

	if count(*dnaString, *persistent, *mod != "") != 1 {
		return fail("give one of --dna-string, --persistent and --mod")
	}

	if (*persistent || *mod != "") && !script.IsKey(*key) {
		return fail("give the key to write the DNA under with --key, letters, digits and underscores")
	}

	file, err := work.Read(path)
	if err != nil {
		return fail("%v", err)
	}

	s, err := session.Open()
	if err != nil {
		return fail("%v", err)
	}

	c, _, err := s.Character(file)
	if err != nil {
		return fail("%v", err)
	}

	switch {
	case *dnaString:
		text, problems := s.Data.Genes.WriteString(c.DNA())
		for _, problem := range problems {
			fmt.Fprintln(os.Stderr, "note: "+problem.String())
		}

		fmt.Println(text)

	case *persistent:
		fmt.Print(c.Persistent(*key, c.DNA()))

	default:
		return exportToMod(s, c, *mod, *key, *into, *replace)
	}

	return 0
}

// exportToMod writes a character's DNA into a file of a mod's character
// folder, laid over the DNA it replaces there.
func exportToMod(s *session.Session, c *character.Character, mod, key, into, replace string) int {
	if info, err := os.Stat(mod); err != nil || !info.IsDir() {
		return fail("the mod folder %s is not there", mod)
	}

	if replace == "" {
		replace = key
	}

	folder := character.CharacterFolder(s.Data.Game)
	dir := filepath.Join(mod, filepath.FromSlash(folder.Path))
	target := filepath.Join(dir, into)

	// The DNA it replaces is read as the game reads the mod, so that what of
	// it the character does not know is written back as it was.
	var original *genes.DNA

	characters, _ := genes.LoadDNA(folders.Open([]folders.Source{{Name: "mod", Path: mod}}))
	if found, ok := characters.Get(replace); ok && len(found.Origins) > 0 && filepath.Base(found.Origins[0].File) == into {
		original = found
	}

	dna := c.Saved(original, s.Data.Game)

	definition, problems := character.Definition(s.Data.Genes, key, dna)
	for _, problem := range problems {
		fmt.Fprintln(os.Stderr, "note: "+problem.String())
	}

	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fail("%v", err)
	}

	replaced, err := script.PutDefinitionFile(target, replace, key, definition)
	if err != nil {
		return fail("%s could not be written: %v", target, err)
	}

	action := "added to"
	if replaced {
		action = "replaced in"
	}

	fmt.Printf("%s %s %s\n", key, action, target)

	return 0
}
