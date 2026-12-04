package main

import (
	"archive/zip"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

func TestArchive(t *testing.T) {
	songs := t.TempDir()
	os.MkdirAll(filepath.Join(songs, ".corbeille"), 0o755)
	files := map[string]string{
		"a.cho":                            "{title: A}\n[G]La\n",
		".corbeille/b-20261204-120000.cho": "{title: B}\n",
	}
	for name, content := range files {
		os.WriteFile(filepath.Join(songs, name), []byte(content), 0o644)
	}
	os.WriteFile(filepath.Join(songs, ".a-123.tmp"), []byte("temporaire"), 0o644)
	os.Symlink("/etc/passwd", filepath.Join(songs, "lien.cho"))

	out := filepath.Join(t.TempDir(), "partitions-2026-12-04.zip")
	n, err := writeArchive(songs, out)
	if err != nil || n != 2 {
		t.Fatalf("archive : %d fichiers, %v", n, err)
	}
	zr, err := zip.OpenReader(out)
	if err != nil {
		t.Fatal(err)
	}
	defer zr.Close()
	var names []string
	for _, f := range zr.File {
		names = append(names, f.Name)
		rc, _ := f.Open()
		b, _ := io.ReadAll(rc)
		rc.Close()
		if string(b) != files[f.Name] {
			t.Errorf("%s : contenu %q", f.Name, b)
		}
	}
	sort.Strings(names)
	if len(names) != 2 || names[0] != ".corbeille/b-20261204-120000.cho" || names[1] != "a.cho" {
		t.Errorf("fichiers du zip : %v", names)
	}
	if left, _ := filepath.Glob(filepath.Join(filepath.Dir(out), ".*.tmp")); len(left) > 0 {
		t.Errorf("temporaire restant : %v", left)
	}
}

func TestArchiveDossierIntrouvable(t *testing.T) {
	outDir := t.TempDir()
	out := filepath.Join(outDir, "x.zip")
	if _, err := writeArchive(filepath.Join(outDir, "absent"), out); err == nil {
		t.Fatal("une erreur est attendue")
	}
	if entries, _ := os.ReadDir(outDir); len(entries) != 0 {
		t.Errorf("aucun fichier ne doit être créé : %v", entries)
	}
}

func TestVersion(t *testing.T) {
	bin := filepath.Join(t.TempDir(), "p")
	for _, c := range []struct{ ldflags, want string }{{"", "dev"}, {"-X main.version=abc1234-dirty", "abc1234-dirty"}} {
		if out, err := exec.Command("go", "build", "-ldflags", c.ldflags, "-o", bin, ".").CombinedOutput(); err != nil {
			t.Fatalf("%v\n%s", err, out)
		}
		out, err := exec.Command(bin, "version").Output()
		if err != nil || strings.TrimSpace(string(out)) != c.want {
			t.Errorf("version = %q %v, attendu %q", out, err, c.want)
		}
	}
}
