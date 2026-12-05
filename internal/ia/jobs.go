package ia

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"log/slog"
	"sort"
	"sync"
	"time"
)

// Limites des tâches.
const (
	MaxRunning = 2               // générations simultanées
	JobTimeout = 4 * time.Minute // durée maximale d'une génération
	JobTTL     = time.Hour       // conservation après la fin
)

// ErrBusy : trop de générations en cours.
var ErrBusy = errors.New("Une génération est déjà en cours : attendez sa fin ou annulez-la.")

// Runner exécute une demande (l'Agent, ou un faux dans les tests).
type Runner interface {
	Run(ctx context.Context, req Request, progress func(string)) (*Result, error)
}

// État d'une tâche.
const (
	StateRunning   = "en cours"
	StateDone      = "terminée"
	StateInvalid   = "invalide" // partition rendue mais invalide : ouvrable quand même
	StateFailed    = "échec"
	StateCancelled = "annulée"
)

// Job est une génération en arrière-plan.
type job struct {
	id, owner string
	label     string
	pieces    int
	started   time.Time

	mu     sync.Mutex
	state  string
	steps  []string
	result *Result
	err    string
	ended  time.Time
	cancel context.CancelFunc
}

// Snapshot est l'état d'une tâche à un instant, pour les pages et le script.
type Snapshot struct {
	ID       string    `json:"id"`
	Label    string    `json:"label"`
	State    string    `json:"state"`
	Done     bool      `json:"done"`
	Steps    []string  `json:"steps"`
	Error    string    `json:"error,omitempty"`
	Problems []string  `json:"problems,omitempty"`
	Notes    []string  `json:"notes,omitempty"`
	Links    []Link    `json:"links,omitempty"`
	Cost     float64   `json:"cost"`
	Started  time.Time `json:"started"`
	Result   *Result   `json:"-"`
}

func (j *job) snapshot() Snapshot {
	j.mu.Lock()
	defer j.mu.Unlock()
	s := Snapshot{ID: j.id, Label: j.label, State: j.state, Done: j.state != StateRunning,
		Steps: append([]string(nil), j.steps...), Error: j.err, Started: j.started, Result: j.result}
	if j.result != nil {
		s.Problems, s.Notes, s.Links, s.Cost = j.result.Problems, j.result.Notes, j.result.Links, j.result.Cost
	}
	return s
}

// Jobs garde les tâches en mémoire. Une tâche n'est visible que de la
// session qui l'a créée (owner).
type Jobs struct {
	runner  Runner
	log     *slog.Logger
	timeout time.Duration
	now     func() time.Time

	mu   sync.Mutex
	jobs map[string]*job
}

// NewJobs renvoie un gestionnaire de tâches.
func NewJobs(runner Runner, log *slog.Logger) *Jobs {
	if log == nil {
		log = slog.Default()
	}
	return &Jobs{runner: runner, log: log, timeout: JobTimeout, now: time.Now, jobs: map[string]*job{}}
}

func newID() string {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	return hex.EncodeToString(b)
}

// Start lance une génération et renvoie son identifiant. label résume la
// demande (pour la liste des tâches récentes).
func (js *Jobs) Start(owner string, req Request, label string) (string, error) {
	js.mu.Lock()
	js.purge()
	running := 0
	for _, j := range js.jobs {
		j.mu.Lock()
		if j.state == StateRunning {
			running++
		}
		j.mu.Unlock()
	}
	if running >= MaxRunning {
		js.mu.Unlock()
		return "", ErrBusy
	}
	ctx, cancel := context.WithTimeout(context.Background(), js.timeout)
	j := &job{id: newID(), owner: owner, label: label, pieces: len(req.Sources), started: js.now(), state: StateRunning, cancel: cancel}
	js.jobs[j.id] = j
	js.mu.Unlock()

	js.log.Info("génération IA lancée", "tache", j.id[:8], "pieces", j.pieces, "lien", req.URL != "", "texte", req.Pasted != "")
	go js.run(ctx, cancel, j, req)
	return j.id, nil
}

func (js *Jobs) run(ctx context.Context, cancel context.CancelFunc, j *job, req Request) {
	defer cancel()
	progress := func(step string) {
		j.mu.Lock()
		defer j.mu.Unlock()
		if j.state == StateRunning {
			j.steps = append(j.steps, step)
		}
	}
	var (
		res *Result
		err error
	)
	func() {
		defer func() {
			if p := recover(); p != nil {
				js.log.Error("génération IA : panique", "tache", j.id[:8], "panique", p)
				err = errors.New("Erreur interne pendant la génération.")
			}
		}()
		res, err = js.runner.Run(ctx, req, progress)
	}()

	j.mu.Lock()
	defer j.mu.Unlock()
	j.ended = js.now()
	attrs := []any{"tache", j.id[:8], "duree", j.ended.Sub(j.started).Round(time.Second).String()}
	if res != nil {
		attrs = append(attrs, "cout", res.Cost, "appels", res.Calls, "jetons", res.Tokens, "plus_long", res.Slowest.Round(time.Second).String())
	}
	switch {
	case j.state == StateCancelled:
		js.log.Info("génération IA annulée", attrs...)
		return
	case err == nil:
		j.state, j.result = StateDone, res
		js.log.Info("génération IA terminée", attrs...)
	case errors.Is(err, ErrInvalid) && res != nil:
		j.state, j.result = StateInvalid, res
		j.err = "La partition produite reste invalide après correction."
		js.log.Warn("génération IA : partition invalide", append(attrs, "problemes", len(res.Problems))...)
	case errors.Is(ctx.Err(), context.DeadlineExceeded):
		j.state, j.err = StateFailed, "La génération a pris trop de temps (4 minutes au maximum). Réessayez avec moins de sources."
		js.log.Warn("génération IA : délai dépassé", attrs...)
	default:
		j.state, j.err = StateFailed, err.Error()
		var ae *APIError
		if errors.As(err, &ae) {
			attrs = append(attrs, "statut", ae.Status, "detail", ae.Detail)
		}
		js.log.Warn("génération IA : échec", append(attrs, "erreur", err.Error())...)
	}
}

// get renvoie une tâche de la session, nil sinon.
func (js *Jobs) get(owner, id string) *job {
	js.mu.Lock()
	defer js.mu.Unlock()
	js.purge()
	j := js.jobs[id]
	if j == nil || j.owner != owner {
		return nil
	}
	return j
}

// Get renvoie l'état d'une tâche de la session.
func (js *Jobs) Get(owner, id string) (Snapshot, bool) {
	j := js.get(owner, id)
	if j == nil {
		return Snapshot{}, false
	}
	return j.snapshot(), true
}

// Cancel annule une tâche en cours de la session. Renvoie false si la tâche
// est introuvable.
func (js *Jobs) Cancel(owner, id string) bool {
	j := js.get(owner, id)
	if j == nil {
		return false
	}
	j.mu.Lock()
	defer j.mu.Unlock()
	if j.state == StateRunning {
		j.state, j.err, j.ended = StateCancelled, "Génération annulée.", js.now()
		j.cancel()
	}
	return true
}

// List renvoie les tâches de la session, les plus récentes d'abord.
func (js *Jobs) List(owner string) []Snapshot {
	js.mu.Lock()
	js.purge()
	var mine []*job
	for _, j := range js.jobs {
		if j.owner == owner {
			mine = append(mine, j)
		}
	}
	js.mu.Unlock()
	out := make([]Snapshot, len(mine))
	for i, j := range mine {
		out[i] = j.snapshot()
	}
	sort.Slice(out, func(a, b int) bool { return out[a].Started.After(out[b].Started) })
	return out
}

// purge retire les tâches finies depuis plus de JobTTL (js.mu tenu).
func (js *Jobs) purge() {
	limit := js.now().Add(-JobTTL)
	for id, j := range js.jobs {
		j.mu.Lock()
		expired := j.state != StateRunning && j.ended.Before(limit)
		j.mu.Unlock()
		if expired {
			delete(js.jobs, id)
		}
	}
}
