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
}

type blockView struct {
	IsGrid bool
	Class  string // verse, chorus, bridge ou free
	Label  string
	Lines  []lineView
	Rows   []chordpro.GridRow
}

// lineView découpe une ligne en mots insécables. Chaque mot est une suite de
// segments accord + texte ; le navigateur ne peut passer à la ligne qu'entre
// deux mots, jamais entre un accord et sa lettre.
type lineView struct {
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
		v.Blocks = append(v.Blocks, newBlockView(b))
	}
	return v
}

func newBlockView(b chordpro.Block) blockView {
	if b.Kind == chordpro.KindGrid {
		return blockView{IsGrid: true, Class: "grid", Label: b.Label, Rows: b.Rows}
	}
	bv := blockView{Class: string(b.Type), Label: b.Label}
	if b.Type == chordpro.SectionNone {
		bv.Class = "free"
	}
	for _, l := range b.Lines {
		bv.Lines = append(bv.Lines, lineView{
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
