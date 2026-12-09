package chordpro

import (
	"bufio"
	"errors"
	"io"
	"strconv"
	"strings"
)

// ErrNoTitle est renvoyée pour un fichier ne déclarant aucun titre.
var ErrNoTitle = errors.New("chordpro: aucun titre ({title: ...}) dans le fichier")

// ParseString analyse une chanson fournie sous forme de texte.
func ParseString(s string) (*Song, error) {
	return Parse(strings.NewReader(s))
}

// Parse lit une chanson au format ChordPro. Les directives inconnues sont
// ignorées ; seule l'absence de titre est une erreur.
func Parse(r io.Reader) (*Song, error) {
	p := &parser{song: &Song{}}
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 64*1024), 1024*1024)
	first := true
	for sc.Scan() {
		line := sc.Text()
		if first {
			line = strings.TrimPrefix(line, "\uFEFF") // BOM éventuel
			first = false
		}
		p.line(strings.TrimRight(line, "\r"))
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	p.flush()
	if p.song.Title == "" {
		return nil, ErrNoTitle
	}
	return p.song, nil
}

type parser struct {
	song       *Song
	cur        *Block // bloc en cours de construction
	explicit   bool   // cur a été ouvert par une directive start_of_*
	lastChorus *Block // dernier refrain défini, pour {chorus}
}

func (p *parser) line(raw string) {
	trimmed := strings.TrimSpace(raw)
	switch {
	case strings.HasPrefix(trimmed, "#"):
		return // commentaire de fichier, jamais affiché
	case strings.HasPrefix(trimmed, "{") && strings.HasSuffix(trimmed, "}"):
		name, value := splitDirective(trimmed[1 : len(trimmed)-1])
		p.directive(name, value)
	case trimmed == "":
		if p.cur != nil && p.cur.Kind == KindSection {
			p.cur.Lines = append(p.cur.Lines, Line{})
		}
	case p.cur != nil && p.cur.Kind == KindGrid:
		p.cur.Rows = append(p.cur.Rows, parseGridRow(trimmed))
	default:
		p.section().Lines = append(p.section().Lines, Line{Segments: parseLyrics(raw)})
	}
}

// splitDirective sépare « nom: valeur » (ou « nom valeur »).
func splitDirective(inner string) (name, value string) {
	inner = strings.TrimSpace(inner)
	if i := strings.IndexByte(inner, ':'); i >= 0 {
		return strings.ToLower(strings.TrimSpace(inner[:i])), strings.TrimSpace(inner[i+1:])
	}
	if i := strings.IndexAny(inner, " \t"); i >= 0 {
		return strings.ToLower(inner[:i]), strings.TrimSpace(inner[i+1:])
	}
	return strings.ToLower(inner), ""
}

func (p *parser) directive(name, value string) {
	s := p.song
	switch name {
	case "title", "t":
		if s.Title == "" {
			s.Title = value
		}
	case "artist":
		if s.Artist == "" {
			s.Artist = value
		}
	case "key":
		if s.Key == "" {
			s.Key = value
		}
	case "capo":
		if n, err := strconv.Atoi(value); err == nil && n > 0 {
			s.Capo = n
		}
	case "meta":
		k, v := splitMeta(value)
		switch {
		case k == "style" && v != "":
			s.addStyle(v)
		case k == FavoriteMeta:
			s.Favorite, s.Retired = true, false
		case k == RetiredMeta:
			s.Retired = !s.Favorite
		}

	case "start_of_verse", "sov":
		p.open(KindSection, SectionVerse, value)
	case "start_of_chorus", "soc":
		p.open(KindSection, SectionChorus, value)
	case "start_of_bridge", "sob":
		p.open(KindSection, SectionBridge, value)
	case "start_of_grid", "sog":
		p.open(KindGrid, SectionNone, value)
	case "end_of_verse", "eov", "end_of_chorus", "eoc", "end_of_bridge", "eob", "end_of_grid", "eog":
		if p.explicit {
			p.flush()
		}

	case "chorus":
		p.recallChorus(value)

	case "comment", "c", "comment_italic", "ci", "comment_box", "cb", "highlight":
		if value == "" {
			return
		}
		if p.cur != nil && p.cur.Kind == KindGrid {
			p.cur.Rows = append(p.cur.Rows, GridRow{Note: value})
			return
		}
		p.section().Lines = append(p.section().Lines, Line{Comment: value})
	}
	// Toute autre directive est ignorée sans erreur.
}

func splitMeta(value string) (key, val string) {
	value = strings.TrimSpace(value)
	i := strings.IndexAny(value, " \t")
	if i < 0 {
		return strings.ToLower(value), ""
	}
	return strings.ToLower(value[:i]), strings.TrimSpace(value[i+1:])
}

func (s *Song) addStyle(style string) {
	for _, existing := range s.Styles {
		if strings.EqualFold(existing, style) {
			return
		}
	}
	s.Styles = append(s.Styles, style)
}

// section renvoie la section courante, en ouvrant une section implicite
// (hors de toute directive) si nécessaire.
func (p *parser) section() *Block {
	if p.cur == nil || p.cur.Kind != KindSection {
		p.flush()
		p.cur = &Block{Kind: KindSection, Type: SectionNone}
		p.explicit = false
	}
	return p.cur
}

func (p *parser) open(kind BlockKind, typ SectionType, label string) {
	p.flush()
	p.cur = &Block{Kind: kind, Type: typ, Label: label}
	p.explicit = true
}

// flush termine le bloc courant et l'ajoute à la chanson.
func (p *parser) flush() {
	b := p.cur
	p.cur, p.explicit = nil, false
	if b == nil {
		return
	}
	if b.Kind == KindSection {
		b.Lines = trimEmptyLines(b.Lines)
		if len(b.Lines) == 0 && (b.Type == SectionNone || b.Label == "") {
			return
		}
		if b.Type == SectionChorus {
			p.lastChorus = b
		}
	} else if len(b.Rows) == 0 && b.Label == "" {
		return
	}
	p.song.Blocks = append(p.song.Blocks, *b)
}

// recallChorus reprend le dernier refrain défini. La directive est ignorée
// à l'intérieur d'une section ouverte ou si aucun refrain n'existe encore.
func (p *parser) recallChorus(label string) {
	if p.explicit || p.lastChorus == nil {
		return
	}
	p.flush()
	c := copyBlock(*p.lastChorus)
	if label != "" {
		c.Label = label
	}
	p.song.Blocks = append(p.song.Blocks, c)
}

func copyBlock(b Block) Block {
	lines := make([]Line, len(b.Lines))
	for i, l := range b.Lines {
		lines[i] = Line{Comment: l.Comment, Segments: append([]Segment(nil), l.Segments...)}
	}
	b.Lines = lines
	return b
}

func trimEmptyLines(lines []Line) []Line {
	for len(lines) > 0 && lines[0].IsEmpty() {
		lines = lines[1:]
	}
	for len(lines) > 0 && lines[len(lines)-1].IsEmpty() {
		lines = lines[:len(lines)-1]
	}
	return lines
}

// parseLyrics découpe une ligne « Quand le so[Em]leil » en segments
// accord + texte. Un crochet non fermé est conservé comme du texte.
func parseLyrics(raw string) []Segment {
	s := strings.TrimRight(strings.ReplaceAll(raw, "\t", " "), " ")
	var segs []Segment
	appendText := func(t string) {
		if t == "" {
			return
		}
		if len(segs) == 0 {
			segs = append(segs, Segment{})
		}
		segs[len(segs)-1].Text += t
	}
	for s != "" {
		open := strings.IndexByte(s, '[')
		if open < 0 {
			appendText(s)
			break
		}
		end := strings.IndexByte(s[open:], ']')
		if end < 0 {
			appendText(s)
			break
		}
		appendText(s[:open])
		chord := strings.TrimSpace(s[open+1 : open+end])
		if chord != "" {
			segs = append(segs, Segment{Chord: chord})
		}
		s = s[open+end+1:]
	}
	return segs
}

// parseGridRow lit une ligne de grille « | G . . . | Em . . . | x2 ».
// Le texte situé avant la première barre ou après la dernière devient une
// annotation de la ligne.
func parseGridRow(line string) GridRow {
	parts := strings.Split(line, "|")
	if len(parts) == 1 {
		return GridRow{Measures: []Measure{parseMeasure(parts[0])}}
	}
	var row GridRow
	var notes []string
	for i, part := range parts {
		if i == 0 || i == len(parts)-1 {
			if t := strings.Trim(strings.TrimSpace(part), ":"); t != "" {
				notes = append(notes, strings.TrimSpace(t))
			}
			continue
		}
		if m := parseMeasure(part); len(m.Beats) > 0 {
			row.Measures = append(row.Measures, m)
		}
	}
	row.Note = strings.Join(notes, " ")
	return row
}

func parseMeasure(s string) Measure {
	var m Measure
	for _, tok := range strings.Fields(s) {
		tok = strings.Trim(tok, "[]")
		switch tok {
		case "", ":":
			continue
		case ".", "/":
			m.Beats = append(m.Beats, Beat{Hold: true})
		default:
			m.Beats = append(m.Beats, Beat{Chord: tok})
		}
	}
	return m
}
