// Package store lit et écrit les fichiers de partitions : lecture avec
// version, enregistrement atomique avec détection des conflits, création avec
// identifiant unique, et mise à la corbeille. Toutes les opérations
// d'écriture sont sérialisées.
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

// validID refuse tout identifiant qui pourrait sortir du dossier ou désigner
// un fichier caché (corbeille, temporaires).
func validID(id string) bool {
	return id != "" && !strings.HasPrefix(id, ".") && !strings.ContainsAny(id, "/\\\x00")
}

func (s *Store) path(id string) string { return filepath.Join(s.dir, id+".cho") }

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

// Save remplace le contenu d'une chanson existante. Sauf si force est vrai,
// il échoue avec ErrConflict si le fichier ne correspond plus à version.
// L'écriture est atomique : le fichier contient toujours l'ancienne ou la
// nouvelle version complète.
func (s *Store) Save(id, text, version string, force bool) error {
	if !validID(id) {
		return ErrInvalidID
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	current, err := os.ReadFile(s.path(id))
	if errors.Is(err, os.ErrNotExist) {
		return ErrNotFound
	}
	if err != nil {
		return err
	}
	if !force && Version(current) != version {
		return ErrConflict
	}
	return s.replace(id, text)
}

// SetFavorite ajoute ou retire la marque {meta: favori} du fichier d'une
// chanson et renvoie le nouveau texte. Rien n'est écrit si la marque est
// déjà dans l'état voulu.
func (s *Store) SetFavorite(id string, fav bool) (string, error) {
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
	text := chordpro.SetFavorite(string(current), fav)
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

// Create enregistre une nouvelle chanson et renvoie son identifiant, dérivé
// du titre (« Été indien » donne « ete-indien », puis « ete-indien-2 »…).
// Un lien physique garantit à la fois l'atomicité et l'unicité du nom.
func (s *Store) Create(title, text string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	base := catalog.Slug(title)
	tmp, err := s.writeTemp(base, text)
	if err != nil {
		return "", err
	}
	defer os.Remove(tmp)
	for n := 1; n < 1000; n++ {
		id := base
		if n > 1 {
			id = base + "-" + strconv.Itoa(n)
		}
		err := os.Link(tmp, s.path(id))
		if err == nil {
			return id, syncDir(s.dir)
		}
		if !errors.Is(err, os.ErrExist) {
			return "", err
		}
	}
	return "", fmt.Errorf("aucun identifiant libre pour %q", base)
}

// Trash déplace la chanson dans la corbeille, sous un nom horodaté, et
// renvoie le chemin du fichier déplacé.
func (s *Store) Trash(id string) (string, error) {
	if !validID(id) {
		return "", ErrInvalidID
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, err := os.Stat(s.path(id)); errors.Is(err, os.ErrNotExist) {
		return "", ErrNotFound
	}
	trash := filepath.Join(s.dir, TrashDir)
	if err := os.MkdirAll(trash, 0o755); err != nil {
		return "", err
	}
	stamp := s.now().Format("20060102-150405")
	dest := filepath.Join(trash, id+"-"+stamp+".cho")
	for n := 2; fileExists(dest); n++ {
		dest = filepath.Join(trash, fmt.Sprintf("%s-%s-%d.cho", id, stamp, n))
	}
	if err := os.Rename(s.path(id), dest); err != nil {
		return "", err
	}
	return dest, syncDir(s.dir)
}

// writeTemp écrit text dans un fichier temporaire caché du même dossier
// (extension .tmp, ignorée au chargement) et le synchronise sur le disque.
func (s *Store) writeTemp(id, text string) (string, error) {
	f, err := os.CreateTemp(s.dir, "."+id+"-*.tmp")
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
