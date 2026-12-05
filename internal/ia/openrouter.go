package ia

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// callTimeout borne chaque appel au modèle.
const callTimeout = 150 * time.Second

// --- Format de l'API (compatible OpenAI) ---------------------------------------

// Message d'une conversation. Content est une chaîne ou une liste de Part.
type Message struct {
	Role       string     `json:"role"`
	Content    any        `json:"content,omitempty"`
	ToolCalls  []ToolCall `json:"tool_calls,omitempty"`
	ToolCallID string     `json:"tool_call_id,omitempty"`
}

// Part est un morceau de message : texte, image ou fichier.
type Part struct {
	Type     string    `json:"type"`
	Text     string    `json:"text,omitempty"`
	ImageURL *ImageURL `json:"image_url,omitempty"`
	File     *File     `json:"file,omitempty"`
}

type ImageURL struct {
	URL string `json:"url"`
}

type File struct {
	Filename string `json:"filename"`
	FileData string `json:"file_data"`
}

// Tool décrit une fonction proposée au modèle.
type Tool struct {
	Type     string       `json:"type"`
	Function ToolFunction `json:"function"`
}

type ToolFunction struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Parameters  any    `json:"parameters"`
}

// ToolCall est un appel d'outil demandé par le modèle.
type ToolCall struct {
	ID       string `json:"id"`
	Type     string `json:"type"`
	Function struct {
		Name      string `json:"name"`
		Arguments string `json:"arguments"`
	} `json:"function"`
}

type request struct {
	Model     string         `json:"model"`
	Messages  []Message      `json:"messages"`
	Tools     []Tool         `json:"tools,omitempty"`
	Plugins   []any          `json:"plugins,omitempty"`
	Reasoning map[string]any `json:"reasoning,omitempty"`
	Usage     struct {
		Include bool `json:"include"`
	} `json:"usage"`
}

// Annotation : source citée par une recherche web.
type Annotation struct {
	Type        string `json:"type"`
	URLCitation struct {
		URL   string `json:"url"`
		Title string `json:"title"`
	} `json:"url_citation"`
}

type response struct {
	Choices []struct {
		Message struct {
			Content     string       `json:"content"`
			ToolCalls   []ToolCall   `json:"tool_calls"`
			Annotations []Annotation `json:"annotations"`
		} `json:"message"`
		FinishReason string `json:"finish_reason"`
	} `json:"choices"`
	Usage struct {
		Cost             float64 `json:"cost"`
		PromptTokens     int     `json:"prompt_tokens"`
		CompletionTokens int     `json:"completion_tokens"`
	} `json:"usage"`
	Error *struct {
		Code    any    `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

// Reply est la réponse du modèle à un appel.
type Reply struct {
	Content     string
	ToolCalls   []ToolCall
	Annotations []Annotation
	Cost        float64 // en dollars
	Tokens      int     // jetons lus et produits
	Duration    time.Duration
}

// --- Client ---------------------------------------------------------------------

// Client appelle l'API d'OpenRouter.
type Client struct {
	cfg       Config
	http      *http.Client
	reasoning map[string]any
}

// NewClient renvoie un client pour la configuration donnée.
func NewClient(cfg Config) *Client {
	return &Client{cfg: cfg, http: &http.Client{Timeout: callTimeout}, reasoning: cfg.reasoningParam(false)}
}

// forRequest renvoie un client réglé pour une demande : modèle choisi (vide :
// celui de la configuration) et réflexion selon la présence de photos ou de PDF.
func (c *Client) forRequest(visual bool, model string) *Client {
	cp := *c
	if model != "" {
		cp.cfg.Model = model
	}
	cp.reasoning = c.cfg.reasoningParam(visual)
	return &cp
}

// APIError est une erreur du service, avec un message pour l'administrateur.
type APIError struct {
	Status  int
	Message string // compréhensible, en français
	Detail  string // message du service, pour le journal
}

func (e *APIError) Error() string { return e.Message }

// Complete envoie une conversation et renvoie la réponse du modèle.
func (c *Client) Complete(ctx context.Context, msgs []Message, tools []Tool, plugins []any) (*Reply, error) {
	start := time.Now()
	req := request{Model: c.cfg.Model, Messages: msgs, Tools: tools, Plugins: plugins, Reasoning: c.reasoning}
	req.Usage.Include = true
	body, err := json.Marshal(req)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, callTimeout)
	defer cancel()
	hreq, err := http.NewRequestWithContext(ctx, http.MethodPost, strings.TrimSuffix(c.cfg.BaseURL, "/")+"/chat/completions", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	hreq.Header.Set("Authorization", "Bearer "+c.cfg.Key)
	hreq.Header.Set("Content-Type", "application/json")
	hreq.Header.Set("HTTP-Referer", "https://partitions.local")
	hreq.Header.Set("X-Title", "Partitions")
	resp, err := c.http.Do(hreq)
	if err != nil {
		if ctx.Err() != nil && !errors.Is(ctx.Err(), context.DeadlineExceeded) {
			return nil, ctx.Err() // annulation
		}
		return nil, &APIError{Status: 0, Message: "Le service d'IA ne répond pas. Réessayez dans un instant.", Detail: err.Error()}
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return nil, &APIError{Message: "Réponse du service d'IA incomplète.", Detail: err.Error()}
	}
	var r response
	jsonErr := json.Unmarshal(data, &r)
	if resp.StatusCode != http.StatusOK || r.Error != nil {
		detail, status := strings.TrimSpace(string(data)), resp.StatusCode
		if r.Error != nil {
			detail = r.Error.Message
			// Erreur dans un corps 200 : le code du service fait foi.
			if code, ok := r.Error.Code.(float64); ok && status == http.StatusOK && code >= 400 && code < 600 {
				status = int(code)
			}
		}
		ae := apiError(status, detail)
		if status == http.StatusTooManyRequests && strings.Contains(c.cfg.Model, "free") {
			ae.Message = "Les modèles gratuits sont saturés : réessayez plus tard, ou choisissez un modèle payant."
		}
		return nil, ae
	}
	if jsonErr != nil || len(r.Choices) == 0 {
		return nil, &APIError{Status: resp.StatusCode, Message: "Réponse du service d'IA illisible.", Detail: truncateRunes(string(data), 300)}
	}
	m := r.Choices[0].Message
	return &Reply{Content: m.Content, ToolCalls: m.ToolCalls, Annotations: m.Annotations, Cost: r.Usage.Cost,
		Tokens: r.Usage.PromptTokens + r.Usage.CompletionTokens, Duration: time.Since(start)}, nil
}

// apiError traduit un code HTTP du service en message pour l'administrateur.
func apiError(status int, detail string) *APIError {
	msg := fmt.Sprintf("Le service d'IA a renvoyé une erreur (%d).", status)
	switch {
	case status == http.StatusUnauthorized || status == http.StatusForbidden:
		msg = "La clé OpenRouter est refusée : vérifiez OPENROUTER_API_KEY."
	case status == http.StatusPaymentRequired:
		msg = "Crédit OpenRouter épuisé : rechargez le compte ou relevez la limite de la clé."
	case status == http.StatusTooManyRequests:
		msg = "Trop de demandes au service d'IA : réessayez dans un instant."
	case status == http.StatusBadRequest:
		msg = "Le service d'IA a refusé la demande (format ou taille des sources)."
	case status >= 500 || status == http.StatusRequestTimeout:
		msg = "Le service d'IA est indisponible pour le moment. Réessayez plus tard."
	}
	return &APIError{Status: status, Message: msg, Detail: truncateRunes(detail, 300)}
}
