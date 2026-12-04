package chordpro

import "regexp"

// NoChord est le silence : le seul contenu entre crochets accepté qui ne soit
// pas un accord. Il n'est jamais transposé ni traduit.
const NoChord = "N.C."

// Les fichiers n'utilisent que la notation américaine : une note (A à G,
// avec # ou b), un suffixe à vocabulaire fermé, et une basse « /note »
// facultative. Le suffixe ne contient que des intervalles, jamais de notes ;
// c'est ce vocabulaire fermé qui rejette les accords français (« Fa », « Dom »,
// « Solm »…) au lieu de les lire comme F + « a » ou D + « om ».
//
// La même grammaire est écrite en JavaScript (internal/web/static/transpose.js) ;
// les deux sont vérifiées par testdata/chords.json.
const chordPattern = `[A-G][#b]?(?:min|maj|dim|aug|sus|add|m|M|\+|-|°|ø|[0-9]|#|b|\(|\)|,)*(?:/[A-G][#b]?)?`

var (
	chordRe = regexp.MustCompile(`^` + chordPattern + `$`)
	keyRe   = regexp.MustCompile(`^[A-G][#b]?m?$`)
)

// IsChord indique si s est un accord valide en notation américaine.
// Le silence « N.C. » n'est pas un accord.
func IsChord(s string) bool { return chordRe.MatchString(s) }

// ValidChord indique si s est acceptable entre crochets : un accord valide
// ou le silence « N.C. ».
func ValidChord(s string) bool { return s == NoChord || IsChord(s) }

// ValidKey indique si s est une tonalité valide : une note, suivie
// éventuellement de « m » pour une tonalité mineure.
func ValidKey(s string) bool { return keyRe.MatchString(s) }

// InvalidChord indique que le segment porte un accord invalide. Un segment
// sans accord n'est jamais invalide.
func (s Segment) InvalidChord() bool { return s.Chord != "" && !ValidChord(s.Chord) }

// Invalid indique que le temps porte un accord invalide. Une prolongation
// (« . ») n'est jamais invalide.
func (b Beat) Invalid() bool { return !b.Hold && !ValidChord(b.Chord) }

// KeyInvalid indique que la chanson déclare une tonalité invalide.
func (s *Song) KeyInvalid() bool { return s.Key != "" && !ValidKey(s.Key) }

// InvalidChords renvoie, dans l'ordre du fichier, les accords invalides de la
// chanson (paroles et grilles), sans la tonalité.
func (s *Song) InvalidChords() []string {
	var bad []string
	for _, b := range s.Blocks {
		for _, l := range b.Lines {
			for _, seg := range l.Segments {
				if seg.InvalidChord() {
					bad = append(bad, seg.Chord)
				}
			}
		}
		for _, r := range b.Rows {
			for _, m := range r.Measures {
				for _, beat := range m.Beats {
					if beat.Invalid() {
						bad = append(bad, beat.Chord)
					}
				}
			}
		}
	}
	return bad
}
