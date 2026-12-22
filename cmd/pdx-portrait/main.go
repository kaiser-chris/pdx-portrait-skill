// Command pdx-portrait helps a language model make the portrait of a
// character of a Paradox game, from a description or reference pictures: it
// says what genes the game has, keeps the character in a working file it
// changes only with checked changes, draws the character to compare with
// what it is meant to look like, and writes it into a mod.
package main

import (
	"flag"
	"fmt"
	"os"
	"runtime"
	"sort"
)

// raylib must run on the thread that opened its window, so the main
// goroutine keeps to one.
func init() {
	runtime.LockOSThread()
}

type command struct {
	summary string
	run     func(args []string) int
}

var commands = map[string]command{
	"settings":    {"show or set the game and mod folders of this computer", runSettings},
	"new":         {"start a working file from scratch, an ethnicity, a character of the game or a DNA string", runNew},
	"show":        {"show the character of a working file", runShow},
	"genes":       {"list the genes a character is made with, by category, with their templates", runGenes},
	"ethnicities": {"list the ethnicities a character can start from", runEthnicities},
	"looks":       {"list the groups of portrait modifiers and their modifiers, such as clothes", runLooks},
	"set":         {"change a working file with a JSON object of checked changes", runSet},
	"colour":      {"find the place in a palette nearest to a colour", runColour},
	"render":      {"draw the face, beside a reference picture, or a sheet of a gene's values", runRender},
	"validate":    {"check a working file for genes that do nothing or that the game does not know", runValidate},
	"export":      {"write the character into a mod, or as a DNA string or persistent DNA", runExport},
	"open":        {"open a character in the PDX Portrait Creator, to refine it by hand", runOpen},
}

// version is set by release builds with -ldflags "-X main.version=1.2.3".
var version = "dev"

func main() {
	if len(os.Args) < 2 || os.Args[1] == "help" || os.Args[1] == "-h" || os.Args[1] == "--help" {
		usage()
		os.Exit(0)
	}

	if os.Args[1] == "version" || os.Args[1] == "--version" {
		fmt.Println("pdx-portrait " + version)
		os.Exit(0)
	}

	cmd, ok := commands[os.Args[1]]
	if !ok {
		fmt.Fprintf(os.Stderr, "unknown command %q\n\n", os.Args[1])
		usage()
		os.Exit(2)
	}

	os.Exit(cmd.run(os.Args[2:]))
}

func usage() {
	fmt.Println("pdx-portrait " + version + ": make the portrait of a character of a Paradox game")
	fmt.Println()
	fmt.Println("usage: pdx-portrait <command> [flags]   (pdx-portrait <command> -h for flags)")
	fmt.Println()

	names := make([]string, 0, len(commands))
	for name := range commands {
		names = append(names, name)
	}
	sort.Strings(names)

	for _, name := range names {
		fmt.Printf("  %-12s %s\n", name, commands[name].summary)
	}
}

func fail(format string, args ...any) int {
	fmt.Fprintf(os.Stderr, "error: "+format+"\n", args...)

	return 2
}

// parseInterspersed parses flags that come before, between or after
// positional arguments, and returns the positional ones.
func parseInterspersed(flags *flag.FlagSet, args []string) []string {
	var positional []string

	for {
		flags.Parse(args)

		rest := flags.Args()
		if len(rest) == 0 {
			return positional
		}

		positional = append(positional, rest[0])
		args = rest[1:]
	}
}

// oneFile is the working file a command is given, the only positional
// argument it takes.
func oneFile(name string, positional []string) (string, bool) {
	if len(positional) != 1 {
		fmt.Fprintf(os.Stderr, "error: %s takes one working file, as in: pdx-portrait %s character.json\n", name, name)

		return "", false
	}

	return positional[0], true
}
