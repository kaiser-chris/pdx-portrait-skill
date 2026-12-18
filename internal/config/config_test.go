package config

import (
	"os"
	"path/filepath"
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
