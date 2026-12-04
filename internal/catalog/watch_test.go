package catalog

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// eventually attend qu'une condition soit vraie, 2 s au plus.
func eventually(t *testing.T, what string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for !cond() {
		if time.Now().After(deadline) {
			t.Fatalf("non détecté en 2 s : %s", what)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

// startWatch lance une surveillance et renvoie une fonction qui l'arrête et
// vérifie qu'elle se termine.
func startWatch(t *testing.T, run func(ctx context.Context)) func() {
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { run(ctx); close(done) }()
	return func() {
		cancel()
		select {
		case <-done:
		case <-time.After(3 * time.Second):
			t.Error("la surveillance ne s'arrête pas")
		}
	}
}

func checkLiveUpdates(t *testing.T, e *syncEnv) {
	t.Helper()
	// Ajout par copie.
	os.WriteFile(filepath.Join(e.dir, "nouvelle.cho"), []byte("{title: Nouvelle}"), 0o644)
	eventually(t, "ajout", func() bool { return e.title("nouvelle") == "Nouvelle" })

	// Modification façon éditeur de texte : fichier temporaire puis renommage.
	tmp := filepath.Join(e.dir, ".nouvelle.cho.swp")
	os.WriteFile(tmp, []byte("{title: Nouvelle modifiée}"), 0o644)
	os.Rename(tmp, filepath.Join(e.dir, "nouvelle.cho"))
	eventually(t, "modification", func() bool { return e.title("nouvelle") == "Nouvelle modifiée" })

	// Suppression.
	os.Remove(filepath.Join(e.dir, "nouvelle.cho"))
	eventually(t, "suppression", func() bool { _, ok := e.c.Song("nouvelle"); return !ok })
}

func TestWatchDetecteLesChangements(t *testing.T) {
	e := newSyncEnv(t, map[string]string{"a.cho": "{title: A}"})
	stop := startWatch(t, e.c.Watch)
	defer stop()
	checkLiveUpdates(t, e)
}

func TestRepliPeriodique(t *testing.T) {
	e := newSyncEnv(t, map[string]string{"a.cho": "{title: A}"})
	stop := startWatch(t, func(ctx context.Context) { e.c.poll(ctx, 50*time.Millisecond) })
	defer stop()
	checkLiveUpdates(t, e)
}

func TestDossierSupprimeRepli(t *testing.T) {
	old := pollInterval
	pollInterval = 50 * time.Millisecond
	defer func() { pollInterval = old }()

	parent := t.TempDir()
	dir := filepath.Join(parent, "songs")
	os.Mkdir(dir, 0o755)
	e := newSyncEnv(t, nil)
	e.c.dir, e.dir = dir, dir
	stop := startWatch(t, e.c.Watch)
	defer stop()

	time.Sleep(100 * time.Millisecond) // surveillance en place
	os.Rename(dir, filepath.Join(parent, "ailleurs"))
	os.Mkdir(dir, 0o755)
	os.WriteFile(filepath.Join(dir, "x.cho"), []byte("{title: X}"), 0o644)
	eventually(t, "chanson du dossier recréé", func() bool { return e.title("x") == "X" })
}
