package ia

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

// fakeRouter est un faux service OpenRouter : il renvoie les réponses
// préparées dans l'ordre et garde les requêtes reçues.
type fakeRouter struct {
	mu       sync.Mutex
	replies  []string
	requests []map[string]any
	srv      *httptest.Server
}

func newFakeRouter(t *testing.T, replies ...string) *fakeRouter {
	f := &fakeRouter{replies: replies}
	f.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req map[string]any
		body, _ := io.ReadAll(r.Body)
		json.Unmarshal(body, &req)
		f.mu.Lock()
		defer f.mu.Unlock()
		f.requests = append(f.requests, req)
		if len(f.replies) == 0 {
			t.Errorf("appel en trop : %s", truncateRunes(string(body), 300))
			w.WriteHeader(500)
			return
		}
		w.Write([]byte(f.replies[0]))
		f.replies = f.replies[1:]
	}))
	t.Cleanup(f.srv.Close)
	return f
}

// call : réponse du modèle qui appelle un outil.
func call(name string, args map[string]any, cost float64) string {
	a, _ := json.Marshal(args)
	r := map[string]any{"choices": []any{map[string]any{"message": map[string]any{"content": "",
		"tool_calls": []any{map[string]any{"id": "c-" + name, "type": "function", "function": map[string]any{"name": name, "arguments": string(a)}}}}}},
		"usage": map[string]any{"cost": cost}}
	b, _ := json.Marshal(r)
	return string(b)
}

// text : réponse du modèle en texte (avec citations éventuelles).
func text(content string, cost float64, urls ...string) string {
	var ann []any
	for _, u := range urls {
		ann = append(ann, map[string]any{"type": "url_citation", "url_citation": map[string]any{"url": u, "title": "Titre de " + u}})
	}
	b, _ := json.Marshal(map[string]any{"choices": []any{map[string]any{"message": map[string]any{"content": content, "annotations": ann}}}, "usage": map[string]any{"cost": cost}})
	return string(b)
}

func (f *fakeRouter) agent(fetcher *Fetcher) *Agent {
	if fetcher == nil {
		fetcher = NewFetcher()
	}
	return &Agent{client: NewClient(Config{Key: "sk-test", Model: "m", BaseURL: f.srv.URL}), fetcher: fetcher}
}

// toolResult renvoie le contenu du résultat d'outil de la requête i.
func (f *fakeRouter) toolResult(i int) string {
	msgs := f.requests[i]["messages"].([]any)
	last := msgs[len(msgs)-1].(map[string]any)
	s, _ := last["content"].(string)
	return s
}

const valide = "{title: Ma chanson}\n{artist: Moi}\n{start_of_verse: Couplet 1}\n[G]Il était une [D4]fois\n{end_of_verse}\n"

func TestAgentLienRechercheEtPartition(t *testing.T) {
	page := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		w.Write([]byte(pageAccords))
	}))
	defer page.Close()
	f := newFakeRouter(t,
		call("rechercher", map[string]any{"requete": "Ma chanson Moi tonalité"}, 0.001),
		text("La tonalité originale est G.", 0.008, "https://exemple.fr/source"),
		call("rendre_partition", map[string]any{"chordpro": valide, "remarques": []string{"Tonalité trouvée sur exemple.fr."}}, 0.002),
	)
	var steps []string
	res, err := f.agent(fetcherPour(port(t, page))).Run(context.Background(), Request{URL: page.URL + "/p", Instruction: "mets un capo 2"}, StepFunc(func(s string) { steps = append(steps, s) }))
	if err != nil {
		t.Fatal(err)
	}
	if res.ChordPro != valide || res.Cost < 0.0109 || res.Cost > 0.0111 || len(res.Notes) != 1 {
		t.Errorf("résultat : %+v", res)
	}
	if len(res.Links) != 2 || res.Links[0].URL != page.URL+"/p" || res.Links[1].URL != "https://exemple.fr/source" {
		t.Errorf("sources : %+v", res.Links)
	}
	if strings.Join(steps, " | ") != "Lecture de la page 127.0.0.1:"+port(t, page)+" | Écriture de la partition | Recherche : Ma chanson Moi tonalité" {
		t.Errorf("étapes : %q", steps)
	}
	// Premier appel : consignes, page lue par le serveur, consigne, outils.
	first, _ := json.Marshal(f.requests[0])
	for _, want := range []string{"[Ebmaj7]Il était une [D4]fois", "mets un capo 2", "rendre_partition", "ne déduis jamais d'accords de la mélodie"} {
		if !strings.Contains(string(first), want) {
			t.Errorf("premier appel sans %q", want)
		}
	}
	// Lien seul : pas de réflexion.
	if r := f.requests[0]["reasoning"].(map[string]any); r["enabled"] != false {
		t.Errorf("lien : réflexion %v", r)
	}
	// La recherche passe par l'extension web, sans outils.
	if p := f.requests[1]["plugins"].([]any)[0].(map[string]any); p["id"] != "web" || f.requests[1]["tools"] != nil {
		t.Errorf("recherche : %v", f.requests[1])
	}
	if !strings.Contains(f.toolResult(2), "La tonalité originale est G.") || !strings.Contains(f.toolResult(2), "https://exemple.fr/source") {
		t.Errorf("résultat de recherche : %s", f.toolResult(2))
	}
}

func TestAgentCorrection(t *testing.T) {
	invalide := strings.Replace(valide, "[G]", "[Sol]", 1)
	f := newFakeRouter(t,
		call("rendre_partition", map[string]any{"chordpro": invalide, "remarques": []string{"première"}}, 0),
		call("rendre_partition", map[string]any{"chordpro": valide, "remarques": []string{"corrigée"}}, 0),
	)
	res, err := f.agent(nil).Run(context.Background(), Request{Pasted: "Il était une fois"}, StepFunc(func(string) {}))
	if err != nil {
		t.Fatal(err)
	}
	if res.ChordPro != valide || strings.Join(res.Notes, "|") != "corrigée" {
		t.Errorf("résultat : %+v", res)
	}
	if !strings.Contains(f.toolResult(1), "Accord invalide : « Sol »") || !strings.Contains(f.toolResult(1), "« G »") {
		t.Errorf("message de correction : %s", f.toolResult(1))
	}
}

func TestAgentInvalidePersistant(t *testing.T) {
	invalide := "{artist: Moi}\n[G]sans titre\n"
	var replies []string
	for i := 0; i <= maxCorrections; i++ {
		replies = append(replies, call("rendre_partition", map[string]any{"chordpro": invalide, "remarques": []string{}}, 0))
	}
	f := newFakeRouter(t, replies...)
	res, err := f.agent(nil).Run(context.Background(), Request{Pasted: "x"}, StepFunc(func(string) {}))
	if !errors.Is(err, ErrInvalid) || res == nil || res.ChordPro != invalide || len(res.Problems) == 0 {
		t.Fatalf("échec attendu : %v %+v", err, res)
	}
}

func TestAgentReponseEnTexte(t *testing.T) {
	f := newFakeRouter(t,
		text("Je réfléchis…", 0),
		text("Voici la partition :\n```chordpro\n"+valide+"```\n", 0),
	)
	res, err := f.agent(nil).Run(context.Background(), Request{Pasted: "x"}, StepFunc(func(string) {}))
	if err != nil || res.ChordPro != valide {
		t.Fatalf("%v %+v", err, res)
	}
	if !strings.Contains(f.toolResult(1), "rendre_partition") {
		t.Errorf("relance : %s", f.toolResult(1))
	}
}

func TestAgentPhotosPDFetOption(t *testing.T) {
	f := newFakeRouter(t, call("rendre_partition", map[string]any{"chordpro": valide, "remarques": []string{}}, 0))
	var steps []string
	_, err := f.agent(nil).Run(context.Background(), Request{Styles: []string{"Variété", " musique  médiévale "}, Sources: []Source{
		{Name: "page1.jpg", MIME: "image/jpeg", Data: []byte{1, 2}},
		{Name: "page2.jpg", MIME: "image/jpeg", Data: []byte{3}},
		{Name: "doc.pdf", MIME: "application/pdf", Data: []byte("%PDF")},
		{Name: "paroles.txt", MIME: "text/plain", Data: []byte("Il était une fois")},
	}}, StepFunc(func(s string) { steps = append(steps, s) }))
	if err != nil {
		t.Fatal(err)
	}
	b, _ := json.Marshal(f.requests[0])
	s := string(b)
	i1, i2, i3 := strings.Index(s, "data:image/jpeg;base64,AQI="), strings.Index(s, "data:image/jpeg;base64,Aw=="), strings.Index(s, "data:application/pdf;base64,JVBERg==")
	if i1 < 0 || i2 < i1 || i3 < i2 || !strings.Contains(s, "Il était une fois") || !strings.Contains(s, "ne déduis jamais d'accords de la mélodie") {
		t.Errorf("sources mal transmises : %s", truncateRunes(s, 2000))
	}
	if !strings.Contains(s, "Styles déjà utilisés sur le site : « Variété », « musique médiévale ». Choisis le ou les styles en priorité dans cette liste") {
		t.Errorf("styles du site absents de la demande : %s", truncateRunes(s, 1500))
	}
	if p := f.requests[0]["plugins"].([]any)[0].(map[string]any); p["id"] != "file-parser" {
		t.Errorf("PDF sans file-parser : %v", f.requests[0]["plugins"])
	}
	if r := f.requests[0]["reasoning"].(map[string]any); r["effort"] != "low" {
		t.Errorf("photos : réflexion %v", r)
	}
	if steps[0] != "Lecture de 2 photos" {
		t.Errorf("étapes : %q", steps)
	}
}

func TestAgentLimiteDeRecherches(t *testing.T) {
	var replies []string
	for i := 0; i <= maxSearches; i++ {
		replies = append(replies, call("rechercher", map[string]any{"requete": "q"}, 0))
		if i < maxSearches {
			replies = append(replies, text("réponse", 0))
		}
	}
	replies = append(replies, call("rendre_partition", map[string]any{"chordpro": valide, "remarques": []string{}}, 0))
	f := newFakeRouter(t, replies...)
	if _, err := f.agent(nil).Run(context.Background(), Request{Pasted: "x"}, StepFunc(func(string) {})); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(f.toolResult(len(f.requests)-1), "Limite de recherches atteinte") {
		t.Errorf("recherche de trop : %s", f.toolResult(len(f.requests)-1))
	}
}

func TestAgentDemandeVideEtErreurService(t *testing.T) {
	f := newFakeRouter(t)
	if _, err := f.agent(nil).Run(context.Background(), Request{Instruction: "seulement une consigne"}, StepFunc(func(string) {})); err == nil || !strings.Contains(err.Error(), "Ajoutez au moins une source") {
		t.Errorf("demande vide : %v", err)
	}
	f = newFakeRouter(t, `{"error":{"code":402,"message":"Insufficient credits"}}`)
	_, err := f.agent(nil).Run(context.Background(), Request{Pasted: "x"}, StepFunc(func(string) {}))
	var ae *APIError
	if !errors.As(err, &ae) || !strings.Contains(ae.Message, "Crédit OpenRouter épuisé") {
		t.Errorf("erreur du service : %v", err)
	}
}

func TestCompletionDesCouplets(t *testing.T) {
	src := "{title: T}\n{artist: A}\n{sov: C1}\n[G]la la\n{eov}\n{sov: C2}\nli li\n{eov}\n{sov: C3}\n[C]lo\n{eov}\n{sov: C4}\nlu\n{eov}\n"
	got, note := completeVerses(src)
	if !strings.HasPrefix(got, "{title: T}\n{meta: synchro couplets}\n{artist: A}") || !strings.Contains(note, "Les couplets 2 et 4 n'avaient pas d'accords") {
		t.Errorf("complétion : %q %q", got, note)
	}
	for _, s := range []string{
		"{title: T}\n{sov}\nla\n{eov}\n{sov}\nli\n{eov}\n",                              // premier couplet sans accords
		"{title: T}\n{sov}\n[G]la\n{eov}\n{sov}\n[C]li\n{eov}\n",                        // tous annotés
		"{title: T}\n{meta: synchro couplets}\n{sov}\n[G]la\n{eov}\n{sov}\nli\n{eov}\n", // déjà marquée
	} {
		if got, note := completeVerses(s); got != s || note != "" {
			t.Errorf("modifiée à tort : %q", s)
		}
	}
	if _, note := completeVerses("{title: T}\n{sov}\n[G]la\n{eov}\n{sov}\nli\n{eov}\n"); !strings.Contains(note, "Le couplet 2 n'avait pas") {
		t.Errorf("singulier : %q", note)
	}
}

func TestRappelDeRefrainDeballe(t *testing.T) {
	src := "{title: T}\n{soc: Refrain}\n[G]la\n{eoc}\n{sov}\n[C]li\n{eov}\n{start_of_chorus: Refrain}\n{chorus}\n{end_of_chorus}\n{soc}\n{chorus: Final}\n{eoc}\n"
	f := newFakeRouter(t, call("rendre_partition", map[string]any{"chordpro": src, "remarques": []string{}}, 0))
	res, err := f.agent(nil).Run(context.Background(), Request{Pasted: "x"}, StepFunc(func(string) {}))
	if err != nil {
		t.Fatal(err)
	}
	want := "{title: T}\n{soc: Refrain}\n[G]la\n{eoc}\n{sov}\n[C]li\n{eov}\n{chorus}\n{chorus: Final}\n"
	if res.ChordPro != want {
		t.Errorf("rappels :\n%s", res.ChordPro)
	}
}

func TestLirePageSansAdresse(t *testing.T) {
	f := newFakeRouter(t,
		call("lire_page", map[string]any{"url": "feuille.jpg"}, 0),
		call("rendre_partition", map[string]any{"chordpro": valide, "remarques": []string{}}, 0),
	)
	var steps []string
	if _, err := f.agent(nil).Run(context.Background(), Request{Pasted: "x"}, StepFunc(func(s string) { steps = append(steps, s) })); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(f.toolResult(1), "déjà joints") || strings.Contains(strings.Join(steps, "|"), "feuille.jpg") {
		t.Errorf("outil : %q, étapes %q", f.toolResult(1), steps)
	}
}

// Les accords viennent des sources : la consigne interdit d'en chercher
// d'autres, sauf quand les sources n'en ont aucun (signalé dans les remarques).
func TestPromptChordSources(t *testing.T) {
	for _, want := range []string{"ne cherche jamais d'autres accords", "Aucun accord dans les sources : accords repris de", "choisis en priorité parmi eux"} {
		if !strings.Contains(systemPrompt, want) {
			t.Errorf("consigne sans %q", want)
		}
	}
}

// La consommation est publiée après chaque appel au modèle.
type usageRec struct{ tokens []int }

func (u *usageRec) Step(string)                 {}
func (u *usageRec) Usage(tokens int, _ float64) { u.tokens = append(u.tokens, tokens) }

func TestAgentConsommationEnDirect(t *testing.T) {
	withUsage := func(r string, tokens int) string {
		var m map[string]any
		json.Unmarshal([]byte(r), &m)
		m["usage"].(map[string]any)["prompt_tokens"] = tokens
		b, _ := json.Marshal(m)
		return string(b)
	}
	f := newFakeRouter(t,
		withUsage(call("rechercher", map[string]any{"requete": "q"}, 0.001), 100),
		withUsage(text("réponse", 0.002), 50),
		withUsage(call("rendre_partition", map[string]any{"chordpro": valide, "remarques": []string{}}, 0.003), 200),
	)
	u := &usageRec{}
	res, err := f.agent(nil).Run(context.Background(), Request{Pasted: "x", Model: "autre/modele"}, u)
	if err != nil {
		t.Fatal(err)
	}
	if want := []int{100, 150, 350}; fmt.Sprint(u.tokens) != fmt.Sprint(want) || res.Tokens != 350 {
		t.Errorf("jetons publiés : %v, total %d", u.tokens, res.Tokens)
	}
	for i, req := range f.requests {
		if req["model"] != "autre/modele" {
			t.Errorf("appel %d : modèle %v", i, req["model"])
		}
	}
}
