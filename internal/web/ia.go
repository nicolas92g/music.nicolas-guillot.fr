package web

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"path"
	"strings"
	"time"
	"unicode/utf8"

	"partitions/internal/auth"
	"partitions/internal/ia"
)

// Limites d'une demande de création par IA.
const (
	iaMaxPieces      = 12
	iaMaxBytes       = 25 << 20 // fichiers et champs d'une demande
	iaMaxTextRunes   = 20000    // texte collé
	iaMaxInstrRunes  = 2000     // consigne
	iaUploadDeadline = 2 * time.Minute
	iaMemory         = 8 << 20 // au-delà, les fichiers passent par le disque
)

func (s *Server) iaEnabled() bool { return s.editEnabled() && s.jobs != nil }

// routeIA déclare les routes de la création par IA, sur le routeur
// principal : plus précises que celles des chansons (/{artiste}/{titre}).
func (s *Server) routeIA() {
	s.mux.HandleFunc("GET /ia", s.editing(s.admin(s.handleIAForm)))
	s.mux.HandleFunc("POST /ia", s.editing(s.handleIACreate))
	s.mux.HandleFunc("GET /ia/{id}", s.editing(s.admin(s.handleIAJob)))
	s.mux.HandleFunc("POST /ia/{id}/annuler", s.editing(s.admin(s.handleIACancel)))
	// Retouche : session et jeton vérifiés par le gestionnaire, qui lit aussi
	// les images jointes (envoi multipart, plus gros que les formulaires).
	s.mux.HandleFunc("POST /ia/retouche", s.editing(s.handleRetouch))
}

// owner identifie la session de la requête sans garder son jeton en clair.
func (s *Server) owner(r *http.Request) string {
	c, err := r.Cookie(sessionCookie)
	if err != nil {
		return ""
	}
	sum := sha256.Sum256([]byte(c.Value))
	return hex.EncodeToString(sum[:])
}

func wantsJSON(r *http.Request) bool {
	return strings.Contains(r.Header.Get("Accept"), "application/json")
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// --- Formulaire ------------------------------------------------------------------

type iaPage struct {
	Layout
	Title       string
	Enabled     bool
	Models      []ia.Model
	Model       string // modèle choisi
	Retry       int    // reprise d'une génération : photos et fichiers à rajouter
	Error       string
	Link        string
	Pasted      string
	Instruction string
	Jobs        []ia.Snapshot
	MaxPieces   int
	MaxBytes    int
	MaxMiB      int
	MaxText     int
}

func (s *Server) iaPage(r *http.Request) *iaPage {
	p := &iaPage{Title: "Créer avec l'IA", Enabled: s.iaEnabled(),
		MaxPieces: iaMaxPieces, MaxBytes: iaMaxBytes, MaxMiB: iaMaxBytes >> 20, MaxText: iaMaxTextRunes}
	if p.Enabled {
		p.Jobs = s.jobs.List(s.owner(r))
		p.Models = s.iaModels.List()
		for _, m := range p.Models {
			if m.Default {
				p.Model = m.ID
			}
		}
	}
	return p
}

// handleIAForm affiche le formulaire ; ?reprendre=… le pré-remplit avec les
// champs d'une génération de la session, pour la relancer avec des précisions.
func (s *Server) handleIAForm(w http.ResponseWriter, r *http.Request) {
	p := s.iaPage(r)
	if id := r.URL.Query().Get("reprendre"); id != "" && p.Enabled {
		if snap, ok := s.jobs.Get(s.owner(r), id); ok {
			rt := snap.Retry
			p.Link, p.Pasted, p.Instruction = rt.Link, rt.Pasted, rt.Instruction
			if rt.Model != "" && s.iaModels.Allowed(rt.Model) {
				p.Model = rt.Model
			}
			p.Retry = rt.Pieces
		}
	}
	s.render(w, r, http.StatusOK, "ia.html", p)
}

// --- Envoi d'une demande ------------------------------------------------------

// iaError répond par une erreur : JSON pour le script, sinon le formulaire
// avec le message et les champs de texte conservés.
func (s *Server) iaError(w http.ResponseWriter, r *http.Request, status int, msg string) {
	if wantsJSON(r) {
		writeJSON(w, status, map[string]string{"error": msg})
		return
	}
	p := s.iaPage(r)
	p.Error = msg
	if r.MultipartForm != nil || r.PostForm != nil {
		p.Link, p.Pasted, p.Instruction = r.PostFormValue("lien"), r.PostFormValue("texte"), r.PostFormValue("consigne")
		if m := r.PostFormValue("modele"); m != "" && s.iaModels.Allowed(m) {
			p.Model = m
		}
	}
	s.render(w, r, status, "ia.html", p)
}

func (s *Server) handleIACreate(w http.ResponseWriter, r *http.Request) {
	csrf, ok := s.session(r)
	if !ok {
		http.Error(w, "Connexion requise.", http.StatusForbidden)
		return
	}
	if !s.iaEnabled() {
		s.notFound(w, r)
		return
	}
	// Les photos d'un téléphone peuvent mettre du temps à arriver : cette
	// route seule repousse ses délais ; ceux du serveur ne changent pas.
	rc := http.NewResponseController(w)
	_ = rc.SetReadDeadline(time.Now().Add(iaUploadDeadline))
	_ = rc.SetWriteDeadline(time.Now().Add(iaUploadDeadline + 30*time.Second))

	r.Body = http.MaxBytesReader(w, r.Body, iaMaxBytes)
	err := r.ParseMultipartForm(iaMemory)
	if errors.Is(err, http.ErrNotMultipart) {
		err = r.ParseForm()
	}
	if r.MultipartForm != nil {
		defer r.MultipartForm.RemoveAll()
	}
	if err != nil {
		var tooBig *http.MaxBytesError
		if errors.As(err, &tooBig) {
			s.iaError(w, r, http.StatusRequestEntityTooLarge, fmt.Sprintf("Demande trop volumineuse : %d Mio au maximum pour l'ensemble des photos et fichiers.", iaMaxBytes>>20))
			return
		}
		s.iaError(w, r, http.StatusBadRequest, "Requête invalide.")
		return
	}
	if !auth.SameToken(r.PostFormValue("csrf"), csrf) {
		s.iaError(w, r, http.StatusForbidden, "Jeton de formulaire invalide : rechargez la page.")
		return
	}

	req := ia.Request{
		URL:         strings.TrimSpace(r.PostFormValue("lien")),
		Pasted:      strings.TrimSpace(r.PostFormValue("texte")),
		Instruction: strings.TrimSpace(r.PostFormValue("consigne")),
		Model:       strings.TrimSpace(r.PostFormValue("modele")),
		Styles:      s.styleNames(),
	}
	if req.Model == "" {
		req.Model = s.iaModels.Default()
	}
	if !s.iaModels.Allowed(req.Model) {
		s.iaError(w, r, http.StatusBadRequest, "Modèle d'IA inconnu : choisissez-en un dans la liste.")
		return
	}
	if utf8.RuneCountInString(req.Pasted) > iaMaxTextRunes {
		s.iaError(w, r, http.StatusRequestEntityTooLarge, fmt.Sprintf("Texte collé trop long : %d caractères au maximum.", iaMaxTextRunes))
		return
	}
	if utf8.RuneCountInString(req.Instruction) > iaMaxInstrRunes {
		s.iaError(w, r, http.StatusRequestEntityTooLarge, fmt.Sprintf("Consigne trop longue : %d caractères au maximum.", iaMaxInstrRunes))
		return
	}
	if req.URL != "" {
		if u, err := url.Parse(req.URL); err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
			s.iaError(w, r, http.StatusBadRequest, "Lien invalide : il doit commencer par http:// ou https://.")
			return
		}
	}
	var files []*multipart.FileHeader
	if r.MultipartForm != nil {
		for _, fh := range r.MultipartForm.File["pieces"] {
			if fh.Size > 0 || fh.Filename != "" {
				files = append(files, fh)
			}
		}
	}
	if len(files) > iaMaxPieces {
		s.iaError(w, r, http.StatusRequestEntityTooLarge, fmt.Sprintf("Trop de photos et fichiers : %d au maximum.", iaMaxPieces))
		return
	}
	for _, fh := range files {
		src, err := readPiece(fh)
		if err != nil {
			s.iaError(w, r, http.StatusBadRequest, err.Error())
			return
		}
		req.Sources = append(req.Sources, src)
	}
	if req.Empty() {
		s.iaError(w, r, http.StatusBadRequest, "Ajoutez au moins une source : photo, fichier, lien ou texte.")
		return
	}

	id, err := s.jobs.Start(s.owner(r), req, iaLabel(req))
	if err != nil {
		s.iaError(w, r, http.StatusTooManyRequests, err.Error())
		return
	}
	if wantsJSON(r) {
		writeJSON(w, http.StatusAccepted, map[string]string{"id": id, "url": "/ia/" + id})
		return
	}
	http.Redirect(w, r, "/ia/"+id, http.StatusSeeOther)
}

// readPiece lit une pièce jointe et vérifie son format d'après son contenu.
func readPiece(fh *multipart.FileHeader) (ia.Source, error) {
	name := path.Base(strings.ReplaceAll(fh.Filename, "\\", "/"))
	if name == "." || name == "/" {
		name = "sans nom"
	}
	f, err := fh.Open()
	if err != nil {
		return ia.Source{}, fmt.Errorf("« %s » est illisible.", name)
	}
	defer f.Close()
	data, err := io.ReadAll(f)
	if err != nil || len(data) == 0 {
		return ia.Source{}, fmt.Errorf("« %s » est vide ou illisible.", name)
	}
	mime := pieceMIME(name, data)
	if mime == "" {
		return ia.Source{}, fmt.Errorf("« %s » : format non pris en charge (photos JPEG, PNG ou WebP, PDF, texte ou ChordPro).", name)
	}
	return ia.Source{Name: name, MIME: mime, Data: data}, nil
}

// pieceMIME renvoie le type d'une pièce d'après son contenu, vide si refusée.
func pieceMIME(name string, data []byte) string {
	ct := http.DetectContentType(data)
	switch {
	case ct == "image/jpeg", ct == "image/png", ct == "image/gif", ct == "image/webp", ct == "application/pdf":
		return ct
	case strings.HasPrefix(ct, "text/plain"):
		return "text/plain"
	}
	switch strings.ToLower(path.Ext(name)) {
	case ".txt", ".cho", ".chopro", ".chordpro", ".crd", ".pro":
		if utf8.Valid(data) {
			return "text/plain"
		}
	}
	return ""
}

// iaLabel résume une demande pour la liste des générations récentes.
func iaLabel(req ia.Request) string {
	var parts []string
	if n := len(req.Sources); n > 0 {
		if n == 1 {
			parts = append(parts, req.Sources[0].Name)
		} else {
			parts = append(parts, fmt.Sprintf("%d photos ou fichiers", n))
		}
	}
	if req.URL != "" {
		if u, err := url.Parse(req.URL); err == nil {
			parts = append(parts, strings.TrimPrefix(u.Host, "www.")+u.Path)
		}
	}
	if req.Pasted != "" {
		parts = append(parts, "texte collé")
	}
	label := strings.Join(parts, " + ")
	if utf8.RuneCountInString(label) > 80 {
		label = string([]rune(label)[:79]) + "…"
	}
	return label
}

// --- Suivi ---------------------------------------------------------------------

type iaJobPage struct {
	Layout
	Title string
	Job   ia.Snapshot
}

func (s *Server) job(w http.ResponseWriter, r *http.Request) (ia.Snapshot, bool) {
	if !s.iaEnabled() {
		s.notFound(w, r)
		return ia.Snapshot{}, false
	}
	snap, ok := s.jobs.Get(s.owner(r), r.PathValue("id"))
	if !ok {
		if wantsJSON(r) {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "Génération introuvable ou expirée."})
		} else {
			s.notFoundMsg(w, r, "Cette génération est introuvable ou a expiré.")
		}
		return ia.Snapshot{}, false
	}
	return snap, true
}

func (s *Server) handleIAJob(w http.ResponseWriter, r *http.Request) {
	snap, ok := s.job(w, r)
	if !ok {
		return
	}
	if wantsJSON(r) {
		writeJSON(w, http.StatusOK, snap)
		return
	}
	s.render(w, r, http.StatusOK, "ia_job.html", &iaJobPage{Title: "Création par l'IA", Job: snap})
}

func (s *Server) handleIACancel(w http.ResponseWriter, r *http.Request) {
	if _, ok := s.job(w, r); !ok {
		return
	}
	s.jobs.Cancel(s.owner(r), r.PathValue("id"))
	if wantsJSON(r) {
		snap, _ := s.jobs.Get(s.owner(r), r.PathValue("id"))
		writeJSON(w, http.StatusOK, snap)
		return
	}
	http.Redirect(w, r, "/ia/"+r.PathValue("id"), http.StatusSeeOther)
}

// iaResult renvoie la partition d'une génération terminée de la session,
// pour pré-remplir l'éditeur (GET /nouvelle?ia=…).
func (s *Server) iaResult(r *http.Request, id string) (ia.Snapshot, bool) {
	if !s.iaEnabled() {
		return ia.Snapshot{}, false
	}
	snap, ok := s.jobs.Get(s.owner(r), id)
	if !ok || snap.Result == nil || (snap.State != ia.StateDone && snap.State != ia.StateInvalid) {
		return snap, false
	}
	return snap, true
}

// price écrit un prix en dollars par million de jetons, à la française.
func price(d float64) string {
	switch {
	case d < 0:
		return "?"
	case d == 0:
		return "0 $"
	}
	t := fmt.Sprintf("%.3f", d)
	if strings.HasSuffix(t, "0") {
		t = t[:len(t)-1]
	}
	return strings.Replace(t, ".", ",", 1) + " $"
}

// tokens écrit un nombre avec une espace fine entre les milliers.
func tokens(n int) string {
	s := fmt.Sprint(n)
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + " " + s[i:]
	}
	return s
}
