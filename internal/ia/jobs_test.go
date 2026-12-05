package ia

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"
)

// fakeRunner rend la main quand on lui envoie un résultat, ou à l'annulation.
type fakeRunner struct {
	release chan func() (*Result, error)
}

func (f *fakeRunner) Run(ctx context.Context, req Request, progress Progress) (*Result, error) {
	progress.Step("Lecture")
	select {
	case fn := <-f.release:
		return fn()
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

func waitDone(t *testing.T, js *Jobs, owner, id string) Snapshot {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if s, ok := js.Get(owner, id); ok && s.Done {
			return s
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatal("tâche jamais terminée")
	return Snapshot{}
}

func TestTacheTermineeEtAppartenance(t *testing.T) {
	r := &fakeRunner{release: make(chan func() (*Result, error))}
	js := NewJobs(r, nil)
	id, err := js.Start("moi", Request{Pasted: "x"}, "texte collé")
	if err != nil || len(id) != 32 {
		t.Fatalf("%q %v", id, err)
	}
	if _, ok := js.Get("autre", id); ok {
		t.Error("tâche visible d'une autre session")
	}
	if js.Cancel("autre", id) {
		t.Error("annulable par une autre session")
	}
	r.release <- func() (*Result, error) {
		return &Result{ChordPro: "{title: T}\n", Cost: 0.01, Notes: []string{"n"}}, nil
	}
	s := waitDone(t, js, "moi", id)
	if s.State != StateDone || s.Result.ChordPro != "{title: T}\n" || s.Cost != 0.01 || len(s.Steps) != 1 || s.Label != "texte collé" {
		t.Errorf("état : %+v", s)
	}
	if l := js.List("moi"); len(l) != 1 || len(js.List("autre")) != 0 {
		t.Errorf("liste : %+v", l)
	}
}

func TestTacheErreursEtInvalide(t *testing.T) {
	r := &fakeRunner{release: make(chan func() (*Result, error))}
	js := NewJobs(r, nil)
	id, _ := js.Start("moi", Request{Pasted: "x"}, "")
	r.release <- func() (*Result, error) {
		return nil, &APIError{Status: 402, Message: "Crédit OpenRouter épuisé.", Detail: "x"}
	}
	if s := waitDone(t, js, "moi", id); s.State != StateFailed || s.Error != "Crédit OpenRouter épuisé." {
		t.Errorf("échec : %+v", s)
	}
	id, _ = js.Start("moi", Request{Pasted: "x"}, "")
	r.release <- func() (*Result, error) {
		return &Result{ChordPro: "sans titre", Problems: []string{"Titre manquant"}}, ErrInvalid
	}
	if s := waitDone(t, js, "moi", id); s.State != StateInvalid || s.Result == nil || len(s.Problems) != 1 {
		t.Errorf("invalide : %+v", s)
	}
}

func TestTacheAnnulationLimiteEtDelai(t *testing.T) {
	r := &fakeRunner{release: make(chan func() (*Result, error))}
	js := NewJobs(r, nil)
	a, _ := js.Start("moi", Request{Pasted: "x"}, "")
	b, _ := js.Start("moi", Request{Pasted: "x"}, "")
	if _, err := js.Start("autre", Request{Pasted: "x"}, ""); !errors.Is(err, ErrBusy) {
		t.Fatalf("3e tâche : %v", err)
	}
	if !js.Cancel("moi", a) {
		t.Fatal("annulation")
	}
	if s := waitDone(t, js, "moi", a); s.State != StateCancelled {
		t.Errorf("annulée : %+v", s)
	}
	if _, err := js.Start("moi", Request{Pasted: "x"}, ""); err != nil {
		t.Errorf("place libérée : %v", err)
	}
	js.Cancel("moi", b)

	// Délai dépassé.
	js2 := NewJobs(r, nil)
	js2.timeout = 30 * time.Millisecond
	id, _ := js2.Start("moi", Request{Pasted: "x"}, "")
	if s := waitDone(t, js2, "moi", id); s.State != StateFailed || s.Error == "" {
		t.Errorf("délai : %+v", s)
	}
}

func TestTacheExpiration(t *testing.T) {
	r := &fakeRunner{release: make(chan func() (*Result, error))}
	var mu sync.Mutex
	now := time.Date(2026, 12, 5, 10, 0, 0, 0, time.UTC)
	js := NewJobs(r, nil)
	js.now = func() time.Time { mu.Lock(); defer mu.Unlock(); return now }
	id, _ := js.Start("moi", Request{Pasted: "x"}, "")
	r.release <- func() (*Result, error) { return &Result{}, nil }
	waitDone(t, js, "moi", id)
	mu.Lock()
	now = now.Add(JobTTL - time.Minute)
	mu.Unlock()
	if _, ok := js.Get("moi", id); !ok {
		t.Fatal("expirée trop tôt")
	}
	mu.Lock()
	now = now.Add(2 * time.Minute)
	mu.Unlock()
	if _, ok := js.Get("moi", id); ok {
		t.Fatal("non expirée")
	}
}
