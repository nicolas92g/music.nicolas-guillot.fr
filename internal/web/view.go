package web

import (
	"strings"

	"partitions/internal/catalog"
	"partitions/internal/chordpro"
)

// link est un lien vers une page de regroupement.
type link struct {
	Name string
	Slug string
}

// songView prépare une chanson pour le template de la page chanson.
type songView struct {
	Layout
	Title  string
	Song   *chordpro.Song
	Artist *link
	Styles []link
	Blocks []blockView
	// Anchors : nombre de repères (data-r) de la partition, numérotés de 0
	// dans l'ordre du document : titres de section, lignes, commentaires,
	// espaces et rangées de grille. La séance de défilement partagé s'y cale.
	Anchors int
}

type blockView struct {
	IsGrid bool
	Class  string // verse, chorus, bridge ou free
	Label  string
	LabelR int // repère du titre de section
	Lines  []lineView
	Rows   []rowView
}

// rowView est une rangée de grille et son repère.
type rowView struct {
	chordpro.GridRow
	R int
}

// lineView découpe une ligne en mots insécables. Chaque mot est une suite de
// segments accord + texte ; le navigateur ne peut passer à la ligne qu'entre
// deux mots, jamais entre un accord et sa lettre.
type lineView struct {
	R         int // repère
	Comment   string
	Empty     bool
	HasChords bool
	NoLyrics  bool // accords seuls (intro, pont instrumental) : masquée avec les accords
	Words     [][]chordpro.Segment
}

func newSongView(s *chordpro.Song) songView {
	v := songView{Title: s.Title, Song: s}
	if a := strings.TrimSpace(s.Artist); a != "" {
		v.Artist = &link{Name: a, Slug: catalog.Slug(a)}
	}
	for _, st := range s.Styles {
		v.Styles = append(v.Styles, link{Name: st, Slug: catalog.Slug(st)})
	}
	for _, b := range s.Blocks {
		v.Blocks = append(v.Blocks, newBlockView(b, &v.Anchors))
	}
	return v
}

// newBlockView prépare un bloc ; n compte les repères déjà numérotés.
func newBlockView(b chordpro.Block, n *int) blockView {
	next := func() int { *n++; return *n - 1 }
	bv := blockView{Class: string(b.Type), Label: b.Label}
	if b.Label != "" {
		bv.LabelR = next()
	}
	if b.Kind == chordpro.KindGrid {
		bv.IsGrid, bv.Class = true, "grid"
		for _, r := range b.Rows {
			bv.Rows = append(bv.Rows, rowView{GridRow: r, R: next()})
		}
		return bv
	}
	if b.Type == chordpro.SectionNone {
		bv.Class = "free"
	}
	for _, l := range b.Lines {
		bv.Lines = append(bv.Lines, lineView{
			R:         next(),
			Comment:   l.Comment,
			Empty:     l.IsEmpty(),
			HasChords: l.HasChords(),
			NoLyrics:  l.HasChords() && noLyrics(l.Segments),
			Words:     splitWords(l.Segments),
		})
	}
	return bv
}

// noLyrics indique si une ligne ne contient aucune parole.
func noLyrics(segs []chordpro.Segment) bool {
	for _, sg := range segs {
		if strings.TrimSpace(sg.Text) != "" {
			return false
		}
	}
	return true
}

// splitWords regroupe les segments par mot : « [G]Quand le so[Em]leil »
// donne [G:Quand] [le] [so, Em:leil].
func splitWords(segs []chordpro.Segment) [][]chordpro.Segment {
	var words [][]chordpro.Segment
	var cur []chordpro.Segment
	push := func() {
		var w []chordpro.Segment
		for _, s := range cur {
			if s.Chord != "" || s.Text != "" {
				w = append(w, s)
			}
		}
		if len(w) > 0 {
			words = append(words, w)
		}
		cur = nil
	}
	for _, seg := range segs {
		parts := strings.Split(seg.Text, " ")
		cur = append(cur, chordpro.Segment{Chord: seg.Chord, Text: parts[0]})
		for _, p := range parts[1:] {
			push()
			cur = []chordpro.Segment{{Text: p}}
		}
	}
	push()
	return words
}

// anchors renvoie le nombre de repères de défilement d'une chanson (0 si elle
// est inconnue), calculé comme pour la page.
func (s *Server) anchors(id string) int {
	song, ok := s.cat.Song(id)
	if !ok {
		return 0
	}
	return newSongView(song).Anchors
}
