// Package web sert les pages du site : navigation, page chanson et
// ressources statiques, toutes embarquées dans le binaire.
package web

import (
	"bytes"
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"errors"
	"fmt"
	"html/template"
	"io/fs"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"time"

	"partitions/internal/auth"
	"partitions/internal/catalog"
	"partitions/internal/chordpro"
	"partitions/internal/ia"
	"partitions/internal/seance"
	"partitions/internal/store"
)

//go:embed templates/*.html
var templateFS embed.FS

//go:embed static/*.css static/*.js static/*.svg static/editor/*.js
var staticFS embed.FS

// Options configure l'édition en ligne. Sans haché de mot de passe,
// l'édition est désactivée et le site est en lecture seule.
type Options struct {
	PasswordHash []byte       // haché bcrypt du mot de passe administrateur
	Store        *store.Store // accès en écriture aux fichiers des partitions
	IA           ia.Config    // création de partitions par IA (désactivée sans clé)
}

// Server répond aux requêtes HTTP à partir du catalogue.
type Server struct {
	cat      *catalog.Catalog
	log      *slog.Logger
	pages    map[string]*template.Template
	mux      *http.ServeMux
	songs    *http.ServeMux // pages de chanson, /artiste/titre…
	hash     []byte
	store    *store.Store
	sessions *auth.Sessions
	limiter  *auth.Limiter
	jobs     *ia.Jobs   // générations par IA ; nil sans clé ou sans édition
	iaModels *ia.Models // modèles proposés, avec leurs prix
	// Retouche par IA dans l'éditeur ; nil sans clé ou sans édition.
	retoucher    *ia.Client
	retouchSlots chan struct{} // retouches en cours
	// Séance de défilement partagé ; nil sans édition.
	seance        *seance.Hub
	seanceLimiter *auth.Limiter // codes d'invitation faux, par adresse IP
	seancePing    time.Duration
}

// New prépare les templates et les routes du site.
func New(cat *catalog.Catalog, log *slog.Logger, opts Options) (*Server, error) {
	if log == nil {
		log = slog.Default()
	}
	if opts.PasswordHash != nil && opts.Store == nil {
		return nil, errors.New("web: l'édition exige un Store")
	}
	version, err := staticVersion()
	if err != nil {
		return nil, err
	}
	funcs := template.FuncMap{
		// asset renvoie l'URL versionnée d'une ressource statique : elle change
		// à chaque modification, le navigateur ne garde donc jamais une
		// ancienne version en cache.
		"asset": func(name string) string { return "/static/" + name + "?v=" + version },
		// cost écrit un coût en dollars, à la française (« 0,0042 $ »).
		"cost": func(d float64) string { return strings.Replace(fmt.Sprintf("%.4f $", d), ".", ",", 1) },
		// price écrit un prix par million de jetons (« 0,05 $ »).
		"price": price,
		// tokens écrit un nombre de jetons avec des espaces (« 12 345 »).
		"tokens": tokens,
	}
	s := &Server{cat: cat, log: log, pages: map[string]*template.Template{}, mux: http.NewServeMux(), songs: http.NewServeMux(),
		hash: opts.PasswordHash, store: opts.Store, sessions: auth.NewSessions(), limiter: auth.NewLimiter()}
	for _, name := range []string{"songs.html", "song.html", "groups.html", "group.html", "notfound.html",
		"login.html", "editor.html", "delete.html", "ia.html", "ia_job.html", "seance.html", "rejoindre.html"} {
		t, err := template.New(name).Funcs(funcs).ParseFS(templateFS, "templates/base.html", "templates/"+name)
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
	s.mux.Handle("GET /static/", staticCache(version, files))

	s.mux.HandleFunc("GET /{$}", s.handleSongs)
	s.mux.HandleFunc("GET /hasard", s.handleRandom)
	s.mux.HandleFunc("GET /chanson/{id}", s.handleOldSongURL)
	s.mux.HandleFunc("GET /artistes", s.handleGroups("Artistes", "artiste", cat.Artists))
	s.mux.HandleFunc("GET /artiste/{slug}", s.handleGroup("artiste", cat.Artist))
	s.mux.HandleFunc("GET /styles", s.handleGroups("Styles", "style", cat.Styles))
	s.mux.HandleFunc("GET /style/{slug}", s.handleGroup("style", cat.Style))
	// Les chansons (/artiste/titre…) ont leur propre routeur : dans le
	// routeur principal, ces motifs entreraient en conflit avec /static/.
	// Les routes fixes ci-dessus sont donc prioritaires, d'où les noms de
	// dossier d'artiste réservés (catalog.ArtistDir).
	s.songs.HandleFunc("GET /{artiste}/{titre}", s.handleSong)
	if opts.PasswordHash != nil && opts.IA.Enabled() {
		s.jobs, s.iaModels = ia.NewJobs(ia.NewAgent(opts.IA), log), ia.NewModels(opts.IA, log)
		s.retoucher, s.retouchSlots = ia.NewClient(opts.IA), make(chan struct{}, retouchParallels)
	}
	if opts.PasswordHash != nil {
		s.seance, s.seanceLimiter, s.seancePing = seance.NewHub(seance.Options{}), auth.NewLimiter(), seancePing
	}
	s.routeEditing()
	s.routeIA()
	s.routeSeance()
	s.songs.HandleFunc("/", s.notFound)
	s.mux.Handle("/", s.songs)
	return s, nil
}

// ServeHTTP ajoute des en-têtes de sécurité à toutes les réponses.
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	h := w.Header()
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Referrer-Policy", "same-origin")
	// blob: : vignettes des photos préparées dans la page (création par IA).
	h.Set("Content-Security-Policy", "default-src 'self'; img-src 'self' blob:; frame-ancestors 'none'; form-action 'self'")
	s.mux.ServeHTTP(w, r)
}

// staticVersion calcule l'empreinte de l'ensemble des ressources statiques.
func staticVersion() (string, error) {
	h := sha256.New()
	err := fs.WalkDir(staticFS, "static", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		data, err := staticFS.ReadFile(path)
		if err != nil {
			return err
		}
		h.Write([]byte(path))
		h.Write(data)
		return nil
	})
	if err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil))[:12], nil
}

// staticCache règle la mise en cache des ressources statiques. Une URL
// versionnée (?v=…, produite par asset) est gardée un an : son contenu ne
// change jamais. Les autres (modules JavaScript importés par song.js) sont
// revalidées à chaque fois, à l'aide de l'ETag (réponse 304 si inchangées).
func staticCache(version string, next http.Handler) http.Handler {
	etag := `"` + version + `"`
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		if r.URL.Query().Get("v") == version {
			h.Set("Cache-Control", "public, max-age=31536000, immutable")
		} else {
			h.Set("Cache-Control", "no-cache")
		}
		h.Set("ETag", etag)
		next.ServeHTTP(w, r)
	})
}

// Layout porte les informations communes à toutes les pages : état de la
// connexion et jeton anti-falsification pour les formulaires.
type Layout struct {
	Admin       bool   // administrateur connecté
	CSRF        string // jeton anti-falsification de la session
	EditEnabled bool   // un mot de passe est configuré
	IA          bool   // création par IA disponible (administrateur, clé configurée)
	Path        string // page courante, pour revenir après connexion
	// Seance : participant d'une séance de défilement partagé (pages de
	// lecture seulement, voir seancePages) ; nil sinon.
	Seance *seanceMember
}

func (l *Layout) layout() *Layout { return l }

// listView est une liste de chansons avec le contexte de la page, pour
// afficher les étoiles.
type listView struct {
	L     *Layout
	Songs []*chordpro.Song
}

// List prépare une liste de chansons pour le gabarit « songlist ».
func (l *Layout) List(songs []*chordpro.Song) listView { return listView{L: l, Songs: songs} }

// Main renvoie les chansons de la liste qui ne sont pas en retrait.
func (v listView) Main() []*chordpro.Song { return keep(v.Songs, false) }

// Retired renvoie les chansons en retrait, affichées repliées en fin de liste.
func (v listView) Retired() []*chordpro.Song { return keep(v.Songs, true) }

func keep(songs []*chordpro.Song, retired bool) []*chordpro.Song {
	var out []*chordpro.Song
	for _, s := range songs {
		if s.Retired == retired {
			out = append(out, s)
		}
	}
	return out
}

// starView porte ce qu'il faut pour afficher l'étoile d'une chanson.
type starView struct {
	Song   *chordpro.Song
	Admin  bool
	CSRF   string
	Return string // page où revenir après un clic
}

// Star prépare l'étoile d'une chanson. Dans une liste, le retour vise la
// chanson (ancre) pour ne pas perdre sa place.
func (l *Layout) Star(s *chordpro.Song, inList bool) starView {
	ret := l.Path
	if inList {
		ret += "#c-" + s.ID
	}
	return starView{Song: s, Admin: l.Admin, CSRF: l.CSRF, Return: ret}
}

// LoginURL renvoie le lien de connexion qui ramène à la page courante.
func (l *Layout) LoginURL() string { return "/connexion?suivant=" + url.QueryEscape(l.Path) }

type layouter interface{ layout() *Layout }

// render exécute un template dans un tampon, pour ne jamais envoyer une page
// à moitié rendue en cas d'erreur.
func (s *Server) render(w http.ResponseWriter, r *http.Request, status int, page string, data layouter) {
	l := data.layout()
	l.EditEnabled = s.editEnabled()
	l.Path = r.URL.RequestURI()
	if csrf, ok := s.session(r); ok {
		l.Admin, l.CSRF = true, csrf
		l.IA = s.iaEnabled()
		// Une page d'administrateur contient le jeton : jamais en cache.
		w.Header().Set("Cache-Control", "no-store")
	}
	// Pages de lecture d'un participant de séance : pastille de séance.
	if seancePages[page] {
		if l.Seance = s.seanceMember(r); l.Seance != nil {
			w.Header().Set("Cache-Control", "no-store") // propre à ce participant
		}
	}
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

// songID renvoie l'identifiant « artiste/titre » d'une adresse de chanson.
func songID(r *http.Request) string { return r.PathValue("artiste") + "/" + r.PathValue("titre") }

func (s *Server) handleSong(w http.ResponseWriter, r *http.Request) {
	song, ok := s.cat.Song(songID(r))
	if !ok {
		s.notFoundMsg(w, r, "Cette chanson est introuvable.")
		return
	}
	view := newSongView(song)
	s.render(w, r, http.StatusOK, "song.html", &view)
}

// handleOldSongURL redirige une ancienne adresse /chanson/<titre> vers
// /<artiste>/<titre>, si une seule chanson porte ce nom de fichier.
func (s *Server) handleOldSongURL(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("id")
	var found string
	for _, song := range s.cat.Songs() {
		if _, base, _ := strings.Cut(song.ID, "/"); base == name {
			if found != "" {
				found = ""
				break // ambigu
			}
			found = song.ID
		}
	}
	if found == "" {
		s.notFoundMsg(w, r, "Cette chanson est introuvable.")
		return
	}
	http.Redirect(w, r, "/"+found, http.StatusMovedPermanently)
}

type groupsPage struct {
	Layout
	Title  string
	Prefix string // « artiste » ou « style », pour construire les liens
	Groups []catalog.Group
}

func (s *Server) handleGroups(title, prefix string, list func() []catalog.Group) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		s.render(w, r, http.StatusOK, "groups.html", &groupsPage{Title: title, Prefix: prefix, Groups: list()})
	}
}

type groupPage struct {
	Layout
	Title string
	Kind  string // « Artiste » ou « Style »
	Group catalog.Group
}

func (s *Server) handleGroup(prefix string, get func(string) (catalog.Group, bool)) http.HandlerFunc {
	kind := map[string]string{"artiste": "Artiste", "style": "Style"}[prefix]
	return func(w http.ResponseWriter, r *http.Request) {
		g, ok := get(r.PathValue("slug"))
		if !ok {
			s.notFoundMsg(w, r, "Ce regroupement est introuvable.")
			return
		}
		s.render(w, r, http.StatusOK, "group.html", &groupPage{Title: g.Name, Kind: kind, Group: g})
	}
}

type notFoundPage struct {
	Layout
	Title   string
	Message string
}

func (s *Server) notFound(w http.ResponseWriter, r *http.Request) {
	s.notFoundMsg(w, r, "Cette page n'existe pas.")
}

func (s *Server) notFoundMsg(w http.ResponseWriter, r *http.Request, msg string) {
	s.render(w, r, http.StatusNotFound, "notfound.html", &notFoundPage{Title: "Introuvable", Message: msg})
}
