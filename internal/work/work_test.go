package work

import (
	"path/filepath"
	"testing"
)

// A working file is read back as it was written, its morphs and accessories
// as template and value and its colours as places.
func TestFileRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "character.json")

	written := &File{Sex: "female", Age: 34, Origin: "scratch", Genes: map[string]Value{
		"gene_chin":  {Template: "chin", Value: 180},
		"hair_color": {Place: [2]int{10, 240}, Colour: true},
	}, Looks: map[string]string{"clothes": ""}}

	if err := written.Write(path); err != nil {
		t.Fatal(err)
	}

	read, err := Read(path)
	if err != nil {
		t.Fatal(err)
	}

	if read.Format != Format || read.Sex != "female" || read.Age != 34 || read.Genes["gene_chin"] != written.Genes["gene_chin"] || read.Genes["hair_color"] != written.Genes["hair_color"] {
		t.Errorf("read %+v, want %+v", read, written)
	}

	if picked, ok := read.Looks["clothes"]; !ok || picked != "" {
		t.Errorf("clothes picked %q, %v; want nothing picked", picked, ok)
	}
}

// Every way of writing a gene change says what it changes, and a field the
// changes do not know is refused.
func TestReadChanges(t *testing.T) {
	changes, err := ReadChanges([]byte(`{"age": 40, "genes": {
		"a": 180, "b": "wide", "c": ["wide", 30], "d": {"template": "narrow"}, "e": [10, 20]
	}, "looks": {"clothes": null, "hats": ""}}`))
	if err != nil {
		t.Fatal(err)
	}

	g := changes.Genes
	if *changes.Age != 40 || *g["a"].Value != 180 || *g["b"].Template != "wide" || *g["c"].Template != "wide" || *g["c"].Value != 30 ||
		*g["d"].Template != "narrow" || g["d"].Value != nil || *g["e"].Place != [2]int{10, 20} {
		t.Errorf("read %+v", changes)
	}

	if picked, ok := changes.Looks["clothes"]; !ok || picked != nil || *changes.Looks["hats"] != "" {
		t.Errorf("looks %+v", changes.Looks)
	}

	for _, bad := range []string{`{"gene": {}}`, `{}`, `{"genes": {"a": true}}`, `{"genes": {"a": {"valu": 3}}}`} {
		if _, err := ReadChanges([]byte(bad)); err == nil {
			t.Errorf("%s is read", bad)
		}
	}
}
