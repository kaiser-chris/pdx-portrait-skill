package config

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

// The tool's own settings win over the portrait creator's, which are read
// where it has none, and nothing is read where neither has any.
func TestLoadFrom(t *testing.T) {
	own, creator := t.TempDir(), t.TempDir()

	if settings, source, err := loadFrom(own, creator); err != nil || source != SourceNone || len(settings.Folders) != 0 {
		t.Fatalf("no settings: %+v, %v, %v", settings, source, err)
	}

	written := `{"Folders": [{"Name": "Victoria 3", "Path": "C:/game"}], "ExportFolder": "C:/out"}`
	if err := os.WriteFile(filepath.Join(creator, settingsFileName), []byte(written), 0o644); err != nil {
		t.Fatal(err)
	}

	settings, source, err := loadFrom(own, creator)
	if err != nil || source != SourceCreator || len(settings.Folders) != 1 || settings.Folders[0].Path != "C:/game" {
		t.Fatalf("the creator's: %+v, %v, %v", settings, source, err)
	}

	settings.AddMod("C:/mods/gate")
	settings.AddMod("C:/mods/gate/")

	if err := settings.saveTo(own); err != nil {
		t.Fatal(err)
	}

	settings, source, err = loadFrom(own, creator)
	if err != nil || source != SourceOwn || len(settings.Folders) != 2 || settings.Folders[1].Name != "gate" {
		t.Fatalf("its own: %+v, %v, %v", settings, source, err)
	}

	settings.SetGame("D:/game")
	settings.ClearMods()

	if len(settings.Folders) != 1 || settings.Folders[0].Path != "D:/game" {
		t.Errorf("after setting the game and clearing the mods: %+v", settings.Folders)
	}
}

// The portrait creator is where its settings say, as long as it is there.
func TestCreatorFrom(t *testing.T) {
	dir := t.TempDir()
	creator := filepath.Join(dir, "pdx-portrait-creator.exe")

	write := func(path string, content any) {
		t.Helper()

		data, err := json.Marshal(content)
		if err != nil {
			t.Fatal(err)
		}

		if err := os.WriteFile(path, data, 0o644); err != nil {
			t.Fatal(err)
		}
	}

	missing := func(when string) {
		t.Helper()

		if path, err := creatorFrom(dir); !errors.Is(err, ErrNoCreator) {
			t.Errorf("%s: %q, %v", when, path, err)
		}
	}

	missing("no settings")

	settings := filepath.Join(dir, settingsFileName)
	write(settings, map[string]any{"Folders": []any{}})
	missing("settings of a version that does not say")

	write(settings, map[string]any{"Executable": creator})
	missing("a creator that is gone")

	write(creator, "")

	if path, err := creatorFrom(dir); err != nil || path != creator {
		t.Errorf("a creator that is there: %q, %v", path, err)
	}
}

// The creator of the Microsoft Store is found by the command Windows keeps
// for it, where the settings name none that is there.
func TestCreatorOfTheStore(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("the Microsoft Store is only on Windows")
	}

	dir := t.TempDir()
	t.Setenv("AppData", dir)
	t.Setenv("LOCALAPPDATA", dir)

	if _, err := Creator(); !errors.Is(err, ErrNoCreator) {
		t.Fatalf("with nothing installed: %v", err)
	}

	alias := storeAlias()
	if err := os.MkdirAll(filepath.Dir(alias), 0o755); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(alias, nil, 0o755); err != nil {
		t.Fatal(err)
	}

	if path, err := Creator(); err != nil || path != alias {
		t.Errorf("found %q, %v, want %s", path, err, alias)
	}
}
