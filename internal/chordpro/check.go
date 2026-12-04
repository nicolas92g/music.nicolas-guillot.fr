package chordpro

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
)

// frenchChord reconnaît un accord écrit en notation française : note, suffixe,
// basse facultative « /Note » ou « (note) ».
var frenchChord = regexp.MustCompile(`^(Do|Ré|Re|Mi|Fa|Sol|La|Si)([#b]?)(.*?)(?:/(Do|Ré|Re|Mi|Fa|Sol|La|Si)([#b]?)|\((do|ré|re|mi|fa|sol|la|si)([#b]?)\))?$`)

var frenchToLetter = map[string]string{
	"do": "C", "ré": "D", "re": "D", "mi": "E", "fa": "F", "sol": "G", "la": "A", "si": "B",
}

// FrenchToUS convertit un accord en notation française (« Solm », « Sib4-3 »,
// « Dom(sol) », « Do/Mi ») en notation américaine. Il renvoie false si
// l'entrée n'est pas un accord français ou si le résultat n'est pas un accord
// valide.
func FrenchToUS(s string) (string, bool) {
	m := frenchChord.FindStringSubmatch(s)
	if m == nil {
		return "", false
	}
	out := frenchToLetter[strings.ToLower(m[1])] + m[2] + m[3]
	switch {
	case m[4] != "":
		out += "/" + frenchToLetter[strings.ToLower(m[4])] + m[5]
	case m[6] != "":
		out += "/" + frenchToLetter[m[6]] + m[7]
	}
	if !IsChord(out) {
		return "", false
	}
	return out, true
}

// Check analyse le texte d'une chanson avant enregistrement. Il renvoie la
// chanson et la liste des problèmes qui empêchent de l'enregistrer : titre
// manquant, accords invalides, tonalité invalide. Une liste vide signifie
// que la chanson peut être enregistrée.
func Check(text string) (*Song, []string) {
	song, err := ParseString(text)
	if errors.Is(err, ErrNoTitle) {
		return nil, []string{"Titre manquant : ajoutez une ligne {title: …}."}
	}
	if err != nil {
		return nil, []string{"Texte illisible : " + err.Error()}
	}
	var problems []string
	seen := map[string]bool{}
	for _, c := range song.InvalidChords() {
		if seen[c] {
			continue // un seul message par accord, même répété
		}
		seen[c] = true
		msg := fmt.Sprintf("Accord invalide : « %s ».", c)
		if us, ok := FrenchToUS(c); ok {
			msg += fmt.Sprintf(" Les accords s'écrivent en notation américaine : « %s ».", us)
		} else if frenchChord.MatchString(c) {
			msg += " Les accords s'écrivent en notation américaine (C, D, E… et non Do, Ré, Mi…)."
		}
		problems = append(problems, msg)
	}
	if song.KeyInvalid() {
		msg := fmt.Sprintf("Tonalité invalide : « %s ». Elle s'écrit comme une note, suivie de « m » si elle est mineure (A, F#m, Bb…).", song.Key)
		if us, ok := FrenchToUS(song.Key); ok && ValidKey(us) {
			msg += fmt.Sprintf(" En notation américaine : « %s ».", us)
		}
		problems = append(problems, msg)
	}
	return song, problems
}
