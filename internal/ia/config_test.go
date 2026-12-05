package ia

import (
	"bytes"
	"log/slog"
	"strings"
	"testing"
)

func TestConfigFrom(t *testing.T) {
	for _, k := range []string{"OPENROUTER_API_KEY", "OPENROUTER_MODEL", "OPENROUTER_BASE_URL"} {
		t.Setenv(k, "")
	}
	c := ConfigFrom(map[string]string{"OPENROUTER_API_KEY": "sk-or-secret"})
	if !c.Enabled() || c.Model != DefaultModel || c.BaseURL != DefaultBaseURL {
		t.Fatalf("défauts : %+v", c)
	}
	t.Setenv("OPENROUTER_MODEL", "anthropic/claude-sonnet-5.5")
	if c := ConfigFrom(map[string]string{"OPENROUTER_MODEL": "autre"}); c.Model != "anthropic/claude-sonnet-5.5" {
		t.Errorf("environnement prioritaire : %q", c.Model)
	}
	if ConfigFrom(nil).Enabled() {
		t.Error("sans clé : désactivé")
	}
}

func TestCleJamaisJournalisee(t *testing.T) {
	var buf bytes.Buffer
	slog.New(slog.NewTextHandler(&buf, nil)).Info("ia", "config", Config{Key: "sk-or-secret", Model: "m"})
	if strings.Contains(buf.String(), "sk-or-secret") || !strings.Contains(buf.String(), "modele=m") {
		t.Fatalf("journal : %s", buf.String())
	}
}

func TestReflexion(t *testing.T) {
	cases := []struct {
		cfg          string
		visual, text string
	}{
		{"", "low", "off"}, {"n'importe", "low", "off"}, {"off", "off", "off"}, {"low", "low", "low"}, {"high", "high", "high"},
	}
	for _, c := range cases {
		cfg := Config{Reasoning: c.cfg}
		if cfg.reasoning(true) != c.visual || cfg.reasoning(false) != c.text {
			t.Errorf("%q → photo %q, texte %q", c.cfg, cfg.reasoning(true), cfg.reasoning(false))
		}
	}
	if p := (Config{}).reasoningParam(true); p["effort"] != "low" {
		t.Errorf("photo : %v", p)
	}
	if p := (Config{}).reasoningParam(false); p["enabled"] != false {
		t.Errorf("texte : %v", p)
	}
}
