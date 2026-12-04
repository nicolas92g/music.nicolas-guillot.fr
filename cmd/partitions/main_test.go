package main

import (
	"bytes"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"partitions/internal/auth"
)

func scripted(answers ...string) func(string) (string, error) {
	return func(string) (string, error) {
		a := answers[0]
		answers = answers[1:]
		return a, nil
	}
}

func TestHashPasswordGenere(t *testing.T) {
	var out, errOut bytes.Buffer
	pw := "un mot de passe solide"
	if err := hashPassword(scripted(pw, pw), &out, &errOut); err != nil {
		t.Fatal(err)
	}
	hash := strings.TrimSpace(out.String())
	if !auth.CheckPassword([]byte(hash), pw) {
		t.Errorf("le haché affiché ne vérifie pas le mot de passe : %q", hash)
	}
	if strings.Contains(out.String()+errOut.String(), pw) {
		t.Error("le mot de passe ne doit jamais être affiché")
	}
}

func TestHashPasswordTropCourt(t *testing.T) {
	var out bytes.Buffer
	if err := hashPassword(scripted("8 carac."), &out, io.Discard); err == nil || out.Len() != 0 {
		t.Errorf("un mot de passe de 8 caractères doit être refusé sans haché (err=%v, sortie=%q)", err, out.String())
	}
}

func TestHashPasswordConfirmationDifferente(t *testing.T) {
	var out bytes.Buffer
	if err := hashPassword(scripted("un mot de passe solide", "un autre mot de passe"), &out, io.Discard); err == nil || out.Len() != 0 {
		t.Error("deux saisies différentes doivent être refusées")
	}
}

func TestChargementMotDePasse(t *testing.T) {
	dir := t.TempDir()
	hash, _ := auth.HashPassword("un mot de passe solide")
	valid := filepath.Join(dir, "admin.hash")
	os.WriteFile(valid, []byte(hash+"\n"), 0o600)
	corrupt := filepath.Join(dir, "corrompu.hash")
	os.WriteFile(corrupt, []byte("n'importe quoi\n"), 0o600)

	cases := map[string]struct {
		path    string
		enabled bool
	}{
		"valide":        {valid, true},
		"absent":        {filepath.Join(dir, "absent"), false},
		"corrompu":      {corrupt, false},
		"non configuré": {"", false},
	}
	for name, c := range cases {
		var logs bytes.Buffer
		got := loadPassword(c.path, slog.New(slog.NewTextHandler(&logs, nil)))
		if (got != nil) != c.enabled {
			t.Errorf("%s : édition activée = %v, attendu %v", name, got != nil, c.enabled)
		}
		if !c.enabled && !strings.Contains(logs.String(), "édition désactivée") {
			t.Errorf("%s : un avertissement est attendu, journal = %q", name, logs.String())
		}
	}
}
