package web

import (
	"bufio"
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
)

// Chansons des essais de séance.
var seanceSongs = map[string]string{
	"vent.cho":  "{title: Vent}\n{artist: Moi}\n{start_of_verse: Couplet 1}\n[G]Un\n[C]Deux\nTrois\n{end_of_verse}\n",
	"autre.cho": "{title: Autre}\n{artist: Moi}\nLa la\n",
}

// openSeance ouvre une séance en tant qu'administrateur et renvoie le cookie
// de participant posé pour lui.
func (e *editEnv) openSeance(role string) (admin string) {
	e.t.Helper()
	cookie, csrf := e.login()
	rec := e.do("POST", "/seance", cookie, url.Values{"csrf": {csrf}, "role": {role}})
	if rec.Code != http.StatusSeeOther {
		e.t.Fatalf("ouverture : %d %s", rec.Code, rec.Body)
	}
	for _, c := range rec.Result().Cookies() {
		if c.Name == seanceCookie {
			return c.Value
		}
	}
	e.t.Fatal("pas de cookie de participant pour l'administrateur")
	return ""
}

// seanceReq envoie un envoi JSON de séance avec un cookie de participant.
func (e *editEnv) seanceReq(path, token, body string, header map[string]string) *httptest.ResponseRecorder {
	e.t.Helper()
	r := httptest.NewRequest("POST", path, strings.NewReader(body))
	r.RemoteAddr = "192.0.2.20:4000"
	r.Header.Set("Content-Type", "application/json")
	for k, v := range header {
		r.Header.Set(k, v)
	}
	if token != "" {
		r.AddCookie(&http.Cookie{Name: seanceCookie, Value: token})
	}
	rec := httptest.NewRecorder()
	e.s.ServeHTTP(rec, r)
	return rec
}

// join rejoint la séance et renvoie le cookie du participant.
func (e *editEnv) join(code, role string) (string, *httptest.ResponseRecorder) {
	e.t.Helper()
	rec := e.seanceReq("/seance/rejoindre", "", `{"code":"`+code+`","role":"`+role+`"}`, nil)
	for _, c := range rec.Result().Cookies() {
		if c.Name == seanceCookie && c.Value != "" {
			return c.Value, rec
		}
	}
	return "", rec
}

func TestSeanceReserveeAAdministrateur(t *testing.T) {
	e := newEditEnv(t, seanceSongs)
	// Visiteur : page redirigée vers la connexion, ouverture refusée, aucun lien.
	if rec := e.do("GET", "/seance", "", nil); rec.Code != http.StatusSeeOther || !strings.HasPrefix(rec.Header().Get("Location"), "/connexion") {
		t.Errorf("page pour un visiteur : %d %s", rec.Code, rec.Header().Get("Location"))
	}
	if rec := e.do("POST", "/seance", "", url.Values{"role": {"pilote"}}); rec.Code != http.StatusForbidden {
		t.Errorf("ouverture par un visiteur : %d", rec.Code)
	}
	if rec := e.do("POST", "/seance/terminer", "", url.Values{}); rec.Code != http.StatusForbidden {
		t.Errorf("fin par un visiteur : %d", rec.Code)
	}
	if e.s.seance.Status().Open {
		t.Fatal("séance ouverte par un visiteur")
	}
	if body := e.do("GET", "/moi/vent", "", nil).Body.String(); strings.Contains(body, `href="/seance"`) {
		t.Error("lien « Séance » visible pour un visiteur")
	}
	cookie, _ := e.login()
	body := e.do("GET", "/moi/vent", cookie, nil).Body.String()
	mustContain(t, body, `<a href="/seance">Séance</a>`)
	// Sans mot de passe : aucune route de séance.
	s := newTestServer(t, seanceSongs)
	if code, _ := get(t, s, "/seance/rejoindre"); code != http.StatusNotFound {
		t.Errorf("séance sans édition : %d", code)
	}
}

func TestSeanceOuvertureEtInvitation(t *testing.T) {
	e := newEditEnv(t, seanceSongs)
	cookie, csrf := e.login()
	body := e.do("GET", "/seance", cookie, nil).Body.String()
	mustContain(t, body, `name="role" value="suiveur" checked`, "Ouvrir la séance")

	rec := e.do("POST", "/seance", cookie, url.Values{"csrf": {csrf}, "role": {"suiveur"}})
	var admin *http.Cookie
	for _, c := range rec.Result().Cookies() {
		if c.Name == seanceCookie {
			admin = c
		}
	}
	if admin == nil || !admin.HttpOnly || !admin.Secure || admin.SameSite != http.SameSiteStrictMode || admin.Path != "/" {
		t.Fatalf("cookie de l'administrateur : %+v", admin)
	}
	st := e.s.seance.Status()
	if !st.Open || st.AdminRole != "suiveur" || len(st.Code) < 22 {
		t.Fatalf("séance : %+v", st)
	}
	page := e.do("GET", "/seance", cookie, nil)
	body = page.Body.String()
	mustContain(t, body, `<svg class="qr"`, `/seance/rejoindre#`+st.Code, "Terminer la séance", "0 pilote, 1 suiveur",
		"Cet appareil ne participe pas")
	r := httptest.NewRequest("GET", "/seance", nil)
	r.AddCookie(&http.Cookie{Name: sessionCookie, Value: cookie})
	r.AddCookie(admin)
	here := httptest.NewRecorder()
	e.s.ServeHTTP(here, r)
	mustContain(t, here.Body.String(), "vous êtes <strong>suiveur</strong>")
	if page.Header().Get("Cache-Control") != "no-store" {
		t.Error("page de séance en cache")
	}
	// Le code n'apparaît qu'après « # », jamais dans une adresse de requête.
	if strings.Count(body, st.Code) != 1 {
		t.Errorf("code présent %d fois dans la page", strings.Count(body, st.Code))
	}

	// Nouvelle séance : l'ancienne est terminée.
	e.do("POST", "/seance", cookie, url.Values{"csrf": {csrf}, "role": {"pilote"}})
	if _, rec := e.join(st.Code, "pilote"); rec.Code != http.StatusForbidden {
		t.Errorf("ancien code : %d", rec.Code)
	}
	if m := e.s.seanceMember(withSeanceCookie(admin.Value)); m != nil {
		t.Error("ancien participant encore reconnu")
	}
	// Fin de séance.
	e.do("POST", "/seance/terminer", cookie, url.Values{"csrf": {csrf}})
	if e.s.seance.Status().Open {
		t.Error("séance non terminée")
	}
}

func withSeanceCookie(token string) *http.Request {
	r := httptest.NewRequest("GET", "/", nil)
	r.AddCookie(&http.Cookie{Name: seanceCookie, Value: token})
	return r
}

func TestSeanceRejoindre(t *testing.T) {
	e := newEditEnv(t, seanceSongs)
	if body := e.do("GET", "/seance/rejoindre", "", nil).Body.String(); !strings.Contains(body, "Aucune séance en cours") {
		t.Error("page sans séance")
	}
	if _, rec := e.join("x", "pilote"); rec.Code != http.StatusNotFound || !strings.Contains(rec.Body.String(), "n'existe plus") {
		t.Errorf("sans séance : %d %s", rec.Code, rec.Body)
	}
	admin := e.openSeance("suiveur")
	code := e.s.seance.Status().Code
	page := e.do("GET", "/seance/rejoindre", "", nil)
	body := page.Body.String()
	mustContain(t, body, `data-role="pilote"`, `value="pilote" checked`)
	if strings.Contains(body, code) {
		t.Error("code dans la page « Rejoindre »")
	}

	// L'administrateur est sur « Vent » : l'invité y est conduit.
	srv := httptest.NewServer(e.s)
	defer srv.Close()
	stream := openStream(t, srv, admin, "moi/vent")
	defer stream.close()
	stream.expect(t, "event: presence", "data: 1")

	tok, rec := e.join(code, "pilote")
	if rec.Code != http.StatusOK || tok == "" || !strings.Contains(rec.Body.String(), `"suite":"/moi/vent"`) {
		t.Fatalf("arrivée : %d %s", rec.Code, rec.Body)
	}
	if m := e.s.seanceMember(withSeanceCookie(tok)); m == nil || m.Role != "pilote" || m.Admin {
		t.Errorf("invité : %+v", m)
	}

	// Refus : type, origine, autre site, corps trop grand.
	for name, h := range map[string]map[string]string{
		"type":       {"Content-Type": "text/plain"},
		"origine":    {"Origin": "https://exemple.org"},
		"autre site": {"Sec-Fetch-Site": "cross-site"},
	} {
		if rec := e.seanceReq("/seance/rejoindre", "", `{"code":"`+code+`","role":"pilote"}`, h); rec.Code < 400 {
			t.Errorf("%s : %d", name, rec.Code)
		}
	}
	if rec := e.seanceReq("/seance/rejoindre", "", `{"code":"`+strings.Repeat("x", 600)+`"}`, nil); rec.Code != http.StatusBadRequest {
		t.Errorf("corps trop grand : %d", rec.Code)
	}
	if rec := e.seanceReq("/seance/rejoindre", "", `{"code":"`+code+`","role":"pilote"}`, map[string]string{"Origin": "http://example.com"}); rec.Code != http.StatusOK {
		t.Errorf("même origine : %d %s", rec.Code, rec.Body)
	}

	// Séance complète : 10 participants au plus.
	for i := 0; i < 7; i++ { // administrateur + 2 invités + 7 = 10
		if _, rec := e.join(code, "suiveur"); rec.Code != http.StatusOK {
			t.Fatalf("participant %d : %d", i, rec.Code)
		}
	}
	if _, rec := e.join(code, "suiveur"); rec.Code != http.StatusConflict || !strings.Contains(rec.Body.String(), "Séance complète") {
		t.Errorf("11ᵉ : %d %s", rec.Code, rec.Body)
	}

	// Codes faux : blocage après 5 échecs, même avec le bon code.
	for i := 0; i < 5; i++ {
		if _, rec := e.join("faux", "pilote"); rec.Code != http.StatusForbidden {
			t.Errorf("code faux %d : %d", i, rec.Code)
		}
	}
	if _, rec := e.join(code, "pilote"); rec.Code != http.StatusTooManyRequests || !strings.Contains(rec.Body.String(), "Trop d'essais") {
		t.Errorf("après 5 échecs : %d %s", rec.Code, rec.Body)
	}
}

// --- Flux ----------------------------------------------------------------------

type sseStream struct {
	resp *http.Response
	r    *bufio.Reader
	t    *testing.T
	// pilots : garder les annonces de la chanson du pilote (sinon sautées,
	// pour lire les autres événements dans l'ordre).
	pilots bool
}

func openStream(t *testing.T, srv *httptest.Server, token, song string) *sseStream {
	t.Helper()
	req, _ := http.NewRequest("GET", srv.URL+"/seance/flux?chanson="+url.QueryEscape(song), nil)
	if token != "" {
		req.AddCookie(&http.Cookie{Name: seanceCookie, Value: token})
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	s := &sseStream{resp: resp, r: bufio.NewReader(resp.Body), t: t}
	if resp.StatusCode == http.StatusOK {
		if ct := resp.Header.Get("Content-Type"); !strings.HasPrefix(ct, "text/event-stream") || resp.Header.Get("Cache-Control") != "no-cache, no-transform" {
			t.Errorf("en-têtes du flux : %q %q", ct, resp.Header.Get("Cache-Control"))
		}
	}
	return s
}

func (s *sseStream) close() { s.resp.Body.Close() }

// next lit la prochaine ligne non vide du flux (2 s au plus).
func (s *sseStream) next(t *testing.T) string {
	t.Helper()
	ch := make(chan string, 1)
	go func() {
		for {
			line, err := s.r.ReadString('\n')
			if err != nil {
				ch <- "EOF"
				return
			}
			line = strings.TrimRight(line, "\n")
			if line == "event: pilote" && !s.pilots {
				s.r.ReadString('\n') // ligne data
				continue
			}
			if line != "" && !strings.HasPrefix(line, "retry:") {
				ch <- line
				return
			}
		}
	}()
	select {
	case l := <-ch:
		return l
	case <-time.After(2 * time.Second):
		t.Fatal("flux muet")
		return ""
	}
}

// expect vérifie les lignes suivantes du flux, dans l'ordre.
func (s *sseStream) expect(t *testing.T, lines ...string) {
	t.Helper()
	for _, want := range lines {
		if got := s.next(t); got != want {
			t.Fatalf("flux : %q, attendu %q", got, want)
		}
	}
}

// until lit le flux jusqu'à la ligne voulue (les événements prêts en même
// temps arrivent dans un ordre quelconque).
func (s *sseStream) until(t *testing.T, want string) {
	t.Helper()
	for l := s.next(t); l != want; l = s.next(t) {
		if l == "EOF" {
			t.Fatalf("flux fermé sans %q", want)
		}
	}
}

func TestSeanceFluxEtPositions(t *testing.T) {
	e := newEditEnv(t, seanceSongs)
	admin := e.openSeance("suiveur")
	code := e.s.seance.Status().Code
	pilot, _ := e.join(code, "pilote")
	srv := httptest.NewServer(e.s)
	defer srv.Close()

	if s := openStream(t, srv, "", "moi/vent"); s.resp.StatusCode != http.StatusUnauthorized {
		t.Errorf("flux sans cookie : %d", s.resp.StatusCode)
	}
	if s := openStream(t, srv, admin, "moi/inconnue"); s.resp.StatusCode != http.StatusNotFound {
		t.Errorf("flux d'une chanson inconnue : %d", s.resp.StatusCode)
	}
	sa := openStream(t, srv, admin, "moi/vent")
	defer sa.close()
	sa.expect(t, "event: presence", "data: 1")
	sp := openStream(t, srv, pilot, "moi/vent")
	defer sp.close()
	sa.expect(t, "event: presence", "data: 2")
	sp.expect(t, "event: presence", "data: 2")

	n := e.s.anchors("moi/vent") // Couplet 1 + 3 lignes
	if n != 4 {
		t.Fatalf("repères : %d", n)
	}
	send := func(token, body string) int {
		return e.seanceReq("/seance/position", token, body, nil).Code
	}
	if c := send(pilot, `{"chanson":"moi/vent","ligne":2,"part":0.25}`); c != http.StatusNoContent {
		t.Fatalf("position : %d", c)
	}
	sa.until(t, "event: position")
	sa.expect(t, `data: {"chanson":"moi/vent","ligne":2,"part":0.25}`)

	// Refus : suiveur, invalides, sans cookie, autre site.
	for body, want := range map[string]int{
		`{"chanson":"moi/inconnue","ligne":0,"part":0}`: http.StatusBadRequest,
		`{"chanson":"moi/vent","ligne":4,"part":0}`:     http.StatusBadRequest,
		`{"chanson":"moi/vent","ligne":-1,"part":0}`:    http.StatusBadRequest,
		`{"chanson":"moi/vent","ligne":1,"part":3}`:     http.StatusBadRequest,
		`{"chanson":"moi/vent","ligne":1.5,"part":0}`:   http.StatusBadRequest,
		`{"chanson":"moi/vent","texte":"<b>"}`:          http.StatusBadRequest,
	} {
		if c := send(pilot, body); c != want {
			t.Errorf("%s : %d, attendu %d", body, c, want)
		}
	}
	if c := send(admin, `{"chanson":"moi/vent","ligne":1,"part":0}`); c != http.StatusForbidden {
		t.Errorf("suiveur : %d", c)
	}
	if c := send("", `{"chanson":"moi/vent","ligne":1,"part":0}`); c != http.StatusUnauthorized {
		t.Errorf("sans cookie : %d", c)
	}
	if rec := e.seanceReq("/seance/position", pilot, `{"chanson":"moi/vent","ligne":1,"part":0}`, map[string]string{"Origin": "https://exemple.org"}); rec.Code != http.StatusForbidden {
		t.Errorf("autre site : %d", rec.Code)
	}

	// Rôle : l'administrateur devient pilote, ses positions vont à l'invité.
	if rec := e.seanceReq("/seance/role", admin, `{"role":"pilote"}`, nil); rec.Code != http.StatusNoContent {
		t.Fatalf("rôle : %d", rec.Code)
	}
	if rec := e.seanceReq("/seance/role", admin, `{"role":"chef"}`, nil); rec.Code != http.StatusBadRequest {
		t.Errorf("rôle inconnu : %d", rec.Code)
	}
	if c := send(admin, `{"chanson":"moi/vent","ligne":3,"part":1}`); c != http.StatusNoContent {
		t.Fatalf("position de l'administrateur : %d", c)
	}
	sp.until(t, "event: position")
	sp.expect(t, `data: {"chanson":"moi/vent","ligne":3,"part":1}`)

	// Débit : au-delà de 20 positions d'un coup, 429.
	codes := map[int]int{}
	for i := 0; i < 25; i++ {
		codes[send(pilot, `{"chanson":"moi/vent","ligne":1,"part":0}`)]++
	}
	if codes[http.StatusTooManyRequests] == 0 {
		t.Errorf("débit non limité : %v", codes)
	}

	// Arrivée sur une chanson suivie : la dernière position aussitôt.
	sp2 := openStream(t, srv, pilot, "moi/vent")
	defer sp2.close()
	sp.until(t, "event: fin")
	sp.expect(t, "data: remplace")
	sp2.until(t, "event: position")

	// Sortie de l'invité : cookie effacé, flux terminé.
	rec := e.seanceReq("/seance/quitter", pilot, `{}`, nil)
	if rec.Code != http.StatusNoContent || !strings.Contains(rec.Header().Get("Set-Cookie"), "Max-Age=0") {
		t.Errorf("sortie : %d %q", rec.Code, rec.Header().Get("Set-Cookie"))
	}
	sp2.until(t, "event: fin")
	sp2.expect(t, "data: fin")
	// Fin de la séance : le flux de l'administrateur reçoit « fin ».
	e.s.seance.End()
	sa.until(t, "event: fin")
}

func TestSeancePing(t *testing.T) {
	e := newEditEnv(t, seanceSongs)
	e.s.seancePing = 30 * time.Millisecond
	admin := e.openSeance("pilote")
	srv := httptest.NewServer(e.s)
	defer srv.Close()
	s := openStream(t, srv, admin, "moi/autre")
	defer s.close()
	s.expect(t, "event: presence", "data: 1", ": ping")
}

func TestSeancePageChanson(t *testing.T) {
	e := newEditEnv(t, seanceSongs)
	visitor := e.do("GET", "/moi/vent", "", nil)
	body := visitor.Body.String()
	if !strings.Contains(body, "<body>") || strings.Contains(body, "seance") || visitor.Header().Get("Cache-Control") == "no-store" {
		t.Errorf("page visiteur modifiée : %q", visitor.Header().Get("Cache-Control"))
	}
	admin := e.openSeance("suiveur")
	tok, _ := e.join(e.s.seance.Status().Code, "pilote")
	r := httptest.NewRequest("GET", "/moi/vent", nil)
	r.AddCookie(&http.Cookie{Name: seanceCookie, Value: tok})
	rec := httptest.NewRecorder()
	e.s.ServeHTTP(rec, r)
	mustContain(t, rec.Body.String(), `<body data-seance="pilote">`, `src="/static/seance.js?v=`)
	if strings.Contains(rec.Body.String(), "Modifier") || rec.Header().Get("Cache-Control") != "no-store" {
		t.Error("page du participant : liens d'administration ou mise en cache")
	}
	r = httptest.NewRequest("GET", "/moi/vent", nil)
	r.AddCookie(&http.Cookie{Name: seanceCookie, Value: admin})
	rec = httptest.NewRecorder()
	e.s.ServeHTTP(rec, r)
	mustContain(t, rec.Body.String(), `<body data-seance="suiveur" data-seance-admin>`)
}

// TestSeanceArretDuServeur : un flux ouvert ne retient pas l'arrêt.
func TestSeanceArretDuServeur(t *testing.T) {
	e := newEditEnv(t, seanceSongs)
	admin := e.openSeance("pilote")
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	srv := &http.Server{Handler: e.s}
	srv.RegisterOnShutdown(e.s.Shutdown)
	go srv.Serve(ln)
	req, _ := http.NewRequest("GET", "http://"+ln.Addr().String()+"/seance/flux?chanson=moi/vent", nil)
	req.AddCookie(&http.Cookie{Name: seanceCookie, Value: admin})
	resp, err := http.DefaultClient.Do(req)
	if err != nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("flux : %v %v", err, resp)
	}
	defer resp.Body.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	start := time.Now()
	if err := srv.Shutdown(ctx); err != nil {
		t.Fatalf("arrêt : %v après %v", err, time.Since(start))
	}
	s := &sseStream{resp: resp, r: bufio.NewReader(resp.Body)}
	s.until(t, "event: fin")
}

// TestSeanceRejoindreLePilote : un suiveur, sur une autre chanson ou hors
// chanson, apprend la chanson du pilote (avec son titre).
func TestSeanceRejoindreLePilote(t *testing.T) {
	e := newEditEnv(t, seanceSongs)
	admin := e.openSeance("suiveur")
	pilot, _ := e.join(e.s.seance.Status().Code, "pilote")
	srv := httptest.NewServer(e.s)
	defer srv.Close()

	// Suiveur sur l'accueil : flux sans chanson.
	sa := openStream(t, srv, admin, "")
	defer sa.close()
	sa.pilots = true
	sa.expect(t, "event: pilote", `data: {"chanson":""}`)
	sp := openStream(t, srv, pilot, "moi/vent")
	defer sp.close()
	sa.expect(t, "event: pilote", `data: {"chanson":"moi/vent","titre":"Vent"}`)
	// Le pilote passe à une autre chanson.
	sp2 := openStream(t, srv, pilot, "moi/autre")
	defer sp2.close()
	sa.expect(t, "event: pilote", `data: {"chanson":"moi/autre","titre":"Autre"}`)

	// Pastille et script sur l'accueil et les listes pour un participant ;
	// pas sur les pages d'édition.
	for path, want := range map[string]bool{"/": true, "/artistes": true, "/artiste/moi": true, "/moi/vent": true} {
		r := httptest.NewRequest("GET", path, nil)
		r.AddCookie(&http.Cookie{Name: seanceCookie, Value: admin})
		rec := httptest.NewRecorder()
		e.s.ServeHTTP(rec, r)
		if got := strings.Contains(rec.Body.String(), "/static/seance.js"); got != want {
			t.Errorf("%s : script de séance %v", path, got)
		}
	}
	cookie, _ := e.login()
	r := httptest.NewRequest("GET", "/moi/vent/modifier", nil)
	r.AddCookie(&http.Cookie{Name: sessionCookie, Value: cookie})
	r.AddCookie(&http.Cookie{Name: seanceCookie, Value: admin})
	rec := httptest.NewRecorder()
	e.s.ServeHTTP(rec, r)
	if strings.Contains(rec.Body.String(), "/static/seance.js") {
		t.Error("pastille de séance dans l'éditeur")
	}
	// Une chanson inconnue reste refusée.
	if s := openStream(t, srv, admin, "moi/inconnue"); s.resp.StatusCode != http.StatusNotFound {
		t.Errorf("chanson inconnue : %d", s.resp.StatusCode)
	}
}
