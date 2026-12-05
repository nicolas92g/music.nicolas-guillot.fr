package ia

import (
	"fmt"
	"strings"

	"partitions/internal/chordpro"
)

// syncVersesMeta active, dans l'éditeur visuel, le report des accords du
// premier couplet sur les autres, syllabe par syllabe (editor/sync.js).
const syncVersesMeta = "{meta: synchro couplets}"

// completeVerses est le filet de sécurité de la complétion des accords : si
// des couplets n'ont aucun accord alors que le premier en a, la partition
// reçoit la marque de synchronisation des couplets, et l'éditeur place ces
// accords à l'ouverture. Renvoie le texte et une remarque (vide si rien).
func completeVerses(text string) (string, string) {
	if strings.Contains(text, syncVersesMeta) {
		return text, ""
	}
	song, err := chordpro.ParseString(text)
	if err != nil {
		return text, ""
	}
	var verses []chordpro.Block
	for _, b := range song.Blocks {
		if b.Kind == chordpro.KindSection && b.Type == chordpro.SectionVerse {
			verses = append(verses, b)
		}
	}
	if len(verses) < 2 || !hasChords(verses[0]) {
		return text, ""
	}
	var missing []string
	for i, v := range verses[1:] {
		if !hasChords(v) {
			missing = append(missing, fmt.Sprint(i+2))
		}
	}
	if len(missing) == 0 {
		return text, ""
	}
	// La marque se place juste après la ligne du titre.
	lines := strings.Split(text, "\n")
	for i, l := range lines {
		t := strings.TrimSpace(l)
		if strings.HasPrefix(t, "{title") || strings.HasPrefix(t, "{t:") || strings.HasPrefix(t, "{t ") {
			lines = append(lines[:i+1], append([]string{syncVersesMeta}, lines[i+1:]...)...)
			break
		}
	}
	which := "Le couplet " + missing[0] + " n'avait"
	if len(missing) > 1 {
		which = "Les couplets " + strings.Join(missing[:len(missing)-1], ", ") + " et " + missing[len(missing)-1] + " n'avaient"
	}
	note := which + " pas d'accords : ceux du couplet 1 y sont reportés syllabe par syllabe à l'ouverture de l'éditeur (option « Synchroniser les accords des couplets »). Vérifiez leur placement."
	return strings.Join(lines, "\n"), note
}

func hasChords(b chordpro.Block) bool {
	for _, l := range b.Lines {
		if l.HasChords() {
			return true
		}
	}
	return false
}
