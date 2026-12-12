package ia

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Model est un modèle proposé, à la création comme à la retouche.
type Model struct {
	ID   string
	Name string
	// Prix annoncés, en dollars par million de jetons lus (Input) et
	// produits (Output) ; lus chez OpenRouter, sinon ceux notés ici.
	Input, Output float64
	Default       bool // modèle de la configuration (OPENROUTER_MODEL)
}

// Free indique un modèle gratuit.
func (m Model) Free() bool { return m.Input == 0 && m.Output == 0 }

// catalog : la liste des modèles, commune à la création et à la retouche,
// affichée par prix des jetons lus croissant (List). Tous lisent les images
// et appellent des outils.
// Les prix notés servent tant que ceux d'OpenRouter n'ont pas été lus ; les
// « latest » suivent la dernière version du modèle.
var catalog = []Model{
	{ID: FreeModel, Name: "Modèle gratuit"},
	{ID: CheapModel, Name: "DeepSeek V4.1 Flash", Input: 0.05, Output: 0.48},
	{ID: "~openai/gpt-luna-latest", Name: "GPT Luna (dernière version)", Input: 0.10, Output: 0.50},
	{ID: "~moonshotai/kimi-pro-latest", Name: "Kimi Pro (dernière version)", Input: 0.24, Output: 8.152},
	{ID: "z-ai/glm-5.4", Name: "GLM 5.4", Input: 1.4, Output: 4.4},
	{ID: "qwen/qwen4-max", Name: "Qwen4 Max", Input: 1.425, Output: 4.275},
	{ID: "~openai/gpt-sol-latest", Name: "GPT Sol (dernière version)", Input: 2, Output: 10},
	{ID: "anthropic/claude-sonnet-5.5", Name: "Claude Sonnet 5.5", Input: 2, Output: 10},
}

// CatalogIDs renvoie les identifiants de la liste commune, dans l'ordre.
func CatalogIDs() []string {
	ids := make([]string, len(catalog))
	for i, m := range catalog {
		ids[i] = m.ID
	}
	return ids
}

// pricesTTL : durée de validité des prix lus chez OpenRouter.
const pricesTTL = 12 * time.Hour

// Models donne la liste des modèles proposés, avec leurs prix à jour.
type Models struct {
	cfg  Config
	http *http.Client
	log  *slog.Logger

	mu       sync.Mutex
	prices   map[string][2]float64 // id → prix par million de jetons
	fetched  time.Time             // dernière lecture réussie
	fetching bool
}

// NewModels renvoie la liste des modèles de la configuration.
func NewModels(cfg Config, log *slog.Logger) *Models {
	if log == nil {
		log = slog.Default()
	}
	return &Models{cfg: cfg, http: &http.Client{Timeout: 20 * time.Second}, log: log}
}

// List renvoie les modèles proposés, celui de la configuration en premier
// s'il ne fait pas partie de la liste. Les prix sont relus en arrière-plan
// quand ils ont plus de 12 heures.
func (ms *Models) List() []Model {
	ms.mu.Lock()
	if !ms.fetching && time.Since(ms.fetched) > pricesTTL {
		ms.fetching = true
		go ms.refresh()
	}
	prices := ms.prices
	ms.mu.Unlock()

	out := make([]Model, 0, len(catalog)+1)
	found := false
	for _, m := range catalog {
		if m.ID == ms.cfg.Model {
			m.Default, found = true, true
		}
		out = append(out, m)
	}
	if !found {
		out = append([]Model{{ID: ms.cfg.Model, Name: ms.cfg.Model, Input: -1, Output: -1, Default: true}}, out...)
	}
	for i := range out {
		if p, ok := prices[out[i].ID]; ok {
			out[i].Input, out[i].Output = p[0], p[1]
		}
	}
	// Par prix des jetons lus croissant (prix à jour) ; le modèle de la
	// configuration hors liste, au prix inconnu, reste en tête.
	slices.SortStableFunc(out, func(a, b Model) int {
		switch {
		case a.Input < b.Input:
			return -1
		case a.Input > b.Input:
			return 1
		}
		return 0
	})
	return out
}

// Default renvoie le modèle de la configuration.
func (ms *Models) Default() string { return ms.cfg.Model }

// Allowed indique si un modèle fait partie de la liste proposée.
func (ms *Models) Allowed(id string) bool {
	if id == ms.cfg.Model {
		return true
	}
	for _, m := range catalog {
		if m.ID == id {
			return true
		}
	}
	return false
}

// refresh lit les prix des modèles chez OpenRouter (liste publique, sans
// la clé).
func (ms *Models) refresh() {
	prices, err := ms.fetch()
	ms.mu.Lock()
	defer ms.mu.Unlock()
	ms.fetching = false
	if err != nil {
		ms.log.Warn("prix des modèles d'IA illisibles", "erreur", err.Error())
		ms.fetched = time.Now().Add(-pricesTTL + 10*time.Minute) // nouvel essai dans 10 minutes
		return
	}
	ms.prices, ms.fetched = prices, time.Now()
}

func (ms *Models) fetch() (map[string][2]float64, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, strings.TrimSuffix(ms.cfg.BaseURL, "/")+"/models", nil)
	if err != nil {
		return nil, err
	}
	resp, err := ms.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, &APIError{Status: resp.StatusCode, Message: "liste des modèles indisponible"}
	}
	var body struct {
		Data []struct {
			ID      string `json:"id"`
			Pricing struct {
				Prompt     string `json:"prompt"`
				Completion string `json:"completion"`
			} `json:"pricing"`
		} `json:"data"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 32<<20)).Decode(&body); err != nil {
		return nil, err
	}
	prices := map[string][2]float64{}
	for _, m := range body.Data {
		in, err1 := strconv.ParseFloat(m.Pricing.Prompt, 64)
		out, err2 := strconv.ParseFloat(m.Pricing.Completion, 64)
		if err1 == nil && err2 == nil && in >= 0 && out >= 0 {
			prices[m.ID] = [2]float64{in * 1e6, out * 1e6}
		}
	}
	if len(prices) == 0 {
		return nil, &APIError{Message: "liste des modèles vide"}
	}
	return prices, nil
}
