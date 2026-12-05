package web

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"testing"

	"partitions/internal/chordpro"
)

// TestEditeurVisuelAffichageIdentique vérifie que le modèle JavaScript de
// l'éditeur visuel (static/editor/model.js) réécrit les partitions sans rien
// changer à leur affichage : la chanson analysée par le parseur Go est la même
// avant et après. Porte sur le fichier piège de testdata/editeur et sur toutes
// les partitions de songs/. Sauté si Node n'est pas installé.
func TestEditeurVisuelAffichageIdentique(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node introuvable")
	}
	files, _ := filepath.Glob("../../testdata/editeur/*.cho")
	songs, _ := filepath.Glob("../../songs/*/*.cho")
	files = append(files, songs...)
	if len(files) == 0 {
		t.Fatal("aucune partition à vérifier")
	}
	out, err := exec.Command(node, append([]string{"jstest/reconvert.mjs"}, files...)...).Output()
	if err != nil {
		t.Fatalf("node : %v", err)
	}
	var rewritten map[string]string
	if err := json.Unmarshal(out, &rewritten); err != nil {
		t.Fatal(err)
	}
	for _, f := range files {
		orig, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		before, err1 := chordpro.ParseString(string(orig))
		after, err2 := chordpro.ParseString(rewritten[f])
		if (err1 == nil) != (err2 == nil) {
			t.Errorf("%s : erreur avant %v, après %v", f, err1, err2)
			continue
		}
		if !reflect.DeepEqual(before, after) {
			t.Errorf("%s : affichage différent après réécriture\navant : %+v\naprès : %+v\ntexte réécrit :\n%s", f, before, after, rewritten[f])
		}
	}
	t.Logf("%d partitions vérifiées", len(files))
}
