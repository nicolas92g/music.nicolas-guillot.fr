// Package web sert les pages du site : navigation, page chanson et
// ressources statiques, toutes embarquées dans le binaire.
package web

import (
	"bytes"
	"embed"
	"html/template"
	"io/fs"
	"log/slog"
	"net/http"
	"strconv"

	"partitions/internal/catalog"
	"partitions/internal/chordpro"
)

//go:embed templates/*.html
var templateFS embed.FS

//go:embed static/*.css static/*.js
var staticFS embed.FS

// Server répond aux requêtes HTTP à partir du catalogue.
type Server struct {
	cat   *catalog.Catalog
	log   *slog.Logger
	pages map[string]*template.Template
	mux   *http.ServeMux
}

// New prépare les templates et les routes du site.
func New(cat *catalog.Catalog, log *slog.Logger) (*Server, error) {
	if log == nil {
		log = slog.Default()
	}
	s := &Server{cat: cat, log: log, pages: map[string]*template.Template{}, mux: http.NewServeMux()}
	for _, name := range []string{"songs.html", "song.html", "groups.html", "group.html", "notfound.html"} {
		t, err := template.ParseFS(templateFS, "templates/base.html", "templates/"+name)
		if err != nil {
			return nil, err
		}
		s.pages[name] = t
	}

	static, err := fs.Sub(staticFS, "static")
	if err != nil {
		return nil, err
	}
	files := http.StripPrefix("/static/", http.FileServer(http.FS(static)))
	s.mux.Handle("GET /static/", cacheFor(600, files))

	s.mux.HandleFunc("GET /{$}", s.handleSongs)
	s.mux.HandleFunc("GET /chanson/{id}", s.handleSong)
	s.mux.HandleFunc("GET /artistes", s.handleGroups("Artistes", "artiste", cat.Artists))
	s.mux.HandleFunc("GET /artiste/{slug}", s.handleGroup("artiste", cat.Artist))
	s.mux.HandleFunc("GET /styles", s.handleGroups("Styles", "style", cat.Styles))
	s.mux.HandleFunc("GET /style/{slug}", s.handleGroup("style", cat.Style))
	s.mux.HandleFunc("GET /", s.notFound)
	return s, nil
}

// ServeHTTP ajoute des en-têtes de sécurité à toutes les réponses.
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	h := w.Header()
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Referrer-Policy", "same-origin")
	h.Set("Content-Security-Policy", "default-src 'self'; frame-ancestors 'none'")
	s.mux.ServeHTTP(w, r)
}

func cacheFor(seconds int, next http.Handler) http.Handler {
	value := "public, max-age=" + strconv.Itoa(seconds)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", value)
		next.ServeHTTP(w, r)
	})
}

// render exécute un template dans un tampon, pour ne jamais envoyer une page
// à moitié rendue en cas d'erreur.
func (s *Server) render(w http.ResponseWriter, status int, page string, data any) {
	var buf bytes.Buffer
	if err := s.pages[page].ExecuteTemplate(&buf, "base", data); err != nil {
		s.log.Error("rendu de page", "page", page, "erreur", err)
		http.Error(w, "Erreur interne", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	_, _ = buf.WriteTo(w)
}

type songsPage struct {
	Title string
	Songs []*chordpro.Song
}

func (s *Server) handleSongs(w http.ResponseWriter, r *http.Request) {
	s.render(w, http.StatusOK, "songs.html", songsPage{Title: "Chansons", Songs: s.cat.Songs()})
}

func (s *Server) handleSong(w http.ResponseWriter, r *http.Request) {
	song, ok := s.cat.Song(r.PathValue("id"))
	if !ok {
		s.notFoundMsg(w, "Cette chanson est introuvable.")
		return
	}
	s.render(w, http.StatusOK, "song.html", newSongView(song))
}

type groupsPage struct {
	Title  string
	Prefix string // « artiste » ou « style », pour construire les liens
	Groups []catalog.Group
}

func (s *Server) handleGroups(title, prefix string, list func() []catalog.Group) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		s.render(w, http.StatusOK, "groups.html", groupsPage{Title: title, Prefix: prefix, Groups: list()})
	}
}

type groupPage struct {
	Title string
	Kind  string // « Artiste » ou « Style »
	Group catalog.Group
}

func (s *Server) handleGroup(prefix string, get func(string) (catalog.Group, bool)) http.HandlerFunc {
	kind := map[string]string{"artiste": "Artiste", "style": "Style"}[prefix]
	return func(w http.ResponseWriter, r *http.Request) {
		g, ok := get(r.PathValue("slug"))
		if !ok {
			s.notFoundMsg(w, "Ce regroupement est introuvable.")
			return
		}
		s.render(w, http.StatusOK, "group.html", groupPage{Title: g.Name, Kind: kind, Group: g})
	}
}

type notFoundPage struct {
	Title   string
	Message string
}

func (s *Server) notFound(w http.ResponseWriter, r *http.Request) {
	s.notFoundMsg(w, "Cette page n'existe pas.")
}

func (s *Server) notFoundMsg(w http.ResponseWriter, msg string) {
	s.render(w, http.StatusNotFound, "notfound.html", notFoundPage{Title: "Introuvable", Message: msg})
}
