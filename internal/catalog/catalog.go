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
	"time"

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
// plusieurs goroutines ; Put, Remove et Sync le mettent à jour de façon sûre.
type Catalog struct {
	mu      sync.RWMutex
	byID    map[string]*chordpro.Song
	sorted  []*chordpro.Song
	artists []Group
	styles  []Group

	dir        string
	log        *slog.Logger
	syncMu     sync.Mutex           // sérialise Sync
	files      map[string]fileState // état des fichiers au dernier Sync, par identifiant
	beforeSync func()               // appelée en tête de chaque Sync (rangement)
}

// SetBeforeSync installe une fonction appelée au début de chaque Sync : le
// rangement des fichiers mal placés, fourni par le magasin (qui dépend de ce
// paquet et ne peut donc pas être appelé directement).
func (c *Catalog) SetBeforeSync(f func()) {
	c.syncMu.Lock()
	defer c.syncMu.Unlock()
	c.beforeSync = f
}

// fileState résume un fichier pour détecter ses modifications sans le relire.
type fileState struct {
	mod  time.Time
	size int64
}

func (a fileState) same(b fileState) bool { return a.size == b.size && a.mod.Equal(b.mod) }

// Load lit tous les fichiers .cho de dir. Un fichier illisible ou invalide
// est signalé dans le journal puis ignoré ; seule l'impossibilité de lire le
// dossier lui-même est une erreur.
func Load(dir string, log *slog.Logger) (*Catalog, error) {
	if log == nil {
		log = slog.Default()
	}
	c := &Catalog{byID: map[string]*chordpro.Song{}, dir: dir, log: log, files: map[string]fileState{}}
	if err := c.Sync(); err != nil {
		return nil, err
	}
	return c, nil
}

// Sync met le catalogue en accord avec le dossier : les fichiers .cho
// nouveaux ou modifiés (date ou taille) sont relus, les disparus retirés.
// Seuls les fichiers des sous-dossiers d'artiste sont des chansons, avec pour
// identifiant « dossier/nom » ; la racine, les dossiers cachés (corbeille) et
// les niveaux plus profonds sont ignorés. Les fichiers inchangés ne sont pas
// relus. Une chanson dont le fichier devient invalide garde sa dernière
// version valide.
func (c *Catalog) Sync() error {
	c.syncMu.Lock()
	defer c.syncMu.Unlock()
	if c.beforeSync != nil {
		c.beforeSync()
	}
	dirs, err := c.subdirs()
	if err != nil {
		return err
	}
	seen := map[string]bool{}
	var puts []*chordpro.Song
	for _, d := range dirs {
		entries, err := os.ReadDir(filepath.Join(c.dir, d))
		if err != nil {
			continue // dossier disparu entre-temps
		}
		for _, e := range entries {
			ext := filepath.Ext(e.Name())
			if e.IsDir() || !strings.EqualFold(ext, ".cho") || strings.HasPrefix(e.Name(), ".") {
				continue
			}
			info, err := e.Info()
			if err != nil {
				continue // fichier disparu entre-temps : il sera retiré au prochain passage
			}
			id := d + "/" + strings.TrimSuffix(e.Name(), ext)
			seen[id] = true
			state := fileState{mod: info.ModTime(), size: info.Size()}
			if old, ok := c.files[id]; ok && old.same(state) {
				continue
			}
			// Mémorisé même en cas d'erreur : l'avertissement n'est pas répété
			// tant que le fichier ne change pas.
			c.files[id] = state
			path := filepath.Join(c.dir, d, e.Name())
			song, err := parseFile(path)
			if err != nil {
				if _, loaded := c.Song(id); loaded {
					c.log.Warn("partition invalide, dernière version valide conservée", "fichier", path, "erreur", err)
				} else {
					c.log.Warn("partition ignorée", "fichier", path, "erreur", err)
				}
				continue
			}
			song.ID = id
			warnInvalidChords(c.log, path, song)
			puts = append(puts, song)
		}
	}
	var removes []string
	for id := range c.files {
		if !seen[id] {
			delete(c.files, id)
			removes = append(removes, id)
		}
	}
	c.apply(puts, removes)
	return nil
}

// subdirs renvoie les sous-dossiers visibles du dossier des partitions.
func (c *Catalog) subdirs() ([]string, error) {
	entries, err := os.ReadDir(c.dir)
	if err != nil {
		return nil, fmt.Errorf("lecture du dossier des partitions : %w", err)
	}
	var dirs []string
	for _, e := range entries {
		if e.IsDir() && !strings.HasPrefix(e.Name(), ".") {
			dirs = append(dirs, e.Name())
		}
	}
	return dirs, nil
}

// Dir renvoie le dossier des partitions.
func (c *Catalog) Dir() string { return c.dir }

// apply ajoute, remplace et retire des chansons avec un seul recalcul des
// index.
func (c *Catalog) apply(puts []*chordpro.Song, removes []string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	changed := len(puts) > 0
	for _, s := range puts {
		c.byID[s.ID] = s
	}
	for _, id := range removes {
		if _, ok := c.byID[id]; ok {
			delete(c.byID, id)
			changed = true
		}
	}
	if changed || c.sorted == nil {
		c.rebuild()
	}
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

// rebuild recalcule la liste triée (favorites en tête, chansons en retrait
// à la fin, puis par titre) et les
// regroupements, qui en conservent l'ordre. Appelé verrou pris
// (ou avant toute publication du catalogue).
func (c *Catalog) rebuild() {
	c.sorted = make([]*chordpro.Song, 0, len(c.byID))
	for _, s := range c.byID {
		c.sorted = append(c.sorted, s)
	}
	sort.Slice(c.sorted, func(i, j int) bool {
		a, b := c.sorted[i], c.sorted[j]
		if ra, rb := rank(a), rank(b); ra != rb {
			return ra < rb // favorites en tête, chansons en retrait à la fin
		}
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
	byCount(c.artists)
	c.styles = group(c.sorted, func(s *chordpro.Song) []string { return s.Styles },
		NoStyleName, NoStyleSlug)
}

// rank place une chanson dans les listes : favorites, puis les autres, puis
// celles en retrait.
func rank(s *chordpro.Song) int {
	switch {
	case s.Favorite:
		return 0
	case s.Retired:
		return 2
	}
	return 1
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

// byCount trie des groupes par nombre de chansons décroissant, puis par nom ;
// le groupe spécial (dernier, slug commençant par « _ ») reste en dernier.
func byCount(groups []Group) {
	n := len(groups)
	if n > 0 && strings.HasPrefix(groups[n-1].Slug, "_") {
		n--
	}
	sort.SliceStable(groups[:n], func(i, j int) bool {
		if a, b := len(groups[i].Songs), len(groups[j].Songs); a != b {
			return a > b
		}
		return Less(groups[i].Name, groups[j].Name)
	})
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

// Artists renvoie les artistes, du plus fourni au moins fourni (à égalité,
// par nom), « Artiste inconnu » en dernier.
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
