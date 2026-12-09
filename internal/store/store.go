// Package store lit et écrit les fichiers de partitions, rangés par artiste
// (« dossier/nom.cho ») : lecture avec version, enregistrement atomique avec
// détection des conflits, création avec identifiant unique, déplacement quand
// l'artiste change, rangement des fichiers mal placés et mise à la
// corbeille. Toutes les opérations d'écriture sont sérialisées.
package store

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"partitions/internal/catalog"
	"partitions/internal/chordpro"
)

// TrashDir est le sous-dossier où partent les chansons supprimées.
const TrashDir = ".corbeille"

// Erreurs renvoyées par le magasin.
var (
	ErrConflict  = errors.New("la chanson a été modifiée depuis l'ouverture de l'éditeur")
	ErrNotFound  = errors.New("chanson introuvable")
	ErrInvalidID = errors.New("identifiant de chanson invalide")
	// ErrNotMoved accompagne un enregistrement réussi dont le fichier n'a pas
	// pu être déplacé dans le dossier du nouvel artiste : il reste à
	// l'ancien endroit et le prochain rangement réessaiera.
	ErrNotMoved = errors.New("chanson enregistrée mais non déplacée")
)

// Store donne accès aux fichiers .cho d'un dossier.
type Store struct {
	dir string
	mu  sync.Mutex
	now func() time.Time
}

// New crée un magasin sur le dossier des partitions.
func New(dir string) *Store {
	return &Store{dir: dir, now: time.Now}
}

// Version renvoie l'empreinte d'un contenu (SHA-256 hexadécimal).
func Version(content []byte) string {
	sum := sha256.Sum256(content)
	return hex.EncodeToString(sum[:])
}

// validSegment refuse tout nom qui pourrait sortir du dossier ou désigner un
// fichier ou dossier caché (corbeille, temporaires).
func validSegment(seg string) bool {
	return seg != "" && !strings.HasPrefix(seg, ".") && !strings.ContainsAny(seg, "/\\\x00")
}

// split découpe un identifiant « dossier/nom » ; ok est faux s'il est
// invalide.
func split(id string) (dir, name string, ok bool) {
	dir, name, found := strings.Cut(id, "/")
	return dir, name, found && validSegment(dir) && validSegment(name)
}

func validID(id string) bool { _, _, ok := split(id); return ok }

func (s *Store) path(id string) string {
	dir, name, _ := split(id)
	return filepath.Join(s.dir, dir, name+".cho")
}

// Read renvoie le contenu du fichier de la chanson et sa version.
func (s *Store) Read(id string) (text, version string, err error) {
	if !validID(id) {
		return "", "", ErrInvalidID
	}
	data, err := os.ReadFile(s.path(id))
	if errors.Is(err, os.ErrNotExist) {
		return "", "", ErrNotFound
	}
	if err != nil {
		return "", "", err
	}
	return string(data), Version(data), nil
}

// Save remplace le contenu d'une chanson existante et renvoie son
// identifiant, nouveau si l'artiste a changé : le fichier est alors déplacé
// dans le dossier du nouvel artiste, sous le même nom (suffixé s'il y est
// pris). Sauf si force est vrai, il échoue avec ErrConflict si le fichier ne
// correspond plus à version. L'écriture est atomique : le fichier contient
// toujours l'ancienne ou la nouvelle version complète. Si seul le
// déplacement échoue, l'ancien identifiant est renvoyé avec ErrNotMoved.
func (s *Store) Save(id, text, version string, force bool) (string, error) {
	if !validID(id) {
		return "", ErrInvalidID
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	current, err := os.ReadFile(s.path(id))
	if errors.Is(err, os.ErrNotExist) {
		return "", ErrNotFound
	}
	if err != nil {
		return "", err
	}
	if !force && Version(current) != version {
		return "", ErrConflict
	}
	if err := s.replace(id, text); err != nil {
		return "", err
	}
	dir, name, _ := split(id)
	want := dirFor(text)
	if want == "" || want == dir {
		return id, nil
	}
	newID, err := s.move(s.path(id), want, name)
	if err != nil {
		return id, fmt.Errorf("%w : %v", ErrNotMoved, err)
	}
	return newID, nil
}

// dirFor renvoie le dossier d'artiste d'un texte de chanson, ou "" s'il
// n'est pas lisible.
func dirFor(text string) string {
	song, err := chordpro.ParseString(text)
	if err != nil {
		return ""
	}
	return catalog.ArtistDir(song.Artist)
}

// move déplace le fichier src dans le dossier d'artiste dir, sous le nom
// base (suffixé « -2 », « -3 »… s'il y est pris), sans jamais rien écraser,
// et renvoie le nouvel identifiant. Le dossier d'origine est retiré s'il est
// devenu vide. Appelé verrou pris.
func (s *Store) move(src, dir, base string) (string, error) {
	id, err := s.linkFree(src, dir, base)
	if err != nil {
		return "", err
	}
	if err := os.Remove(src); err != nil {
		os.Remove(s.path(id)) // retour à l'état initial
		return "", err
	}
	// Le déplacement est fait : un échec de synchronisation du dossier ne
	// doit pas le faire passer pour un échec.
	_ = s.syncFrom(filepath.Dir(src))
	return id, nil
}

// syncFrom enregistre sur le disque le départ d'un fichier du dossier dir,
// après avoir retiré ce dossier s'il est un dossier d'artiste devenu vide.
func (s *Store) syncFrom(dir string) error {
	if dir != s.dir && os.Remove(dir) == nil {
		return syncDir(s.dir)
	}
	return syncDir(dir)
}

// linkFree crée un lien vers src dans le dossier d'artiste dir, au premier
// nom libre parmi base, base-2, base-3… et renvoie l'identifiant obtenu. Le
// lien physique garantit à la fois l'atomicité et l'unicité du nom.
func (s *Store) linkFree(src, dir, base string) (string, error) {
	if err := os.MkdirAll(filepath.Join(s.dir, dir), 0o755); err != nil {
		return "", err
	}
	for n := 1; n < 1000; n++ {
		id := dir + "/" + base
		if n > 1 {
			id += "-" + strconv.Itoa(n)
		}
		err := os.Link(src, s.path(id))
		if err == nil {
			return id, syncDir(filepath.Join(s.dir, dir))
		}
		if !errors.Is(err, os.ErrExist) {
			return "", err
		}
	}
	return "", fmt.Errorf("aucun nom libre pour %q dans %q", base, dir)
}

// SetFavorite ajoute ou retire la marque {meta: favori} du fichier d'une
// chanson (l'ajout retire {meta: retrait}) et renvoie le nouveau texte. Rien
// n'est écrit si la marque est déjà dans l'état voulu.
func (s *Store) SetFavorite(id string, fav bool) (string, error) {
	return s.mark(id, func(text string) string { return chordpro.SetFavorite(text, fav) })
}

// SetRetired ajoute ou retire la marque {meta: retrait}, comme SetFavorite
// (l'ajout retire {meta: favori}).
func (s *Store) SetRetired(id string, on bool) (string, error) {
	return s.mark(id, func(text string) string { return chordpro.SetRetired(text, on) })
}

// mark applique change au texte d'une chanson et l'enregistre s'il diffère.
func (s *Store) mark(id string, change func(string) string) (string, error) {
	if !validID(id) {
		return "", ErrInvalidID
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	current, err := os.ReadFile(s.path(id))
	if errors.Is(err, os.ErrNotExist) {
		return "", ErrNotFound
	}
	if err != nil {
		return "", err
	}
	text := change(string(current))
	if text == string(current) {
		return text, nil
	}
	return text, s.replace(id, text)
}

// replace remplace atomiquement le contenu du fichier d'une chanson.
// Appelé verrou pris.
func (s *Store) replace(id, text string) error {
	tmp, err := s.writeTemp(id, text)
	if err != nil {
		return err
	}
	if err := os.Rename(tmp, s.path(id)); err != nil {
		os.Remove(tmp)
		return err
	}
	return syncDir(s.dir)
}

// Create enregistre une nouvelle chanson dans le dossier de son artiste et
// renvoie son identifiant, dont le nom est dérivé du titre (« Été indien »
// donne « joe-dassin/ete-indien », puis « joe-dassin/ete-indien-2 »…).
func (s *Store) Create(title, text string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	base := catalog.Slug(title)
	dir := dirFor(text)
	if dir == "" {
		dir = catalog.UnknownArtistSlug
	}
	tmp, err := s.writeTemp(base, text)
	if err != nil {
		return "", err
	}
	defer os.Remove(tmp)
	return s.linkFree(tmp, dir, base)
}

// Trash déplace la chanson dans la corbeille, dans le dossier de son artiste
// et sous un nom horodaté, et renvoie le chemin du fichier déplacé.
func (s *Store) Trash(id string) (string, error) {
	if !validID(id) {
		return "", ErrInvalidID
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, err := os.Stat(s.path(id)); errors.Is(err, os.ErrNotExist) {
		return "", ErrNotFound
	}
	dir, name, _ := split(id)
	trash := filepath.Join(s.dir, TrashDir, dir)
	if err := os.MkdirAll(trash, 0o755); err != nil {
		return "", err
	}
	stamp := s.now().Format("20060102-150405")
	dest := filepath.Join(trash, name+"-"+stamp+".cho")
	for n := 2; fileExists(dest); n++ {
		dest = filepath.Join(trash, fmt.Sprintf("%s-%s-%d.cho", name, stamp, n))
	}
	if err := os.Rename(s.path(id), dest); err != nil {
		return "", err
	}
	return dest, s.syncFrom(filepath.Join(s.dir, dir))
}

// writeTemp écrit text dans un fichier temporaire caché du même dossier
// (extension .tmp, ignorée au chargement) et le synchronise sur le disque.
func (s *Store) writeTemp(id, text string) (string, error) {
	f, err := os.CreateTemp(s.dir, "."+filepath.Base(id)+"-*.tmp")
	if err != nil {
		return "", err
	}
	name := f.Name()
	_, werr := f.WriteString(text)
	serr := f.Sync()
	cerr := f.Close()
	if err := errors.Join(werr, serr, cerr); err != nil {
		os.Remove(name)
		return "", err
	}
	if err := os.Chmod(name, 0o644); err != nil {
		os.Remove(name)
		return "", err
	}
	return name, nil
}

func syncDir(dir string) error {
	d, err := os.Open(dir)
	if err != nil {
		return err
	}
	defer d.Close()
	return d.Sync()
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// TidyReport décrit un rangement : fichiers déplacés (chemins relatifs au
// dossier des partitions, avant et après) et fichiers laissés en place car
// illisibles.
type TidyReport struct {
	Moved   [][2]string
	Skipped []string
}

// Tidy range dans le dossier de son artiste tout fichier .cho mal placé : à
// la racine du dossier des partitions, ou dans un sous-dossier qui ne
// correspond pas à son artiste. Le contenu et le nom sont conservés (nom
// suffixé s'il est déjà pris). Les fichiers illisibles ou sans titre restent
// en place ; ceux de la racine sont signalés dans le rapport. Les dossiers
// cachés (corbeille) ne sont pas touchés.
func (s *Store) Tidy() (TidyReport, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var r TidyReport
	entries, err := os.ReadDir(s.dir)
	if err != nil {
		return r, err
	}
	dirs := []string{""} // racine
	for _, e := range entries {
		if e.IsDir() && !strings.HasPrefix(e.Name(), ".") {
			dirs = append(dirs, e.Name())
		}
	}
	var errs []error
	for _, d := range dirs {
		files, err := os.ReadDir(filepath.Join(s.dir, d))
		if err != nil {
			continue // dossier disparu entre-temps
		}
		for _, f := range files {
			ext := filepath.Ext(f.Name())
			if !f.Type().IsRegular() || !strings.EqualFold(ext, ".cho") || strings.HasPrefix(f.Name(), ".") {
				continue
			}
			src := filepath.Join(s.dir, d, f.Name())
			rel := filepath.ToSlash(filepath.Join(d, f.Name()))
			data, err := os.ReadFile(src)
			if err != nil {
				continue
			}
			want := dirFor(string(data))
			if want == "" {
				if d == "" {
					r.Skipped = append(r.Skipped, rel)
				}
				continue // invalide : le catalogue le signale déjà s'il est rangé
			}
			if want == d {
				continue
			}
			id, err := s.move(src, want, strings.TrimSuffix(f.Name(), ext))
			if err != nil {
				errs = append(errs, fmt.Errorf("%s : %w", rel, err))
				continue
			}
			r.Moved = append(r.Moved, [2]string{rel, id + ".cho"})
		}
	}
	if len(r.Moved) > 0 {
		syncDir(s.dir)
	}
	return r, errors.Join(errs...)
}
