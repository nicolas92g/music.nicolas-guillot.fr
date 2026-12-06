package catalog

import (
	"strings"
	"unicode"
)

// accents associe les lettres accentuées courantes (français et proches) à
// leur forme sans accent. Les ligatures donnent deux lettres.
var accents = strings.NewReplacer(
	"à", "a", "â", "a", "ä", "a", "á", "a", "ã", "a", "å", "a",
	"é", "e", "è", "e", "ê", "e", "ë", "e",
	"î", "i", "ï", "i", "í", "i", "ì", "i",
	"ô", "o", "ö", "o", "ó", "o", "ò", "o", "õ", "o",
	"ù", "u", "û", "u", "ü", "u", "ú", "u",
	"ÿ", "y", "ç", "c", "ñ", "n", "œ", "oe", "æ", "ae",
)

// Fold renvoie la forme de comparaison d'un texte : minuscules, sans accents,
// sans espaces en début ni en fin, espaces internes réduits à un seul.
func Fold(s string) string {
	s = strings.Join(strings.Fields(strings.ToLower(s)), " ")
	return accents.Replace(s)
}

// Less compare deux textes dans l'ordre alphabétique en ignorant la casse et
// les accents ; le texte brut départage les égalités pour un ordre stable.
func Less(a, b string) bool {
	fa, fb := Fold(a), Fold(b)
	if fa != fb {
		return fa < fb
	}
	return a < b
}

// Slug transforme un nom en segment d'URL lisible : « Chanson française »
// devient « chanson-francaise ». Lettres et chiffres sont conservés, le reste
// devient un tiret.
func Slug(name string) string {
	var b strings.Builder
	dash := false
	for _, r := range Fold(name) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			if dash && b.Len() > 0 {
				b.WriteByte('-')
			}
			b.WriteRune(r)
			dash = false
		} else {
			dash = true
		}
	}
	if b.Len() == 0 {
		return "groupe"
	}
	return b.String()
}

// Dossiers d'artiste qui masqueraient une page du site (/artiste/…, /style/…,
// /chanson/…, /static/…, /ia/…) : ils reçoivent le suffixe « -2 ».
var reservedDirs = map[string]bool{"artiste": true, "style": true, "chanson": true, "static": true, "ia": true, "seance": true}

// ArtistDir renvoie le nom du sous-dossier où ranger les chansons d'un
// artiste : son slug (le même que l'adresse de sa page), « _inconnu » sans
// artiste.
func ArtistDir(artist string) string {
	if strings.TrimSpace(artist) == "" {
		return UnknownArtistSlug
	}
	d := Slug(artist)
	if reservedDirs[d] {
		d += "-2"
	}
	return d
}
