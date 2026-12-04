package chordpro

import (
	"errors"
	"reflect"
	"testing"
)

func mustParse(t *testing.T, src string) *Song {
	t.Helper()
	s, err := ParseString(src)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	return s
}

// --- Métadonnées -----------------------------------------------------------

func TestMetadonneesCompletes(t *testing.T) {
	s := mustParse(t, "{title: Exemple}\n{artist: Moi}\n{meta: style folk}\n{capo: 2}\n{key: A}\n")
	if s.Title != "Exemple" || s.Artist != "Moi" || s.Capo != 2 || s.Key != "A" {
		t.Errorf("métadonnées inattendues : %+v", s)
	}
	if !reflect.DeepEqual(s.Styles, []string{"folk"}) {
		t.Errorf("styles = %q, attendu [folk]", s.Styles)
	}
}

func TestTitreAbrege(t *testing.T) {
	if s := mustParse(t, "{t: Court}"); s.Title != "Court" {
		t.Errorf("titre = %q", s.Title)
	}
}

func TestPlusieursStyles(t *testing.T) {
	s := mustParse(t, "{title: X}\n{meta: style folk}\n{meta: style chanson française}\n{meta: style Folk}\n")
	want := []string{"folk", "chanson française"}
	if !reflect.DeepEqual(s.Styles, want) {
		t.Errorf("styles = %q, attendu %q", s.Styles, want)
	}
}

func TestMetadonneesFacultativesAbsentes(t *testing.T) {
	s := mustParse(t, "{title: Seul}\nLa la la\n")
	if s.Artist != "" || len(s.Styles) != 0 || s.Capo != 0 || s.Key != "" {
		t.Errorf("attendu aucune métadonnée facultative : %+v", s)
	}
}

func TestCapoInvalideIgnore(t *testing.T) {
	for _, v := range []string{"abc", "-1", "0", ""} {
		if s := mustParse(t, "{title: X}\n{capo: "+v+"}"); s.Capo != 0 {
			t.Errorf("capo %q : obtenu %d, attendu 0", v, s.Capo)
		}
	}
}

// --- Accords dans les paroles ----------------------------------------------

func TestAccordAuMilieuDunMot(t *testing.T) {
	got := parseLyrics("Quand le so[Em]leil")
	want := []Segment{{Text: "Quand le so"}, {Chord: "Em", Text: "leil"}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("segments = %+v, attendu %+v", got, want)
	}
}

func TestAccordEnFinDeLigne(t *testing.T) {
	got := parseLyrics("[G]Sans jamais [D]")
	want := []Segment{{Chord: "G", Text: "Sans jamais "}, {Chord: "D"}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("segments = %+v, attendu %+v", got, want)
	}
}

func TestAccordsComplexes(t *testing.T) {
	got := parseLyrics("[F#m7]a[C/E]b[N.C.]")
	want := []Segment{{Chord: "F#m7", Text: "a"}, {Chord: "C/E", Text: "b"}, {Chord: "N.C."}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("segments = %+v, attendu %+v", got, want)
	}
}

func TestLigneSansAccord(t *testing.T) {
	got := parseLyrics("Juste des paroles")
	want := []Segment{{Text: "Juste des paroles"}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("segments = %+v, attendu %+v", got, want)
	}
	if (Line{Segments: got}).HasChords() {
		t.Error("HasChords devrait être faux")
	}
}

func TestCrochetNonFerme(t *testing.T) {
	got := parseLyrics("Texte [G sans fin")
	want := []Segment{{Text: "Texte [G sans fin"}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("segments = %+v, attendu %+v", got, want)
	}
}

// --- Sections ---------------------------------------------------------------

func TestCoupletAvecLibelle(t *testing.T) {
	s := mustParse(t, "{title: X}\n{start_of_verse: Couplet 1}\n[G]Un\nDeux\n{end_of_verse}\n")
	if len(s.Blocks) != 1 {
		t.Fatalf("%d blocs, attendu 1", len(s.Blocks))
	}
	b := s.Blocks[0]
	if b.Kind != KindSection || b.Type != SectionVerse || b.Label != "Couplet 1" || len(b.Lines) != 2 {
		t.Errorf("bloc inattendu : %+v", b)
	}
}

func TestAbreviationsEtOrdre(t *testing.T) {
	src := "{title: X}\nIntro libre\n{soc}\nRefrain\n{eoc}\n{sob: Pont}\nPont\n{eob}\n{sov}\nCouplet\n{eov}\nFin libre\n"
	s := mustParse(t, src)
	var types []SectionType
	for _, b := range s.Blocks {
		types = append(types, b.Type)
	}
	want := []SectionType{SectionNone, SectionChorus, SectionBridge, SectionVerse, SectionNone}
	if !reflect.DeepEqual(types, want) {
		t.Errorf("types = %q, attendu %q", types, want)
	}
	if s.Blocks[0].Lines[0].Segments[0].Text != "Intro libre" || s.Blocks[4].Lines[0].Segments[0].Text != "Fin libre" {
		t.Error("les lignes hors section doivent être conservées dans l'ordre")
	}
}

func TestSectionSansAccords(t *testing.T) {
	s := mustParse(t, "{title: X}\n{sov: Parlé}\nEt là il se tait\n{eov}\n")
	l := s.Blocks[0].Lines[0]
	if l.HasChords() || l.Segments[0].Text != "Et là il se tait" {
		t.Errorf("ligne inattendue : %+v", l)
	}
}

func TestLignesVidesDansUneSection(t *testing.T) {
	s := mustParse(t, "{title: X}\n{sov}\n\nA\n\nB\n\n{eov}\n")
	lines := s.Blocks[0].Lines
	if len(lines) != 3 || !lines[1].IsEmpty() {
		t.Errorf("attendu A, vide, B : %+v", lines)
	}
}

// --- Grilles ----------------------------------------------------------------

func TestGrilleIntro(t *testing.T) {
	s := mustParse(t, "{title: X}\n{start_of_grid: Intro}\n| G . . . | Em . . . |\n{end_of_grid}\n")
	b := s.Blocks[0]
	if b.Kind != KindGrid || b.Label != "Intro" || len(b.Rows) != 1 {
		t.Fatalf("grille inattendue : %+v", b)
	}
	m := b.Rows[0].Measures
	if len(m) != 2 || !reflect.DeepEqual(m[0].Chords(), []string{"G"}) || !reflect.DeepEqual(m[1].Chords(), []string{"Em"}) {
		t.Errorf("mesures inattendues : %+v", m)
	}
	if len(m[0].Beats) != 4 || !m[0].Beats[1].Hold {
		t.Errorf("la prolongation « . » doit être conservée : %+v", m[0].Beats)
	}
}

func TestGrilleAbregeeAvecAnnotation(t *testing.T) {
	s := mustParse(t, "{title: X}\n{sog}\n|| Am . | F G ||  x2\n{eog}\n")
	row := s.Blocks[0].Rows[0]
	if len(row.Measures) != 2 || row.Note != "x2" {
		t.Errorf("ligne de grille inattendue : %+v", row)
	}
	if !reflect.DeepEqual(row.Measures[1].Chords(), []string{"F", "G"}) {
		t.Errorf("accords = %q", row.Measures[1].Chords())
	}
}

// --- Rappel du refrain ------------------------------------------------------

func TestRefrainRappele(t *testing.T) {
	s := mustParse(t, "{title: X}\n{soc: Refrain}\n[C]Souffle\n{eoc}\n{sov}\nCouplet\n{eov}\n{chorus}\n")
	if len(s.Blocks) != 3 {
		t.Fatalf("%d blocs, attendu 3", len(s.Blocks))
	}
	if !reflect.DeepEqual(s.Blocks[0], s.Blocks[2]) {
		t.Errorf("le rappel doit reprendre le refrain : %+v vs %+v", s.Blocks[0], s.Blocks[2])
	}
}

func TestRappelSansRefrainDefini(t *testing.T) {
	s := mustParse(t, "{title: X}\n{chorus}\nLa la\n")
	if len(s.Blocks) != 1 || s.Blocks[0].Type != SectionNone {
		t.Errorf("le rappel doit être ignoré : %+v", s.Blocks)
	}
}

// --- Commentaires, directives inconnues, erreurs ----------------------------

func TestCommentaires(t *testing.T) {
	s := mustParse(t, "{title: X}\n# note privée\n{comment: Arpèges}\n{sov}\n{c: Doucement}\nLa\n{eov}\n")
	if got := s.Blocks[0].Lines[0].Comment; got != "Arpèges" {
		t.Errorf("commentaire hors section = %q", got)
	}
	if got := s.Blocks[1].Lines[0].Comment; got != "Doucement" {
		t.Errorf("commentaire dans le couplet = %q", got)
	}
	for _, b := range s.Blocks {
		for _, l := range b.Lines {
			for _, seg := range l.Segments {
				if seg.Text == "# note privée" {
					t.Error("les lignes # doivent être ignorées")
				}
			}
		}
	}
}

func TestDirectiveInconnue(t *testing.T) {
	s := mustParse(t, "{title: X}\n{tempo: 120}\n{sov}\nLa\n{eov}\n")
	if len(s.Blocks) != 1 || s.Title != "X" {
		t.Errorf("la directive inconnue ne doit avoir aucun effet : %+v", s)
	}
}

func TestFichierSansTitre(t *testing.T) {
	_, err := ParseString("{artist: Moi}\n[G]La la\n")
	if !errors.Is(err, ErrNoTitle) {
		t.Errorf("erreur = %v, attendu ErrNoTitle", err)
	}
}

func TestBOMEtCRLF(t *testing.T) {
	s := mustParse(t, "\uFEFF{title: Windows}\r\n[G]La\r\n")
	if s.Title != "Windows" || s.Blocks[0].Lines[0].Segments[0].Text != "La" {
		t.Errorf("BOM/CRLF mal gérés : %+v", s)
	}
}
