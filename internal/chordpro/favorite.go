package chordpro

import (
	"regexp"
	"strings"
)

// FavoriteMeta est le nom de la métadonnée qui marque une chanson favorite :
// {meta: favori}.
const FavoriteMeta = "favori"

var (
	favoriteLine = regexp.MustCompile(`(?i)^\s*\{\s*meta\s*:\s*favori(\s[^}]*)?\s*\}\s*$`)
	titleLine    = regexp.MustCompile(`(?i)^\s*\{\s*(title|t)\s*:`)
)

// SetFavorite ajoute ou retire la directive {meta: favori} du texte d'une
// chanson. À l'ajout, elle est placée juste après la ligne de titre (en tête
// à défaut). Toutes les autres lignes sont conservées à l'identique.
func SetFavorite(text string, fav bool) string {
	lines := strings.SplitAfter(text, "\n")
	out := make([]string, 0, len(lines)+1)
	for _, l := range lines {
		if !favoriteLine.MatchString(strings.TrimRight(l, "\r\n")) {
			out = append(out, l)
		}
	}
	if fav {
		at := 0
		for i, l := range out {
			if titleLine.MatchString(l) {
				at = i + 1
				break
			}
		}
		directive := "{meta: " + FavoriteMeta + "}\n"
		if at > 0 && !strings.HasSuffix(out[at-1], "\n") {
			out[at-1] += "\n" // ligne de titre en fin de fichier, sans retour à la ligne
		}
		out = append(out[:at], append([]string{directive}, out[at:]...)...)
	}
	return strings.Join(out, "")
}
