package catalog

import (
	"bytes"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// syncEnv prépare un dossier et un catalogue dont on peut lire le journal.
type syncEnv struct {
	t    *testing.T
	dir  string
	c    *Catalog
	logs *bytes.Buffer
}

func newSyncEnv(t *testing.T, files map[string]string) *syncEnv {
	t.Helper()
	dir := writeFiles(t, files)
	var logs bytes.Buffer
	c, err := Load(dir, slog.New(slog.NewTextHandler(&logs, nil)))
	if err != nil {
		t.Fatal(err)
	}
	return &syncEnv{t: t, dir: dir, c: c, logs: &logs}
}

// write écrit un fichier et avance sa date de modification, pour que le
// changement soit visible même sur un système de fichiers peu précis.
func (e *syncEnv) write(name, content string) {
	e.t.Helper()
	path := filepath.Join(e.dir, name)
	os.MkdirAll(filepath.Dir(path), 0o755)
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		e.t.Fatal(err)
	}
	later := time.Now().Add(time.Duration(len(content)+1) * time.Second)
	os.Chtimes(path, later, later)
}

func (e *syncEnv) sync() {
	e.t.Helper()
	if err := e.c.Sync(); err != nil {
		e.t.Fatal(err)
	}
}

func (e *syncEnv) title(id string) string {
	s, ok := e.c.Song(id)
	if !ok {
		return ""
	}
	return s.Title
}

func TestSyncAjoutModificationSuppression(t *testing.T) {
	e := newSyncEnv(t, map[string]string{"d/a.cho": "{title: A}\n{artist: Moi}"})

	e.write("d/b.cho", "{title: B}")
	e.sync()
	if e.title("d/b") != "B" || e.c.Len() != 2 {
		t.Fatalf("ajout non pris en compte : %v", titles(e.c.Songs()))
	}

	e.write("d/a.cho", "{title: A}\n{artist: Lui}")
	e.sync()
	if _, ok := e.c.Artist("moi"); ok {
		t.Error("l'ancien artiste doit disparaître de la navigation")
	}
	if g, ok := e.c.Artist("lui"); !ok || len(g.Songs) != 1 {
		t.Error("le nouvel artiste doit apparaître")
	}

	os.Remove(filepath.Join(e.dir, "d", "b.cho"))
	e.sync()
	if _, ok := e.c.Song("d/b"); ok || e.c.Len() != 1 {
		t.Error("la chanson supprimée doit disparaître")
	}
}

func TestSyncRenommage(t *testing.T) {
	e := newSyncEnv(t, map[string]string{"d/exemple.cho": "{title: Exemple}"})
	os.Rename(filepath.Join(e.dir, "d", "exemple.cho"), filepath.Join(e.dir, "d", "autre.cho"))
	e.sync()
	if _, ok := e.c.Song("d/exemple"); ok || e.title("d/autre") != "Exemple" {
		t.Errorf("renommage : %v", titles(e.c.Songs()))
	}
}

func TestSyncNeRelitPasLesFichiersInchanges(t *testing.T) {
	e := newSyncEnv(t, map[string]string{"d/a.cho": "{title: A}"})
	before, _ := e.c.Song("d/a")
	e.sync()
	after, _ := e.c.Song("d/a")
	if before != after {
		t.Error("un fichier inchangé ne doit pas être relu")
	}
}

func TestSyncFichierDevenuInvalide(t *testing.T) {
	e := newSyncEnv(t, map[string]string{"d/a.cho": "{title: A}\n[G]La"})
	e.write("d/a.cho", "{artist: Moi}\n[G]La") // titre effacé par erreur
	e.sync()
	if e.title("d/a") != "A" {
		t.Fatal("la dernière version valide doit être conservée")
	}
	if !strings.Contains(e.logs.String(), "dernière version valide conservée") || !strings.Contains(e.logs.String(), "a.cho") {
		t.Errorf("un avertissement nommant le fichier est attendu :\n%s", e.logs)
	}

	n := strings.Count(e.logs.String(), "level=WARN")
	e.sync()
	if strings.Count(e.logs.String(), "level=WARN") != n {
		t.Error("l'avertissement ne doit pas être répété tant que le fichier ne change pas")
	}

	e.write("d/a.cho", "{title: A corrigée}\n[G]La")
	e.sync()
	if e.title("d/a") != "A corrigée" {
		t.Error("la version corrigée doit être affichée")
	}
}

func TestSyncNouveauFichierInvalideIgnore(t *testing.T) {
	e := newSyncEnv(t, nil)
	e.write("d/x.cho", "[G]Sans titre")
	e.sync()
	if e.c.Len() != 0 || !strings.Contains(e.logs.String(), "partition ignorée") {
		t.Errorf("un nouveau fichier invalide doit être ignoré et signalé :\n%s", e.logs)
	}
}

func TestSyncIgnoreCorbeilleEtTemporaires(t *testing.T) {
	e := newSyncEnv(t, nil)
	os.Mkdir(filepath.Join(e.dir, ".corbeille"), 0o755)
	os.WriteFile(filepath.Join(e.dir, ".corbeille", "vieux.cho"), []byte("{title: Vieux}"), 0o644)
	e.write(".a-123.tmp", "{title: Temporaire}")
	e.write("notes.txt", "{title: Notes}")
	e.sync()
	if e.c.Len() != 0 {
		t.Errorf("seuls les .cho du dossier doivent être chargés : %v", titles(e.c.Songs()))
	}
}
