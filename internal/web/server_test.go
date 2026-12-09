package web

import (
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"partitions/internal/catalog"
	"partitions/internal/chordpro"
	"partitions/internal/store"
)

func newTestServer(t *testing.T, files map[string]string) *Server {
	t.Helper()
	dir := t.TempDir()
	for name, content := range files {
		os.MkdirAll(filepath.Dir(filepath.Join(dir, name)), 0o755)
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
	s, err := New(cat, quiet, Options{})
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func get(t *testing.T, s *Server, path string) (int, string) {
	t.Helper()
	rec := httptest.NewRecorder()
	s.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
	return rec.Code, rec.Body.String()
}

func mustContain(t *testing.T, body string, parts ...string) {
	t.Helper()
	for _, p := range parts {
		if !strings.Contains(body, p) {
			t.Errorf("la page devrait contenir %q", p)
		}
	}
}

var sample = map[string]string{
	"avec-capo.cho": `{title: Avec capo}
{artist: Moi}
{meta: style folk}
{meta: style rock}
{capo: 2}
{key: A}
{start_of_grid: Intro}
| G . . . | Em . . . |
{end_of_grid}
{start_of_verse: Couplet 1}
Quand le so[Em]leil
{end_of_verse}
{start_of_chorus: Refrain}
[C]Souffle
{end_of_chorus}
{comment: Arpèges}
`,
	"sans-capo.cho": "{title: Sans capo}\n{artist: moi }\nLa la la\n",
	"orpheline.cho": "{title: Été indien}\n[G]Hum\n",
}

// --- 4.3 Page chanson -------------------------------------------------------

func TestPageChanson(t *testing.T) {
	s := newTestServer(t, sample)
	code, body := get(t, s, "/moi/avec-capo")
	if code != http.StatusOK {
		t.Fatalf("statut %d", code)
	}
	mustContain(t, body,
		"<h1>Avec capo</h1>",
		`href="/artiste/moi">Moi</a>`,
		`href="/style/folk">folk</a>`, `href="/style/rock">rock</a>`,
		"Capo 2",
		`data-key="A"`,
		`<section class="block grid"><h2 data-r="0">Intro</h2>`,
		`<div class="grid-row" data-r="1">`,
		`<section class="block verse"><h2 data-r="2">Couplet 1</h2>`,
		`<section class="block chorus"><h2 data-r="4">Refrain</h2>`,
		`<p class="comment" data-r="6">Arpèges</p>`,
		`data-chord="Em"`,
	)
}

func TestChansonSansCapo(t *testing.T) {
	s := newTestServer(t, sample)
	_, body := get(t, s, "/moi/sans-capo")
	if strings.Contains(body, "Capo") {
		t.Error("aucune indication de capo ne doit être affichée")
	}
	if strings.Contains(body, "data-key") {
		t.Error("aucune tonalité ne doit être affichée")
	}
}

func TestCapoSansModificationDesAccords(t *testing.T) {
	s := newTestServer(t, sample)
	_, body := get(t, s, "/moi/avec-capo")
	// Le capo est purement informatif : les accords sont ceux du fichier.
	mustContain(t, body, `data-chord="G">G<`, `data-chord="C">C<`)
}

func TestChansonInexistante(t *testing.T) {
	s := newTestServer(t, sample)
	code, body := get(t, s, "/_inconnu/inconnue")
	if code != http.StatusNotFound {
		t.Errorf("statut %d, attendu 404", code)
	}
	mustContain(t, body, "introuvable")
}

func TestEnTetesDeSecurite(t *testing.T) {
	s := newTestServer(t, sample)
	rec := httptest.NewRecorder()
	s.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	if rec.Header().Get("X-Content-Type-Options") != "nosniff" || rec.Header().Get("Content-Security-Policy") == "" {
		t.Errorf("en-têtes manquants : %v", rec.Header())
	}
}

func TestEchappementHTML(t *testing.T) {
	s := newTestServer(t, map[string]string{"x.cho": "{title: <script>alert(1)</script>}\n[G]<b>gras</b>\n"})
	_, body := get(t, s, "/_inconnu/x")
	if strings.Contains(body, "<script>alert") || strings.Contains(body, "<b>gras") {
		t.Error("le contenu du fichier doit être échappé")
	}
}

// --- 4.4 Découpage en mots insécables --------------------------------------

func TestDecoupageEnMots(t *testing.T) {
	segs := []chordpro.Segment{{Text: "Quand le so"}, {Chord: "Em", Text: "leil brille"}}
	got := splitWords(segs)
	want := [][]chordpro.Segment{
		{{Text: "Quand"}},
		{{Text: "le"}},
		{{Text: "so"}, {Chord: "Em", Text: "leil"}},
		{{Text: "brille"}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("mots = %+v\nattendu %+v", got, want)
	}
}

func TestDecoupageAccordSurEspaceEtFinDeLigne(t *testing.T) {
	segs := []chordpro.Segment{{Chord: "G", Text: " Oh"}, {Chord: "D"}}
	got := splitWords(segs)
	want := [][]chordpro.Segment{{{Chord: "G"}}, {{Text: "Oh"}, {Chord: "D"}}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("mots = %+v\nattendu %+v", got, want)
	}
}

// --- 4.5 Navigation ---------------------------------------------------------

func TestAccueil(t *testing.T) {
	s := newTestServer(t, sample)
	code, body := get(t, s, "/")
	if code != http.StatusOK {
		t.Fatalf("statut %d", code)
	}
	mustContain(t, body, `href="/artistes"`, `href="/styles"`, `href="/_inconnu/orpheline"`)
	// Liste complète, après la sélection au hasard : tri alphabétique sans
	// tenir compte des accents ni de la casse.
	_, list, ok := strings.Cut(body, `id="toutes"`)
	if !ok {
		t.Fatal("liste complète absente")
	}
	a, b, c := strings.Index(list, "Avec capo"), strings.Index(list, "Sans capo"), strings.Index(list, "Été indien")
	if !(a >= 0 && a < c && c < b) {
		t.Errorf("ordre inattendu : Avec=%d Été=%d Sans=%d", a, c, b)
	}
}

func TestAccueilSelection(t *testing.T) {
	files := map[string]string{}
	for i := range 10 {
		files[fmt.Sprintf("c%d.cho", i)] = fmt.Sprintf("{title: Chanson %d}\n{artist: Artiste %d}\n{meta: style Style %d}\n", i, i%8, i%3)
	}
	s := newTestServer(t, files)
	r := httptest.NewRequest("GET", "/", nil)
	rec := httptest.NewRecorder()
	s.ServeHTTP(rec, r)
	body := rec.Body.String()
	if rec.Header().Get("Cache-Control") != "no-store" {
		t.Error("la sélection au hasard ne doit pas être gardée en cache")
	}
	mustContain(t, body, "10 chansons", `href="/artistes">8 artistes</a>`, `href="/styles">3 styles</a>`,
		`href="/hasard"`, "Au hasard", "Tous les artistes →")
	section := func(id string) string {
		_, after, _ := strings.Cut(body, `id="`+id+`"`)
		before, _, _ := strings.Cut(after, "</section>")
		return before
	}
	if n := strings.Count(section("h-hasard"), "<li>"); n != homeSongs {
		t.Errorf("%d chansons au hasard, attendu %d", n, homeSongs)
	}
	if n := strings.Count(section("h-artistes"), `class="name"`); n != homeArtists {
		t.Errorf("%d artistes au hasard, attendu %d", n, homeArtists)
	}
	// Styles : les plus fournis en tête (Style 0 : 4 chansons ; 1 et 2 : 3).
	st := section("h-styles")
	if i0, i1 := strings.Index(st, "Style 0"), strings.Index(st, "Style 1"); i0 < 0 || i1 < i0 {
		t.Errorf("styles : %s", st)
	}
}

func TestChansonAuHasard(t *testing.T) {
	s := newTestServer(t, sample)
	seen := map[string]bool{}
	for range 30 {
		rec := httptest.NewRecorder()
		s.ServeHTTP(rec, httptest.NewRequest("GET", "/hasard", nil))
		loc := rec.Header().Get("Location")
		if rec.Code != http.StatusSeeOther || rec.Header().Get("Cache-Control") != "no-store" {
			t.Fatalf("hasard : %d %q", rec.Code, loc)
		}
		if code, _ := get(t, s, loc); code != http.StatusOK {
			t.Fatalf("%s : %d", loc, code)
		}
		seen[loc] = true
	}
	if len(seen) < 2 {
		t.Errorf("toujours la même chanson : %v", seen)
	}
	empty := newTestServer(t, map[string]string{})
	rec := httptest.NewRecorder()
	empty.ServeHTTP(rec, httptest.NewRequest("GET", "/hasard", nil))
	if rec.Header().Get("Location") != "/" {
		t.Errorf("sans chanson : %q", rec.Header().Get("Location"))
	}
}

func TestListeDesArtistes(t *testing.T) {
	s := newTestServer(t, sample)
	_, body := get(t, s, "/artistes")
	mustContain(t, body, `href="/artiste/moi">Moi <span class="n">(2)</span>`,
		`href="/artiste/_inconnu">Artiste inconnu <span class="n">(1)</span>`)
	if strings.Index(body, "/artiste/moi") > strings.Index(body, "/artiste/_inconnu") {
		t.Error("« Artiste inconnu » doit être en dernier")
	}
}

func TestPageArtiste(t *testing.T) {
	s := newTestServer(t, sample)
	code, body := get(t, s, "/artiste/moi")
	if code != http.StatusOK {
		t.Fatalf("statut %d", code)
	}
	mustContain(t, body, "<h1>Moi</h1>", "/moi/avec-capo", "/moi/sans-capo")
	if strings.Contains(body, "/_inconnu/orpheline") {
		t.Error("la page de l'artiste ne doit lister que ses chansons")
	}
}

func TestStyles(t *testing.T) {
	s := newTestServer(t, sample)
	_, body := get(t, s, "/styles")
	mustContain(t, body, `href="/style/folk">folk <span class="n">(1)</span>`,
		`href="/style/rock">rock <span class="n">(1)</span>`,
		`href="/style/_sans-style">Sans style <span class="n">(2)</span>`)
	for _, path := range []string{"/style/folk", "/style/rock"} {
		_, page := get(t, s, path)
		mustContain(t, page, "/moi/avec-capo")
	}
}

func TestRegroupementInconnu(t *testing.T) {
	s := newTestServer(t, sample)
	if code, _ := get(t, s, "/style/jazz"); code != http.StatusNotFound {
		t.Errorf("statut %d, attendu 404", code)
	}
}

func TestRessourcesStatiques(t *testing.T) {
	s := newTestServer(t, sample)
	for _, p := range []string{"/static/style.css", "/static/transpose.js", "/static/song.js"} {
		if code, _ := get(t, s, p); code != http.StatusOK {
			t.Errorf("%s : statut %d", p, code)
		}
	}
}

func TestRessourcesVersionnees(t *testing.T) {
	s := newTestServer(t, sample)
	_, body := get(t, s, "/moi/avec-capo")
	m := regexp.MustCompile(`href="/static/style\.css\?v=([0-9a-f]{12})"`).FindStringSubmatch(body)
	if m == nil || !strings.Contains(body, `src="/static/song.js?v=`+m[1]+`"`) {
		t.Fatal("les ressources doivent être appelées avec une URL versionnée")
	}
	cache := func(path string, header ...string) (int, string) {
		r := httptest.NewRequest(http.MethodGet, path, nil)
		if len(header) == 2 {
			r.Header.Set(header[0], header[1])
		}
		rec := httptest.NewRecorder()
		s.ServeHTTP(rec, r)
		return rec.Code, rec.Header().Get("Cache-Control")
	}
	if _, cc := cache("/static/style.css?v=" + m[1]); !strings.Contains(cc, "immutable") {
		t.Errorf("URL versionnée : Cache-Control %q", cc)
	}
	if _, cc := cache("/static/transpose.js"); cc != "no-cache" {
		t.Errorf("URL non versionnée : Cache-Control %q", cc)
	}
	if code, _ := cache("/static/transpose.js", "If-None-Match", `"`+m[1]+`"`); code != http.StatusNotModified {
		t.Errorf("revalidation d'une ressource inchangée : %d, attendu 304", code)
	}
}

// --- Accords invalides -------------------------------------------------------

func TestAccordInvalideSignaleSansDataChord(t *testing.T) {
	s := newTestServer(t, map[string]string{
		"faute.cho": "{title: Faute}\n{key: Sol}\n[Gm]Un [Solm]deux [N.C.]trois\n{start_of_grid: Intro}\n| G . . . | Fa . . . |\n{end_of_grid}\n",
	})
	code, body := get(t, s, "/_inconnu/faute")
	if code != http.StatusOK {
		t.Fatalf("la chanson doit rester affichée, statut %d", code)
	}
	// Les accords invalides (paroles, grille, tonalité) sont signalés et
	// n'ont pas de data-chord / data-key : ils échappent à la transposition.
	mustContain(t, body,
		`<span class="c invalid" title="Accord invalide">Solm</span>`,
		`<span class="c invalid" title="Accord invalide">Fa</span>`,
		`<span class="key invalid" title="Tonalité invalide">Sol</span>`,
		`data-chord="Gm"`, `data-chord="G"`, `data-chord="N.C."`,
	)
	for _, bad := range []string{`data-chord="Solm"`, `data-chord="Fa"`, `data-key="Sol"`} {
		if strings.Contains(body, bad) {
			t.Errorf("la page ne doit pas contenir %s", bad)
		}
	}
}

func TestChansonValideSansMarquageInvalide(t *testing.T) {
	s := newTestServer(t, sample)
	_, body := get(t, s, "/moi/avec-capo")
	if strings.Contains(body, "invalid") {
		t.Error("une chanson valide ne doit contenir aucun marquage d'accord invalide")
	}
}

func TestMenuBurger(t *testing.T) {
	s := newTestServer(t, sample)
	_, body := get(t, s, "/")
	mustContain(t, body, `aria-controls="menu" aria-expanded="false" aria-label="Menu"`, `<div class="menu" id="menu">`,
		`<script src="/static/menu.js?v=`)
	// Les liens de navigation sont dans le menu.
	menu := body[strings.Index(body, `id="menu"`):strings.Index(body, "</header>")]
	if !strings.Contains(menu, `href="/artistes"`) || !strings.Contains(menu, `href="/styles"`) {
		t.Errorf("liens hors du menu :\n%s", menu)
	}
	if code, js := get(t, s, "/static/menu.js"); code != http.StatusOK || !strings.Contains(js, "aria-expanded") {
		t.Errorf("menu.js : %d", code)
	}
}

func TestAnciennesAdresses(t *testing.T) {
	s := newTestServer(t, map[string]string{
		"unique.cho":     "{title: Unique}\n{artist: Moi}\n",
		"moi/double.cho": "{title: Double}\n{artist: Moi}\n",
		"lui/double.cho": "{title: Double}\n{artist: Lui}\n",
	})
	rec := httptest.NewRecorder()
	s.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/chanson/unique", nil))
	if rec.Code != http.StatusMovedPermanently || rec.Header().Get("Location") != "/moi/unique" {
		t.Errorf("redirection : %d vers %q", rec.Code, rec.Header().Get("Location"))
	}
	for _, path := range []string{"/chanson/double", "/chanson/absente"} {
		if code, _ := get(t, s, path); code != http.StatusNotFound {
			t.Errorf("%s : code %d, attendu 404", path, code)
		}
	}
}

func TestAdressesDesChansons(t *testing.T) {
	s := newTestServer(t, map[string]string{
		"a.cho": "{title: Statique}\n{artist: Static}\n",
		"b.cho": "{title: Rangée}\n{artist: Guillaume de Machaut}\n",
	})
	if code, body := get(t, s, "/static-2/a"); code != 200 || !strings.Contains(body, "Statique") {
		t.Errorf("dossier réservé : code %d", code)
	}
	if code, _ := get(t, s, "/guillaume-de-machaut/b"); code != 200 {
		t.Errorf("chanson rangée : code %d", code)
	}
	// Les pages fixes restent prioritaires ; les adresses inconnues répondent 404.
	if code, _ := get(t, s, "/static/style.css"); code != 200 {
		t.Errorf("ressource statique : code %d", code)
	}
	for _, path := range []string{"/x", "/a/b/c", "/guillaume-de-machaut/b/inconnu", "/moi/b/modifier"} {
		if code, _ := get(t, s, path); code != http.StatusNotFound {
			t.Errorf("%s : code %d, attendu 404", path, code)
		}
	}
	rec := httptest.NewRecorder()
	s.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/guillaume-de-machaut/b", nil))
	if rec.Code != http.StatusNotFound {
		t.Errorf("POST sur une chanson : %d, attendu 404", rec.Code)
	}
}

func TestBoutonAccords(t *testing.T) {
	s := newTestServer(t, map[string]string{
		"a.cho": "{title: A}\n{artist: Moi}\n[G] [C]\n[G]Pa[C]roles\nSans accord\n",
	})
	_, body := get(t, s, "/moi/a")
	mustContain(t, body,
		`<span class="label">Accords</span>`,
		`<button type="button" data-chords="on" aria-pressed="true">Afficher</button>`,
		`<button type="button" data-chords="off" aria-pressed="false">Masquer</button>`,
		`<span class="label with-chords">Transposer</span>`,
		`<span class="label with-chords">Notation</span>`,
		// Taille : réglable même accords masqués (pas de classe with-chords).
		`<span class="label">Taille</span>`,
		`<button type="button" data-size="-1" aria-label="Réduire la taille">A−</button>`,
		`<button type="button" data-size="1" aria-label="Agrandir la taille">A+</button>`)
	if n := strings.Count(body, "chords-only"); n != 1 {
		t.Errorf("une seule ligne d'accords seuls attendue, %d trouvées", n)
	}
}

// TestReperesDeDefilement vérifie que les repères data-r de la page chanson
// se suivent depuis 0 et que leur nombre égale celui que le serveur utilise
// pour vérifier les positions de la séance de défilement partagé.
func TestReperesDeDefilement(t *testing.T) {
	songs := map[string]string{
		"a.cho": sample["avec-capo.cho"],
		"b.cho": "{title: B}\n{artist: Moi}\n{start_of_chorus: Refrain}\n[C]Souf[G]fle\n\n[Am] [F]\n{end_of_chorus}\n{start_of_verse}\nUn\nDeux\n{end_of_verse}\n{chorus}\n{comment: fin}\n{start_of_grid}\n| C . | G . |\n| F . | C . |\n{end_of_grid}\n",
		"c.cho": "{title: C}\n{artist: Moi}\n",
	}
	s := newTestServer(t, songs)
	re := regexp.MustCompile(`data-r="(\d+)"`)
	for _, id := range []string{"moi/a", "moi/b", "moi/c"} {
		_, body := get(t, s, "/"+id)
		m := re.FindAllStringSubmatch(body, -1)
		for i, x := range m {
			if x[1] != strconv.Itoa(i) {
				t.Errorf("%s : repère n° %d numéroté %s", id, i, x[1])
				break
			}
		}
		if n := s.anchors(id); n != len(m) {
			t.Errorf("%s : %d repères dans la page, %d comptés par le serveur", id, len(m), n)
		}
	}
	if s.anchors("moi/b") < 10 {
		t.Errorf("moi/b : %d repères seulement", s.anchors("moi/b"))
	}
	if s.anchors("moi/inconnue") != 0 {
		t.Error("chanson inconnue : aucun repère attendu")
	}
}

func TestLogo(t *testing.T) {
	s := newTestServer(t, nil)
	_, page := get(t, s, "/")
	mustContain(t, page, `<link rel="icon" href="/static/logo.svg?v=`, `type="image/svg+xml">`,
		`<a class="brand" href="/"><svg class="logo" viewBox="0 0 64 64" aria-hidden="true"`)
	m := regexp.MustCompile(`href="(/static/logo\.svg\?v=[^"]+)"`).FindStringSubmatch(page)
	if m == nil {
		t.Fatal("lien de l'icône introuvable")
	}
	r := httptest.NewRequest("GET", m[1], nil)
	rec := httptest.NewRecorder()
	s.ServeHTTP(rec, r)
	if rec.Code != 200 || rec.Header().Get("Content-Type") != "image/svg+xml" || !strings.Contains(rec.Body.String(), `class="pick"`) {
		t.Errorf("logo.svg : %d %q", rec.Code, rec.Header().Get("Content-Type"))
	}
}
