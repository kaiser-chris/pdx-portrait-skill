package main

import (
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/kaiser-chris/pdx-portrait-skill/internal/session"
	"github.com/kaiser-chris/pdx-portrait-skill/internal/work"
)

func runSet(args []string) int {
	flags := flag.NewFlagSet("set", flag.ExitOnError)
	input := flags.String("input", "", "a JSON file of changes, - for standard input")
	inline := flags.String("json", "", "the changes as JSON, in the place of --input")
	path, ok := oneFile("set", parseInterspersed(flags, args))

	if !ok {
		return 2
	}

	var data []byte
	var err error

	switch {
	case *inline != "":
		data = []byte(*inline)
	case *input == "-":
		data, err = io.ReadAll(os.Stdin)
	case *input != "":
		data, err = os.ReadFile(*input)
	default:
		return fail("give the changes with --json '<object>' or --input <file>")
	}

	if err != nil {
		return fail("%v", err)
	}

	changes, err := work.ReadChanges(data)
	if err != nil {
		return fail("%v", err)
	}

	file, err := work.Read(path)
	if err != nil {
		return fail("%v", err)
	}

	s, err := session.Open()
	if err != nil {
		return fail("%v", err)
	}

	changed, warnings, problems := s.Apply(file, changes)

	for _, warning := range warnings {
		fmt.Println("warning: " + warning)
	}

	if len(problems) > 0 {
		for _, problem := range problems {
			fmt.Println("error: " + problem)
		}

		fmt.Println("nothing was changed")

		return 1
	}

	if err := changed.Write(path); err != nil {
		return fail("%v", err)
	}

	fmt.Printf("%s: %d genes, %d looks and %d other changes made\n", path, len(changes.Genes), len(changes.Looks), count(changes.Sex != nil, changes.Age != nil, changes.Notes != nil))

	return 0
}

func count(flags ...bool) int {
	n := 0
	for _, flag := range flags {
		if flag {
			n++
		}
	}

	return n
}
