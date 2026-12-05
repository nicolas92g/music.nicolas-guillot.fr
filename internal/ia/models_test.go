package ia

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestModelesListeEtPrix(t *testing.T) {
	var auth string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		auth = r.Header.Get("Authorization")
		w.Write([]byte(`{"data":[{"id":"google/gemini-3.1-flash-lite","pricing":{"prompt":"0.0000002","completion":"0.000001"}}]}`))
	}))
	defer srv.Close()

	// Modèle de la configuration hors liste : proposé en premier, par défaut.
	ms := NewModels(Config{Key: "sk-secret", Model: "perso/modele", BaseURL: srv.URL}, nil)
	list := ms.List()
	if list[0].ID != "perso/modele" || !list[0].Default || len(list) != len(catalog)+1 {
		t.Fatalf("liste : %+v", list[0])
	}
	if !ms.Allowed("perso/modele") || !ms.Allowed("openrouter/free") || ms.Allowed("anthropic/claude-opus-5.5") {
		t.Error("modèles permis")
	}
	if !list[1].Free() || list[1].ID != "openrouter/free" {
		t.Errorf("modèle gratuit : %+v", list[1])
	}

	// Les prix d'OpenRouter remplacent ceux notés, une fois lus.
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		for _, m := range ms.List() {
			if m.ID == "google/gemini-3.1-flash-lite" && m.Input > 0.19 && m.Input < 0.21 && m.Output > 0.99 && m.Output < 1.01 {
				if auth != "" {
					t.Error("clé envoyée pour la liste publique des modèles")
				}
				return
			}
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Error("prix non mis à jour")
}

func TestModelesDefautDansLaListe(t *testing.T) {
	ms := NewModels(Config{Model: DefaultModel, BaseURL: "http://127.0.0.1:1"}, nil)
	n := 0
	for _, m := range ms.List() {
		if m.Default {
			n++
			if m.ID != DefaultModel || m.Input <= 0 {
				t.Errorf("par défaut : %+v", m)
			}
		}
	}
	if n != 1 || len(ms.List()) != len(catalog) {
		t.Errorf("%d modèles par défaut", n)
	}
}
