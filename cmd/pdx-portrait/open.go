package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/kaiser-chris/pdx-portrait-skill/internal/config"
	"github.com/kaiser-chris/pdx-portrait-skill/internal/work"
)

// runOpen opens a character in the portrait creator, for the user to refine
// by hand. The creator reads the working file itself, so nothing of the game
// is read here.
func runOpen(args []string) int {
	flags := flag.NewFlagSet("open", flag.ExitOnError)
	printed := flags.Bool("print", false, "print the command that opens it instead of running it, to offer to the user")
	path, ok := oneFile("open", parseInterspersed(flags, args))

	if !ok {
		return 2
	}

	// The creator would say what is wrong with the file too, but to the user
	// rather than to whoever made it.
	if _, err := work.Read(path); err != nil {
		return fail("%v", err)
	}

	creator, err := config.Creator()
	if errors.Is(err, config.ErrNoCreator) {
		fmt.Fprintln(os.Stderr, err)

		return 1
	}

	if err != nil {
		return fail("%v", err)
	}

	// The creator runs in a folder of its own.
	file, err := filepath.Abs(path)
	if err != nil {
		return fail("%v", err)
	}

	if *printed {
		fmt.Println(commandLine(runtime.GOOS, creator, file))

		return 0
	}

	if err := startDetached(creator, file); err != nil {
		return fail("the portrait creator could not be started: %v", err)
	}

	fmt.Printf("opening %s in %s\n", file, creator)

	return 0
}

// startDetached starts a program that goes on when this one, and the
// terminal or the agent that ran it, is done. It runs in its own folder, so
// that it does not keep the one this tool is run in from being removed.
func startDetached(program string, args ...string) error {
	command := exec.Command(program, args...)
	command.Dir = filepath.Dir(program)
	detach(command)

	if err := command.Start(); err != nil {
		return err
	}

	return command.Process.Release()
}

// commandLine is a program and a file as they are typed in the shell of a
// system: PowerShell on Windows, where a quoted program is run with &.
func commandLine(system, program, file string) string {
	if system == "windows" {
		quote := func(text string) string { return "'" + strings.ReplaceAll(text, "'", "''") + "'" }

		return "& " + quote(program) + " " + quote(file)
	}

	quote := func(text string) string { return "'" + strings.ReplaceAll(text, "'", `'\''`) + "'" }

	return quote(program) + " " + quote(file)
}
