package web

import (
	"errors"
	"fmt"
	"math"
	"net/http"
	"net/url"
	"strings"
	"time"

	"partitions/internal/auth"
	"partitions/internal/catalog"
	"partitions/internal/chordpro"
	"partitions/internal/ia"
	"partitions/internal/store"
)

// Limites de taille des requêtes.
const (
	MaxSongBytes  = 256 << 10             // texte d'une chanson
	maxFormBytes  = MaxSongBytes + 16<<10 // formulaire complet (marge pour les autres champs)
	maxLoginBytes = 4 << 10
)

const sessionCookie = "session"

// newSongTemplate pré-remplit l'éditeur d'une nouvelle chanson.
const newSongTemplate = `{title: Titre de la chanson}
{artist: Artiste}

{start_of_verse: Couplet 1}
[C]Paroles du premier [G]couplet
{end_of_verse}
`

func (s *Server) editEnabled() bool { return s.hash != nil }

// routeEditing déclare les routes de connexion et de modification. Elles
// répondent toujours 404 quand l'édition est désactivée.
func (s *Server) routeEditing() {
	s.mux.HandleFunc("GET /connexion", s.editing(s.handleLoginForm))
	s.mux.HandleFunc("POST /connexion", s.editing(s.handleLogin))
	s.mux.HandleFunc("POST /deconnexion", s.editing(s.admin(s.handleLogout)))
	s.mux.HandleFunc("GET /nouvelle", s.editing(s.admin(s.handleNewForm)))
	s.mux.HandleFunc("POST /nouvelle", s.editing(s.admin(s.handleCreate)))
	s.songs.HandleFunc("GET /{artiste}/{titre}/modifier", s.editing(s.admin(s.handleEditForm)))
	s.songs.HandleFunc("POST /{artiste}/{titre}/modifier", s.editing(s.admin(s.handleSave)))
	s.songs.HandleFunc("GET /{artiste}/{titre}/supprimer", s.editing(s.admin(s.handleDeleteForm)))
	s.songs.HandleFunc("POST /{artiste}/{titre}/supprimer", s.editing(s.admin(s.handleDelete)))
	s.songs.HandleFunc("POST /{artiste}/{titre}/favori", s.editing(s.admin(s.handleFavorite)))
	s.songs.HandleFunc("POST /{artiste}/{titre}/retrait", s.editing(s.admin(s.handleRetired)))
}

func (s *Server) editing(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !s.editEnabled() {
			s.notFound(w, r)
			return
		}
		next(w, r)
	}
}

// session renvoie le jeton anti-falsification de la session de la requête.
func (s *Server) session(r *http.Request) (csrf string, ok bool) {
	if !s.editEnabled() {
		return "", false
	}
	c, err := r.Cookie(sessionCookie)
	if err != nil {
		return "", false
	}
	return s.sessions.Get(c.Value)
}

// admin exige une session. Sans elle, une page redirige vers la connexion et
// une action répond 403. Une action exige aussi le jeton anti-falsification.
func (s *Server) admin(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		csrf, ok := s.session(r)
		if r.Method == http.MethodGet || r.Method == http.MethodHead {
			if !ok {
				http.Redirect(w, r, "/connexion?suivant="+url.QueryEscape(r.URL.RequestURI()), http.StatusSeeOther)
				return
			}
			next(w, r)
			return
		}
		if !ok {
			http.Error(w, "Connexion requise.", http.StatusForbidden)
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, maxFormBytes)
		if err := r.ParseForm(); err != nil {
			var tooBig *http.MaxBytesError
			if errors.As(err, &tooBig) {
				http.Error(w, fmt.Sprintf("Texte trop volumineux (%d Kio au maximum).", MaxSongBytes>>10), http.StatusRequestEntityTooLarge)
				return
			}
			http.Error(w, "Requête invalide.", http.StatusBadRequest)
			return
		}
		if !auth.SameToken(r.PostFormValue("csrf"), csrf) {
			http.Error(w, "Jeton de formulaire invalide : rechargez la page.", http.StatusForbidden)
			return
		}
		next(w, r)
	}
}

// --- Connexion ---------------------------------------------------------------

type loginPage struct {
	Layout
	Title string
	Next  string
	Error string
}

func (s *Server) handleLoginForm(w http.ResponseWriter, r *http.Request) {
	next := auth.SafeNext(r.URL.Query().Get("suivant"))
	if _, ok := s.session(r); ok {
		http.Redirect(w, r, next, http.StatusSeeOther)
		return
	}
	s.render(w, r, http.StatusOK, "login.html", &loginPage{Title: "Connexion", Next: next})
}

func (s *Server) handleLogin(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxLoginBytes)
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Requête invalide.", http.StatusBadRequest)
		return
	}
	page := &loginPage{Title: "Connexion", Next: auth.SafeNext(r.PostFormValue("suivant"))}
	ip := auth.ClientIP(r)
	if ok, wait := s.limiter.Allowed(ip); !ok {
		minutes := int(math.Ceil(wait.Minutes()))
		page.Error = fmt.Sprintf("Trop de tentatives. Réessayez dans %d minute%s.", minutes, plural(minutes))
		s.log.Warn("connexion bloquée", "ip", ip)
		s.render(w, r, http.StatusTooManyRequests, "login.html", page)
		return
	}
	if !auth.CheckPassword(s.hash, r.PostFormValue("motdepasse")) {
		s.limiter.Fail(ip)
		s.log.Warn("échec de connexion", "ip", ip)
		page.Error = "Mot de passe incorrect"
		s.render(w, r, http.StatusUnauthorized, "login.html", page)
		return
	}
	s.limiter.Success(ip)
	token, _, expires := s.sessions.Create()
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookie,
		Value:    token,
		Path:     "/",
		Expires:  expires,
		MaxAge:   int(time.Until(expires).Seconds()),
		HttpOnly: true,
		Secure:   !plainHTTP(r),
		SameSite: http.SameSiteStrictMode,
	})
	s.log.Info("connexion de l'administrateur", "ip", ip)
	http.Redirect(w, r, page.Next, http.StatusSeeOther)
}

func plural(n int) string {
	if n > 1 {
		return "s"
	}
	return ""
}

func (s *Server) handleLogout(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie(sessionCookie); err == nil {
		s.sessions.Delete(c.Value)
	}
	http.SetCookie(w, &http.Cookie{Name: sessionCookie, Value: "", Path: "/", MaxAge: -1,
		HttpOnly: true, Secure: !plainHTTP(r), SameSite: http.SameSiteStrictMode})
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

// --- Éditeur -------------------------------------------------------------------

type editorPage struct {
	Layout
	Title    string
	Action   string // URL du formulaire
	Cancel   string // lien d'annulation
	ID       string // vide pour une nouvelle chanson
	Text     string
	Version  string
	Problems []string
	Conflict bool
	IA       *ia.Snapshot   // proposition de l'IA : remarques, sources, coût
	Unsaved  bool           // contenu pas encore enregistré (protection de sortie)
	Styles   []string       // styles déjà utilisés, proposés dans l'éditeur visuel
	Retouch  []retouchModel // modèles de la retouche par IA ; vide sans clé
}

func (s *Server) handleEditForm(w http.ResponseWriter, r *http.Request) {
	id := songID(r)
	text, version, err := s.store.Read(id)
	if err != nil {
		s.storeError(w, r, err)
		return
	}
	s.render(w, r, http.StatusOK, "editor.html", s.editorFor(id, text, version))
}

func (s *Server) editorFor(id, text, version string) *editorPage {
	p := &editorPage{Title: "Nouvelle chanson", Action: "/nouvelle", Cancel: "/", Text: text, Version: version}
	p.Styles = s.styleNames()
	p.Retouch = s.retouchModels()
	if id != "" {
		p.ID, p.Action, p.Cancel = id, "/"+id+"/modifier", "/"+id
		p.Title = "Modifier"
		if song, ok := s.cat.Song(id); ok {
			p.Title = "Modifier « " + song.Title + " »"
		}
	}
	return p
}

// styleNames renvoie les styles déjà utilisés sur le site, sans le groupe
// « Sans style ».
func (s *Server) styleNames() []string {
	var out []string
	for _, g := range s.cat.Styles() {
		if g.Slug != catalog.NoStyleSlug {
			out = append(out, g.Name)
		}
	}
	return out
}

// submittedText lit le texte envoyé, en ramenant les fins de ligne des
// navigateurs (CRLF) à celles des fichiers (LF).
func submittedText(r *http.Request) string {
	return strings.ReplaceAll(r.PostFormValue("texte"), "\r\n", "\n")
}

// check valide le texte ; en cas de problème, il réaffiche l'éditeur avec le
// texte saisi et renvoie nil.
func (s *Server) check(w http.ResponseWriter, r *http.Request, page *editorPage) *chordpro.Song {
	if len(page.Text) > MaxSongBytes {
		page.Problems = []string{fmt.Sprintf("Texte trop volumineux : %d Kio au maximum.", MaxSongBytes>>10)}
		s.render(w, r, http.StatusRequestEntityTooLarge, "editor.html", page)
		return nil
	}
	song, problems := chordpro.Check(page.Text)
	if len(problems) > 0 {
		page.Problems = problems
		s.render(w, r, http.StatusUnprocessableEntity, "editor.html", page)
		return nil
	}
	return song
}

func (s *Server) handleSave(w http.ResponseWriter, r *http.Request) {
	id := songID(r)
	page := s.editorFor(id, submittedText(r), r.PostFormValue("version"))
	song := s.check(w, r, page)
	if song == nil {
		return
	}
	newID, err := s.store.Save(id, page.Text, page.Version, r.PostFormValue("forcer") == "1")
	if errors.Is(err, store.ErrNotMoved) {
		// Enregistrée, mais restée dans l'ancien dossier : le prochain
		// rangement réessaiera.
		s.log.Warn("chanson enregistrée sans changer de dossier", "chanson", id, "erreur", err)
		err = nil
	}
	switch {
	case errors.Is(err, store.ErrConflict):
		page.Conflict = true
		s.render(w, r, http.StatusConflict, "editor.html", page)
		return
	case errors.Is(err, store.ErrNotFound), errors.Is(err, store.ErrInvalidID):
		s.storeError(w, r, err)
		return
	case err != nil:
		s.log.Error("enregistrement", "chanson", id, "erreur", err)
		page.Problems = []string{"L'enregistrement a échoué : le fichier n'a pas été modifié. Votre texte est conservé ci-dessous."}
		s.render(w, r, http.StatusInternalServerError, "editor.html", page)
		return
	}
	if newID != id {
		s.cat.Remove(id)
		s.log.Info("chanson déplacée", "avant", id, "après", newID)
	}
	song.ID = newID
	s.cat.Put(song)
	s.log.Info("chanson enregistrée", "chanson", newID)
	done(w, r, "/"+newID)
}

func (s *Server) handleNewForm(w http.ResponseWriter, r *http.Request) {
	if id := r.URL.Query().Get("ia"); id != "" {
		snap, ok := s.iaResult(r, id)
		if !ok {
			if snap.ID != "" { // génération en cours ou en échec : sa page de suivi
				http.Redirect(w, r, "/ia/"+snap.ID, http.StatusSeeOther)
				return
			}
			s.notFoundMsg(w, r, "Cette génération est introuvable ou a expiré.")
			return
		}
		p := s.editorFor("", snap.Result.ChordPro, "")
		p.Title, p.IA, p.Unsaved = "Nouvelle chanson (proposition de l'IA)", &snap, true
		s.render(w, r, http.StatusOK, "editor.html", p)
		return
	}
	s.render(w, r, http.StatusOK, "editor.html", s.editorFor("", newSongTemplate, ""))
}

func (s *Server) handleCreate(w http.ResponseWriter, r *http.Request) {
	page := s.editorFor("", submittedText(r), "")
	song := s.check(w, r, page)
	if song == nil {
		return
	}
	id, err := s.store.Create(song.Title, page.Text)
	if err != nil {
		s.log.Error("création", "titre", song.Title, "erreur", err)
		page.Problems = []string{"La création a échoué : aucun fichier n'a été écrit. Votre texte est conservé ci-dessous."}
		s.render(w, r, http.StatusInternalServerError, "editor.html", page)
		return
	}
	song.ID = id
	s.cat.Put(song)
	s.log.Info("chanson créée", "chanson", id)
	done(w, r, "/"+id)
}

// done conclut une action réussie par la page de destination : redirection
// pour un formulaire classique ; pour un envoi en arrière-plan de
// navigation.js, l'adresse en JSON, que le script ouvre en retirant le
// formulaire de l'historique (le retour ne ramène pas à un formulaire déjà
// validé). Les échecs gardent leur page HTML.
func done(w http.ResponseWriter, r *http.Request, next string) {
	if strings.Contains(r.Header.Get("Accept"), "application/json") {
		writeJSON(w, http.StatusOK, map[string]string{"suite": next})
		return
	}
	http.Redirect(w, r, next, http.StatusSeeOther)
}

// --- Suppression -----------------------------------------------------------------

type deletePage struct {
	Layout
	Title string
	Song  *chordpro.Song
}

func (s *Server) handleDeleteForm(w http.ResponseWriter, r *http.Request) {
	song, ok := s.cat.Song(songID(r))
	if !ok {
		s.notFoundMsg(w, r, "Cette chanson est introuvable.")
		return
	}
	s.render(w, r, http.StatusOK, "delete.html", &deletePage{Title: "Supprimer « " + song.Title + " »", Song: song})
}

func (s *Server) handleDelete(w http.ResponseWriter, r *http.Request) {
	id := songID(r)
	dest, err := s.store.Trash(id)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) || errors.Is(err, store.ErrInvalidID) {
			s.storeError(w, r, err)
			return
		}
		s.log.Error("suppression", "chanson", id, "erreur", err)
		http.Error(w, "La suppression a échoué : la chanson n'a pas été modifiée.", http.StatusInternalServerError)
		return
	}
	s.cat.Remove(id)
	s.log.Info("chanson mise à la corbeille", "chanson", id, "fichier", dest)
	done(w, r, "/")
}

// --- Favoris ---------------------------------------------------------------------

// handleFavorite pose ou retire la marque favori (état explicite : favori=1
// ou 0), puis revient à la page d'origine.
func (s *Server) handleFavorite(w http.ResponseWriter, r *http.Request) {
	s.handleMark(w, r, "favori", s.store.SetFavorite)
}

// handleRetired met une chanson en retrait ou l'en sort (retrait=1 ou 0) :
// l'inverse d'un favori.
func (s *Server) handleRetired(w http.ResponseWriter, r *http.Request) {
	s.handleMark(w, r, "retrait", s.store.SetRetired)
}

// handleMark pose ou retire une marque (champ name = 1 ou 0). Les deux
// marques s'excluent : la réponse donne l'état des deux.
func (s *Server) handleMark(w http.ResponseWriter, r *http.Request, name string, set func(string, bool) (string, error)) {
	id := songID(r)
	on := r.PostFormValue(name) == "1"
	text, err := set(id, on)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) || errors.Is(err, store.ErrInvalidID) {
			s.storeError(w, r, err)
			return
		}
		s.log.Error(name, "chanson", id, "erreur", err)
		what := map[string]string{"favori": "Le favori", "retrait": "La mise en retrait"}[name]
		http.Error(w, what+" n'a pas pu être enregistré : la chanson n'a pas été modifiée.", http.StatusInternalServerError)
		return
	}
	fav, retired := false, false
	if song, err := chordpro.ParseString(text); err == nil {
		song.ID = id
		s.cat.Put(song)
		fav, retired = song.Favorite, song.Retired
	}
	s.log.Info(name, "chanson", id, name, on)
	// Requête en arrière-plan (favorite.js) : l'état, sans redirection.
	if strings.Contains(r.Header.Get("Accept"), "application/json") {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		fmt.Fprintf(w, `{"favori":%t,"retrait":%t}`, fav, retired)
		return
	}
	ret := "/" + id
	if v := r.PostFormValue("retour"); v != "" {
		ret = auth.SafeNext(v)
	}
	http.Redirect(w, r, ret, http.StatusSeeOther)
}

func (s *Server) storeError(w http.ResponseWriter, r *http.Request, err error) {
	if errors.Is(err, store.ErrNotFound) || errors.Is(err, store.ErrInvalidID) {
		s.notFoundMsg(w, r, "Cette chanson est introuvable.")
		return
	}
	s.log.Error("lecture d'une chanson", "erreur", err)
	http.Error(w, "Erreur interne", http.StatusInternalServerError)
}
