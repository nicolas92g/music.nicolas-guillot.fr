package ia

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestClientRequeteEtReponse(t *testing.T) {
	var got map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/chat/completions" || r.Header.Get("Authorization") != "Bearer sk-test" {
			t.Errorf("requête : %s %s", r.URL.Path, r.Header.Get("Authorization"))
		}
		body, _ := io.ReadAll(r.Body)
		json.Unmarshal(body, &got)
		w.Write([]byte(`{"choices":[{"message":{"content":"ok","tool_calls":[{"id":"a1","type":"function","function":{"name":"rendre_partition","arguments":"{\"chordpro\":\"x\"}"}}],
			"annotations":[{"type":"url_citation","url_citation":{"url":"https://fr.wikipedia.org/x","title":"Wiki"}}]}}],"usage":{"cost":0.0012}}`))
	}))
	defer srv.Close()
	c := NewClient(Config{Key: "sk-test", Model: "m/x", BaseURL: srv.URL})
	msgs := []Message{{Role: "user", Content: []Part{{Type: "text", Text: "bonjour"}, {Type: "image_url", ImageURL: &ImageURL{URL: "data:image/jpeg;base64,AA"}}}}}
	r, err := c.Complete(context.Background(), msgs, []Tool{{Type: "function", Function: ToolFunction{Name: "t", Parameters: map[string]any{"type": "object"}}}}, []any{map[string]any{"id": "web"}})
	if err != nil {
		t.Fatal(err)
	}
	if r.Content != "ok" || len(r.ToolCalls) != 1 || r.ToolCalls[0].Function.Name != "rendre_partition" || r.Cost != 0.0012 ||
		r.Annotations[0].URLCitation.URL != "https://fr.wikipedia.org/x" {
		t.Errorf("réponse : %+v", r)
	}
	if got["model"] != "m/x" || got["usage"].(map[string]any)["include"] != true || len(got["tools"].([]any)) != 1 || len(got["plugins"].([]any)) != 1 {
		t.Errorf("corps envoyé : %v", got)
	}
	if r, _ := got["reasoning"].(map[string]any); r["enabled"] != false {
		t.Errorf("sans réflexion par défaut : %v", got["reasoning"])
	}
	part := got["messages"].([]any)[0].(map[string]any)["content"].([]any)[1].(map[string]any)
	if part["image_url"].(map[string]any)["url"] != "data:image/jpeg;base64,AA" {
		t.Errorf("image : %v", part)
	}
}

func TestClientErreurs(t *testing.T) {
	cases := map[int]string{401: "clé OpenRouter est refusée", 402: "Crédit OpenRouter épuisé", 429: "Trop de demandes", 503: "indisponible", 400: "refusé la demande"}
	for status, want := range cases {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(status)
			w.Write([]byte(`{"error":{"code":` + "1" + `,"message":"détail sk-test"}}`))
		}))
		_, err := NewClient(Config{Key: "sk-test", Model: "m", BaseURL: srv.URL}).Complete(context.Background(), nil, nil, nil)
		srv.Close()
		var ae *APIError
		if !errors.As(err, &ae) || ae.Status != status || !strings.Contains(ae.Message, want) {
			t.Errorf("%d : %v", status, err)
		}
	}
	// Modèle gratuit saturé : message dédié.
	busy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(429) }))
	_, err := NewClient(Config{Key: "k", Model: "m", BaseURL: busy.URL}).forRequest(true, "openrouter/free").Complete(context.Background(), nil, nil, nil)
	busy.Close()
	if err == nil || !strings.Contains(err.Error(), "modèles gratuits sont saturés") {
		t.Errorf("gratuit saturé : %v", err)
	}
	// Erreur renvoyée avec un code 200.
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"error":{"code":502,"message":"fournisseur en panne"}}`))
	}))
	defer srv.Close()
	if _, err := NewClient(Config{Key: "k", Model: "m", BaseURL: srv.URL}).Complete(context.Background(), nil, nil, nil); err == nil {
		t.Error("erreur dans un 200 ignorée")
	}
}

func TestClientAnnulation(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.Copy(io.Discard, r.Body) // sinon le serveur ne voit pas la déconnexion du client
		<-r.Context().Done()
	}))
	defer srv.Close()
	ctx, cancel := context.WithCancel(context.Background())
	go func() { time.Sleep(50 * time.Millisecond); cancel() }()
	_, err := NewClient(Config{Key: "k", Model: "m", BaseURL: srv.URL}).Complete(ctx, nil, nil, nil)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("annulation : %v", err)
	}
}
