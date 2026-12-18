package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/kaiser-chris/pdx-parser-go/game"

	"github.com/kaiser-chris/pdx-portrait-skill/internal/config"
)

func runSettings(args []string) int {
	flags := flag.NewFlagSet("settings", flag.ExitOnError)
	gameFolder := flags.String("game", "", "set the game folder")
	mod := flags.String("mod", "", "add a mod folder, read after the game and the mods before it")
	clearMods := flags.Bool("clear-mods", false, "remove the mod folders")
	flags.Parse(args)

	settings, source, err := config.Load()
	if err != nil {
		return fail("%v", err)
	}

	changed := *gameFolder != "" || *mod != "" || *clearMods

	if *gameFolder != "" {
		if _, err := os.Stat(*gameFolder); err != nil {
			return fail("the game folder %s is not there", *gameFolder)
		}

		settings.SetGame(*gameFolder)
	}

	if *clearMods {
		settings.ClearMods()
	}

	if *mod != "" {
		if len(settings.Folders) == 0 {
			return fail("set the game folder first, with --game")
		}

		if _, err := os.Stat(*mod); err != nil {
			return fail("the mod folder %s is not there", *mod)
		}

		settings.AddMod(*mod)
	}

	if changed {
		if err := settings.Save(); err != nil {
			return fail("the settings could not be saved: %v", err)
		}

		source = config.SourceOwn
	}

	if len(settings.Folders) == 0 {
		fmt.Println("no folders are set; set the game folder with: pdx-portrait settings --game <game folder>")

		return 0
	}

	fmt.Printf("settings: %s\n", source)

	for index, folder := range settings.Folders {
		kind := "mod"
		if index == 0 {
			kind = "game"
		}

		fmt.Printf("  %s: %s", kind, folder.Path)

		if index == 0 {
			fmt.Printf(" (%s)", game.Detect(folder.Path))
		}

		fmt.Println()
	}

	if os.Getenv(config.GameEnv) != "" {
		fmt.Printf("%s names the game for this run, without the mods of the settings\n", config.GameEnv)
	}

	return 0
}
