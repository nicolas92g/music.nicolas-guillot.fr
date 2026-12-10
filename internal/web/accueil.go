package web

import (
	"math/rand/v2"
	"net/http"
	"sort"

	"partitions/internal/catalog"
	"partitions/internal/chordpro"
)

// Page d'accueil : en tête, une sélection tirée au hasard à chaque visite
// (chansons, artistes), les styles et un lien « chanson au hasard » ; puis la
// liste complète des chansons, favorites en tête.

const (
	homeSongs       = 8  // chansons tirées au hasard (2 ou 4 colonnes)
	homeArtists     = 6  // artistes tirés au hasard
	homeArtistSongs = 3  // chansons citées par artiste
	homeStyles      = 12 // styles affichés, les plus fournis
)

type homeArtist struct {
	catalog.Group
	Picks []*chordpro.Song // quelques chansons de l'artiste, au hasard
}

type songsPage struct {
	Layout
	Title   string
	Songs   []*chordpro.Song // toutes, favorites en tête
	Picks   []*chordpro.Song // sélection au hasard
	Artists []homeArtist
	Styles  []catalog.Group
	// Totaux (artistes et styles réels, sans « Artiste inconnu » ni « Sans style »).
	NArtists, NStyles int
	MoreArtists       bool // tous les artistes ne sont pas affichés
	MoreStyles        bool
}

// pick tire au plus n éléments distincts de list, dans un ordre aléatoire.
func pick[T any](list []T, n int) []T {
	idx := rand.Perm(len(list))
	if len(idx) > n {
		idx = idx[:n]
	}
	out := make([]T, len(idx))
	for i, j := range idx {
		out[i] = list[j]
	}
	return out
}

// realGroups retire le groupe spécial (« Artiste inconnu », « Sans style »).
func realGroups(groups []catalog.Group) []catalog.Group {
	out := groups[:0:0]
	for _, g := range groups {
		if g.Slug != catalog.UnknownArtistSlug && g.Slug != catalog.NoStyleSlug {
			out = append(out, g)
		}
	}
	return out
}

func (s *Server) handleSongs(w http.ResponseWriter, r *http.Request) {
	p := &songsPage{Title: "Chansons", Songs: s.cat.Songs()}
	// Les chansons en retrait ne sont jamais proposées.
	p.Picks = pick(shown(p.Songs), homeSongs)
	artists := realGroups(s.cat.Artists())
	p.NArtists = len(artists)
	var candidates []homeArtist // artistes ayant des chansons à proposer
	for _, g := range artists {
		if songs := shown(g.Songs); len(songs) > 0 {
			candidates = append(candidates, homeArtist{Group: g, Picks: songs})
		}
	}
	p.MoreArtists = len(candidates) > homeArtists || len(candidates) < len(artists)
	p.Artists = pick(candidates, homeArtists)
	// Tirés au hasard, affichés du plus fourni au moins fourni.
	sort.SliceStable(p.Artists, func(i, j int) bool { return len(p.Artists[i].Songs) > len(p.Artists[j].Songs) })
	for i := range p.Artists {
		p.Artists[i].Picks = pick(p.Artists[i].Picks, homeArtistSongs)
	}
	styles := realGroups(s.cat.Styles())
	p.NStyles, p.MoreStyles = len(styles), len(styles) > homeStyles
	sort.SliceStable(styles, func(i, j int) bool { return len(styles[i].Songs) > len(styles[j].Songs) })
	if len(styles) > homeStyles {
		styles = styles[:homeStyles]
	}
	p.Styles = styles
	// La sélection change à chaque visite : pas de copie en cache.
	w.Header().Set("Cache-Control", "no-store")
	s.render(w, r, http.StatusOK, "songs.html", p)
}

// shown renvoie les chansons qui ne sont pas en retrait.
func shown(songs []*chordpro.Song) []*chordpro.Song {
	var out []*chordpro.Song
	for _, s := range songs {
		if !s.Retired {
			out = append(out, s)
		}
	}
	return out
}

// handleRandom ouvre une chanson tirée au hasard, jamais une chanson en
// retrait.
func (s *Server) handleRandom(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	songs := shown(s.cat.Songs())
	if len(songs) == 0 {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}
	http.Redirect(w, r, "/"+songs[rand.IntN(len(songs))].ID, http.StatusSeeOther)
}
