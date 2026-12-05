package web

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"

	"partitions/internal/catalog"
	"partitions/internal/chordpro"
)

func newTestServer(t *testing.T, files map[string]string) *Server {
	t.Helper()
	dir := t.TempDir()
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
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
	code, body := get(t, s, "/chanson/avec-capo")
	if code != http.StatusOK {
		t.Fatalf("statut %d", code)
	}
	mustContain(t, body,
		"<h1>Avec capo</h1>",
		`href="/artiste/moi">Moi</a>`,
		`href="/style/folk">folk</a>`, `href="/style/rock">rock</a>`,
		"Capo 2",
		`data-key="A"`,
		`<section class="block grid"><h2>Intro</h2>`,
		`<section class="block verse"><h2>Couplet 1</h2>`,
		`<section class="block chorus"><h2>Refrain</h2>`,
		`<p class="comment">Arpèges</p>`,
		`data-chord="Em"`,
	)
}

func TestChansonSansCapo(t *testing.T) {
	s := newTestServer(t, sample)
	_, body := get(t, s, "/chanson/sans-capo")
	if strings.Contains(body, "Capo") {
		t.Error("aucune indication de capo ne doit être affichée")
	}
	if strings.Contains(body, "data-key") {
		t.Error("aucune tonalité ne doit être affichée")
	}
}

func TestCapoSansModificationDesAccords(t *testing.T) {
	s := newTestServer(t, sample)
	_, body := get(t, s, "/chanson/avec-capo")
	// Le capo est purement informatif : les accords sont ceux du fichier.
	mustContain(t, body, `data-chord="G">G<`, `data-chord="C">C<`)
}

func TestChansonInexistante(t *testing.T) {
	s := newTestServer(t, sample)
	code, body := get(t, s, "/chanson/inconnue")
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
	_, body := get(t, s, "/chanson/x")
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
	mustContain(t, body, `href="/artistes"`, `href="/styles"`, `href="/chanson/orpheline"`)
	// Tri alphabétique sans tenir compte des accents ni de la casse.
	a, b, c := strings.Index(body, "Avec capo"), strings.Index(body, "Sans capo"), strings.Index(body, "Été indien")
	if !(a < c && c < b) {
		t.Errorf("ordre inattendu : Avec=%d Été=%d Sans=%d", a, c, b)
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
	mustContain(t, body, "<h1>Moi</h1>", "/chanson/avec-capo", "/chanson/sans-capo")
	if strings.Contains(body, "/chanson/orpheline") {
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
		mustContain(t, page, "/chanson/avec-capo")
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
	_, body := get(t, s, "/chanson/avec-capo")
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
	code, body := get(t, s, "/chanson/faute")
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
	_, body := get(t, s, "/chanson/avec-capo")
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
