// Package ia crée des partitions ChordPro à partir de sources (photos,
// fichiers, pages web, texte) grâce à un agent d'IA joint par OpenRouter.
//
// L'agent lit les sources, peut consulter des pages web et faire des
// recherches sur internet, puis rend une partition que le serveur valide
// (chordpro.Check). Les générations sont des tâches en arrière-plan, suivies
// par la page /ia.
package ia

import (
	"log/slog"

	"partitions/internal/envfile"
)

// DefaultModel lit les images, appelle des outils et coûte moins d'un
// centime par partition.
const DefaultModel = "deepseek/deepseek-v4.1-flash"

// DefaultBaseURL est l'adresse de l'API d'OpenRouter.
const DefaultBaseURL = "https://openrouter.ai/api/v1"

// Config est la configuration du service d'IA.
type Config struct {
	Key     string // clé OpenRouter (OPENROUTER_API_KEY) ; vide : fonction désactivée
	Model   string // modèle (OPENROUTER_MODEL)
	BaseURL string // adresse de l'API (OPENROUTER_BASE_URL, pour les essais)
	// Reasoning règle la réflexion du modèle (OPENROUTER_REASONING). Vide :
	// « low » quand la demande contient une photo ou un PDF (sans réflexion,
	// la transcription invente), désactivée sinon (un lien ou un texte est
	// déjà structuré : réponse 5 à 10 fois plus rapide). « off », « low »,
	// « medium » ou « high » s'appliquent à toutes les demandes.
	Reasoning string
}

// ConfigFrom lit la configuration dans l'environnement, sinon dans le
// fichier .env déjà lu.
func ConfigFrom(file map[string]string) Config {
	c := Config{
		Key:       envfile.Lookup(file, "OPENROUTER_API_KEY"),
		Model:     envfile.Lookup(file, "OPENROUTER_MODEL"),
		BaseURL:   envfile.Lookup(file, "OPENROUTER_BASE_URL"),
		Reasoning: envfile.Lookup(file, "OPENROUTER_REASONING"),
	}
	if c.Model == "" {
		c.Model = DefaultModel
	}
	if c.BaseURL == "" {
		c.BaseURL = DefaultBaseURL
	}
	return c
}

// Enabled indique si une clé est configurée.
func (c Config) Enabled() bool { return c.Key != "" }

// LogValue permet de journaliser la configuration sans jamais écrire la clé.
func (c Config) LogValue() slog.Value {
	mode := c.Reasoning
	if !validReasoning(mode) {
		mode = "auto"
	}
	return slog.GroupValue(slog.String("modele", c.Model), slog.String("reflexion", mode), slog.Bool("cle", c.Enabled()))
}

func validReasoning(s string) bool { return s == "off" || s == "low" || s == "medium" || s == "high" }

// reasoning renvoie l'effort de réflexion d'une demande ; visual : la
// demande contient une photo ou un PDF.
func (c Config) reasoning(visual bool) string {
	switch {
	case validReasoning(c.Reasoning):
		return c.Reasoning
	case visual:
		return "low"
	}
	return "off"
}

// reasoningParam est le paramètre « reasoning » de l'API.
func (c Config) reasoningParam(visual bool) map[string]any {
	if r := c.reasoning(visual); r != "off" {
		return map[string]any{"effort": r}
	}
	return map[string]any{"enabled": false}
}
