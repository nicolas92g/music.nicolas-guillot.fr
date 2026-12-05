package ia

import (
	"regexp"
	"strings"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

// Éléments sans contenu utile pour une partition.
var skipped = map[atom.Atom]bool{
	atom.Script: true, atom.Style: true, atom.Noscript: true, atom.Svg: true, atom.Nav: true,
	atom.Header: true, atom.Footer: true, atom.Form: true, atom.Iframe: true, atom.Template: true,
	atom.Button: true, atom.Select: true, atom.Head: true, atom.Aside: true,
}

// Éléments de bloc : un saut de ligne avant et après.
var blocks = map[atom.Atom]bool{
	atom.Div: true, atom.P: true, atom.Li: true, atom.Ul: true, atom.Ol: true, atom.Tr: true, atom.Table: true,
	atom.H1: true, atom.H2: true, atom.H3: true, atom.H4: true, atom.H5: true, atom.H6: true, atom.Pre: true,
	atom.Section: true, atom.Article: true, atom.Main: true, atom.Blockquote: true, atom.Dt: true, atom.Dd: true,
}

// Attributs qui portent un accord placé dans les paroles (sites de partitions courants).
var chordAttrs = []string{"data-chords", "data-chord", "data-display-chords"}

var (
	asciiSpaces = regexp.MustCompile(`[ \t\r\n\f]+`)
	manyBlank   = regexp.MustCompile(`\n{3,}`)
)

// extractHTML renvoie le titre et le texte d'une page : titre et description
// en tête, puis le contenu ligne par ligne. Un accord porté par un attribut
// devient « [Accord] » à sa place dans la ligne ; les espaces insécables et
// typographiques (alignement des accords) sont gardés.
func extractHTML(src string) (title, text string) {
	doc, err := html.Parse(strings.NewReader(src))
	if err != nil {
		return "", ""
	}
	var description string
	var b strings.Builder
	lineStart := true // dernier caractère écrit : un saut de ligne (ou rien)
	write := func(s string) {
		if s != "" {
			b.WriteString(s)
			lineStart = strings.HasSuffix(s, "\n")
		}
	}
	var walk func(n *html.Node, pre bool)
	walk = func(n *html.Node, pre bool) {
		switch n.Type {
		case html.TextNode:
			s := n.Data
			if !pre {
				s = asciiSpaces.ReplaceAllString(s, " ")
				if lineStart {
					s = strings.TrimPrefix(s, " ") // blanc HTML en début de ligne
				}
			}
			write(normalizeSpaces(s))
			return
		case html.ElementNode:
			switch n.DataAtom {
			case atom.Title:
				if title == "" && n.FirstChild != nil {
					title = strings.TrimSpace(n.FirstChild.Data)
				}
				return
			case atom.Meta:
				if strings.EqualFold(attr(n, "name"), "description") || strings.EqualFold(attr(n, "property"), "og:description") {
					if description == "" {
						description = strings.TrimSpace(attr(n, "content"))
					}
				}
				return
			case atom.Br:
				write("\n")
				return
			}
			for _, a := range chordAttrs {
				if v := strings.TrimSpace(attr(n, a)); v != "" {
					write("[" + v + "]")
					return // le contenu éventuel répète l'accord
				}
			}
			if skipped[n.DataAtom] && n.DataAtom != atom.Head {
				return
			}
			if n.DataAtom == atom.Head {
				// titre et description seulement
				for c := n.FirstChild; c != nil; c = c.NextSibling {
					if c.Type == html.ElementNode && (c.DataAtom == atom.Title || c.DataAtom == atom.Meta) {
						walk(c, false)
					}
				}
				return
			}
			if blocks[n.DataAtom] {
				write("\n")
			}
			for c := n.FirstChild; c != nil; c = c.NextSibling {
				walk(c, pre || n.DataAtom == atom.Pre)
			}
			if blocks[n.DataAtom] {
				write("\n")
			}
			return
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c, pre)
		}
	}
	walk(doc, false)

	lines := strings.Split(b.String(), "\n")
	for i, l := range lines {
		lines[i] = strings.TrimRight(l, " ")
	}
	body := strings.TrimSpace(manyBlank.ReplaceAllString(strings.Join(lines, "\n"), "\n\n"))
	var head strings.Builder
	if title != "" {
		head.WriteString("Titre de la page : " + title + "\n")
	}
	if description != "" {
		head.WriteString("Description : " + description + "\n")
	}
	if head.Len() > 0 {
		head.WriteString("\n")
	}
	return title, truncateRunes(head.String()+body, maxPageTextRunes)
}

// normalizeSpaces remplace les espaces insécables et typographiques par des
// espaces simples, sans les fusionner : ils alignent souvent les accords.
func normalizeSpaces(s string) string {
	return strings.Map(func(r rune) rune {
		if r == ' ' || (r >= ' ' && r <= ' ') || r == ' ' {
			return ' '
		}
		return r
	}, s)
}

func attr(n *html.Node, name string) string {
	for _, a := range n.Attr {
		if a.Key == name {
			return a.Val
		}
	}
	return ""
}
