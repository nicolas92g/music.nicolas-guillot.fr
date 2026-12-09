package web

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

var favorisSample = map[string]string{
	"avril.cho":      "{title: Avril}\n",
	"ballade.cho":    "{title: ballade}\n",
	"ete-indien.cho": "# note\n{title: Été indien}\n{artist: Moi}\n[Am]Tu sais\n",
}

// order renvoie les identifiants des chansons dans l'ordre d'une liste.
func order(body string) []string {
	var ids []string
	for _, part := range strings.Split(body, `<li id="c-`)[1:] {
		id := part[:strings.Index(part, `"`)]
		ids = append(ids, id[strings.Index(id, "/")+1:]) // sans le dossier d'artiste
	}
	return ids
}

func TestAjoutFavoriDepuisLaListe(t *testing.T) {
	e := newEditEnv(t, favorisSample)
	cookie, csrf := e.login()
	if got := order(e.do("GET", "/", cookie, nil).Body.String()); strings.Join(got, ",") != "avril,ballade,ete-indien" {
		t.Fatalf("ordre initial : %v", got)
	}
	rec := e.do("POST", "/moi/ete-indien/favori", cookie,
		url.Values{"csrf": {csrf}, "favori": {"1"}, "retour": {"/#c-moi/ete-indien"}})
	if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/#c-moi/ete-indien" {
		t.Fatalf("favori : %d vers %q", rec.Code, rec.Header().Get("Location"))
	}
	if got := e.file("ete-indien.cho"); got != "# note\n{title: Été indien}\n{meta: favori}\n{artist: Moi}\n[Am]Tu sais\n" {
		t.Errorf("fichier : %q", got)
	}
	body := e.do("GET", "/", cookie, nil).Body.String()
	if got := order(body); strings.Join(got, ",") != "ete-indien,avril,ballade" {
		t.Errorf("la favorite doit passer en tête : %v", got)
	}
	mustContain(t, body, `aria-label="Retirer des favoris"`, `aria-label="Ajouter aux favoris"`, `name="retour" value="/#c-_inconnu/avril"`)
	// Aussi en tête sur la page de l'artiste.
	_, moi := get(t, e.s, "/artiste/moi")
	mustContain(t, moi, `<span class="star" role="img" aria-label="Favori"`)
}

func TestRetraitDepuisLaPageChanson(t *testing.T) {
	sample := map[string]string{"a.cho": "{title: A}\n{meta: favori}\n[G]La\n"}
	e := newEditEnv(t, sample)
	cookie, csrf := e.login()
	page := e.do("GET", "/_inconnu/a", cookie, nil).Body.String()
	mustContain(t, page, `name="retour" value="/_inconnu/a"`, `name="favori" value="0"`, `class="star" aria-pressed="true"`)
	rec := e.do("POST", "/_inconnu/a/favori", cookie, url.Values{"csrf": {csrf}, "favori": {"0"}, "retour": {"/_inconnu/a"}})
	if rec.Header().Get("Location") != "/_inconnu/a" || e.file("a.cho") != "{title: A}\n[G]La\n" {
		t.Errorf("retrait : %q, fichier %q", rec.Header().Get("Location"), e.file("a.cho"))
	}
	mustContain(t, e.do("GET", "/_inconnu/a", cookie, nil).Body.String(), `class="star off" aria-pressed="false"`)
}

func TestFavoriProtege(t *testing.T) {
	e := newEditEnv(t, favorisSample)
	cookie, _ := e.login()
	before := e.file("avril.cho")
	for name, c := range map[string]string{"sans session": "", "sans jeton": cookie} {
		if rec := e.do("POST", "/_inconnu/avril/favori", c, url.Values{"favori": {"1"}}); rec.Code != http.StatusForbidden {
			t.Errorf("%s : %d, attendu 403", name, rec.Code)
		}
	}
	if e.file("avril.cho") != before {
		t.Error("le fichier ne doit pas avoir changé")
	}
}

func TestFavoriCasLimites(t *testing.T) {
	e := newEditEnv(t, favorisSample)
	cookie, csrf := e.login()
	if rec := e.do("POST", "/_inconnu/absente/favori", cookie, url.Values{"csrf": {csrf}, "favori": {"1"}}); rec.Code != 404 {
		t.Errorf("chanson absente : %d", rec.Code)
	}
	rec := e.do("POST", "/_inconnu/avril/favori", cookie, url.Values{"csrf": {csrf}, "favori": {"1"}, "retour": {"//exemple.org"}})
	if loc := rec.Header().Get("Location"); loc != "/" {
		t.Errorf("retour vers un autre site : %q, attendu /", loc)
	}
	rec = e.do("POST", "/_inconnu/ballade/favori", cookie, url.Values{"csrf": {csrf}, "favori": {"1"}})
	if loc := rec.Header().Get("Location"); loc != "/_inconnu/ballade" {
		t.Errorf("sans retour : %q", loc)
	}
	// Édition désactivée : 404.
	s := newTestServer(t, favorisSample)
	r := httptest.NewRecorder()
	s.ServeHTTP(r, httptest.NewRequest("POST", "/_inconnu/avril/favori", nil))
	if r.Code != 404 {
		t.Errorf("édition désactivée : %d", r.Code)
	}
}

func TestEtoilesPourLesVisiteurs(t *testing.T) {
	s := newTestServer(t, map[string]string{
		"a.cho": "{title: A}\n{meta: favori}\n",
		"b.cho": "{title: B}\n",
	})
	_, home := get(t, s, "/")
	if strings.Count(home, `class="star"`) != 1 || strings.Contains(home, "<button type=\"submit\" class=\"star") || strings.Contains(home, "star off") {
		t.Errorf("visiteur : une seule étoile jaune, aucun bouton de favori attendu")
	}
	_, a := get(t, s, "/_inconnu/a")
	mustContain(t, a, `<span class="star" role="img" aria-label="Favori"`)
	if _, b := get(t, s, "/_inconnu/b"); strings.Contains(b, `class="star`) {
		t.Error("aucune étoile pour une chanson non favorite")
	}
}

func TestFavoriEnArrierePlan(t *testing.T) {
	e := newEditEnv(t, favorisSample)
	cookie, csrf := e.login()
	r := httptest.NewRequest("POST", "/_inconnu/avril/favori", strings.NewReader(url.Values{"csrf": {csrf}, "favori": {"1"}, "retour": {"/"}}.Encode()))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	r.Header.Set("Accept", "application/json")
	r.AddCookie(&http.Cookie{Name: sessionCookie, Value: cookie})
	rec := httptest.NewRecorder()
	e.s.ServeHTTP(rec, r)
	if rec.Code != 200 || rec.Body.String() != `{"favori":true,"retrait":false}` || rec.Header().Get("Content-Type") != "application/json" {
		t.Errorf("réponse : %d %q %q", rec.Code, rec.Body, rec.Header().Get("Content-Type"))
	}
	if !strings.Contains(e.file("avril.cho"), "{meta: favori}") {
		t.Error("le favori doit être enregistré")
	}
}

func TestEtoileADroiteEtScriptAdmin(t *testing.T) {
	e := newEditEnv(t, favorisSample)
	cookie, _ := e.login()
	home := e.do("GET", "/", cookie, nil).Body.String()
	li := home[strings.Index(home, `<li id="c-_inconnu/avril">`):]
	li = li[:strings.Index(li, "</li>")]
	if strings.Index(li, "<a ") > strings.Index(li, "star-form") {
		t.Error("l'étoile doit suivre le titre (à droite)")
	}
	mustContain(t, home, `src="/static/favorite.js?v=`)
	page := e.do("GET", "/_inconnu/avril", cookie, nil).Body.String()
	if strings.Index(page, "<h1>") > strings.Index(page, "star-form") {
		t.Error("sur la page chanson, l'étoile doit suivre le titre")
	}
	if _, visitor := get(t, e.s, "/"); strings.Contains(visitor, "favorite.js") {
		t.Error("le script ne doit être chargé que pour l'administrateur")
	}
}

func TestMiseEnRetrait(t *testing.T) {
	e := newEditEnv(t, map[string]string{
		"avril.cho":      "{title: Avril}\n{artist: Moi}\n",
		"ballade.cho":    "{title: ballade}\n{artist: Moi}\n{meta: favori}\n",
		"ete-indien.cho": "{title: Été indien}\n{artist: Moi}\n",
	})
	cookie, csrf := e.login()
	mustContain(t, e.do("GET", "/", cookie, nil).Body.String(), `action="/moi/avril/retrait"`, `aria-label="Mettre en retrait"`)

	// Sans JavaScript : redirection vers la page d'origine.
	rec := e.do("POST", "/moi/avril/retrait", cookie, url.Values{"csrf": {csrf}, "retrait": {"1"}, "retour": {"/#c-moi/avril"}})
	if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/#c-moi/avril" || e.file("avril.cho") != "{title: Avril}\n{meta: retrait}\n{artist: Moi}\n" {
		t.Fatalf("mise en retrait : %d %q, fichier %q", rec.Code, rec.Header().Get("Location"), e.file("avril.cho"))
	}
	// En arrière-plan, sur une favorite : le favori est retiré.
	r := httptest.NewRequest("POST", "/moi/ballade/retrait", strings.NewReader(url.Values{"csrf": {csrf}, "retrait": {"1"}}.Encode()))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	r.Header.Set("Accept", "application/json")
	r.AddCookie(&http.Cookie{Name: sessionCookie, Value: cookie})
	rec = httptest.NewRecorder()
	e.s.ServeHTTP(rec, r)
	if rec.Body.String() != `{"favori":false,"retrait":true}` || strings.Contains(e.file("ballade.cho"), "favori") {
		t.Errorf("retrait d'une favorite : %q, fichier %q", rec.Body, e.file("ballade.cho"))
	}

	// Listes : en fin, repliées sous « En retrait » ; jamais tirées au hasard.
	home := e.do("GET", "/", cookie, nil).Body.String()
	mustContain(t, home, `<summary>En retrait <span class="n">(2)</span></summary>`, `aria-label="Sortir du retrait"`)
	if got := order(home); strings.Join(got, ",") != "ete-indien,avril,ballade" {
		t.Errorf("ordre : %v", got)
	}
	_, picks, _ := strings.Cut(home, `id="h-hasard"`)
	picks, _, _ = strings.Cut(picks, `id="toutes"`)
	if strings.Contains(picks, "/moi/avril") || strings.Contains(picks, "/moi/ballade") || !strings.Contains(picks, "/moi/ete-indien") {
		t.Errorf("chanson en retrait proposée sur l'accueil : %s", picks)
	}
	for range 20 {
		rec := e.do("GET", "/hasard", "", nil)
		if loc := rec.Header().Get("Location"); loc != "/moi/ete-indien" {
			t.Fatalf("hasard : %q", loc)
		}
	}
	_, artist := get(t, e.s, "/artiste/moi")
	mustContain(t, artist, `<details class="retired-list">`)
	// Les visiteurs ne voient pas la flèche.
	if strings.Contains(artist, "retrait-form") {
		t.Error("flèche de retrait visible pour un visiteur")
	}
	// Sortie du retrait.
	e.do("POST", "/moi/avril/retrait", cookie, url.Values{"csrf": {csrf}, "retrait": {"0"}})
	if strings.Contains(e.file("avril.cho"), "retrait") {
		t.Errorf("sortie du retrait : %q", e.file("avril.cho"))
	}
}
