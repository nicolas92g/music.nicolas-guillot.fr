package auth

import (
	"errors"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// --- Mot de passe (1.2, 1.3) --------------------------------------------------

func TestValidationLongueur(t *testing.T) {
	if err := ValidateNewPassword("court123"); !errors.Is(err, ErrPasswordTooShort) {
		t.Errorf("8 caractères : erreur = %v, attendu ErrPasswordTooShort", err)
	}
	if err := ValidateNewPassword("éèàçùôîâêûëï"); err != nil {
		t.Errorf("12 caractères accentués : erreur inattendue %v", err)
	}
	if _, err := HashPassword("trop-court"); err == nil {
		t.Error("HashPassword doit refuser un mot de passe trop court")
	}
}

func TestHacheVerifiable(t *testing.T) {
	h, err := HashPassword("un mot de passe solide")
	if err != nil {
		t.Fatal(err)
	}
	if h == "un mot de passe solide" || !CheckPassword([]byte(h), "un mot de passe solide") {
		t.Error("le haché doit vérifier le mot de passe sans le contenir")
	}
	if CheckPassword([]byte(h), "un autre mot de passe") {
		t.Error("un autre mot de passe ne doit pas être accepté")
	}
}

func TestChargementDuFichier(t *testing.T) {
	dir := t.TempDir()
	h, _ := HashPassword("un mot de passe solide")
	valid := filepath.Join(dir, "admin.hash")
	os.WriteFile(valid, []byte(h+"\n"), 0o600)
	corrupt := filepath.Join(dir, "corrompu.hash")
	os.WriteFile(corrupt, []byte("pas un haché"), 0o600)

	got, err := LoadHash(valid)
	if err != nil || !CheckPassword(got, "un mot de passe solide") {
		t.Errorf("fichier valide : %v", err)
	}
	for name, path := range map[string]string{"absent": filepath.Join(dir, "absent"), "corrompu": corrupt, "non configuré": ""} {
		if _, err := LoadHash(path); err == nil {
			t.Errorf("fichier %s : une erreur est attendue", name)
		}
	}
}

// --- Sessions (2.1) ---------------------------------------------------------------

func TestSessions(t *testing.T) {
	s := NewSessions()
	now := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	s.now = func() time.Time { return now }

	token, csrf, expires := s.Create()
	if len(token) < 40 || token == csrf || !expires.Equal(now.Add(30*24*time.Hour)) {
		t.Errorf("session inattendue : %q %q %v", token, csrf, expires)
	}
	if got, ok := s.Get(token); !ok || got != csrf {
		t.Error("la session doit être valide juste après sa création")
	}
	if _, ok := s.Get("inventé"); ok {
		t.Error("un jeton inconnu ne doit pas être accepté")
	}

	now = now.Add(29 * 24 * time.Hour)
	if _, ok := s.Get(token); !ok {
		t.Error("la session doit être valide au bout de 29 jours")
	}
	now = now.Add(2 * 24 * time.Hour) // 31 jours
	if _, ok := s.Get(token); ok {
		t.Error("la session doit avoir expiré au bout de 31 jours")
	}
}

func TestDeconnexion(t *testing.T) {
	s := NewSessions()
	token, _, _ := s.Create()
	s.Delete(token)
	if _, ok := s.Get(token); ok {
		t.Error("une session supprimée ne doit plus être valide")
	}
}

func TestJetonsUniquesEtComparaison(t *testing.T) {
	s := NewSessions()
	a, _, _ := s.Create()
	b, _, _ := s.Create()
	if a == b {
		t.Error("deux sessions ne doivent pas partager un jeton")
	}
	if !SameToken(a, a) || SameToken(a, b) || SameToken("", "") {
		t.Error("SameToken incorrect")
	}
}

// --- Limitation des tentatives (2.2) -------------------------------------------

func TestBlocageApresCinqEchecs(t *testing.T) {
	l := NewLimiter()
	now := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	l.now = func() time.Time { return now }
	for i := 0; i < 4; i++ {
		l.Fail("1.2.3.4")
		now = now.Add(2 * time.Minute)
	}
	if ok, _ := l.Allowed("1.2.3.4"); !ok {
		t.Fatal("4 échecs ne doivent pas bloquer")
	}
	l.Fail("1.2.3.4") // 5e échec en moins de 10 minutes
	if ok, wait := l.Allowed("1.2.3.4"); ok || wait != 15*time.Minute {
		t.Errorf("attendu un blocage de 15 min, obtenu ok=%v attente=%v", ok, wait)
	}
	if ok, _ := l.Allowed("5.6.7.8"); !ok {
		t.Error("une autre adresse ne doit pas être bloquée")
	}
	now = now.Add(15 * time.Minute)
	if ok, _ := l.Allowed("1.2.3.4"); !ok {
		t.Error("le blocage doit être levé au bout de 15 minutes")
	}
}

func TestEchecsEspacesNeBloquentPas(t *testing.T) {
	l := NewLimiter()
	now := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	l.now = func() time.Time { return now }
	for i := 0; i < 10; i++ {
		l.Fail("1.2.3.4")
		now = now.Add(4 * time.Minute) // jamais 5 échecs dans 15 minutes
	}
	if ok, _ := l.Allowed("1.2.3.4"); !ok {
		t.Error("des échecs espacés ne doivent pas bloquer")
	}
}

func TestSuccesEffaceLesEchecs(t *testing.T) {
	l := NewLimiter()
	for i := 0; i < 4; i++ {
		l.Fail("1.2.3.4")
	}
	l.Success("1.2.3.4")
	l.Fail("1.2.3.4")
	if ok, _ := l.Allowed("1.2.3.4"); !ok {
		t.Error("une connexion réussie doit remettre le compteur à zéro")
	}
}

func TestAdresseDuClient(t *testing.T) {
	cases := []struct {
		remote, xff, want string
	}{
		{"127.0.0.1:5000", "203.0.113.7", "203.0.113.7"},          // derrière Caddy
		{"127.0.0.1:5000", "6.6.6.6, 203.0.113.7", "203.0.113.7"}, // valeur forgée ignorée
		{"[::1]:5000", "203.0.113.7", "203.0.113.7"},              // bouclage IPv6
		{"198.51.100.2:5000", "1.1.1.1", "198.51.100.2"},          // en-tête falsifié, accès direct
		{"127.0.0.1:5000", "", "127.0.0.1"},                       // local sans proxy
		{"127.0.0.1:5000", "pas-une-ip", "127.0.0.1"},             // valeur invalide
	}
	for _, c := range cases {
		r := httptest.NewRequest("POST", "/connexion", nil)
		r.RemoteAddr = c.remote
		if c.xff != "" {
			r.Header.Set("X-Forwarded-For", c.xff)
		}
		if got := ClientIP(r); got != c.want {
			t.Errorf("remote=%s xff=%q : %s, attendu %s", c.remote, c.xff, got, c.want)
		}
	}
}

// --- Redirection après connexion (2.3) -------------------------------------------

func TestSuivantLimiteAuSite(t *testing.T) {
	ok := []string{"/", "/chanson/exemple/modifier", "/nouvelle?x=1"}
	for _, n := range ok {
		if got := SafeNext(n); got != n {
			t.Errorf("SafeNext(%q) = %q, attendu inchangé", n, got)
		}
	}
	bad := []string{"//exemple.org", `/\exemple.org`, "https://exemple.org", "", "chanson", "/\t/exemple.org", "/\n/exemple.org"}
	for _, n := range bad {
		if got := SafeNext(n); got != "/" {
			t.Errorf("SafeNext(%q) = %q, attendu /", n, got)
		}
	}
}

func TestChargementFormatEnv(t *testing.T) {
	dir := t.TempDir()
	h, _ := HashPassword("un mot de passe solide")
	formats := map[string]string{
		"simple":      "PARTITIONS_PASSWORD_HASH=" + h + "\n",
		"apostrophes": "# commentaire\nAUTRE=1\n\nPARTITIONS_PASSWORD_HASH='" + h + "'\n",
		"guillemets":  "export PARTITIONS_PASSWORD_HASH=\"" + h + "\"\r\n",
	}
	for name, content := range formats {
		path := filepath.Join(dir, name+".env")
		os.WriteFile(path, []byte(content), 0o600)
		got, err := LoadHash(path)
		if err != nil || !CheckPassword(got, "un mot de passe solide") {
			t.Errorf(".env %s : %v", name, err)
		}
	}
	sans := filepath.Join(dir, "sans.env")
	os.WriteFile(sans, []byte("AUTRE=1\n"), 0o600)
	if _, err := LoadHash(sans); err == nil {
		t.Error("un .env sans PARTITIONS_PASSWORD_HASH doit être refusé")
	}
}
