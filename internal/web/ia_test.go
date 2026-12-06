package web

import (
	"bytes"
	"encoding/json"
	"io"
	"log/slog"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"

	"partitions/internal/catalog"
	"partitions/internal/chordpro"
	"partitions/internal/ia"
	"partitions/internal/store"
)

const iaKey = "sk-or-cle-de-test-secrete"

// fakeOpenRouter répond à chaque appel par une partition rendue. Si gate
// n'est pas nil, chaque réponse attend sa fermeture (ou la déconnexion).
type fakeOpenRouter struct {
	mu     sync.Mutex
	bodies []string
	gate   chan struct{}
	reply  string
}

func (f *fakeOpenRouter) handler(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet && strings.HasSuffix(r.URL.Path, "/models") {
		// Prix des modèles : DeepSeek à un prix reconnaissable.
		w.Write([]byte(`{"data":[{"id":"deepseek/deepseek-v4.1-flash","pricing":{"prompt":"0.000000077","completion":"0.0000005"}}]}`))
		return
	}
	body, _ := io.ReadAll(r.Body)
	f.mu.Lock()
	f.bodies = append(f.bodies, string(body))
	gate, reply := f.gate, f.reply
	f.mu.Unlock()
	if gate != nil {
		select {
		case <-gate:
		case <-r.Context().Done():
			return
		}
	}
	w.Write([]byte(reply))
}

func renderReply(chordpro string, notes ...string) string {
	args, _ := json.Marshal(map[string]any{"chordpro": chordpro, "remarques": notes})
	b, _ := json.Marshal(map[string]any{
		"choices": []any{map[string]any{"message": map[string]any{"tool_calls": []any{map[string]any{
			"id": "c1", "type": "function", "function": map[string]any{"name": "rendre_partition", "arguments": string(args)}}}}}},
		"usage": map[string]any{"cost": 0.0042, "prompt_tokens": 12000, "completion_tokens": 345}})
	return string(b)
}

const iaSong = "{title: Lettre à France}\n{artist: Michel Polnareff}\n{start_of_verse: Couplet 1}\n[Gm]Ce soir je suis [D7]loin\n{end_of_verse}\n{start_of_verse: Couplet 2}\nEt je pense à toi\n{end_of_verse}\n"

func newIAEnv(t *testing.T, key string) (*editEnv, *fakeOpenRouter) {
	t.Helper()
	f := &fakeOpenRouter{reply: renderReply(iaSong, "Artiste trouvé sur wikipedia.")}
	srv := httptest.NewServer(http.HandlerFunc(f.handler))
	t.Cleanup(srv.Close)
	dir := t.TempDir()
	quiet := slog.New(slog.NewTextHandler(io.Discard, nil))
	cat, err := catalog.Load(dir, quiet)
	if err != nil {
		t.Fatal(err)
	}
	s, err := New(cat, quiet, Options{PasswordHash: testHash, Store: store.New(dir),
		IA: ia.Config{Key: key, Model: "test/modele", BaseURL: srv.URL}})
	if err != nil {
		t.Fatal(err)
	}
	return &editEnv{t: t, s: s, dir: dir}, f
}

type piece struct{ name, content string }

// postIA envoie une demande multipart.
func (e *editEnv) postIA(cookie string, fields map[string]string, pieces []piece, json bool) *httptest.ResponseRecorder {
	e.t.Helper()
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	for k, v := range fields {
		mw.WriteField(k, v)
	}
	for _, p := range pieces {
		fw, _ := mw.CreateFormFile("pieces", p.name)
		fw.Write([]byte(p.content))
	}
	mw.Close()
	r := httptest.NewRequest("POST", "/ia", &buf)
	r.RemoteAddr = "192.0.2.10:4000"
	r.Header.Set("Content-Type", mw.FormDataContentType())
	if json {
		r.Header.Set("Accept", "application/json")
	}
	if cookie != "" {
		r.AddCookie(&http.Cookie{Name: sessionCookie, Value: cookie})
	}
	rec := httptest.NewRecorder()
	e.s.ServeHTTP(rec, r)
	return rec
}

func (e *editEnv) getJSON(path, cookie string) (int, ia.Snapshot) {
	e.t.Helper()
	r := httptest.NewRequest("GET", path, nil)
	r.Header.Set("Accept", "application/json")
	r.AddCookie(&http.Cookie{Name: sessionCookie, Value: cookie})
	rec := httptest.NewRecorder()
	e.s.ServeHTTP(rec, r)
	var snap ia.Snapshot
	json.Unmarshal(rec.Body.Bytes(), &snap)
	return rec.Code, snap
}

func (e *editEnv) waitJob(cookie, id string) ia.Snapshot {
	e.t.Helper()
	for i := 0; i < 400; i++ {
		if code, snap := e.getJSON("/ia/"+id, cookie); code == 200 && snap.Done {
			return snap
		}
		time.Sleep(5 * time.Millisecond)
	}
	e.t.Fatal("génération jamais terminée")
	return ia.Snapshot{}
}

// Débuts de fichiers reconnus par http.DetectContentType.
const (
	jpeg = "\xff\xd8\xff\xe0 photo "
	png  = "\x89PNG\r\n\x1a\n photo "
)

func TestIAMenuEtAcces(t *testing.T) {
	e, _ := newIAEnv(t, iaKey)
	if body := e.do("GET", "/", "", nil).Body.String(); strings.Contains(body, "Créer avec l") {
		t.Error("lien visible d'un visiteur")
	}
	if rec := e.do("GET", "/ia", "", nil); rec.Code != http.StatusSeeOther || !strings.HasPrefix(rec.Header().Get("Location"), "/connexion") {
		t.Errorf("visiteur : %d %s", rec.Code, rec.Header().Get("Location"))
	}
	if rec := e.postIA("", map[string]string{"texte": "x"}, nil, true); rec.Code != http.StatusForbidden {
		t.Errorf("envoi sans session : %d", rec.Code)
	}
	cookie, _ := e.login()
	if rec := e.postIA(cookie, map[string]string{"texte": "x", "csrf": "faux"}, nil, true); rec.Code != http.StatusForbidden {
		t.Errorf("envoi sans jeton : %d", rec.Code)
	}
	body := e.do("GET", "/", cookie, nil).Body.String()
	mustContain(t, body, `<a href="/ia">Créer avec l'IA</a>`)
	page := e.do("GET", "/ia", cookie, nil).Body.String()
	mustContain(t, page, `enctype="multipart/form-data"`, `capture="environment"`, `name="melodie"`, `name="lien"`, "OpenRouter",
		`<option value="test/modele" data-note="Modèle choisi dans la configuration`, "(par défaut)", "Modèle gratuit — gratuit",
		"DeepSeek V4.1 Flash — 0,05 $ / 0,48 $", "Arrêter l'IA")
	// Les prix d'OpenRouter, lus en arrière-plan, remplacent ceux notés.
	deadline := time.Now().Add(2 * time.Second)
	for !strings.Contains(page, "DeepSeek V4.1 Flash — 0,077 $ / 0,50 $") && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
		page = e.do("GET", "/ia", cookie, nil).Body.String()
	}
	mustContain(t, page, "DeepSeek V4.1 Flash — 0,077 $ / 0,50 $")
	if strings.Contains(page, iaKey) {
		t.Error("clé dans la page")
	}

	// Sans clé : pas de lien, page d'explication.
	e2, _ := newIAEnv(t, "")
	c2, _ := e2.login()
	if strings.Contains(e2.do("GET", "/", c2, nil).Body.String(), `href="/ia"`) {
		t.Error("lien sans clé")
	}
	off := e2.do("GET", "/ia", c2, nil)
	mustContain(t, off.Body.String(), "OPENROUTER_API_KEY", "n'est pas configurée")
	if strings.Contains(off.Body.String(), "multipart") {
		t.Error("formulaire sans clé")
	}
}

func TestIAParcoursComplet(t *testing.T) {
	e, f := newIAEnv(t, iaKey)
	existing, _ := chordpro.Check("{title: Déjà là}\n{meta: style Ballade}\n")
	existing.ID = "moi/deja-la"
	e.s.cat.Put(existing)
	cookie, csrf := e.login()
	rec := e.postIA(cookie, map[string]string{"csrf": csrf, "texte": "paroles collées", "consigne": "capo 2", "melodie": "1"},
		[]piece{{"page2.png", png}, {"page1.jpg", jpeg}, {"accords.cho", "{title: X}\n[C]la"}}, true)
	if rec.Code != http.StatusAccepted {
		t.Fatalf("envoi : %d %s", rec.Code, rec.Body)
	}
	var created struct{ ID, URL string }
	json.Unmarshal(rec.Body.Bytes(), &created)
	snap := e.waitJob(cookie, created.ID)
	if snap.State != ia.StateDone || snap.Cost != 0.0042 || snap.Tokens != 12345 || snap.Model != "test/modele" || len(snap.Steps) == 0 {
		t.Fatalf("tâche : %+v", snap)
	}
	if strings.Contains(rec.Body.String()+e.do("GET", "/ia/"+created.ID, cookie, nil).Body.String(), "chordpro") {
		t.Error("partition exposée par l'état")
	}

	// Les pièces arrivent au modèle dans l'ordre envoyé.
	sent := f.bodies[0]
	i1, i2, i3 := strings.Index(sent, "page2.png"), strings.Index(sent, "page1.jpg"), strings.Index(sent, "accords.cho")
	if i1 < 0 || i2 < i1 || i3 < i2 || !strings.Contains(sent, "data:image/png;base64,") || !strings.Contains(sent, "capo 2") ||
		!strings.Contains(sent, "Option activée") || !strings.Contains(sent, `"model":"test/modele"`) {
		t.Errorf("requête au modèle : %.600s", sent)
	}
	if !strings.Contains(sent, "Styles déjà utilisés sur le site : « Ballade »") {
		t.Errorf("styles du site non transmis : %.800s", sent)
	}

	// L'éditeur s'ouvre avec la partition et les remarques, sans rien enregistrer.
	ed := e.do("GET", "/nouvelle?ia="+created.ID, cookie, nil)
	body := ed.Body.String()
	mustContain(t, body, "data-unsaved", "Lettre à France", "{meta: synchro couplets}", "Artiste trouvé sur wikipedia.",
		"Le couplet 2 n&#39;avait pas d&#39;accords", "0,0042 $", `action="/nouvelle"`)
	if len(e.s.cat.Songs()) != 1 { // seulement la chanson déjà là
		t.Error("chanson créée avant l'enregistrement")
	}
	if strings.Contains(body, iaKey) {
		t.Error("clé dans l'éditeur")
	}

	// Liste des générations récentes.
	mustContain(t, e.do("GET", "/ia", cookie, nil).Body.String(), "Générations récentes", "/ia/"+created.ID, "3 photos ou fichiers &#43; texte collé", "12 345 jetons · 0,0042 $")
	mustContain(t, e.do("GET", "/ia/"+created.ID, cookie, nil).Body.String(), "<code>test/modele</code> · 12 345 jetons · 0,0042 $")

	// Une autre session ne voit pas la génération.
	other, _ := e.login()
	if code, _ := e.getJSON("/ia/"+created.ID, other); code != http.StatusNotFound {
		t.Errorf("autre session : %d", code)
	}
	if rec := e.do("GET", "/nouvelle?ia="+created.ID, other, nil); rec.Code != http.StatusNotFound {
		t.Errorf("éditeur, autre session : %d", rec.Code)
	}
}

func TestIASansJavaScriptEtAnnulation(t *testing.T) {
	e, f := newIAEnv(t, iaKey)
	f.gate = make(chan struct{})
	cookie, csrf := e.login()
	rec := e.postIA(cookie, map[string]string{"csrf": csrf, "lien": "", "texte": "Il était une fois"}, nil, false)
	if rec.Code != http.StatusSeeOther || !strings.HasPrefix(rec.Header().Get("Location"), "/ia/") {
		t.Fatalf("envoi sans JavaScript : %d %s", rec.Code, rec.Body)
	}
	loc := rec.Header().Get("Location")
	page := e.do("GET", loc, cookie, nil).Body.String()
	mustContain(t, page, `<meta http-equiv="refresh" content="3">`, "Génération en cours", loc+"/annuler")
	// Pendant la génération, l'éditeur renvoie vers le suivi.
	if rec := e.do("GET", "/nouvelle?ia="+strings.TrimPrefix(loc, "/ia/"), cookie, nil); rec.Code != http.StatusSeeOther {
		t.Errorf("éditeur pendant la génération : %d", rec.Code)
	}
	rec = e.do("POST", loc+"/annuler", cookie, url.Values{"csrf": {csrf}})
	if rec.Code != http.StatusSeeOther {
		t.Fatalf("annulation : %d", rec.Code)
	}
	page = e.do("GET", loc, cookie, nil).Body.String()
	mustContain(t, page, "IA arrêtée.", "/ia?reprendre="+strings.TrimPrefix(loc, "/ia/"))
	if strings.Contains(page, "http-equiv") {
		t.Error("rafraîchissement après la fin")
	}
	close(f.gate)

	// Relance avec des précisions : les champs de texte sont repris.
	form := e.do("GET", "/ia?reprendre="+strings.TrimPrefix(loc, "/ia/"), cookie, nil).Body.String()
	mustContain(t, form, ">Il était une fois</textarea>")
	if strings.Contains(form, "Ajoutez à nouveau") {
		t.Error("pas de pièce à rajouter")
	}
}

func TestIAChoixDuModele(t *testing.T) {
	e, f := newIAEnv(t, iaKey)
	cookie, csrf := e.login()
	rec := e.postIA(cookie, map[string]string{"csrf": csrf, "texte": "x", "modele": "google/gemini-3.1-flash-lite"}, []piece{{"p.png", png}}, true)
	if rec.Code != http.StatusAccepted {
		t.Fatalf("envoi : %d %s", rec.Code, rec.Body)
	}
	var created struct{ ID string }
	json.Unmarshal(rec.Body.Bytes(), &created)
	if snap := e.waitJob(cookie, created.ID); snap.Model != "google/gemini-3.1-flash-lite" {
		t.Errorf("modèle de la tâche : %q", snap.Model)
	}
	f.mu.Lock()
	sent := f.bodies[0]
	f.mu.Unlock()
	if !strings.Contains(sent, `"model":"google/gemini-3.1-flash-lite"`) {
		t.Errorf("modèle envoyé : %.200s", sent)
	}
	// La relance garde le modèle et rappelle les pièces à rajouter.
	form := e.do("GET", "/ia?reprendre="+created.ID, cookie, nil).Body.String()
	mustContain(t, form, `<option value="google/gemini-3.1-flash-lite" data-note=`, "Ajoutez à nouveau la photo ou le fichier")
	opt := form[strings.Index(form, `value="google/gemini-3.1-flash-lite"`):]
	if opt = opt[:strings.Index(opt, ">")]; !strings.HasSuffix(opt, " selected") {
		t.Error("modèle non sélectionné")
	}

	// Un modèle hors de la liste est refusé (pas de modèle hors de prix).
	rec = e.postIA(cookie, map[string]string{"csrf": csrf, "texte": "x", "modele": "anthropic/claude-opus-5.5"}, nil, true)
	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "Modèle d") {
		t.Errorf("modèle inconnu : %d %s", rec.Code, rec.Body)
	}
}

func TestIADemandesRefusees(t *testing.T) {
	e, _ := newIAEnv(t, iaKey)
	cookie, csrf := e.login()
	cases := []struct {
		name   string
		fields map[string]string
		pieces []piece
		code   int
		msg    string
	}{
		{"vide", map[string]string{"consigne": "seulement une consigne"}, nil, 400, "Ajoutez au moins une source"},
		{"format", nil, []piece{{"photo.heic", "\x00\x00\x00\x18ftypheic"}}, 400, "format non pris en charge"},
		{"lien", map[string]string{"lien": "file:///etc/passwd"}, nil, 400, "Lien invalide"},
		{"trop de pièces", nil, func() []piece {
			var p []piece
			for i := 0; i < 13; i++ {
				p = append(p, piece{"p.jpg", jpeg})
			}
			return p
		}(), 413, "12 au maximum"},
		{"trop gros", nil, []piece{{"grosse.jpg", jpeg + strings.Repeat("x", iaMaxBytes)}}, 413, "25 Mio au maximum"},
		{"texte trop long", map[string]string{"texte": strings.Repeat("é", iaMaxTextRunes+1)}, nil, 413, "20000 caractères"},
	}
	for _, c := range cases {
		fields := map[string]string{"csrf": csrf}
		for k, v := range c.fields {
			fields[k] = v
		}
		rec := e.postIA(cookie, fields, c.pieces, true)
		if rec.Code != c.code || !strings.Contains(rec.Body.String(), c.msg) {
			t.Errorf("%s : %d %s", c.name, rec.Code, rec.Body)
		}
	}
	// Sans JavaScript : le formulaire revient avec le message et les champs.
	rec := e.postIA(cookie, map[string]string{"csrf": csrf, "consigne": "ma consigne", "melodie": "1"}, nil, false)
	mustContain(t, rec.Body.String(), "Ajoutez au moins une source", ">ma consigne</textarea>", `value="1" checked`)
}

func TestIAErreurDuService(t *testing.T) {
	e, f := newIAEnv(t, iaKey)
	f.reply = `{"error":{"code":402,"message":"Insufficient credits"}}`
	cookie, csrf := e.login()
	rec := e.postIA(cookie, map[string]string{"csrf": csrf, "texte": "x"}, nil, true)
	var created struct{ ID string }
	json.Unmarshal(rec.Body.Bytes(), &created)
	snap := e.waitJob(cookie, created.ID)
	if snap.State != ia.StateFailed || !strings.Contains(snap.Error, "Crédit OpenRouter épuisé") {
		t.Errorf("erreur : %+v", snap)
	}
	mustContain(t, e.do("GET", "/ia/"+created.ID, cookie, nil).Body.String(), "Crédit OpenRouter épuisé")
}

func TestIAPartitionInvalideOuvrable(t *testing.T) {
	e, f := newIAEnv(t, iaKey)
	f.reply = renderReply("{artist: Sans titre}\n[G]la\n")
	cookie, csrf := e.login()
	rec := e.postIA(cookie, map[string]string{"csrf": csrf, "texte": "x"}, nil, true)
	var created struct{ ID string }
	json.Unmarshal(rec.Body.Bytes(), &created)
	if snap := e.waitJob(cookie, created.ID); snap.State != ia.StateInvalid {
		t.Fatalf("état : %+v", snap)
	}
	mustContain(t, e.do("GET", "/ia/"+created.ID, cookie, nil).Body.String(), "Ouvrir quand même dans l")
	mustContain(t, e.do("GET", "/nouvelle?ia="+created.ID, cookie, nil).Body.String(), "reste invalide", "Titre manquant", "{artist: Sans titre}")
}
