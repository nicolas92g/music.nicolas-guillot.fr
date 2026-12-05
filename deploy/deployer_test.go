package deploy

import (
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
)

// Faux Pi : ssh et scp exécutent en local, systemctl lance vraiment le
// binaire installé (sauf s'il annonce la version « casse »).
const fakeSSH = `#!/usr/bin/env bash
while [[ $1 == -* ]]; do shift; done
shift   # hôte
exec bash -c "$*"
`

const fakeSCP = `#!/usr/bin/env bash
args=(); for a in "$@"; do [[ $a == -* ]] || args+=("$a"); done
dest=${args[-1]#*:}; unset 'args[-1]'
cp "${args[@]}" "$dest"
`

const fakeSystemctl = `#!/usr/bin/env bash
set -u
echo "$*" >> "$FAKE_STATE/systemctl.log"
pidf=$FAKE_STATE/pid
alive() { [[ -f $pidf ]] && kill -0 "$(cat "$pidf")" 2>/dev/null; }
case $1 in
  restart)
    if alive; then
      pid=$(cat "$pidf"); kill "$pid"
      for i in $(seq 50); do kill -0 "$pid" 2>/dev/null || break; sleep 0.1; done
    fi
    rm -f "$pidf"
    [[ $("$FAKE_PREFIX/partitions" version) == casse ]] && exit 0   # démarre… et ne répond pas
    cd "$FAKE_PREFIX"
    setsid "$FAKE_PREFIX/partitions" -addr "127.0.0.1:$FAKE_PORT" -songs "$FAKE_PREFIX/songs" \
      >> "$FAKE_STATE/server.log" 2>&1 < /dev/null &
    echo $! > "$pidf" ;;
  is-active) alive ;;
  *) ;;
esac
`

type pi struct {
	t                                   *testing.T
	root, prefix, state, units, sudoers string
	port                                int
}

func newPi(t *testing.T) *pi {
	if testing.Short() {
		t.Skip("déploiement simulé : long, ignoré avec -short (tests lancés par deployer.sh)")
	}
	if runtime := os.Getenv("GOOS"); runtime != "" && runtime != "linux" {
		t.Skip("script prévu pour Linux")
	}
	root := t.TempDir()
	p := &pi{t: t, root: root, prefix: filepath.Join(root, "opt", "partitions"), state: filepath.Join(root, "etat"),
		units: filepath.Join(root, "systemd"), sudoers: filepath.Join(root, "sudoers.d")}
	for _, d := range []string{p.state, p.units, p.sudoers, filepath.Join(root, "bin"), filepath.Join(root, "home")} {
		os.MkdirAll(d, 0o755)
	}
	for name, body := range map[string]string{"ssh": fakeSSH, "scp": fakeSCP, "systemctl": fakeSystemctl} {
		os.WriteFile(filepath.Join(root, "bin", name), []byte(body), 0o755)
	}
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	p.port = l.Addr().(*net.TCPAddr).Port
	l.Close()
	t.Cleanup(func() {
		if b, err := os.ReadFile(filepath.Join(p.state, "pid")); err == nil {
			if pid, err := strconv.Atoi(strings.TrimSpace(string(b))); err == nil {
				syscall.Kill(pid, syscall.SIGTERM)
			}
		}
	})
	return p
}

// deploy lance deployer.sh depuis une copie du dépôt dont le songs/ et le .env
// sont ceux du test (le vrai dépôt n'est pas touché).
func (p *pi) deploy(version string, args ...string) (string, error) {
	bin := filepath.Join(p.root, "bin")
	visudo := "/usr/sbin/visudo" // vraie vérification de la règle sudo si disponible
	if _, err := os.Stat(visudo); err != nil {
		visudo = "true"
	}
	cmd := exec.Command("bash", append([]string{"deployer.sh", "--sans-tests"}, args...)...)
	cmd.Env = append(os.Environ(),
		"SSH="+bin+"/ssh", "SCP="+bin+"/scp", "SYSTEMCTL="+bin+"/systemctl", "SUDO=",
		"JOURNALCTL=true", "VISUDO="+visudo, "UNIT_DIR="+p.units, "SUDOERS_DIR="+p.sudoers,
		"PREFIX="+p.prefix, "PORT="+strconv.Itoa(p.port), "VERSION="+version, "HOME="+filepath.Join(p.root, "home"),
		"FAKE_STATE="+p.state, "FAKE_PREFIX="+p.prefix, "FAKE_PORT="+strconv.Itoa(p.port))
	out, err := cmd.CombinedOutput()
	return string(out), err
}

func (p *pi) get(t *testing.T, path string) (int, string) {
	resp, err := http.Get("http://127.0.0.1:" + strconv.Itoa(p.port) + path)
	if err != nil {
		t.Fatalf("le site ne répond pas : %v", err)
	}
	defer resp.Body.Close()
	b := make([]byte, 1<<20)
	n, _ := resp.Body.Read(b)
	return resp.StatusCode, string(b[:n])
}

func (p *pi) version(t *testing.T) string {
	out, err := exec.Command(filepath.Join(p.prefix, "partitions"), "version").Output()
	if err != nil {
		t.Fatal(err)
	}
	return strings.TrimSpace(string(out))
}

// snapshot : contenu de tous les fichiers sous dir (chemin relatif → contenu).
func snapshot(t *testing.T, dir string) map[string]string {
	m := map[string]string{}
	filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err == nil && info.Mode().IsRegular() {
			b, _ := os.ReadFile(path)
			rel, _ := filepath.Rel(dir, path)
			m[rel] = string(b)
		}
		return nil
	})
	return m
}

// countSongs compte les .cho d'un dossier de partitions, à la racine et dans
// les dossiers d'artiste (corbeille exclue).
func countSongs(dir string) int {
	a, _ := filepath.Glob(filepath.Join(dir, "*.cho"))
	b, _ := filepath.Glob(filepath.Join(dir, "*", "*.cho"))
	return len(a) + len(b)
}

func TestInstallationPuisRedeploiement(t *testing.T) {
	p := newPi(t)
	out, err := p.deploy("v1", "--installer", "pi@test")
	if err != nil {
		t.Fatalf("installation : %v\n%s", err, out)
	}
	if code, _ := p.get(t, "/"); code != 200 || p.version(t) != "v1" {
		t.Fatalf("après installation : %d, version %q\n%s", code, p.version(t), out)
	}
	for _, u := range []string{"partitions.service", "partitions-sauvegarde.service", "partitions-sauvegarde.timer"} {
		b, err := os.ReadFile(filepath.Join(p.units, u))
		if err != nil || strings.Contains(string(b), "/home/pi") || strings.Contains(string(b), "=/opt/partitions") {
			t.Errorf("%s non installée ou non adaptée : %v\n%s", u, err, b)
		}
	}
	me, _ := exec.Command("id", "-un").Output()
	unit, _ := os.ReadFile(filepath.Join(p.units, "partitions.service"))
	if !strings.Contains(string(unit), "User="+strings.TrimSpace(string(me))+"\n") {
		t.Errorf("utilisateur non adapté :\n%s", unit)
	}
	rule, err := os.ReadFile(filepath.Join(p.sudoers, "partitions"))
	if err != nil || !strings.Contains(string(rule), "NOPASSWD:") || !strings.HasSuffix(strings.TrimSpace(string(rule)), "is-active partitions") {
		t.Errorf("règle sudo : %v %q", err, rule)
	}
	log, _ := os.ReadFile(filepath.Join(p.state, "systemctl.log"))
	if !strings.Contains(string(log), "enable --now partitions-sauvegarde.timer") {
		t.Errorf("minuteur non activé :\n%s", log)
	}
	if _, err := os.Stat(filepath.Join(p.prefix, ".deploiement")); !os.IsNotExist(err) {
		t.Error("le dossier de transit doit être supprimé")
	}

	// Données présentes sur le Pi, puis redéploiement : elles ne bougent pas.
	songs := filepath.Join(p.prefix, "songs")
	os.MkdirAll(filepath.Join(songs, ".corbeille", "moi"), 0o755)
	os.MkdirAll(filepath.Join(songs, "moi"), 0o755)
	os.WriteFile(filepath.Join(songs, "moi", "sur-le-pi.cho"), []byte("{title: Sur le Pi}\n{artist: Moi}\n"), 0o644)
	os.WriteFile(filepath.Join(songs, ".corbeille", "moi", "x-20261204-120000.cho"), []byte("{title: X}\n"), 0o644)
	os.WriteFile(filepath.Join(p.prefix, ".env"), []byte("PARTITIONS_PASSWORD_HASH='secret-du-pi'\n"), 0o600)
	os.WriteFile(filepath.Join(p.prefix, "sauvegardes", "partitions-2026-12-03.zip"), []byte("zip"), 0o644)
	before := snapshot(t, p.prefix)

	out, err = p.deploy("v2", "pi@test")
	if err != nil {
		t.Fatalf("redéploiement : %v\n%s", err, out)
	}
	if p.version(t) != "v2" || !strings.Contains(out, "en ligne : version v2") {
		t.Errorf("version %q\n%s", p.version(t), out)
	}
	if _, body := p.get(t, "/"); !strings.Contains(body, "Sur le Pi") {
		t.Error("la chanson du Pi doit être servie")
	}
	after := snapshot(t, p.prefix)
	for name, content := range before {
		if strings.HasPrefix(name, "songs/") || strings.HasPrefix(name, "sauvegardes/") || name == ".env" {
			if after[name] != content {
				t.Errorf("%s modifié par le déploiement", name)
			}
		}
	}
	if old, ok := after["partitions.old"]; !ok || old != before["partitions"] {
		t.Error("partitions.old doit être le binaire précédent")
	}
}

func TestRetourArriere(t *testing.T) {
	p := newPi(t)
	if out, err := p.deploy("v1", "--installer", "pi@test"); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	out, err := p.deploy("casse", "pi@test")
	if err == nil {
		t.Fatalf("le déploiement d'une version qui ne répond pas doit échouer :\n%s", out)
	}
	if !strings.Contains(out, "ne répond pas") || !strings.Contains(out, "retour arrière : version v1") {
		t.Errorf("sortie :\n%s", out)
	}
	if code, _ := p.get(t, "/"); code != 200 || p.version(t) != "v1" {
		t.Errorf("v1 doit être de nouveau en ligne : %d %q", code, p.version(t))
	}
}

func TestCopieDesPartitions(t *testing.T) {
	p := newPi(t)
	// Le dépôt n'a pas forcément de songs/ : on en fournit un temporaire via un lien.
	if _, err := os.Stat("../songs"); err != nil {
		t.Skip("pas de dossier songs/ local")
	}
	n := countSongs("../songs")
	out, err := p.deploy("v1", "--installer", "--avec-partitions", "pi@test")
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	// Le serveur les a rangées par artiste au démarrage : on compte les deux
	// niveaux.
	if got := countSongs(filepath.Join(p.prefix, "songs")); got != n {
		t.Errorf("%d partitions copiées, attendu %d", got, n)
	}
	// Seconde demande : le Pi a des partitions, refus sans rien toucher.
	os.MkdirAll(filepath.Join(p.prefix, "songs", "_inconnu"), 0o755)
	os.WriteFile(filepath.Join(p.prefix, "songs", "_inconnu", "propre-au-pi.cho"), []byte("{title: Pi}\n"), 0o644)
	before := snapshot(t, filepath.Join(p.prefix, "songs"))
	out, err = p.deploy("v2", "--avec-partitions", "pi@test")
	if err == nil || !strings.Contains(out, "Refus") {
		t.Fatalf("la copie doit être refusée :\n%s", out)
	}
	if after := snapshot(t, filepath.Join(p.prefix, "songs")); len(after) != len(before) || p.version(t) != "v1" {
		t.Errorf("rien ne doit changer : %d → %d fichiers, version %q", len(before), len(after), p.version(t))
	}
}

func TestCompilationEnEchecRienEnvoye(t *testing.T) {
	p := newPi(t)
	cmd := exec.Command("bash", "-c", "GOFLAGS=-mod=invalide bash deployer.sh --sans-tests pi@test")
	cmd.Env = append(os.Environ(), "SSH="+filepath.Join(p.root, "bin", "ssh"), "PREFIX="+p.prefix)
	if out, err := cmd.CombinedOutput(); err == nil {
		t.Fatalf("la compilation doit échouer :\n%s", out)
	}
	if _, err := os.Stat(p.prefix); !os.IsNotExist(err) {
		t.Error("rien ne doit être créé sur le Pi")
	}
}

func TestPiNonInstalle(t *testing.T) {
	p := newPi(t)
	out, err := p.deploy("v1", "pi@test")
	if err == nil || !strings.Contains(out, "--installer") {
		t.Errorf("un Pi sans installation doit renvoyer vers --installer :\n%s", out)
	}
}
