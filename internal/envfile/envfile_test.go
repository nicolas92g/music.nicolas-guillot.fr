package envfile

import (
	"os"
	"path/filepath"
	"testing"
)

func TestRead(t *testing.T) {
	path := filepath.Join(t.TempDir(), ".env")
	content := "# commentaire\n\nPARTITIONS_PASSWORD_HASH='$2a$10$abc'\nexport OPENROUTER_API_KEY=\"sk-or-test\"\n  OPENROUTER_MODEL = autre/modele  \nsans-egal\n"
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	got, err := Read(path)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{"PARTITIONS_PASSWORD_HASH": "$2a$10$abc", "OPENROUTER_API_KEY": "sk-or-test", "OPENROUTER_MODEL": "autre/modele"}
	if len(got) != len(want) {
		t.Fatalf("lu %v", got)
	}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("%s = %q, attendu %q", k, got[k], v)
		}
	}
}

func TestFichierAbsent(t *testing.T) {
	got, err := Read(filepath.Join(t.TempDir(), "absent"))
	if err != nil || len(got) != 0 {
		t.Fatalf("absent : %v %v", got, err)
	}
	if got, _ := Read(""); len(got) != 0 {
		t.Fatal("chemin vide")
	}
}

func TestEnvironnementPrioritaire(t *testing.T) {
	file := map[string]string{"OPENROUTER_MODEL": "du/fichier"}
	t.Setenv("OPENROUTER_MODEL", "")
	if v := Lookup(file, "OPENROUTER_MODEL"); v != "du/fichier" {
		t.Errorf("sans variable : %q", v)
	}
	t.Setenv("OPENROUTER_MODEL", "de/l-environnement")
	if v := Lookup(file, "OPENROUTER_MODEL"); v != "de/l-environnement" {
		t.Errorf("avec variable : %q", v)
	}
}
