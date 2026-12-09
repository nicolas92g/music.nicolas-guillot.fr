// Package chordpro lit le sous-ensemble du format ChordPro utilisé par le
// site et le transforme en un modèle de chanson indépendant du rendu.
package chordpro

// Song est une chanson analysée. Elle est considérée comme immuable une fois
// produite par Parse.
type Song struct {
	ID     string   // identifiant (dérivé du nom de fichier, renseigné par l'appelant)
	Title  string   // titre, obligatoire
	Artist string   // artiste, vide si absent
	Styles []string // styles, dans l'ordre du fichier, sans doublon
	Capo   int      // position du capo, 0 si aucun
	Key    string   // tonalité déclarée, vide si absente
	Blocks []Block  // contenu, dans l'ordre du fichier

	Favorite bool // marquée par {meta: favori}
	// En retrait, marquée par {meta: retrait} : jamais proposée au hasard,
	// en fin de liste. Toujours faux pour une favorite.
	Retired bool
}

// BlockKind distingue les sections de paroles des grilles d'accords.
type BlockKind int

const (
	// KindSection est une suite de lignes de paroles (avec ou sans accords).
	KindSection BlockKind = iota
	// KindGrid est une grille d'accords seuls, organisée en mesures.
	KindGrid
)

// SectionType précise la nature d'une section de paroles.
type SectionType string

const (
	SectionNone   SectionType = ""       // lignes hors de toute section
	SectionVerse  SectionType = "verse"  // couplet
	SectionChorus SectionType = "chorus" // refrain
	SectionBridge SectionType = "bridge" // pont
)

// Block est un élément de la chanson : une section ou une grille.
type Block struct {
	Kind  BlockKind
	Type  SectionType // pour KindSection uniquement
	Label string      // libellé facultatif
	Lines []Line      // pour KindSection
	Rows  []GridRow   // pour KindGrid
}

// Line est une ligne de paroles, un commentaire ou une ligne vide.
type Line struct {
	Segments []Segment // vide pour une ligne vide ou un commentaire
	Comment  string    // non vide si la ligne est une indication ({comment})
}

// IsComment indique si la ligne est une indication à afficher.
func (l Line) IsComment() bool { return l.Comment != "" }

// IsEmpty indique si la ligne est une ligne vide (séparateur).
func (l Line) IsEmpty() bool { return l.Comment == "" && len(l.Segments) == 0 }

// HasChords indique si au moins un accord est ancré dans la ligne.
func (l Line) HasChords() bool {
	for _, s := range l.Segments {
		if s.Chord != "" {
			return true
		}
	}
	return false
}

// Segment associe un accord (éventuellement vide) au texte sur lequel il est
// ancré : l'accord tombe sur le premier caractère de Text.
type Segment struct {
	Chord string
	Text  string
}

// GridRow est une ligne de grille : des mesures et une annotation éventuelle
// (par exemple « x2 »).
type GridRow struct {
	Measures []Measure
	Note     string
}

// Measure est une mesure de grille, composée de temps.
type Measure struct {
	Beats []Beat
}

// Chords renvoie les accords joués dans la mesure, sans les prolongations.
func (m Measure) Chords() []string {
	var out []string
	for _, b := range m.Beats {
		if !b.Hold {
			out = append(out, b.Chord)
		}
	}
	return out
}

// Beat est un temps de grille : soit un accord, soit la prolongation de
// l'accord précédent (« . »).
type Beat struct {
	Chord string
	Hold  bool
}
