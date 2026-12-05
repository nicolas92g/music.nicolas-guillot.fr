package ia

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Model est un modèle proposé dans la liste de la page de création.
type Model struct {
	ID   string
	Name string
	Note string // à quoi il sert, en quelques mots
	// Prix en dollars par million de jetons lus (Input) et produits
	// (Output) ; lus chez OpenRouter, sinon ceux notés ici.
	Input, Output float64
	Default       bool // modèle de la configuration (OPENROUTER_MODEL)
}

// Free indique un modèle gratuit.
func (m Model) Free() bool { return m.Input == 0 && m.Output == 0 }

// catalog : modèles qui lisent les images et appellent des outils, choisis
// pour la tâche et bon marché, après essai sur une partition photographiée
// (2 pages, décembre 2026). Les prix notés servent tant que ceux d'OpenRouter
// n'ont pas été lus. Écartés à l'essai : Gemma 4 gratuit (saturé), Nemotron
// gratuit (trop lent), Qwen 3.8 Flash et GPT-6 Luna (accords mal lus) ; les
// trois derniers ont été ajoutés ensuite à la demande, sans essai.
var catalog = []Model{
	{ID: "openrouter/free", Name: "Modèle gratuit", Note: "Gratuit : OpenRouter choisit un modèle gratuit disponible. Plus lent (40 s constatés), qualité variable, refusé quand les modèles gratuits sont saturés ; les sources peuvent être conservées par le fournisseur. Les recherches sur internet restent payantes."},
	{ID: "deepseek/deepseek-v4.1-flash", Name: "DeepSeek V4.1 Flash", Note: "Le moins cher des modèles payants, exact sur des photos nettes et sur les liens (environ 1 centime avec une recherche sur internet).", Input: 0.05, Output: 0.48},
	{ID: "google/gemini-3.1-flash-lite", Name: "Gemini 3.1 Flash Lite", Note: "Très bonne lecture des photos et des PDF, et le plus rapide (moins de 10 s, environ 0,5 centime constaté).", Input: 0.25, Output: 1.50},
	{ID: "google/gemini-3.8-flash", Name: "Gemini 3.8 Flash", Note: "Le plus précis, pour les photos difficiles ou manuscrites (environ 1 centime constaté).", Input: 0.825, Output: 4.125},
	{ID: "anthropic/claude-haiku-5.5", Name: "Claude Haiku 5.5", Note: "Très fiable sur le format et les consignes, mais plus lent (45 s et 2 centimes constatés).", Input: 0.10, Output: 0.50},
	// Ajoutés à la demande, sans essai : les « latest » suivent la dernière
	// version d'OpenAI (prix relus chez OpenRouter).
	{ID: "~openai/gpt-luna-latest", Name: "GPT Luna (dernière version)", Note: "Petit modèle rapide d'OpenAI, non essayé ici (sa version GPT-6 avait mal lu un accord, pour environ 4 centimes).", Input: 0.10, Output: 0.50},
	{ID: "anthropic/claude-sonnet-5.5", Name: "Claude Sonnet 5.5", Note: "Modèle plus puissant d'Anthropic, non essayé ici : nettement plus cher (environ 20 fois DeepSeek).", Input: 2, Output: 10},
	{ID: "~openai/gpt-sol-latest", Name: "GPT Sol (dernière version)", Note: "Modèle plus puissant d'OpenAI, non essayé ici : nettement plus cher (environ 20 fois DeepSeek).", Input: 2, Output: 10},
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
		out = append([]Model{{ID: ms.cfg.Model, Name: ms.cfg.Model, Note: "Modèle choisi dans la configuration du serveur (OPENROUTER_MODEL).", Input: -1, Output: -1, Default: true}}, out...)
	}
	for i := range out {
		if p, ok := prices[out[i].ID]; ok {
			out[i].Input, out[i].Output = p[0], p[1]
		}
	}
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
