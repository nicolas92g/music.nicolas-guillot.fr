// Package catalog charge les partitions d'un dossier et les indexe en mémoire
// par identifiant, par artiste et par style.
package catalog

import (
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"

	"partitions/internal/chordpro"
)

// Slugs réservés aux groupes spéciaux. Un slug calculé par Slug ne commence
// jamais par « _ », il n'y a donc pas de collision possible.
const (
	UnknownArtistSlug = "_inconnu"
	NoStyleSlug       = "_sans-style"
	UnknownArtistName = "Artiste inconnu"
	NoStyleName       = "Sans style"
)

// Group rassemble les chansons d'un artiste ou d'un style.
type Group struct {
	Name  string           // nom affiché
	Slug  string           // segment d'URL
	Songs []*chordpro.Song // triées par titre
}

// Catalog est l'ensemble des chansons chargées. Il peut être lu depuis
// plusieurs goroutines ; Put le met à jour de façon sûre.
type Catalog struct {
	mu      sync.RWMutex
	byID    map[string]*chordpro.Song
	sorted  []*chordpro.Song
	artists []Group
	styles  []Group
}

// Load lit tous les fichiers .cho de dir. Un fichier illisible ou invalide
// est signalé dans le journal puis ignoré ; seule l'impossibilité de lire le
// dossier lui-même est une erreur.
func Load(dir string, log *slog.Logger) (*Catalog, error) {
	if log == nil {
		log = slog.Default()
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("lecture du dossier des partitions : %w", err)
	}
	c := &Catalog{byID: make(map[string]*chordpro.Song)}
	for _, e := range entries {
		ext := filepath.Ext(e.Name())
		if e.IsDir() || !strings.EqualFold(ext, ".cho") {
			continue
		}
		path := filepath.Join(dir, e.Name())
		song, err := parseFile(path)
		if err != nil {
			log.Warn("partition ignorée", "fichier", path, "erreur", err)
			continue
		}
		song.ID = strings.TrimSuffix(e.Name(), ext)
		warnInvalidChords(log, path, song)
		c.byID[song.ID] = song
	}
	c.rebuild()
	return c, nil
}

// warnInvalidChords journalise un avertissement par accord invalide (et un
// pour la tonalité). La chanson est conservée : l'accord invalide sera
// affiché tel quel et signalé sur la page.
func warnInvalidChords(log *slog.Logger, path string, song *chordpro.Song) {
	for _, chord := range song.InvalidChords() {
		log.Warn("accord invalide", "fichier", path, "accord", chord)
	}
	if song.KeyInvalid() {
		log.Warn("tonalité invalide", "fichier", path, "tonalité", song.Key)
	}
}

func parseFile(path string) (*chordpro.Song, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return chordpro.Parse(f)
}

// Remove retire une chanson et met les index à jour. Un identifiant inconnu
// est sans effet.
func (c *Catalog) Remove(id string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if _, ok := c.byID[id]; !ok {
		return
	}
	delete(c.byID, id)
	c.rebuild()
}

// Put ajoute ou remplace une chanson et met les index à jour.
func (c *Catalog) Put(song *chordpro.Song) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.byID[song.ID] = song
	c.rebuild()
}

// rebuild recalcule la liste triée et les regroupements. Appelé verrou pris
// (ou avant toute publication du catalogue).
func (c *Catalog) rebuild() {
	c.sorted = make([]*chordpro.Song, 0, len(c.byID))
	for _, s := range c.byID {
		c.sorted = append(c.sorted, s)
	}
	sort.Slice(c.sorted, func(i, j int) bool {
		a, b := c.sorted[i], c.sorted[j]
		if Fold(a.Title) != Fold(b.Title) {
			return Less(a.Title, b.Title)
		}
		return a.ID < b.ID
	})
	c.artists = group(c.sorted, func(s *chordpro.Song) []string {
		if strings.TrimSpace(s.Artist) == "" {
			return nil
		}
		return []string{s.Artist}
	}, UnknownArtistName, UnknownArtistSlug)
	c.styles = group(c.sorted, func(s *chordpro.Song) []string { return s.Styles },
		NoStyleName, NoStyleSlug)
}

// group répartit les chansons (déjà triées) selon les valeurs renvoyées par
// keys. Les valeurs de même slug (casse, espaces, accents) sont fusionnées ;
// le nom affiché est la première variante rencontrée. Les chansons sans
// valeur forment un groupe spécial placé en dernier.
func group(songs []*chordpro.Song, keys func(*chordpro.Song) []string, noneName, noneSlug string) []Group {
	idx := map[string]int{}
	var groups []Group
	none := Group{Name: noneName, Slug: noneSlug}
	for _, s := range songs {
		values := keys(s)
		added := false
		for _, v := range values {
			v = strings.Join(strings.Fields(v), " ")
			if v == "" {
				continue
			}
			slug := Slug(v)
			i, ok := idx[slug]
			if !ok {
				i = len(groups)
				idx[slug] = i
				groups = append(groups, Group{Name: v, Slug: slug})
			}
			if n := len(groups[i].Songs); n == 0 || groups[i].Songs[n-1] != s {
				groups[i].Songs = append(groups[i].Songs, s)
			}
			added = true
		}
		if !added {
			none.Songs = append(none.Songs, s)
		}
	}
	sort.Slice(groups, func(i, j int) bool { return Less(groups[i].Name, groups[j].Name) })
	if len(none.Songs) > 0 {
		groups = append(groups, none)
	}
	return groups
}

// Len renvoie le nombre de chansons chargées.
func (c *Catalog) Len() int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return len(c.sorted)
}

// Songs renvoie toutes les chansons, triées par titre.
func (c *Catalog) Songs() []*chordpro.Song {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return append([]*chordpro.Song(nil), c.sorted...)
}

// Song renvoie la chanson d'identifiant id.
func (c *Catalog) Song(id string) (*chordpro.Song, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	s, ok := c.byID[id]
	return s, ok
}

// Artists renvoie les artistes triés, « Artiste inconnu » en dernier.
func (c *Catalog) Artists() []Group {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return append([]Group(nil), c.artists...)
}

// Styles renvoie les styles triés, « Sans style » en dernier.
func (c *Catalog) Styles() []Group {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return append([]Group(nil), c.styles...)
}

// Artist renvoie le groupe d'artiste de slug donné.
func (c *Catalog) Artist(slug string) (Group, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return find(c.artists, slug)
}

// Style renvoie le groupe de style de slug donné.
func (c *Catalog) Style(slug string) (Group, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return find(c.styles, slug)
}

func find(groups []Group, slug string) (Group, bool) {
	for _, g := range groups {
		if g.Slug == slug {
			return g, true
		}
	}
	return Group{}, false
}
