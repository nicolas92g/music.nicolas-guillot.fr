package chordpro

import (
	"strings"
	"testing"
)

func TestCheckTexteValide(t *testing.T) {
	song, problems := Check("{title: OK}\n{key: Gm}\n[Gm]La [Cm/G]la [N.C.]\n")
	if song == nil || len(problems) != 0 {
		t.Errorf("texte valide refusé : %v", problems)
	}
}

func TestCheckAccordInvalide(t *testing.T) {
	_, problems := Check("{title: X}\n[Gx#]La\n{soc}\n[Gx#]Re\n{eoc}\n{chorus}\n")
	if len(problems) != 1 || !strings.Contains(problems[0], "« Gx# »") {
		t.Errorf("attendu un seul message citant Gx# : %v", problems)
	}
}

func TestCheckAccordFrancais(t *testing.T) {
	_, problems := Check("{title: X}\n[Solm]La [Dom(sol)]la [Sib4-3]la\n")
	want := []string{"« Gm »", "« Cm/G »", "« Bb4-3 »"}
	if len(problems) != 3 {
		t.Fatalf("attendu 3 problèmes : %v", problems)
	}
	for i, w := range want {
		if !strings.Contains(problems[i], "notation américaine") || !strings.Contains(problems[i], w) {
			t.Errorf("message %d = %q, attendu l'indication %s", i, problems[i], w)
		}
	}
}

func TestCheckTonaliteInvalide(t *testing.T) {
	_, problems := Check("{title: X}\n{key: Solm}\n")
	if len(problems) != 1 || !strings.Contains(problems[0], "Tonalité invalide") || !strings.Contains(problems[0], "« Gm »") {
		t.Errorf("message inattendu : %v", problems)
	}
}

func TestCheckTitreManquant(t *testing.T) {
	song, problems := Check("{artist: Moi}\n[G]La\n")
	if song != nil || len(problems) != 1 || !strings.HasPrefix(problems[0], "Titre manquant") {
		t.Errorf("attendu « Titre manquant » : %v", problems)
	}
}

func TestFrenchToUS(t *testing.T) {
	cases := map[string]string{"Solm": "Gm", "Rém": "Dm", "Mib": "Eb", "Fa4": "F4", "Do/Mi": "C/E",
		"Solm(fa)": "Gm/F", "Ré#m7": "D#m7", "Si": "B", "Lab": "Ab"}
	for fr, us := range cases {
		if got, ok := FrenchToUS(fr); !ok || got != us {
			t.Errorf("FrenchToUS(%q) = %q,%v ; attendu %q", fr, got, ok, us)
		}
	}
	for _, bad := range []string{"G", "Gm", "N.C.", "Solx?", ""} {
		if got, ok := FrenchToUS(bad); ok {
			t.Errorf("FrenchToUS(%q) = %q : aucune conversion attendue", bad, got)
		}
	}
}
