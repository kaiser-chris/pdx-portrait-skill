package session

import (
	"os"
	"testing"

	"github.com/kaiser-chris/pdx-parser-go/character"
	"github.com/kaiser-chris/pdx-parser-go/genes"

	"github.com/kaiser-chris/pdx-portrait-skill/internal/config"
	"github.com/kaiser-chris/pdx-portrait-skill/internal/work"
)

// Changes are made all or not at all, and a character goes through its
// working file unchanged. It reads a real installation of Victoria 3, named
// by PDX_GAME_DIR.
func TestApply(t *testing.T) {
	dir := os.Getenv("PDX_GAME_DIR")
	if dir == "" {
		t.Skip("PDX_GAME_DIR names no game folder")
	}

	t.Setenv(config.GameEnv, dir)

	s, err := Open()
	if err != nil {
		t.Fatal(err)
	}

	file := s.File(character.New(s.Data.Genes, genes.Female, nil), &work.File{Notes: "kept"})

	good, wrong, place := 200, 300, [2]int{40, 200}

	changed, _, problems := s.Apply(file, &work.Changes{Genes: map[string]work.GeneChange{
		"gene_chin_forward": {Value: &good}, "hair_color": {Place: &place},
	}})
	if len(problems) > 0 {
		t.Fatal(problems)
	}

	if changed.Genes["gene_chin_forward"].Value != good || changed.Genes["hair_color"].Place != place || changed.Notes != "kept" {
		t.Errorf("changed to %+v", changed)
	}

	if file.Genes["gene_chin_forward"].Value == good {
		t.Error("the file the changes were made to changed with them")
	}

	c, unknown, err := s.Character(changed)
	if err != nil || len(unknown) > 0 {
		t.Fatal(unknown, err)
	}

	for key, value := range s.File(c, changed).Genes {
		if value != changed.Genes[key] {
			t.Errorf("%s came back as %+v, not %+v", key, value, changed.Genes[key])
		}
	}

	if half, _, problems := s.Apply(file, &work.Changes{Genes: map[string]work.GeneChange{
		"gene_chin_forward": {Value: &good}, "gene_chin_width": {Value: &wrong}, "no_such_gene": {Value: &good},
	}}); half != nil || len(problems) != 2 {
		t.Errorf("wrong changes gave %v with the problems %v", half, problems)
	}
}
