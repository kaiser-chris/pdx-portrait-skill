// Package config keeps the settings of this computer: the game folder and
// the mod folders portraits are read from. They are the user's, never part of
// a character's working file, which may be shared with others.
//
// Someone who uses the portrait creator has set the folders there already,
// so where this tool has no settings of its own it reads the creator's.
package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/kaiser-chris/pdx-parser-go/script"
)

// The folders inside the user's configuration directory, %AppData% on
// Windows and ~/.config on Linux, that this tool and the portrait creator
// keep their settings in, and the file they keep them in.
const (
	folderName        = "pdx-portrait"
	creatorFolderName = "pdx-portrait-creator"
	settingsFileName  = "settings.json"
)

// GameEnv is the environment variable that names a game folder to read, alone,
// in the place of the folders of the settings, for one run.
const GameEnv = "PDX_PORTRAIT_GAME"

// Folder is a game or mod folder, written as the portrait creator writes it.
type Folder struct {
	Name string
	Path string
}

// Settings are the folders portraits are read from, in order: the game
// first, then the mods, each overriding the ones before it as the game reads
// them.
type Settings struct {
	Folders []Folder
}

// Source says where settings were read from.
type Source string

const (
	SourceOwn     Source = "own"
	SourceCreator Source = "portrait creator"
	SourceNone    Source = "none"
)

// ErrNoCreator is returned where the portrait creator has never been started,
// or not since it began to say where it is, or is no longer there.
var ErrNoCreator = errors.New("the PDX Portrait Creator was not found; start it once, in a version that opens characters, and it is found from then on: https://github.com/kaiser-chris/pdx-portrait-creator/releases")

// Creator is the path of the portrait creator last started, which it keeps in
// its own settings, whether or not this tool has settings of its own.
func Creator() (string, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("find the user's configuration folder: %w", err)
	}

	found, err := creatorFrom(filepath.Join(base, creatorFolderName))

	// The creator from the Microsoft Store moves with every update, and what
	// it noted is gone until it is started again. Windows keeps a command for
	// it that stays, which is there before its first start as well.
	if alias := storeAlias(); errors.Is(err, ErrNoCreator) && isFile(alias) {
		return alias, nil
	}

	return found, err
}

// storeAlias is where Windows keeps the command that starts the creator from
// the Microsoft Store; elsewhere there is nothing at it.
func storeAlias() string {
	local := os.Getenv("LOCALAPPDATA")
	if local == "" {
		return ""
	}

	return filepath.Join(local, "Microsoft", "WindowsApps", "pdx-portrait-creator.exe")
}

func creatorFrom(dir string) (string, error) {
	path := filepath.Join(dir, settingsFileName)

	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return "", ErrNoCreator
	}

	if err != nil {
		return "", err
	}

	var settings struct{ Executable string }
	if err := json.Unmarshal(data, &settings); err != nil {
		return "", fmt.Errorf("read %s: %w", path, err)
	}

	if isFile(settings.Executable) {
		return settings.Executable, nil
	}

	return "", ErrNoCreator
}

func isFile(path string) bool {
	info, err := os.Stat(path)

	return err == nil && !info.IsDir()
}

// Dir is the folder in the user's configuration directory this tool keeps
// its settings in.
func Dir() (string, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("find the user's configuration folder: %w", err)
	}

	return filepath.Join(base, folderName), nil
}

// Load reads the tool's own settings, or the portrait creator's where it has
// none, and lets GameEnv take the place of their folders.
func Load() (*Settings, Source, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return &Settings{}, SourceNone, fmt.Errorf("find the user's configuration folder: %w", err)
	}

	settings, source, err := loadFrom(filepath.Join(base, folderName), filepath.Join(base, creatorFolderName))
	// The mods of the settings are for the game of the settings, so another
	// game is read alone.
	if game := os.Getenv(GameEnv); game != "" {
		settings = &Settings{Folders: []Folder{{Name: "game", Path: game}}}
	}

	return settings, source, err
}

// loadFrom reads the settings of the first of the folders that has any.
func loadFrom(own, creator string) (*Settings, Source, error) {
	for _, candidate := range []struct {
		dir    string
		source Source
	}{{own, SourceOwn}, {creator, SourceCreator}} {
		path := filepath.Join(candidate.dir, settingsFileName)

		data, err := os.ReadFile(path)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}

		if err != nil {
			return &Settings{}, SourceNone, err
		}

		settings := &Settings{}
		if err := json.Unmarshal(data, settings); err != nil {
			return &Settings{}, SourceNone, fmt.Errorf("read %s: %w", path, err)
		}

		return settings, candidate.source, nil
	}

	return &Settings{}, SourceNone, nil
}

// Save writes the settings as the tool's own, leaving the portrait
// creator's as they are.
func (s *Settings) Save() error {
	dir, err := Dir()
	if err != nil {
		return err
	}

	return s.saveTo(dir)
}

func (s *Settings) saveTo(dir string) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}

	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}

	return script.WriteFile(filepath.Join(dir, settingsFileName), append(data, '\n'))
}

// SetGame makes a folder the game, the first of the folders.
func (s *Settings) SetGame(path string) {
	game := Folder{Name: "game", Path: path}

	if len(s.Folders) == 0 {
		s.Folders = []Folder{game}

		return
	}

	s.Folders[0] = game
}

// AddMod adds a mod folder after the others, named after its folder; a mod
// that is there already is left where it is.
func (s *Settings) AddMod(path string) {
	for _, folder := range s.Folders {
		if filepath.Clean(folder.Path) == filepath.Clean(path) {
			return
		}
	}

	s.Folders = append(s.Folders, Folder{Name: filepath.Base(filepath.Clean(path)), Path: path})
}

// ClearMods leaves the game alone.
func (s *Settings) ClearMods() {
	if len(s.Folders) > 1 {
		s.Folders = s.Folders[:1]
	}
}
