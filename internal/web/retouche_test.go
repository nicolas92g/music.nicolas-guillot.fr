package web

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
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
	"partitions/internal/ia"
	"partitions/internal/store"
)

const retouchText = "{title: Essai}\n{start_of_verse}\n[Am]Quand le [C]soleil [Am]brille\n{end_of_verse}\n"

// fakeRetouchService imite OpenRouter pour la retouche : réponse ou erreur
// réglables, appels comptés, réponse retenue jusqu'à la fermeture de gate.
type fakeRetouchService struct {
	mu     sync.Mutex
	calls  int
	models []string
	bodies []string
	status int
	reply  string
	gate   chan struct{}
}

func (f *fakeRetouchService) handler(w http.ResponseWriter, r *http.Request) {
	if strings.HasSuffix(r.URL.Path, "/models") {
		w.Write([]byte(`{"data":[{"id":"deepseek/deepseek-v4.1-flash","pricing":{"prompt":"0.00000005","completion":"0.00000048"}}]}`))
		return
	}
	var req struct {
		Model string `json:"model"`
	}
	body, _ := io.ReadAll(r.Body)
	json.Unmarshal(body, &req)
	f.mu.Lock()
	f.calls++
	f.models = append(f.models, req.Model)
	f.bodies = append(f.bodies, string(body))
	status, reply, gate := f.status, f.reply, f.gate
	f.mu.Unlock()
	if gate != nil {
		select {
		case <-gate:
		case <-r.Context().Done():
			return
		}
	}
	if status != 0 {
		w.WriteHeader(status)
		w.Write([]byte(`{"error":{"code":` + itoa(status) + `,"message":"détail"}}`))
		return
	}
	b, _ := json.Marshal(map[string]any{"choices": []any{map[string]any{"message": map[string]any{"content": reply}}},
		"usage": map[string]any{"cost": 0.00012, "prompt_tokens": 900, "completion_tokens": 300}})
	w.Write(b)
}

func itoa(n int) string { b, _ := json.Marshal(n); return string(b) }

func (f *fakeRetouchService) count() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.calls
}

func newRetouchEnv(t *testing.T, key string, logs io.Writer) (*editEnv, *fakeRetouchService) {
	t.Helper()
	removed := strings.Replace(retouchText, "[Am]Quand le [C]soleil [Am]brille", "Quand le [C]soleil brille", 1)
	f := &fakeRetouchService{reply: "J'ai retiré les Am.\n```chordpro\n" + removed + "```"}
	srv := httptest.NewServer(http.HandlerFunc(f.handler))
	t.Cleanup(srv.Close)
	dir := t.TempDir()
	if logs == nil {
		logs = io.Discard
	}
	log := slog.New(slog.NewTextHandler(logs, nil))
	cat, err := catalog.Load(dir, log)
	if err != nil {
		t.Fatal(err)
	}
	s, err := New(cat, log, Options{PasswordHash: testHash, Store: store.New(dir),
		IA: ia.Config{Key: key, Model: "test/modele", BaseURL: srv.URL}})
	if err != nil {
		t.Fatal(err)
	}
	return &editEnv{t: t, s: s, dir: dir}, f
}

func retouchForm(csrf string, edit func(url.Values)) url.Values {
	v := url.Values{"csrf": {csrf}, "texte": {retouchText}, "consigne": {"enlève tous les Lam ligne 3"}, "ligne": {"3"}, "modele": {ia.FreeModel}}
	if edit != nil {
		edit(v)
	}
	return v
}

func decodeRetouch(t *testing.T, rec *httptest.ResponseRecorder) retouchReply {
	t.Helper()
	var r retouchReply
	if err := json.Unmarshal(rec.Body.Bytes(), &r); err != nil {
		t.Fatalf("réponse non JSON (%d) : %s", rec.Code, rec.Body.String())
	}
	return r
}

func TestRetoucheSucces(t *testing.T) {
	var logs bytes.Buffer
	e, f := newRetouchEnv(t, iaKey, &logs)
	cookie, csrf := e.login()
	rec := e.do("POST", "/ia/retouche", cookie, retouchForm(csrf, nil))
	r := decodeRetouch(t, rec)
	if rec.Code != 200 || !strings.Contains(r.Text, "Quand le [C]soleil brille") || r.Message != "J'ai retiré les Am." || r.Cost != "gratuit" {
		t.Fatalf("retouche : %d %+v", rec.Code, r)
	}
	if rec.Header().Get("Cache-Control") != "no-store" {
		t.Error("réponse sans Cache-Control: no-store")
	}
	if f.models[0] != ia.FreeModel {
		t.Errorf("modèle : %v", f.models)
	}
	// DeepSeek : coût en dollars.
	rec = e.do("POST", "/ia/retouche", cookie, retouchForm(csrf, func(v url.Values) { v.Set("modele", ia.CheapModel) }))
	if r := decodeRetouch(t, rec); r.Cost != "0,0001 $" || f.models[1] != ia.CheapModel {
		t.Errorf("DeepSeek : %+v %v", r, f.models)
	}
	// Journal : modèle, issue, coût ; jamais la consigne, le texte ni la clé.
	out := logs.String()
	for _, s := range []string{"retouche par IA", "modele=openrouter/free", "issue=proposition"} {
		if !strings.Contains(out, s) {
			t.Errorf("journal sans %q :\n%s", s, out)
		}
	}
	for _, s := range []string{"Lam", "soleil", iaKey} {
		if strings.Contains(out, s) {
			t.Errorf("journal avec %q :\n%s", s, out)
		}
	}
}

func TestRetoucheRefus(t *testing.T) {
	e, f := newRetouchEnv(t, iaKey, nil)
	cookie, csrf := e.login()
	// Visiteur, jeton invalide : refusés comme les autres actions.
	if rec := e.do("POST", "/ia/retouche", "", retouchForm(csrf, nil)); rec.Code != http.StatusForbidden {
		t.Errorf("visiteur : %d", rec.Code)
	}
	if rec := e.do("POST", "/ia/retouche", cookie, retouchForm("faux", nil)); rec.Code != http.StatusForbidden {
		t.Errorf("jeton invalide : %d", rec.Code)
	}
	cases := map[string]func(url.Values){
		"modèle hors liste":    func(v url.Values) { v.Set("modele", "test/modele") },
		"consigne vide":        func(v url.Values) { v.Set("consigne", "  ") },
		"consigne trop longue": func(v url.Values) { v.Set("consigne", strings.Repeat("é", retouchMaxInstr+1)) },
		"texte vide":           func(v url.Values) { v.Set("texte", "\n") },
		"texte trop grand":     func(v url.Values) { v.Set("texte", "{title: A}\n"+strings.Repeat("a", retouchMaxBytes)) },
	}
	for name, edit := range cases {
		rec := e.do("POST", "/ia/retouche", cookie, retouchForm(csrf, edit))
		if r := decodeRetouch(t, rec); rec.Code < 400 || r.Error == "" {
			t.Errorf("%s : %d %+v", name, rec.Code, r)
		}
	}
	if n := f.count(); n != 0 {
		t.Errorf("%d appels au service pour des demandes refusées", n)
	}
}

func TestRetoucheSansCle(t *testing.T) {
	e, _ := newRetouchEnv(t, "", nil)
	cookie, csrf := e.login()
	if rec := e.do("POST", "/ia/retouche", cookie, retouchForm(csrf, nil)); rec.Code != http.StatusNotFound {
		t.Errorf("sans clé : %d", rec.Code)
	}
}

func TestRetoucheGratuitSature(t *testing.T) {
	e, f := newRetouchEnv(t, iaKey, nil)
	f.status = http.StatusTooManyRequests
	cookie, csrf := e.login()
	rec := e.do("POST", "/ia/retouche", cookie, retouchForm(csrf, nil))
	r := decodeRetouch(t, rec)
	if rec.Code != http.StatusBadGateway || !r.Saturated || !strings.Contains(r.Error, "saturés") {
		t.Errorf("saturé : %d %+v", rec.Code, r)
	}
	rec = e.do("POST", "/ia/retouche", cookie, retouchForm(csrf, func(v url.Values) { v.Set("modele", ia.CheapModel) }))
	if r := decodeRetouch(t, rec); r.Saturated {
		t.Errorf("DeepSeek n'est pas un modèle gratuit saturé : %+v", r)
	}
}

func TestRetoucheSimultanees(t *testing.T) {
	e, f := newRetouchEnv(t, iaKey, nil)
	f.gate = make(chan struct{})
	cookie, csrf := e.login()
	var wg sync.WaitGroup
	for i := 0; i < retouchParallels; i++ {
		wg.Add(1)
		go func() { defer wg.Done(); e.do("POST", "/ia/retouche", cookie, retouchForm(csrf, nil)) }()
	}
	for f.count() < retouchParallels {
		time.Sleep(5 * time.Millisecond)
	}
	if rec := e.do("POST", "/ia/retouche", cookie, retouchForm(csrf, nil)); rec.Code != http.StatusTooManyRequests {
		t.Errorf("retouche de trop : %d", rec.Code)
	}
	close(f.gate)
	wg.Wait()
}

func TestRetoucheAnnulee(t *testing.T) {
	var logs bytes.Buffer
	e, f := newRetouchEnv(t, iaKey, &logs)
	f.gate = make(chan struct{})
	defer close(f.gate)
	cookie, csrf := e.login()
	ctx, cancel := context.WithCancel(context.Background())
	r := httptest.NewRequest("POST", "/ia/retouche", strings.NewReader(retouchForm(csrf, nil).Encode())).WithContext(ctx)
	r.RemoteAddr = "192.0.2.10:4000"
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	r.AddCookie(&http.Cookie{Name: sessionCookie, Value: cookie})
	done := make(chan *httptest.ResponseRecorder)
	go func() { rec := httptest.NewRecorder(); e.s.ServeHTTP(rec, r); done <- rec }()
	for f.count() < 1 {
		time.Sleep(5 * time.Millisecond)
	}
	cancel()
	select {
	case rec := <-done:
		if rec.Body.Len() != 0 {
			t.Errorf("réponse après annulation : %s", rec.Body.String())
		}
	case <-time.After(5 * time.Second):
		t.Fatal("l'annulation n'interrompt pas l'appel au service")
	}
	if !strings.Contains(logs.String(), "retouche par IA annulée") {
		t.Errorf("journal : %s", logs.String())
	}
}

func TestRetoucheDansEditeur(t *testing.T) {
	e, _ := newRetouchEnv(t, iaKey, nil)
	cookie, _ := e.login()
	page := e.do("GET", "/nouvelle", cookie, nil).Body.String()
	mustContain(t, page, `<datalist id="retouche-modeles">`,
		`<option value="openrouter/free" label="Modèle gratuit" data-prix="gratuit">`,
		`<option value="deepseek/deepseek-v4.1-flash" label="DeepSeek V4.1 Flash" data-prix="0,05 $ / 0,48 $" data-secours>`,
		`<option value="~moonshotai/kimi-pro-latest" label="Kimi Pro" data-prix=`)
	// Par prix des jetons lus croissant.
	if i, j, k := strings.Index(page, `"openrouter/free"`), strings.Index(page, `"~openai/gpt-luna-latest"`), strings.Index(page, `"qwen/qwen4-max"`); !(i < j && j < k) {
		t.Errorf("ordre des modèles : %d %d %d", i, j, k)
	}
	for _, gone := range []string{"gemini", "haiku", "centime par retouche"} {
		if strings.Contains(page, gone) {
			t.Errorf("la page ne devrait plus contenir %q", gone)
		}
	}
	if strings.Index(page, "openrouter/free") > strings.Index(page, "deepseek/") {
		t.Error("le modèle gratuit doit venir en premier")
	}
	e2, _ := newRetouchEnv(t, "", nil)
	cookie, _ = e2.login()
	if page := e2.do("GET", "/nouvelle", cookie, nil).Body.String(); strings.Contains(page, "retouche-modeles") {
		t.Error("sans clé, pas de retouche")
	}
}

// postRetouch envoie une retouche en multipart, avec des images.
func (e *editEnv) postRetouch(cookie string, fields url.Values, images ...string) *httptest.ResponseRecorder {
	e.t.Helper()
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	for k, vs := range fields {
		for _, v := range vs {
			mw.WriteField(k, v)
		}
	}
	for i, img := range images {
		fw, _ := mw.CreateFormFile("images", fmt.Sprintf("capture-%d.jpg", i+1))
		fw.Write([]byte(img))
	}
	mw.Close()
	r := httptest.NewRequest("POST", "/ia/retouche", &buf)
	r.Header.Set("Content-Type", mw.FormDataContentType())
	if cookie != "" {
		r.AddCookie(&http.Cookie{Name: sessionCookie, Value: cookie})
	}
	rec := httptest.NewRecorder()
	e.s.ServeHTTP(rec, r)
	return rec
}

func TestRetoucheAvecImages(t *testing.T) {
	var logs bytes.Buffer
	e, f := newRetouchEnv(t, iaKey, &logs)
	cookie, csrf := e.login()
	// Image sans consigne : consigne implicite, image transmise au modèle.
	rec := e.postRetouch(cookie, retouchForm(csrf, func(v url.Values) { v.Set("consigne", "") }), jpeg, png)
	if r := decodeRetouch(t, rec); rec.Code != 200 || r.Text == "" {
		t.Fatalf("retouche avec images : %d %+v", rec.Code, r)
	}
	sent := f.bodies[len(f.bodies)-1]
	for _, want := range []string{"data:image/jpeg;base64,", "data:image/png;base64,", "Image jointe 2", "Mets la chanson en accord avec l'image jointe"} {
		if !strings.Contains(sent, want) {
			t.Errorf("requête au modèle sans %q : %.400s", want, sent)
		}
	}
	if !strings.Contains(logs.String(), "images=2") {
		t.Errorf("journal sans le nombre d'images :\n%s", logs.String())
	}
	// Refus : fichier qui n'est pas une image, trop d'images, jeton absent.
	for name, c := range map[string]struct {
		images []string
		csrf   string
		code   int
		msg    string
	}{
		"pas une image":  {[]string{"%PDF-1.4 x"}, csrf, 400, "n'est pas une image"},
		"trop d'images":  {[]string{jpeg, jpeg, jpeg, jpeg, jpeg}, csrf, 400, "Trop d'images"},
		"jeton invalide": {[]string{jpeg}, "faux", 403, "Jeton"},
	} {
		calls := f.count()
		rec := e.postRetouch(cookie, retouchForm(c.csrf, nil), c.images...)
		if rec.Code != c.code || !strings.Contains(rec.Body.String(), c.msg) || f.count() != calls {
			t.Errorf("%s : %d %s", name, rec.Code, rec.Body)
		}
	}
	if rec := e.postRetouch("", retouchForm(csrf, nil), jpeg); rec.Code != 403 {
		t.Errorf("sans session : %d", rec.Code)
	}
	// Sans image, la consigne reste obligatoire.
	if rec := e.postRetouch(cookie, retouchForm(csrf, func(v url.Values) { v.Set("consigne", " ") })); rec.Code != 400 {
		t.Errorf("sans consigne ni image : %d", rec.Code)
	}
}
