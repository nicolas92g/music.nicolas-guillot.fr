package store

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func newStore(t *testing.T, files map[string]string) (*Store, string) {
	t.Helper()
	dir := t.TempDir()
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return New(dir), dir
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func noTempLeft(t *testing.T, dir string) {
	t.Helper()
	tmps, _ := filepath.Glob(filepath.Join(dir, ".*.tmp"))
	if len(tmps) > 0 {
		t.Errorf("fichiers temporaires restants : %v", tmps)
	}
}

// --- 3.2 Lecture et enregistrement -----------------------------------------------

func TestLectureAvecVersion(t *testing.T) {
	s, _ := newStore(t, map[string]string{"a.cho": "# note\n{title: A}\n"})
	text, version, err := s.Read("a")
	if err != nil || text != "# note\n{title: A}\n" || version != Version([]byte(text)) {
		t.Errorf("lecture inattendue : %q %q %v", text, version, err)
	}
	if _, _, err := s.Read("absent"); !errors.Is(err, ErrNotFound) {
		t.Errorf("chanson absente : %v", err)
	}
}

func TestEnregistrementNormal(t *testing.T) {
	s, dir := newStore(t, map[string]string{"a.cho": "{title: A}\n"})
	_, v, _ := s.Read("a")
	if err := s.Save("a", "{title: A modifiée}\n", v, false); err != nil {
		t.Fatal(err)
	}
	if got := readFile(t, filepath.Join(dir, "a.cho")); got != "{title: A modifiée}\n" {
		t.Errorf("contenu = %q", got)
	}
	noTempLeft(t, dir)
}

func TestConflitRefuse(t *testing.T) {
	s, dir := newStore(t, map[string]string{"a.cho": "{title: A}\n"})
	_, v, _ := s.Read("a")
	// Modification depuis un autre appareil.
	if err := s.Save("a", "{title: Ordinateur}\n", v, false); err != nil {
		t.Fatal(err)
	}
	// Enregistrement depuis le téléphone, avec l'ancienne version.
	if err := s.Save("a", "{title: Téléphone}\n", v, false); !errors.Is(err, ErrConflict) {
		t.Fatalf("erreur = %v, attendu ErrConflict", err)
	}
	if got := readFile(t, filepath.Join(dir, "a.cho")); got != "{title: Ordinateur}\n" {
		t.Errorf("le fichier ne doit pas avoir changé : %q", got)
	}
}

func TestConflitForce(t *testing.T) {
	s, dir := newStore(t, map[string]string{"a.cho": "{title: A}\n"})
	if err := s.Save("a", "{title: Forcé}\n", "version-périmée", true); err != nil {
		t.Fatal(err)
	}
	if got := readFile(t, filepath.Join(dir, "a.cho")); got != "{title: Forcé}\n" {
		t.Errorf("contenu = %q", got)
	}
}

func TestEchecDecritureLaisseLeFichierIntact(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root ignore les droits du dossier")
	}
	s, dir := newStore(t, map[string]string{"a.cho": "{title: A}\n"})
	_, v, _ := s.Read("a")
	os.Chmod(dir, 0o555)
	defer os.Chmod(dir, 0o755)
	if err := s.Save("a", "{title: Nouveau}\n", v, false); err == nil {
		t.Fatal("l'écriture dans un dossier en lecture seule doit échouer")
	}
	if got := readFile(t, filepath.Join(dir, "a.cho")); got != "{title: A}\n" {
		t.Errorf("l'ancien fichier doit être intact : %q", got)
	}
	noTempLeft(t, dir)
}

func TestIdentifiantsDangereux(t *testing.T) {
	s, _ := newStore(t, nil)
	for _, id := range []string{"", "../etc/passwd", ".corbeille", "a/b", `a\b`, ".cache"} {
		if _, _, err := s.Read(id); !errors.Is(err, ErrInvalidID) {
			t.Errorf("Read(%q) : %v, attendu ErrInvalidID", id, err)
		}
		if err := s.Save(id, "x", "", true); !errors.Is(err, ErrInvalidID) {
			t.Errorf("Save(%q) : %v, attendu ErrInvalidID", id, err)
		}
	}
}

// --- 3.3 Création et corbeille ----------------------------------------------------

func TestCreationAvecSuffixe(t *testing.T) {
	s, dir := newStore(t, nil)
	id1, err := s.Create("Été indien", "{title: Été indien}\n")
	if err != nil || id1 != "ete-indien" {
		t.Fatalf("première création : %q %v", id1, err)
	}
	id2, err := s.Create("Été indien", "{title: Été indien}\n# bis\n")
	if err != nil || id2 != "ete-indien-2" {
		t.Fatalf("deuxième création : %q %v", id2, err)
	}
	if got := readFile(t, filepath.Join(dir, "ete-indien.cho")); got != "{title: Été indien}\n" {
		t.Errorf("la première chanson ne doit pas être modifiée : %q", got)
	}
	if got := readFile(t, filepath.Join(dir, "ete-indien-2.cho")); !strings.Contains(got, "# bis") {
		t.Errorf("contenu de la seconde : %q", got)
	}
	noTempLeft(t, dir)
}

func TestCorbeille(t *testing.T) {
	s, dir := newStore(t, map[string]string{"exemple.cho": "{title: Exemple}\n"})
	s.now = func() time.Time { return time.Date(2026, 12, 4, 15, 30, 0, 0, time.UTC) }
	dest, err := s.Trash("exemple")
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(dir, ".corbeille", "exemple-20261204-153000.cho")
	if dest != want || readFile(t, want) != "{title: Exemple}\n" {
		t.Errorf("fichier mis à la corbeille : %q, attendu %q", dest, want)
	}
	if _, err := os.Stat(filepath.Join(dir, "exemple.cho")); !os.IsNotExist(err) {
		t.Error("le fichier doit avoir quitté le dossier des partitions")
	}
	// Même nom, même seconde : pas d'écrasement.
	os.WriteFile(filepath.Join(dir, "exemple.cho"), []byte("{title: Exemple 2}\n"), 0o644)
	dest2, err := s.Trash("exemple")
	if err != nil || dest2 == dest {
		t.Errorf("seconde suppression : %q %v", dest2, err)
	}
	if _, err := s.Trash("absent"); !errors.Is(err, ErrNotFound) {
		t.Errorf("chanson absente : %v", err)
	}
}

func TestFavori(t *testing.T) {
	s, dir := newStore(t, map[string]string{"a.cho": "# note\n{title: A}\n[G]La\n"})
	text, err := s.SetFavorite("a", true)
	want := "# note\n{title: A}\n{meta: favori}\n[G]La\n"
	if err != nil || text != want || readFile(t, filepath.Join(dir, "a.cho")) != want {
		t.Fatalf("ajout : %q %v", text, err)
	}
	noTempLeft(t, dir)

	// Déjà favori : aucune écriture (la date du fichier ne change pas).
	old := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)
	os.Chtimes(filepath.Join(dir, "a.cho"), old, old)
	if _, err := s.SetFavorite("a", true); err != nil {
		t.Fatal(err)
	}
	if info, _ := os.Stat(filepath.Join(dir, "a.cho")); !info.ModTime().Equal(old) {
		t.Error("un favori déjà posé ne doit pas réécrire le fichier")
	}

	if _, err := s.SetFavorite("a", false); err != nil || readFile(t, filepath.Join(dir, "a.cho")) != "# note\n{title: A}\n[G]La\n" {
		t.Errorf("retrait : %v", err)
	}
	if _, err := s.SetFavorite("absent", true); !errors.Is(err, ErrNotFound) {
		t.Errorf("chanson absente : %v", err)
	}
	if _, err := s.SetFavorite("../x", true); !errors.Is(err, ErrInvalidID) {
		t.Errorf("identifiant dangereux : %v", err)
	}
}
