package web

import (
	"bytes"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"golang.org/x/crypto/bcrypt"

	"partitions/internal/catalog"
	"partitions/internal/store"
)

const testPassword = "un mot de passe solide"

// Haché calculé une fois, au coût minimal pour accélérer les tests.
var testHash, _ = bcrypt.GenerateFromPassword([]byte(testPassword), bcrypt.MinCost)

type editEnv struct {
	t   *testing.T
	s   *Server
	dir string
}

func newEditEnv(t *testing.T, files map[string]string) *editEnv {
	t.Helper()
	dir := t.TempDir()
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	// Rangement par artiste, comme au démarrage du serveur.
	if _, err := store.New(dir).Tidy(); err != nil {
		t.Fatal(err)
	}
	quiet := slog.New(slog.NewTextHandler(io.Discard, nil))
	cat, err := catalog.Load(dir, quiet)
	if err != nil {
		t.Fatal(err)
	}
	s, err := New(cat, quiet, Options{PasswordHash: testHash, Store: store.New(dir)})
	if err != nil {
		t.Fatal(err)
	}
	return &editEnv{t: t, s: s, dir: dir}
}

// do envoie une requête, avec un cookie de session facultatif.
func (e *editEnv) do(method, path, cookie string, form url.Values) *httptest.ResponseRecorder {
	e.t.Helper()
	var body io.Reader
	if form != nil {
		body = strings.NewReader(form.Encode())
	}
	r := httptest.NewRequest(method, path, body)
	r.RemoteAddr = "192.0.2.10:4000"
	if form != nil {
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	if cookie != "" {
		r.AddCookie(&http.Cookie{Name: sessionCookie, Value: cookie})
	}
	rec := httptest.NewRecorder()
	e.s.ServeHTTP(rec, r)
	return rec
}

// login se connecte et renvoie le cookie de session et le jeton CSRF.
func (e *editEnv) login() (cookie, csrf string) {
	e.t.Helper()
	rec := e.do("POST", "/connexion", "", url.Values{"motdepasse": {testPassword}, "suivant": {"/"}})
	if rec.Code != http.StatusSeeOther {
		e.t.Fatalf("connexion : code %d", rec.Code)
	}
	for _, c := range rec.Result().Cookies() {
		if c.Name == sessionCookie {
			cookie = c.Value
		}
	}
	page := e.do("GET", "/", cookie, nil).Body.String()
	m := regexp.MustCompile(`name="csrf" value="([^"]+)"`).FindStringSubmatch(page)
	if cookie == "" || m == nil {
		e.t.Fatal("cookie ou jeton CSRF introuvable après connexion")
	}
	return cookie, m[1]
}

func (e *editEnv) file(name string) string {
	e.t.Helper()
	path := filepath.Join(e.dir, name)
	if _, err := os.Stat(path); err != nil {
		// Nom seul : fichier rangé dans un dossier d'artiste.
		if found, _ := filepath.Glob(filepath.Join(e.dir, "*", name)); len(found) == 1 {
			path = found[0]
		}
	}
	b, err := os.ReadFile(path)
	if err != nil {
		e.t.Fatal(err)
	}
	return string(b)
}

// editorFields extrait la version du formulaire d'édition.
func (e *editEnv) version(cookie, id string) string {
	e.t.Helper()
	page := e.do("GET", "/"+id+"/modifier", cookie, nil).Body.String()
	m := regexp.MustCompile(`name="version" value="([^"]*)"`).FindStringSubmatch(page)
	if m == nil {
		e.t.Fatal("version introuvable dans l'éditeur")
	}
	return m[1]
}

var exemple = map[string]string{
	"exemple.cho": "# note personnelle\n{title: Exemple}\n{artist: Moi}\n\n[G]La la [C]la\n",
}

// --- authentification ----------------------------------------------------------

func TestEditionDesactiveeSansMotDePasse(t *testing.T) {
	s := newTestServer(t, exemple) // sans Options : lecture seule
	for _, c := range []struct{ method, path string }{
		{"GET", "/connexion"}, {"POST", "/connexion"}, {"GET", "/nouvelle"}, {"POST", "/nouvelle"},
		{"GET", "/moi/exemple/modifier"}, {"POST", "/moi/exemple/modifier"},
		{"POST", "/moi/exemple/supprimer"}, {"POST", "/deconnexion"},
	} {
		rec := httptest.NewRecorder()
		s.ServeHTTP(rec, httptest.NewRequest(c.method, c.path, nil))
		if rec.Code != http.StatusNotFound {
			t.Errorf("%s %s : %d, attendu 404", c.method, c.path, rec.Code)
		}
	}
	if code, body := get(t, s, "/moi/exemple"); code != 200 || strings.Contains(body, "Connexion") {
		t.Error("le site public doit fonctionner, sans lien de connexion")
	}
}

func TestConnexion(t *testing.T) {
	e := newEditEnv(t, exemple)
	rec := e.do("POST", "/connexion", "", url.Values{"motdepasse": {testPassword}, "suivant": {"/moi/exemple/modifier"}})
	if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/moi/exemple/modifier" {
		t.Fatalf("connexion : %d vers %q", rec.Code, rec.Header().Get("Location"))
	}
	c := rec.Result().Cookies()[0]
	if c.Name != sessionCookie || !c.HttpOnly || !c.Secure || c.SameSite != http.SameSiteStrictMode || len(c.Value) < 22 {
		t.Errorf("cookie de session inattendu : %+v", c)
	}
	if c.MaxAge < 29*24*3600 || c.MaxAge > 30*24*3600 {
		t.Errorf("durée du cookie : %d s, attendu 30 jours", c.MaxAge)
	}
}

func TestMotDePasseIncorrect(t *testing.T) {
	e := newEditEnv(t, exemple)
	rec := e.do("POST", "/connexion", "", url.Values{"motdepasse": {"mauvais mot de passe"}})
	if rec.Code != http.StatusUnauthorized || len(rec.Result().Cookies()) != 0 {
		t.Errorf("code %d, cookies %v", rec.Code, rec.Result().Cookies())
	}
	mustContain(t, rec.Body.String(), "Mot de passe incorrect")
}

func TestRedirectionExterneRefusee(t *testing.T) {
	e := newEditEnv(t, exemple)
	rec := e.do("POST", "/connexion", "", url.Values{"motdepasse": {testPassword}, "suivant": {"//exemple.org"}})
	if loc := rec.Header().Get("Location"); loc != "/" {
		t.Errorf("redirection vers %q, attendu /", loc)
	}
}

func TestBlocageApresCinqEchecs(t *testing.T) {
	e := newEditEnv(t, exemple)
	for i := 0; i < 5; i++ {
		e.do("POST", "/connexion", "", url.Values{"motdepasse": {"mauvais"}})
	}
	rec := e.do("POST", "/connexion", "", url.Values{"motdepasse": {testPassword}})
	if rec.Code != http.StatusTooManyRequests || len(rec.Result().Cookies()) != 0 {
		t.Errorf("le bon mot de passe doit être refusé pendant le blocage : %d", rec.Code)
	}
	mustContain(t, rec.Body.String(), "Réessayez dans 15 minutes")
}

func TestPageEditionSansSession(t *testing.T) {
	e := newEditEnv(t, exemple)
	rec := e.do("GET", "/moi/exemple/modifier", "", nil)
	want := "/connexion?suivant=" + url.QueryEscape("/moi/exemple/modifier")
	if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != want {
		t.Fatalf("%d vers %q, attendu %q", rec.Code, rec.Header().Get("Location"), want)
	}
	form := e.do("GET", want, "", nil).Body.String()
	mustContain(t, form, `name="suivant" value="/moi/exemple/modifier"`)
}

func TestActionsSansSessionOuSansJeton(t *testing.T) {
	e := newEditEnv(t, exemple)
	before := e.file("exemple.cho")
	cookie, _ := e.login()
	cases := []struct {
		name, cookie string
		form         url.Values
	}{
		{"sans session", "", url.Values{"texte": {"{title: Pirate}"}, "csrf": {"x"}}},
		{"session inventée", "invente", url.Values{"texte": {"{title: Pirate}"}}},
		{"sans jeton", cookie, url.Values{"texte": {"{title: Pirate}"}, "forcer": {"1"}}},
		{"jeton faux", cookie, url.Values{"texte": {"{title: Pirate}"}, "forcer": {"1"}, "csrf": {"faux"}}},
	}
	for _, c := range cases {
		for _, path := range []string{"/moi/exemple/modifier", "/moi/exemple/supprimer", "/nouvelle"} {
			if rec := e.do("POST", path, c.cookie, c.form); rec.Code != http.StatusForbidden {
				t.Errorf("%s, %s : %d, attendu 403", c.name, path, rec.Code)
			}
		}
	}
	if e.file("exemple.cho") != before {
		t.Error("le fichier ne doit pas avoir changé")
	}
	if files, _ := filepath.Glob(filepath.Join(e.dir, "*", "*.cho")); len(files) != 1 {
		t.Errorf("aucune chanson ne doit avoir été créée : %v", files)
	}
}

func TestDeconnexion(t *testing.T) {
	e := newEditEnv(t, exemple)
	cookie, csrf := e.login()
	if rec := e.do("POST", "/deconnexion", cookie, url.Values{"csrf": {csrf}}); rec.Code != http.StatusSeeOther {
		t.Fatalf("déconnexion : %d", rec.Code)
	}
	rec := e.do("POST", "/moi/exemple/supprimer", cookie, url.Values{"csrf": {csrf}})
	if rec.Code != http.StatusForbidden {
		t.Errorf("ancien cookie après déconnexion : %d, attendu 403", rec.Code)
	}
	if rec := e.do("GET", "/moi/exemple/modifier", cookie, nil); rec.Code != http.StatusSeeOther {
		t.Errorf("la page d'édition doit redemander la connexion : %d", rec.Code)
	}
}

func TestInterfaceSelonConnexion(t *testing.T) {
	e := newEditEnv(t, exemple)
	visitor := e.do("GET", "/moi/exemple", "", nil).Body.String()
	for _, link := range []string{"/modifier", "/supprimer", "/nouvelle", "Déconnexion"} {
		if strings.Contains(visitor, link) {
			t.Errorf("un visiteur ne doit pas voir %q", link)
		}
	}
	mustContain(t, visitor, `href="/connexion?suivant=%2Fmoi%2Fexemple"`)

	cookie, _ := e.login()
	rec := e.do("GET", "/moi/exemple", cookie, nil)
	mustContain(t, rec.Body.String(), `href="/moi/exemple/modifier"`, `href="/moi/exemple/supprimer"`,
		`href="/nouvelle"`, "Déconnexion")
	if strings.Contains(rec.Body.String(), `href="/connexion`) {
		t.Error("l'administrateur connecté ne doit plus voir le lien Connexion")
	}
	if rec.Header().Get("Cache-Control") != "no-store" {
		t.Error("une page d'administrateur ne doit pas être mise en cache")
	}
}

// --- edition-partition --------------------------------------------------------------

func TestOuvertureEditeur(t *testing.T) {
	e := newEditEnv(t, exemple)
	cookie, _ := e.login()
	rec := e.do("GET", "/moi/exemple/modifier", cookie, nil)
	if rec.Code != 200 {
		t.Fatalf("code %d", rec.Code)
	}
	mustContain(t, rec.Body.String(), "# note personnelle\n{title: Exemple}\n{artist: Moi}\n\n[G]La la [C]la\n</textarea>",
		`href="/moi/exemple" data-retour>Annuler`)
	if rec := e.do("GET", "/moi/absente/modifier", cookie, nil); rec.Code != 404 {
		t.Errorf("chanson absente : %d", rec.Code)
	}
}

// TestEditeurVisuel vérifie la page d'édition de l'éditeur visuel : la zone
// de texte reste la donnée envoyée (et suffit sans JavaScript), le script de
// l'éditeur est versionné et ses modules sont servis.
func TestEditeurVisuel(t *testing.T) {
	e := newEditEnv(t, exemple)
	cookie, _ := e.login()
	for _, path := range []string{"/moi/exemple/modifier", "/nouvelle"} {
		body := e.do("GET", path, cookie, nil).Body.String()
		mustContain(t, body, `class="editor" data-editor data-sortie=`, `<div class="raw-text">`, `<textarea id="texte" name="texte"`,
			`<script type="module" src="/static/editor/ui.js?v=`)
	}
	for _, m := range []string{"ui", "model", "lyrics", "syllables", "sync"} {
		rec := e.do("GET", "/static/editor/"+m+".js", "", nil)
		if rec.Code != 200 || !strings.Contains(rec.Header().Get("Content-Type"), "javascript") {
			t.Errorf("module %s : code %d, type %q", m, rec.Code, rec.Header().Get("Content-Type"))
		}
	}
}

// TestMarqueursSynchroInvisibles : les options de l'éditeur visuel,
// enregistrées dans le fichier, n'apparaissent pas sur la page chanson.
func TestMarqueursSynchroInvisibles(t *testing.T) {
	e := newEditEnv(t, map[string]string{"s.cho": "{title: Synchro}\n{artist: Moi}\n{meta: synchro refrains}\n{meta: synchro couplets}\n" +
		"{soc}\n[G]la\n{eoc}\n{sov}\n[C]li\n{eov}\n{chorus}\n"})
	body := e.do("GET", "/moi/s", "", nil).Body.String()
	if !strings.Contains(body, "Synchro") || strings.Contains(body, "synchro") || strings.Contains(body, "refrains") || strings.Contains(body, "couplets") {
		t.Errorf("marqueur visible sur la page :\n%s", body)
	}
}

func TestEnregistrementEtNavigation(t *testing.T) {
	e := newEditEnv(t, exemple)
	cookie, csrf := e.login()
	text := "# note personnelle\r\n{title: L'exemple}\r\n{artist: Lui}\r\n\r\n[G]La la [C]la\r\n"
	rec := e.do("POST", "/moi/exemple/modifier", cookie,
		url.Values{"csrf": {csrf}, "version": {e.version(cookie, "moi/exemple")}, "texte": {text}})
	// Nouvel artiste : le fichier change de dossier (même nom malgré le
	// nouveau titre) et l'administrateur suit la chanson.
	if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/lui/exemple" {
		t.Fatalf("enregistrement : %d vers %q\n%s", rec.Code, rec.Header().Get("Location"), rec.Body)
	}
	if got := e.file("lui/exemple.cho"); got != strings.ReplaceAll(text, "\r\n", "\n") {
		t.Errorf("fichier écrit : %q", got)
	}
	if _, err := os.Stat(filepath.Join(e.dir, "moi")); !os.IsNotExist(err) {
		t.Error("l'ancien dossier, vidé, doit avoir disparu")
	}
	_, body := get(t, e.s, "/lui/exemple")
	mustContain(t, body, "L&#39;exemple")
	if code, _ := get(t, e.s, "/moi/exemple"); code != 404 {
		t.Error("l'ancienne adresse doit répondre 404")
	}
	if code, _ := get(t, e.s, "/artiste/moi"); code != 404 {
		t.Error("la chanson ne doit plus apparaître sous « Moi »")
	}
	_, lui := get(t, e.s, "/artiste/lui")
	mustContain(t, lui, `href="/lui/exemple"`)

	// Nouveau titre seul : ni l'adresse ni le fichier ne changent.
	text = "{title: Encore un autre titre}\n{artist: Lui}\n"
	rec = e.do("POST", "/lui/exemple/modifier", cookie,
		url.Values{"csrf": {csrf}, "version": {e.version(cookie, "lui/exemple")}, "texte": {text}})
	if rec.Header().Get("Location") != "/lui/exemple" || e.file("lui/exemple.cho") != text {
		t.Errorf("titre modifié : vers %q", rec.Header().Get("Location"))
	}
}

func TestValidationAvantEnregistrement(t *testing.T) {
	cases := map[string]struct{ text, want string }{
		"accord invalide":    {"{title: X}\n[Gx#]La\n", "« Gx# »"},
		"notation française": {"{title: X}\n[Solm]La\n", "notation américaine : « Gm »"},
		"titre manquant":     {"{artist: Moi}\n[G]La\n", "Titre manquant"},
	}
	for name, c := range cases {
		e := newEditEnv(t, exemple)
		cookie, csrf := e.login()
		before := e.file("exemple.cho")
		rec := e.do("POST", "/moi/exemple/modifier", cookie,
			url.Values{"csrf": {csrf}, "version": {e.version(cookie, "moi/exemple")}, "texte": {c.text}})
		if rec.Code != http.StatusUnprocessableEntity {
			t.Errorf("%s : code %d", name, rec.Code)
		}
		mustContain(t, rec.Body.String(), c.want, escaped(c.text)+"</textarea>")
		if e.file("exemple.cho") != before {
			t.Errorf("%s : rien ne doit être écrit", name)
		}
	}
}

// escaped échappe un texte comme le fait html/template.
func escaped(s string) string {
	var b bytes.Buffer
	for _, r := range s {
		switch r {
		case '<':
			b.WriteString("&lt;")
		case '>':
			b.WriteString("&gt;")
		case '&':
			b.WriteString("&amp;")
		case '\'':
			b.WriteString("&#39;")
		case '"':
			b.WriteString("&#34;")
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}

func TestConflitPuisForcage(t *testing.T) {
	e := newEditEnv(t, exemple)
	cookie, csrf := e.login()
	phone := e.version(cookie, "moi/exemple") // éditeur ouvert sur le téléphone
	computer := e.version(cookie, "moi/exemple")
	e.do("POST", "/moi/exemple/modifier", cookie,
		url.Values{"csrf": {csrf}, "version": {computer}, "texte": {"{title: Ordinateur}\n{artist: Moi}\n"}})

	rec := e.do("POST", "/moi/exemple/modifier", cookie,
		url.Values{"csrf": {csrf}, "version": {phone}, "texte": {"{title: Téléphone}\n{artist: Moi}\n"}})
	if rec.Code != http.StatusConflict {
		t.Fatalf("conflit : code %d", rec.Code)
	}
	mustContain(t, rec.Body.String(), "a changé depuis", "{title: Téléphone}\n{artist: Moi}\n</textarea>",
		`name="forcer" value="1"`, `href="/moi/exemple/modifier">Recharger`)
	if e.file("exemple.cho") != "{title: Ordinateur}\n{artist: Moi}\n" {
		t.Fatal("le conflit ne doit rien écrire")
	}

	rec = e.do("POST", "/moi/exemple/modifier", cookie,
		url.Values{"csrf": {csrf}, "version": {phone}, "texte": {"{title: Téléphone}\n{artist: Moi}\n"}, "forcer": {"1"}})
	if rec.Code != http.StatusSeeOther || e.file("exemple.cho") != "{title: Téléphone}\n{artist: Moi}\n" {
		t.Errorf("enregistrement forcé : %d, fichier %q", rec.Code, e.file("exemple.cho"))
	}
}

func TestEchecDecriture(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root ignore les droits du dossier")
	}
	e := newEditEnv(t, exemple)
	cookie, csrf := e.login()
	v := e.version(cookie, "moi/exemple")
	os.Chmod(e.dir, 0o555)
	defer os.Chmod(e.dir, 0o755)
	rec := e.do("POST", "/moi/exemple/modifier", cookie,
		url.Values{"csrf": {csrf}, "version": {v}, "texte": {"{title: Nouveau}\n"}})
	if rec.Code != http.StatusInternalServerError {
		t.Errorf("code %d", rec.Code)
	}
	mustContain(t, rec.Body.String(), "L&#39;enregistrement a échoué", "{title: Nouveau}\n</textarea>")
	if !strings.HasPrefix(e.file("exemple.cho"), "# note personnelle") {
		t.Error("l'ancien fichier doit être intact")
	}
}

func TestTailleLimitee(t *testing.T) {
	e := newEditEnv(t, exemple)
	cookie, csrf := e.login()
	before := e.file("exemple.cho")
	huge := "{title: Énorme}\n" + strings.Repeat("la la la la la la la\n", 50000) // ~1 Mio
	rec := e.do("POST", "/moi/exemple/modifier", cookie,
		url.Values{"csrf": {csrf}, "version": {e.version(cookie, "moi/exemple")}, "texte": {huge}})
	if rec.Code != http.StatusRequestEntityTooLarge || e.file("exemple.cho") != before {
		t.Errorf("1 Mio : code %d, fichier modifié : %v", rec.Code, e.file("exemple.cho") != before)
	}
	// Juste au-dessus de 256 Kio, sous la limite du formulaire.
	over := "{title: Gros}\n" + strings.Repeat("a", MaxSongBytes)
	rec = e.do("POST", "/moi/exemple/modifier", cookie,
		url.Values{"csrf": {csrf}, "version": {e.version(cookie, "moi/exemple")}, "texte": {over}})
	if rec.Code != http.StatusRequestEntityTooLarge || e.file("exemple.cho") != before {
		t.Errorf("256 Kio + 14 octets : code %d", rec.Code)
	}
}

func TestCreation(t *testing.T) {
	e := newEditEnv(t, exemple)
	cookie, csrf := e.login()
	form := e.do("GET", "/nouvelle", cookie, nil).Body.String()
	mustContain(t, form, "{title: Titre de la chanson}", `action="/nouvelle"`)

	text := "{title: Été indien}\n{artist: Moi}\n[Am]Tu sais\n"
	rec := e.do("POST", "/nouvelle", cookie, url.Values{"csrf": {csrf}, "texte": {text}})
	if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/moi/ete-indien" {
		t.Fatalf("création : %d vers %q\n%s", rec.Code, rec.Header().Get("Location"), rec.Body)
	}
	if e.file("ete-indien.cho") != text {
		t.Error("contenu du fichier créé")
	}
	rec = e.do("POST", "/nouvelle", cookie, url.Values{"csrf": {csrf}, "texte": {text + "# bis\n"}})
	if rec.Header().Get("Location") != "/moi/ete-indien-2" || e.file("ete-indien.cho") != text {
		t.Errorf("titre déjà pris : %q", rec.Header().Get("Location"))
	}
	if code, _ := get(t, e.s, "/moi/ete-indien-2"); code != 200 {
		t.Error("la nouvelle chanson doit être visible immédiatement")
	}
	_, moi := get(t, e.s, "/artiste/moi")
	mustContain(t, moi, `href="/moi/ete-indien"`, `href="/moi/ete-indien-2"`)

	rec = e.do("POST", "/nouvelle", cookie, url.Values{"csrf": {csrf}, "texte": {"[Solm]Sans titre"}})
	if rec.Code != http.StatusUnprocessableEntity {
		t.Errorf("création invalide : %d", rec.Code)
	}
}

func TestSuppression(t *testing.T) {
	e := newEditEnv(t, exemple)
	cookie, csrf := e.login()
	confirm := e.do("GET", "/moi/exemple/supprimer", cookie, nil)
	mustContain(t, confirm.Body.String(), "Supprimer « Exemple »", ".corbeille", `action="/moi/exemple/supprimer"`)

	rec := e.do("POST", "/moi/exemple/supprimer", cookie, url.Values{"csrf": {csrf}})
	if rec.Code != http.StatusSeeOther {
		t.Fatalf("suppression : %d", rec.Code)
	}
	if code, _ := get(t, e.s, "/moi/exemple"); code != 404 {
		t.Error("la chanson doit répondre 404")
	}
	if _, home := get(t, e.s, "/"); strings.Contains(home, "/moi/exemple") {
		t.Error("la chanson ne doit plus apparaître dans la navigation")
	}
	trashed, _ := filepath.Glob(filepath.Join(e.dir, ".corbeille", "moi", "exemple-2*.cho"))
	if len(trashed) != 1 {
		t.Errorf("fichier attendu dans la corbeille : %v", trashed)
	}
	// Restauration manuelle puis redémarrage.
	os.Rename(trashed[0], filepath.Join(e.dir, "exemple.cho"))
	restarted := newEditEnv(t, map[string]string{"exemple.cho": e.file("exemple.cho")})
	if code, _ := get(t, restarted.s, "/moi/exemple"); code != 200 {
		t.Error("la chanson restaurée doit réapparaître après redémarrage")
	}
}

// TestEditeurStylesExistants vérifie que l'éditeur reçoit la liste des styles
// déjà utilisés (sans le groupe « Sans style »), pour la liste déroulante.
func TestEditeurStylesExistants(t *testing.T) {
	e := newEditEnv(t, map[string]string{
		"a.cho": "{title: A}\n{artist: Moi}\n{meta: style rock}\n{meta: style Chanson française}\n",
		"b.cho": "{title: B}\n{artist: Moi}\n{meta: style folk}\n",
		"c.cho": "{title: C}\n{artist: Moi}\n",
	})
	cookie, _ := e.login()
	for _, path := range []string{"/moi/a/modifier", "/nouvelle"} {
		body := e.do("GET", path, cookie, nil).Body.String()
		mustContain(t, body, `<datalist id="styles-connus">`, `<option value="Chanson française">`,
			`<option value="folk">`, `<option value="rock">`)
		if strings.Contains(body, catalog.NoStyleName) {
			t.Errorf("%s : le groupe « %s » ne doit pas être proposé", path, catalog.NoStyleName)
		}
	}
}

// Sur le réseau local, le site est servi en HTTP simple à l'adresse IP du Pi :
// le cookie de session ne peut pas y être Secure, sinon le navigateur le
// refuse. Il le reste dans tous les autres cas, même si l'en-tête vient
// d'ailleurs que du proxy local.
func TestConnexionHTTPLocal(t *testing.T) {
	e := newEditEnv(t, exemple)
	cases := []struct {
		remote, proto string
		secure        bool
	}{
		{"127.0.0.1:5000", "http", false},
		{"127.0.0.1:5000", "https", true},
		{"127.0.0.1:5000", "", true},
		{"192.0.2.10:4000", "http", true},
	}
	for _, c := range cases {
		form := url.Values{"motdepasse": {testPassword}, "suivant": {"/"}}
		r := httptest.NewRequest("POST", "/connexion", strings.NewReader(form.Encode()))
		r.RemoteAddr = c.remote
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		if c.proto != "" {
			r.Header.Set("X-Forwarded-Proto", c.proto)
			r.Header.Set("X-Forwarded-For", "192.168.1.20")
		}
		rec := httptest.NewRecorder()
		e.s.ServeHTTP(rec, r)
		cookies := rec.Result().Cookies()
		if rec.Code != http.StatusSeeOther || len(cookies) == 0 {
			t.Fatalf("%s %q : %d", c.remote, c.proto, rec.Code)
		}
		if cookies[0].Secure != c.secure {
			t.Errorf("%s %q : Secure = %v, attendu %v", c.remote, c.proto, cookies[0].Secure, c.secure)
		}
	}
}

// TestSortieEnArriereFond : envoyés par navigation.js (Accept JSON), les
// formulaires réussis renvoient l'adresse de destination au lieu d'une
// redirection ; les échecs gardent leur page HTML. Les formulaires et leurs
// liens « Annuler » portent les attributs lus par le script.
func TestSortieEnArriereFond(t *testing.T) {
	e := newEditEnv(t, map[string]string{"a.cho": "{title: A}\n{artist: Moi}\n[C]la\n"})
	cookie, csrf := e.login()
	send := func(method, path string, form url.Values) *httptest.ResponseRecorder {
		t.Helper()
		r := httptest.NewRequest(method, path, strings.NewReader(form.Encode()))
		r.RemoteAddr = "192.0.2.10:4000"
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		r.Header.Set("Accept", "application/json")
		r.AddCookie(&http.Cookie{Name: sessionCookie, Value: cookie})
		rec := httptest.NewRecorder()
		e.s.ServeHTTP(rec, r)
		return rec
	}
	expect := func(rec *httptest.ResponseRecorder, want string) {
		t.Helper()
		if rec.Code != http.StatusOK || !strings.Contains(rec.Header().Get("Content-Type"), "application/json") || strings.TrimSpace(rec.Body.String()) != `{"suite":"`+want+`"}` {
			t.Fatalf("réponse %d %q %q, attendu la suite %s", rec.Code, rec.Header().Get("Content-Type"), rec.Body.String(), want)
		}
	}

	page := e.do("GET", "/moi/a/modifier", cookie, nil).Body.String()
	for _, want := range []string{`data-sortie="/moi/a"`, `<a href="/moi/a" data-retour>Annuler</a>`, `navigation.js`} {
		if !strings.Contains(page, want) {
			t.Errorf("éditeur sans %s", want)
		}
	}
	if page := e.do("GET", "/nouvelle", cookie, nil).Body.String(); !strings.Contains(page, `data-sortie=""`) {
		t.Error("nouvelle chanson : data-sortie vide attendu (la destination remplace le formulaire)")
	}
	if page := e.do("GET", "/moi/a/supprimer", cookie, nil).Body.String(); !strings.Contains(page, `data-sortie="/moi/a"`) || !strings.Contains(page, `data-retour>Annuler`) {
		t.Error("confirmation de suppression sans data-sortie ni data-retour")
	}

	// Modification réussie.
	expect(send("POST", "/moi/a/modifier", url.Values{"csrf": {csrf}, "version": {e.version(cookie, "moi/a")}, "texte": {"{title: A}\n{artist: Moi}\n[G]la\n"}}), "/moi/a")
	// Échec : page HTML de l'éditeur, code d'erreur.
	rec := send("POST", "/moi/a/modifier", url.Values{"csrf": {csrf}, "version": {"perimee"}, "texte": {"{title: A}\n[D]la\n"}})
	if rec.Code != http.StatusConflict || !strings.Contains(rec.Header().Get("Content-Type"), "text/html") {
		t.Fatalf("conflit : %d %q, attendu la page HTML", rec.Code, rec.Header().Get("Content-Type"))
	}
	// Création, puis suppression.
	expect(send("POST", "/nouvelle", url.Values{"csrf": {csrf}, "texte": {"{title: B}\n{artist: Moi}\n[C]x\n"}}), "/moi/b")
	expect(send("POST", "/moi/b/supprimer", url.Values{"csrf": {csrf}}), "/")
	// Sans script : redirection, comme avant.
	if rec := e.do("POST", "/nouvelle", cookie, url.Values{"csrf": {csrf}, "texte": {"{title: C}\n{artist: Moi}\n[C]x\n"}}); rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/moi/c" {
		t.Fatalf("formulaire classique : %d %q", rec.Code, rec.Header().Get("Location"))
	}
}
