// Tests du script de sauvegarde, avec un rclone simulé : « gdrive:chemin »
// désigne un dossier local. Ils exigent bash et les outils GNU (Linux).
package deploy

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"testing"
	"time"
)

const fakeRclone = `#!/usr/bin/env bash
# rclone simulé : remote « gdrive:X » = dossier $FAKE_DRIVE/X
set -euo pipefail
p() { echo "$FAKE_DRIVE/${1#gdrive:}"; }
case "$1" in
  copyto)
    if [[ -n ${FAKE_FAIL:-} ]]; then echo "Failed to copy: réseau injoignable" >&2; exit 1; fi
    mkdir -p "$(dirname "$(p "$3")")"; cp "$2" "$(p "$3")" ;;
  lsf) find "$(p "$3")" -maxdepth 1 -type f -printf '%f\n' ;;
  deletefile) rm "$(p "$2")" ;;
  *) echo "commande inattendue : $*" >&2; exit 1 ;;
esac
`

type env struct {
	t                        *testing.T
	bin, songs, local, drive string
	rclone                   string
}

func newEnv(t *testing.T) *env {
	if runtime.GOOS != "linux" {
		t.Skip("script prévu pour Linux")
	}
	root := t.TempDir()
	e := &env{t: t, bin: filepath.Join(root, "partitions"), songs: filepath.Join(root, "songs"),
		local: filepath.Join(root, "sauvegardes"), drive: filepath.Join(root, "drive"), rclone: filepath.Join(root, "rclone")}
	if out, err := exec.Command("go", "build", "-o", e.bin, "../cmd/partitions").CombinedOutput(); err != nil {
		t.Fatalf("compilation : %v\n%s", err, out)
	}
	os.WriteFile(e.rclone, []byte(fakeRclone), 0o755)
	os.MkdirAll(filepath.Join(e.songs, ".corbeille"), 0o755)
	os.WriteFile(filepath.Join(e.songs, "a.cho"), []byte("{title: A}\n"), 0o644)
	os.MkdirAll(filepath.Join(e.drive, "Partitions", "sauvegardes"), 0o755)
	return e
}

func (e *env) run(extra ...string) (string, error) {
	cmd := exec.Command("bash", "sauvegarde.sh")
	cmd.Env = append(os.Environ(), "PARTITIONS_BIN="+e.bin, "SONGS_DIR="+e.songs, "LOCAL_DIR="+e.local,
		"REMOTE=gdrive:Partitions/sauvegardes", "RCLONE="+e.rclone, "FAKE_DRIVE="+e.drive)
	cmd.Env = append(cmd.Env, extra...)
	out, err := cmd.CombinedOutput()
	return string(out), err
}

func list(t *testing.T, dir string) []string {
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, e := range entries {
		names = append(names, e.Name())
	}
	sort.Strings(names)
	return names
}

var today = "partitions-" + time.Now().Format("2006-01-02") + ".zip"

func TestPremiereSauvegarde(t *testing.T) {
	e := newEnv(t)
	if out, err := e.run(); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	remote := filepath.Join(e.drive, "Partitions", "sauvegardes")
	if got := list(t, e.local); len(got) != 1 || got[0] != today {
		t.Errorf("Pi : %v", got)
	}
	if got := list(t, remote); len(got) != 1 || got[0] != today {
		t.Errorf("Drive : %v", got)
	}
	// Seconde sauvegarde le même jour : remplacée, pas dupliquée.
	if out, err := e.run(); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if got := list(t, remote); len(got) != 1 {
		t.Errorf("même jour : %v", got)
	}
}

func TestConservationDeSept(t *testing.T) {
	e := newEnv(t)
	remote := filepath.Join(e.drive, "Partitions", "sauvegardes")
	os.MkdirAll(e.local, 0o755)
	var old []string
	for d := 7; d >= 1; d-- { // 7 sauvegardes des jours précédents
		old = append(old, "partitions-"+time.Now().AddDate(0, 0, -d).Format("2006-01-02")+".zip")
	}
	for _, dir := range []string{e.local, remote} {
		for _, n := range append(old, "notes.txt", "partitions-manuel.zip") {
			os.WriteFile(filepath.Join(dir, n), []byte("x"), 0o644)
		}
	}
	out, err := e.run()
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	want := append(append([]string{}, old[1:]...), today, "notes.txt", "partitions-manuel.zip")
	sort.Strings(want)
	for name, dir := range map[string]string{"Pi": e.local, "Drive": remote} {
		if got := list(t, dir); strings.Join(got, ",") != strings.Join(want, ",") {
			t.Errorf("%s :\n obtenu  %v\n attendu %v", name, got, want)
		}
	}
	if !strings.Contains(out, "supprimé de Drive : "+old[0]) {
		t.Errorf("la suppression doit être journalisée :\n%s", out)
	}
}

func TestEchecDEnvoiSansSuppression(t *testing.T) {
	e := newEnv(t)
	os.MkdirAll(e.local, 0o755)
	for d := 1; d <= 9; d++ {
		os.WriteFile(filepath.Join(e.local, fmt.Sprintf("partitions-2020-01-%02d.zip", d)), []byte("x"), 0o644)
	}
	out, err := e.run("FAKE_FAIL=1")
	if err == nil {
		t.Fatalf("le script doit échouer quand l'envoi échoue :\n%s", out)
	}
	if !strings.Contains(out, "réseau injoignable") {
		t.Errorf("l'erreur de rclone doit apparaître dans la sortie :\n%s", out)
	}
	if got := list(t, e.local); len(got) != 10 {
		t.Errorf("aucune ancienne sauvegarde ne doit être supprimée, et le zip du jour doit rester : %v", got)
	}
}

func TestKeepInvalide(t *testing.T) {
	e := newEnv(t)
	if out, err := e.run("KEEP=0"); err == nil || !strings.Contains(out, "KEEP") {
		t.Errorf("KEEP=0 doit être refusé :\n%s", out)
	}
}
