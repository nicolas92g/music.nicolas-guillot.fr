package chordpro

import (
	"regexp"
	"strings"
)

// Marques posées d'un clic par l'administrateur, chacune par une directive
// {meta: …} seule sur sa ligne :
//   - {meta: favori} : chanson mise en avant (en tête des listes) ;
//   - {meta: retrait} : chanson en retrait, l'inverse (jamais proposée au
//     hasard, en fin de liste).
//
// Les deux s'excluent : poser l'une retire l'autre. Si un fichier écrit à la
// main porte les deux, la chanson est favorite.
const (
	FavoriteMeta = "favori"
	RetiredMeta  = "retrait"
)

var (
	markLines = map[string]*regexp.Regexp{
		FavoriteMeta: regexp.MustCompile(`(?i)^\s*\{\s*meta\s*:\s*favori(\s[^}]*)?\s*\}\s*$`),
		RetiredMeta:  regexp.MustCompile(`(?i)^\s*\{\s*meta\s*:\s*retrait(\s[^}]*)?\s*\}\s*$`),
	}
	titleLine = regexp.MustCompile(`(?i)^\s*\{\s*(title|t)\s*:`)
)

// SetFavorite ajoute ou retire la directive {meta: favori} du texte d'une
// chanson ; l'ajout retire {meta: retrait}. À l'ajout, la directive est
// placée juste après la ligne de titre (en tête à défaut). Toutes les autres
// lignes sont conservées à l'identique.
func SetFavorite(text string, fav bool) string {
	if fav {
		text = setMark(text, RetiredMeta, false)
	}
	return setMark(text, FavoriteMeta, fav)
}

// SetRetired ajoute ou retire la directive {meta: retrait}, comme
// SetFavorite ; l'ajout retire {meta: favori}.
func SetRetired(text string, on bool) string {
	if on {
		text = setMark(text, FavoriteMeta, false)
	}
	return setMark(text, RetiredMeta, on)
}

func setMark(text, name string, on bool) string {
	line := markLines[name]
	lines := strings.SplitAfter(text, "\n")
	out := make([]string, 0, len(lines)+1)
	for _, l := range lines {
		if !line.MatchString(strings.TrimRight(l, "\r\n")) {
			out = append(out, l)
		}
	}
	if on {
		at := 0
		for i, l := range out {
			if titleLine.MatchString(l) {
				at = i + 1
				break
			}
		}
		directive := "{meta: " + name + "}\n"
		if at > 0 && !strings.HasSuffix(out[at-1], "\n") {
			out[at-1] += "\n" // ligne de titre en fin de fichier, sans retour à la ligne
		}
		out = append(out[:at], append([]string{directive}, out[at:]...)...)
	}
	return strings.Join(out, "")
}
