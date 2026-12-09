package chordpro

import "testing"

func TestLectureFavori(t *testing.T) {
	for text, want := range map[string]bool{
		"{title: A}\n{meta: favori}\n":       true,
		"{title: A}\n{ META : Favori }\n":    true,
		"{title: A}\n{meta: style favori}\n": false, // un style nommé « favori »
		"{title: A}\n{meta: style folk}\n":   false,
	} {
		s, err := ParseString(text)
		if err != nil {
			t.Fatal(err)
		}
		if s.Favorite != want {
			t.Errorf("%q : favori = %v, attendu %v", text, s.Favorite, want)
		}
		if want && len(s.Styles) != 0 {
			t.Errorf("%q : la marque ne doit pas devenir un style", text)
		}
	}
}

func TestSetFavorite(t *testing.T) {
	cases := []struct {
		name, in string
		fav      bool
		want     string
	}{
		{"ajout après le titre", "# note\n{title: A}\n{artist: Moi}\n[G]La\n", true,
			"# note\n{title: A}\n{meta: favori}\n{artist: Moi}\n[G]La\n"},
		{"titre court {t:}", "{t: A}\n[G]La\n", true, "{t: A}\n{meta: favori}\n[G]La\n"},
		{"titre en dernière ligne", "# x\n{title: A}", true, "# x\n{title: A}\n{meta: favori}\n"},
		{"sans titre : en tête", "[G]La\n", true, "{meta: favori}\n[G]La\n"},
		{"retrait", "{title: A}\n{meta: favori}\n[G]La\n", false, "{title: A}\n[G]La\n"},
		{"retrait des variantes", "{title: A}\n { Meta: FAVORI } \r\n[G]La\n{meta:favori}\n", false, "{title: A}\n[G]La\n"},
		{"ajout idempotent", "{title: A}\n{meta: favori}\n[G]La\n", true, "{title: A}\n{meta: favori}\n[G]La\n"},
		{"retrait sans marque", "{title: A}\n[G]La\n", false, "{title: A}\n[G]La\n"},
		{"style favori conservé", "{title: A}\n{meta: style favori}\n", false, "{title: A}\n{meta: style favori}\n"},
	}
	for _, c := range cases {
		if got := SetFavorite(c.in, c.fav); got != c.want {
			t.Errorf("%s :\n obtenu  %q\n attendu %q", c.name, got, c.want)
		}
	}
}

func TestLectureRetrait(t *testing.T) {
	for text, want := range map[string][2]bool{ // favori, retrait
		"{title: A}\n{meta: retrait}\n":                 {false, true},
		"{title: A}\n{ Meta: RETRAIT }\n":               {false, true},
		"{title: A}\n{meta: style retrait}\n":           {false, false},
		"{title: A}\n{meta: retrait}\n{meta: favori}\n": {true, false}, // les deux : favorite
		"{title: A}\n{meta: favori}\n{meta: retrait}\n": {true, false},
	} {
		s, err := ParseString(text)
		if err != nil {
			t.Fatal(err)
		}
		if got := [2]bool{s.Favorite, s.Retired}; got != want || (s.Retired && len(s.Styles) != 0) {
			t.Errorf("%q : favori, retrait = %v, attendu %v (styles %q)", text, got, want, s.Styles)
		}
	}
}

func TestMarquesExclusives(t *testing.T) {
	cases := []struct {
		name, got, want string
	}{
		{"retrait posé", SetRetired("{title: A}\n[G]La\n", true), "{title: A}\n{meta: retrait}\n[G]La\n"},
		{"retrait retire le favori", SetRetired("{title: A}\n{meta: favori}\n[G]La\n", true), "{title: A}\n{meta: retrait}\n[G]La\n"},
		{"favori retire le retrait", SetFavorite("{title: A}\n{meta: retrait}\n[G]La\n", true), "{title: A}\n{meta: favori}\n[G]La\n"},
		{"retrait enlevé", SetRetired("{title: A}\n{meta: retrait}\n[G]La\n", false), "{title: A}\n[G]La\n"},
		{"favori enlevé : retrait absent conservé", SetFavorite("{title: A}\n{meta: favori}\n", false), "{title: A}\n"},
		{"retrait enlevé : favori conservé", SetRetired("{title: A}\n{meta: favori}\n", false), "{title: A}\n{meta: favori}\n"},
	}
	for _, c := range cases {
		if c.got != c.want {
			t.Errorf("%s :\n obtenu  %q\n attendu %q", c.name, c.got, c.want)
		}
	}
}
