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
	"testing"
)

const retouchSong = `{title: Essai}
{artist: Moi}

{start_of_verse}
[Am]Quand le [C]soleil [Am]brille
Deux
Trois
Quatre
Cinq
Six
Sept
Huit
{end_of_verse}
`

// fakeRetouch répond aux appels successifs par les contenus donnés, et garde
// les messages reçus.
type fakeRetouch struct {
	srv      *httptest.Server
	replies  []string
	requests [][]Message
}

func newFakeRetouch(t *testing.T, replies ...string) *fakeRetouch {
	f := &fakeRetouch{replies: replies}
	f.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		var req struct {
			Model    string    `json:"model"`
			Messages []Message `json:"messages"`
			Tools    []Tool    `json:"tools"`
		}
		json.Unmarshal(body, &req)
		if len(req.Tools) > 0 {
			t.Errorf("la retouche ne propose pas d'outils")
		}
		f.requests = append(f.requests, req.Messages)
		if len(f.replies) == 0 {
			t.Fatal("appel inattendu")
		}
		content := f.replies[0]
		f.replies = f.replies[1:]
		out, _ := json.Marshal(map[string]any{
			"choices": []any{map[string]any{"message": map[string]any{"content": content}}},
			"usage":   map[string]any{"cost": 0.0001, "prompt_tokens": 100, "completion_tokens": 50},
		})
		w.Write(out)
	}))
	t.Cleanup(f.srv.Close)
	return f
}

func (f *fakeRetouch) client() *Client {
	return NewClient(Config{Key: "sk-test", Model: DefaultModel, BaseURL: f.srv.URL})
}

func block(s string) string { return "```chordpro\n" + s + "```" }

func TestRetoucheBloc(t *testing.T) {
	want := strings.Replace(retouchSong, "[Am]Quand le [C]soleil [Am]brille", "Quand le [C]soleil brille", 1)
	f := newFakeRetouch(t, "J'ai retiré les deux Am de la ligne 5.\n\n"+block(want))
	res, err := Retouch(context.Background(), f.client(), RetouchRequest{Text: retouchSong, Instruction: "enlève tous les Lam ligne 5", Line: 5, Model: FreeModel})
	if err != nil {
		t.Fatal(err)
	}
	if res.Text != want || res.Message != "J'ai retiré les deux Am de la ligne 5." || len(res.Problems) != 0 || res.Outcome() != "proposition" {
		t.Errorf("résultat : %+v", res)
	}
	if res.Cost != 0.0001 || res.Tokens != 150 {
		t.Errorf("coût : %v, jetons : %d", res.Cost, res.Tokens)
	}
	msgs := f.requests[0]
	user := msgs[1].Content.(string)
	for _, s := range []string{" 1| {title: Essai}", " 5| [Am]Quand le [C]soleil [Am]brille", "13| {end_of_verse}",
		"Ligne visée par l'administrateur (curseur) : 5\n 5| [Am]Quand", "Consigne : enlève tous les Lam ligne 5"} {
		if !strings.Contains(user, s) {
			t.Errorf("message sans %q :\n%s", s, user)
		}
	}
	if msgs[0].Role != "system" || !strings.Contains(msgs[0].Content.(string), "Applique exactement la consigne") {
		t.Errorf("consigne système : %v", msgs[0])
	}
}

func TestRetoucheSansLigneVisee(t *testing.T) {
	f := newFakeRetouch(t, block(retouchSong))
	if _, err := Retouch(context.Background(), f.client(), RetouchRequest{Text: retouchSong, Instruction: "x", Model: FreeModel}); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(f.requests[0][1].Content.(string), "Ligne visée") {
		t.Error("aucune ligne visée ne doit être indiquée")
	}
}

func TestRetoucheNumerosRecopies(t *testing.T) {
	var numbered strings.Builder
	for i, l := range strings.Split(strings.TrimSuffix(retouchSong, "\n"), "\n") {
		fmt.Fprintf(&numbered, "%2d| %s\n", i+1, l)
	}
	f := newFakeRetouch(t, block(numbered.String()))
	res, err := Retouch(context.Background(), f.client(), RetouchRequest{Text: retouchSong, Instruction: "x", Model: FreeModel})
	if err != nil || res.Text != retouchSong {
		t.Errorf("numéros non retirés : %v\n%s", err, res.Text)
	}
}

func TestRetoucheQuestion(t *testing.T) {
	f := newFakeRetouch(t, "Quel couplet voulez-vous modifier ?")
	res, err := Retouch(context.Background(), f.client(), RetouchRequest{Text: retouchSong, Instruction: "change le couplet", Model: CheapModel})
	if err != nil || res.Text != "" || res.Message != "Quel couplet voulez-vous modifier ?" || res.Outcome() != "message" {
		t.Errorf("question : %v %+v", err, res)
	}
}

func TestRetoucheTronquee(t *testing.T) {
	f := newFakeRetouch(t, block("{title: Essai}\n[Am]Quand le soleil\n"))
	_, err := Retouch(context.Background(), f.client(), RetouchRequest{Text: retouchSong, Instruction: "mets en Ré", Model: FreeModel})
	if !errors.Is(err, ErrIncomplete) {
		t.Errorf("réponse tronquée acceptée : %v", err)
	}
	// La consigne demande de supprimer : la réponse courte est acceptée.
	f = newFakeRetouch(t, block("{title: Essai}\n[Am]Quand le soleil\n"))
	if _, err := Retouch(context.Background(), f.client(), RetouchRequest{Text: retouchSong, Instruction: "supprime le couplet", Model: FreeModel}); err != nil {
		t.Errorf("suppression demandée : %v", err)
	}
}

func TestRetoucheCorrigeeALaRelance(t *testing.T) {
	bad := strings.Replace(retouchSong, "[C]soleil", "[Lam]soleil", 1)
	good := strings.Replace(retouchSong, "[C]soleil", "[Am]soleil", 1)
	f := newFakeRetouch(t, "Fait.\n"+block(bad), "Corrigé.\n"+block(good))
	res, err := Retouch(context.Background(), f.client(), RetouchRequest{Text: retouchSong, Instruction: "remplace Do par Lam", Model: FreeModel})
	if err != nil || res.Text != good || len(res.Problems) != 0 || res.Message != "Corrigé." {
		t.Errorf("relance : %v %+v", err, res)
	}
	if len(f.requests) != 2 || len(f.requests[1]) != 4 || !strings.Contains(f.requests[1][3].Content.(string), "Lam") {
		t.Errorf("message de correction : %+v", f.requests)
	}
	if res.Cost != 0.0002 {
		t.Errorf("coût cumulé : %v", res.Cost)
	}
}

func TestRetoucheInvalideApresRelance(t *testing.T) {
	bad := strings.Replace(retouchSong, "[C]soleil", "[Lam]soleil", 1)
	f := newFakeRetouch(t, block(bad), block(bad))
	res, err := Retouch(context.Background(), f.client(), RetouchRequest{Text: retouchSong, Instruction: "x", Model: FreeModel})
	if err != nil || res.Text != bad || len(res.Problems) == 0 || res.Outcome() != "invalide" {
		t.Errorf("invalide : %v %+v", err, res)
	}
}

func TestRetoucheProblemeDejaPresent(t *testing.T) {
	before := strings.Replace(retouchSong, "[C]soleil", "[Lam]soleil", 1)
	after := strings.Replace(before, "Deux", "Deux !", 1)
	f := newFakeRetouch(t, block(after))
	res, err := Retouch(context.Background(), f.client(), RetouchRequest{Text: before, Instruction: "x", Model: FreeModel})
	if err != nil || res.Text != after || len(res.Problems) != 0 || len(f.requests) != 1 {
		t.Errorf("problème déjà présent : %v %+v (%d appels)", err, res, len(f.requests))
	}
}

func TestRetoucheChansonSansBloc(t *testing.T) {
	f := newFakeRetouch(t, retouchSong)
	res, err := Retouch(context.Background(), f.client(), RetouchRequest{Text: retouchSong, Instruction: "x", Model: FreeModel})
	if err != nil || res.Text != retouchSong {
		t.Errorf("chanson sans bloc : %v %+v", err, res)
	}
}

func TestRetoucheAnnulee(t *testing.T) {
	f := newFakeRetouch(t, block(retouchSong))
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := Retouch(ctx, f.client(), RetouchRequest{Text: retouchSong, Instruction: "x", Model: FreeModel}); !errors.Is(err, context.Canceled) {
		t.Errorf("annulation : %v", err)
	}
}

func TestRetoucheLignesModifiees(t *testing.T) {
	cases := []struct{ name, reply, want string }{
		{"remplacement", "J'ai retiré les Am.\n```modifs\n5| Quand le [C]soleil brille\n```",
			strings.Replace(retouchSong, "[Am]Quand le [C]soleil [Am]brille", "Quand le [C]soleil brille", 1)},
		{"suppression et ajout", "```modifs :\n6-\n7+| Sept et demi\n0+| # tout début\n```",
			"# tout début\n" + strings.Replace(strings.Replace(retouchSong, "Deux\n", "", 1), "Trois\n", "Trois\nSept et demi\n", 1)},
		{"ligne vidée", "```modifs\n6|\n```", strings.Replace(retouchSong, "Deux\n", "\n", 1)},
		{"sans bloc", "13+| {comment: fin}", retouchSong + "{comment: fin}\n"},
		{"bloc vide : aucune modification", "Il n'y a pas de Lam ligne 6.\n```modifs\n```", retouchSong},
	}
	for _, c := range cases {
		f := newFakeRetouch(t, c.reply)
		res, err := Retouch(context.Background(), f.client(), RetouchRequest{Text: retouchSong, Instruction: "x", Model: FreeModel})
		if err != nil || res.Text != c.want {
			t.Errorf("%s : %v\n%q\nattendu\n%q", c.name, err, res.Text, c.want)
		}
	}
}

func TestRetoucheModificationsIllisibles(t *testing.T) {
	// Numéro hors de la chanson, ou ligne étrangère au format : pas de proposition.
	for _, reply := range []string{"```modifs\n99| hors chanson\n```", "```modifs\n5| ok\ntexte libre\n```"} {
		f := newFakeRetouch(t, reply)
		res, err := Retouch(context.Background(), f.client(), RetouchRequest{Text: retouchSong, Instruction: "x", Model: FreeModel})
		if err != nil || res.Text != "" || res.Message == "" {
			t.Errorf("%q : %v %+v", reply, err, res)
		}
	}
}

func TestRetoucheAvecImage(t *testing.T) {
	f := newFakeRetouch(t, "J'ai corrigé l'accord.\n```modifs\n5| [Am]Quand le [G]soleil [Am]brille\n```")
	res, err := Retouch(context.Background(), f.client(), RetouchRequest{Text: retouchSong, Instruction: "corrige d'après la photo",
		Model: FreeModel, Images: []Source{{Name: "image-1", MIME: "image/jpeg", Data: []byte{1, 2}}}})
	if err != nil || !strings.Contains(res.Text, "[Am]Quand le [G]soleil [Am]brille") {
		t.Fatalf("retouche : %+v %v", res, err)
	}
	b, _ := json.Marshal(f.requests[0][1].Content)
	for _, want := range []string{"corrige d'après la photo", "Image jointe 1", "data:image/jpeg;base64,AQI="} {
		if !strings.Contains(string(b), want) {
			t.Errorf("message sans %q : %s", want, b)
		}
	}
}
