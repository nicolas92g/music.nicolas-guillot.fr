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
		os.MkdirAll(filepath.Dir(filepath.Join(dir, name)), 0o755)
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
	s, _ := newStore(t, map[string]string{"_inconnu/a.cho": "# note\n{title: A}\n"})
	text, version, err := s.Read("_inconnu/a")
	if err != nil || text != "# note\n{title: A}\n" || version != Version([]byte(text)) {
		t.Errorf("lecture inattendue : %q %q %v", text, version, err)
	}
	if _, _, err := s.Read("_inconnu/absent"); !errors.Is(err, ErrNotFound) {
		t.Errorf("chanson absente : %v", err)
	}
}

func TestEnregistrementNormal(t *testing.T) {
	s, dir := newStore(t, map[string]string{"_inconnu/a.cho": "{title: A}\n"})
	_, v, _ := s.Read("_inconnu/a")
	if _, err := s.Save("_inconnu/a", "{title: A modifiée}\n", v, false); err != nil {
		t.Fatal(err)
	}
	if got := readFile(t, filepath.Join(dir, "_inconnu", "a.cho")); got != "{title: A modifiée}\n" {
		t.Errorf("contenu = %q", got)
	}
	noTempLeft(t, dir)
}

func TestConflitRefuse(t *testing.T) {
	s, dir := newStore(t, map[string]string{"_inconnu/a.cho": "{title: A}\n"})
	_, v, _ := s.Read("_inconnu/a")
	// Modification depuis un autre appareil.
	if _, err := s.Save("_inconnu/a", "{title: Ordinateur}\n", v, false); err != nil {
		t.Fatal(err)
	}
	// Enregistrement depuis le téléphone, avec l'ancienne version.
	if _, err := s.Save("_inconnu/a", "{title: Téléphone}\n", v, false); !errors.Is(err, ErrConflict) {
		t.Fatalf("erreur = %v, attendu ErrConflict", err)
	}
	if got := readFile(t, filepath.Join(dir, "_inconnu", "a.cho")); got != "{title: Ordinateur}\n" {
		t.Errorf("le fichier ne doit pas avoir changé : %q", got)
	}
}

func TestConflitForce(t *testing.T) {
	s, dir := newStore(t, map[string]string{"_inconnu/a.cho": "{title: A}\n"})
	if _, err := s.Save("_inconnu/a", "{title: Forcé}\n", "version-périmée", true); err != nil {
		t.Fatal(err)
	}
	if got := readFile(t, filepath.Join(dir, "_inconnu", "a.cho")); got != "{title: Forcé}\n" {
		t.Errorf("contenu = %q", got)
	}
}

func TestEchecDecritureLaisseLeFichierIntact(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root ignore les droits du dossier")
	}
	s, dir := newStore(t, map[string]string{"_inconnu/a.cho": "{title: A}\n"})
	_, v, _ := s.Read("_inconnu/a")
	os.Chmod(dir, 0o555)
	defer os.Chmod(dir, 0o755)
	if _, err := s.Save("_inconnu/a", "{title: Nouveau}\n", v, false); err == nil {
		t.Fatal("l'écriture dans un dossier en lecture seule doit échouer")
	}
	if got := readFile(t, filepath.Join(dir, "_inconnu", "a.cho")); got != "{title: A}\n" {
		t.Errorf("l'ancien fichier doit être intact : %q", got)
	}
	noTempLeft(t, dir)
}

func TestIdentifiantsDangereux(t *testing.T) {
	s, _ := newStore(t, nil)
	for _, id := range []string{"", "a", "../etc/passwd", ".corbeille/a", "a/b/c", `a\b/c`, "moi/.cache", "/a", "a/", "../a"} {
		if _, _, err := s.Read(id); !errors.Is(err, ErrInvalidID) {
			t.Errorf("Read(%q) : %v, attendu ErrInvalidID", id, err)
		}
		if _, err := s.Save(id, "x", "", true); !errors.Is(err, ErrInvalidID) {
			t.Errorf("Save(%q) : %v, attendu ErrInvalidID", id, err)
		}
	}
}

// --- Création et corbeille ------------------------------------------------------

func TestCreationAvecSuffixe(t *testing.T) {
	s, dir := newStore(t, nil)
	text := "{title: Été indien}\n{artist: Joe Dassin}\n"
	id1, err := s.Create("Été indien", text)
	if err != nil || id1 != "joe-dassin/ete-indien" {
		t.Fatalf("première création : %q %v", id1, err)
	}
	id2, err := s.Create("Été indien", text+"# bis\n")
	if err != nil || id2 != "joe-dassin/ete-indien-2" {
		t.Fatalf("deuxième création : %q %v", id2, err)
	}
	if got := readFile(t, filepath.Join(dir, "joe-dassin", "ete-indien.cho")); got != text {
		t.Errorf("la première chanson ne doit pas être modifiée : %q", got)
	}
	if got := readFile(t, filepath.Join(dir, "joe-dassin", "ete-indien-2.cho")); !strings.Contains(got, "# bis") {
		t.Errorf("contenu de la seconde : %q", got)
	}
	// Même titre, autre artiste : pas de suffixe.
	if id, err := s.Create("Été indien", "{title: Été indien}\n{artist: Moi}\n"); err != nil || id != "moi/ete-indien" {
		t.Errorf("autre artiste : %q %v", id, err)
	}
	// Sans artiste.
	if id, err := s.Create("Orpheline", "{title: Orpheline}\n"); err != nil || id != "_inconnu/orpheline" {
		t.Errorf("sans artiste : %q %v", id, err)
	}
	noTempLeft(t, dir)
}

func TestCorbeille(t *testing.T) {
	s, dir := newStore(t, map[string]string{"moi/exemple.cho": "{artist: Moi}\n{title: Exemple}\n"})
	s.now = func() time.Time { return time.Date(2026, 12, 4, 15, 30, 0, 0, time.UTC) }
	dest, err := s.Trash("moi/exemple")
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(dir, ".corbeille", "moi", "exemple-20261204-153000.cho")
	if dest != want || readFile(t, want) != "{artist: Moi}\n{title: Exemple}\n" {
		t.Errorf("fichier mis à la corbeille : %q, attendu %q", dest, want)
	}
	if _, err := os.Stat(filepath.Join(dir, "moi")); !os.IsNotExist(err) {
		t.Error("le dossier d'artiste vidé doit être retiré")
	}
	// Même nom, même seconde : pas d'écrasement.
	os.MkdirAll(filepath.Join(dir, "moi"), 0o755)
	os.WriteFile(filepath.Join(dir, "moi", "exemple.cho"), []byte("{title: Exemple 2}\n"), 0o644)
	dest2, err := s.Trash("moi/exemple")
	if err != nil || dest2 == dest {
		t.Errorf("seconde suppression : %q %v", dest2, err)
	}
	if _, err := s.Trash("moi/absent"); !errors.Is(err, ErrNotFound) {
		t.Errorf("chanson absente : %v", err)
	}
}

// --- Changement d'artiste et rangement --------------------------------------------

func TestChangementDArtisteDeplaceLeFichier(t *testing.T) {
	s, dir := newStore(t, map[string]string{
		"moi/exemple.cho": "{title: Exemple}\n{artist: Moi}\n",
		"moi/autre.cho":   "{title: Autre}\n{artist: Moi}\n",
		"lui/exemple.cho": "{title: Déjà là}\n{artist: Lui}\n",
	})
	_, v, _ := s.Read("moi/exemple")
	text := "{title: Exemple}\n{artist: Lui}\n"
	id, err := s.Save("moi/exemple", text, v, false)
	if err != nil || id != "lui/exemple-2" {
		t.Fatalf("déplacement : %q %v", id, err)
	}
	if readFile(t, filepath.Join(dir, "lui", "exemple-2.cho")) != text {
		t.Error("le nouveau fichier doit contenir le texte enregistré")
	}
	if readFile(t, filepath.Join(dir, "lui", "exemple.cho")) != "{title: Déjà là}\n{artist: Lui}\n" {
		t.Error("le fichier déjà présent ne doit pas être écrasé")
	}
	if _, err := os.Stat(filepath.Join(dir, "moi", "exemple.cho")); !os.IsNotExist(err) {
		t.Error("l'ancien fichier doit avoir disparu")
	}

	// Artiste inchangé : pas de déplacement.
	_, v, _ = s.Read("moi/autre")
	if id, err := s.Save("moi/autre", "{title: Autre}\n{artist: moi}\n[G]La\n", v, false); err != nil || id != "moi/autre" {
		t.Errorf("artiste inchangé : %q %v", id, err)
	}
	// Dernier fichier parti : le dossier vide est retiré.
	_, v, _ = s.Read("moi/autre")
	if id, err := s.Save("moi/autre", "{title: Autre}\n", v, false); err != nil || id != "_inconnu/autre" {
		t.Errorf("artiste retiré : %q %v", id, err)
	}
	if _, err := os.Stat(filepath.Join(dir, "moi")); !os.IsNotExist(err) {
		t.Error("le dossier vidé doit être retiré")
	}
	noTempLeft(t, dir)
}

func TestRangement(t *testing.T) {
	files := map[string]string{
		"ete-indien.cho":            "{title: Été indien}\n{artist: Joe Dassin}\n",
		"joe-dassin/ete-indien.cho": "{title: Été indien (autre)}\n{artist: Joe Dassin}\n",
		"moi/exemple.cho":           "{title: Exemple}\n{artist: Lui}\n",
		"Lui/grand.cho":             "{title: Grand}\n{artist: Lui}\n",
		"sans-titre.cho":            "{artist: Moi}\n[G]La\n",
		"orpheline.cho":             "{title: Orpheline}\n",
		"notes.txt":                 "{title: Pas une chanson}",
		".corbeille/vieux.cho":      "{title: Vieux}\n{artist: Moi}\n",
		"bien/rangee.cho":           "{title: Rangée}\n{artist: Bien}\n",
	}
	s, dir := newStore(t, files)
	r, err := s.Tidy()
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{ // destination -> contenu d'origine
		"joe-dassin/ete-indien-2.cho": files["ete-indien.cho"],
		"joe-dassin/ete-indien.cho":   files["joe-dassin/ete-indien.cho"],
		"lui/exemple.cho":             files["moi/exemple.cho"],
		"lui/grand.cho":               files["Lui/grand.cho"],
		"_inconnu/orpheline.cho":      files["orpheline.cho"],
		"sans-titre.cho":              files["sans-titre.cho"],
		"notes.txt":                   files["notes.txt"],
		".corbeille/vieux.cho":        files[".corbeille/vieux.cho"],
		"bien/rangee.cho":             files["bien/rangee.cho"],
	}
	for path, content := range want {
		if got := readFile(t, filepath.Join(dir, path)); got != content {
			t.Errorf("%s : %q, attendu %q", path, got, content)
		}
	}
	for _, gone := range []string{"ete-indien.cho", "moi", "Lui", "orpheline.cho"} {
		if _, err := os.Stat(filepath.Join(dir, gone)); !os.IsNotExist(err) {
			t.Errorf("%s doit avoir disparu", gone)
		}
	}
	if len(r.Moved) != 4 || len(r.Skipped) != 1 || r.Skipped[0] != "sans-titre.cho" {
		t.Errorf("rapport : %+v", r)
	}
	// Second passage : plus rien à faire.
	if r, err := s.Tidy(); err != nil || len(r.Moved) != 0 {
		t.Errorf("second rangement : %+v %v", r, err)
	}
	noTempLeft(t, dir)
}

func TestFavori(t *testing.T) {
	s, dir := newStore(t, map[string]string{"_inconnu/a.cho": "# note\n{title: A}\n[G]La\n"})
	text, err := s.SetFavorite("_inconnu/a", true)
	want := "# note\n{title: A}\n{meta: favori}\n[G]La\n"
	if err != nil || text != want || readFile(t, filepath.Join(dir, "_inconnu", "a.cho")) != want {
		t.Fatalf("ajout : %q %v", text, err)
	}
	noTempLeft(t, dir)

	// Déjà favori : aucune écriture (la date du fichier ne change pas).
	old := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)
	os.Chtimes(filepath.Join(dir, "_inconnu", "a.cho"), old, old)
	if _, err := s.SetFavorite("_inconnu/a", true); err != nil {
		t.Fatal(err)
	}
	if info, _ := os.Stat(filepath.Join(dir, "_inconnu", "a.cho")); !info.ModTime().Equal(old) {
		t.Error("un favori déjà posé ne doit pas réécrire le fichier")
	}

	if _, err := s.SetFavorite("_inconnu/a", false); err != nil || readFile(t, filepath.Join(dir, "_inconnu", "a.cho")) != "# note\n{title: A}\n[G]La\n" {
		t.Errorf("retrait : %v", err)
	}
	if _, err := s.SetFavorite("_inconnu/absent", true); !errors.Is(err, ErrNotFound) {
		t.Errorf("chanson absente : %v", err)
	}
	if _, err := s.SetFavorite("../x", true); !errors.Is(err, ErrInvalidID) {
		t.Errorf("identifiant dangereux : %v", err)
	}
}

func TestRetrait(t *testing.T) {
	s, dir := newStore(t, map[string]string{"_inconnu/a.cho": "{title: A}\n{meta: favori}\n[G]La\n"})
	path := filepath.Join(dir, "_inconnu", "a.cho")
	if text, err := s.SetRetired("_inconnu/a", true); err != nil || text != "{title: A}\n{meta: retrait}\n[G]La\n" || readFile(t, path) != text {
		t.Fatalf("mise en retrait : %q %v", text, err)
	}
	noTempLeft(t, dir)
	if _, err := s.SetRetired("_inconnu/a", false); err != nil || readFile(t, path) != "{title: A}\n[G]La\n" {
		t.Errorf("sortie du retrait : %v", err)
	}
	if _, err := s.SetRetired("../x", true); !errors.Is(err, ErrInvalidID) {
		t.Errorf("identifiant dangereux : %v", err)
	}
}
