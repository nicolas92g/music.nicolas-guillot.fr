package chordpro

import (
	"encoding/json"
	"os"
	"reflect"
	"testing"
)

// cases est le jeu de cas partagé avec les tests JavaScript.
type cases struct {
	Chords    []string          `json:"chords"`
	Silence   []string          `json:"silence"`
	Invalid   []string          `json:"invalid"`
	French    map[string]string `json:"french"`    // notation française -> américaine
	NotFrench []string          `json:"notFrench"` // sans conversion française
	Keys      struct {
		Valid   []string `json:"valid"`
		Invalid []string `json:"invalid"`
	} `json:"keys"`
}

func loadCases(t *testing.T) cases {
	t.Helper()
	data, err := os.ReadFile("../../testdata/chords.json")
	if err != nil {
		t.Fatal(err)
	}
	var c cases
	if err := json.Unmarshal(data, &c); err != nil {
		t.Fatal(err)
	}
	if len(c.Chords) == 0 || len(c.Invalid) == 0 || len(c.Silence) == 0 {
		t.Fatal("jeu de cas vide")
	}
	return c
}

func TestAccordsValides(t *testing.T) {
	for _, ch := range loadCases(t).Chords {
		if !IsChord(ch) || !ValidChord(ch) {
			t.Errorf("%q devrait être un accord valide", ch)
		}
	}
}

func TestSilenceNEstPasUnAccord(t *testing.T) {
	for _, s := range loadCases(t).Silence {
		if IsChord(s) {
			t.Errorf("%q ne doit pas être un accord", s)
		}
		if !ValidChord(s) {
			t.Errorf("%q doit rester acceptable entre crochets", s)
		}
	}
}

func TestAccordsInvalides(t *testing.T) {
	for _, ch := range loadCases(t).Invalid {
		if IsChord(ch) || ValidChord(ch) {
			t.Errorf("%q devrait être invalide", ch)
		}
	}
}

func TestTonalites(t *testing.T) {
	c := loadCases(t)
	for _, k := range c.Keys.Valid {
		if !ValidKey(k) {
			t.Errorf("tonalité %q devrait être valide", k)
		}
	}
	for _, k := range c.Keys.Invalid {
		if ValidKey(k) {
			t.Errorf("tonalité %q devrait être invalide", k)
		}
	}
}

func TestChansonConserveLesAccordsInvalides(t *testing.T) {
	song, err := ParseString(`{title: Essai}
{key: Sol}
[Gm]Bonjour [Solm]le [N.C.]monde[Gx#]
{start_of_grid: Intro}
| G . . . | Fa . . . |
{end_of_grid}
`)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"Solm", "Gx#", "Fa"}
	if got := song.InvalidChords(); !reflect.DeepEqual(got, want) {
		t.Errorf("accords invalides = %v, attendu %v", got, want)
	}
	if !song.KeyInvalid() {
		t.Error("la tonalité Sol devrait être invalide")
	}
}

func TestChansonValideSansAccordInvalide(t *testing.T) {
	song, err := ParseString("{title: Essai}\n{key: Am}\n[Am]Un [N.C.]deux [C/G]trois\n")
	if err != nil {
		t.Fatal(err)
	}
	if bad := song.InvalidChords(); len(bad) != 0 {
		t.Errorf("aucun accord invalide attendu, obtenu %v", bad)
	}
	if song.KeyInvalid() {
		t.Error("la tonalité Am est valide")
	}
}
