package web

// Séance de défilement partagé : pages, flux d'événements (SSE) et envois.
//
// L'administrateur ouvre la séance sur /seance et partage un lien
// …/seance/rejoindre#<code>. Le code, après « # », n'est jamais envoyé dans
// une adresse : la page « Rejoindre » le lit et le poste en JSON, puis le
// serveur pose un cookie de participant (HttpOnly, SameSite=Strict). Les
// téléphones reçoivent les positions par GET /seance/flux et les pilotes les
// envoient par POST /seance/position.

import (
	"encoding/json"
	"errors"
	"fmt"
	"html/template"
	"math"
	"mime"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"rsc.io/qr"

	"partitions/internal/auth"
	"partitions/internal/seance"
)

const (
	seanceCookie   = "seance"
	maxSeanceBytes = 512              // corps JSON d'un envoi de séance
	seancePing     = 20 * time.Second // commentaire SSE qui garde la connexion ouverte
)

// routeSeance déclare les routes de la séance. Elles répondent toujours 404
// quand l'édition est désactivée (pas d'administrateur, donc pas de séance).
func (s *Server) routeSeance() {
	s.mux.HandleFunc("GET /seance", s.editing(s.admin(s.handleSeancePage)))
	s.mux.HandleFunc("POST /seance", s.editing(s.admin(s.handleSeanceOpen)))
	s.mux.HandleFunc("POST /seance/terminer", s.editing(s.admin(s.handleSeanceEnd)))
	s.mux.HandleFunc("GET /seance/rejoindre", s.editing(s.handleJoinPage))
	s.mux.HandleFunc("POST /seance/rejoindre", s.editing(s.handleJoin))
	s.mux.HandleFunc("GET /seance/flux", s.editing(s.handleSeanceStream))
	s.mux.HandleFunc("POST /seance/position", s.editing(s.handleSeancePosition))
	s.mux.HandleFunc("POST /seance/role", s.editing(s.handleSeanceRole))
	s.mux.HandleFunc("POST /seance/quitter", s.editing(s.handleSeanceLeave))
}

// Shutdown termine la séance et ses flux : à appeler à l'arrêt du serveur
// (http.Server.RegisterOnShutdown), sinon Shutdown attendrait les flux.
func (s *Server) Shutdown() {
	if s.seance != nil {
		s.seance.Shutdown()
	}
}

// seancePages : pages où un participant voit la pastille de séance (pas les
// pages d'édition, dont la barre d'outils occupe le bas de l'écran).
var seancePages = map[string]bool{"songs.html": true, "song.html": true, "groups.html": true, "group.html": true, "notfound.html": true}

// --- Cookie de participant -----------------------------------------------------

func setSeanceCookie(w http.ResponseWriter, r *http.Request, token string, expires time.Time) {
	http.SetCookie(w, &http.Cookie{Name: seanceCookie, Value: token, Path: "/", Expires: expires,
		MaxAge: int(time.Until(expires).Seconds()), HttpOnly: true, Secure: !plainHTTP(r), SameSite: http.SameSiteStrictMode})
}

func clearSeanceCookie(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, &http.Cookie{Name: seanceCookie, Value: "", Path: "/", MaxAge: -1,
		HttpOnly: true, Secure: !plainHTTP(r), SameSite: http.SameSiteStrictMode})
}

func seanceToken(r *http.Request) string {
	if c, err := r.Cookie(seanceCookie); err == nil {
		return c.Value
	}
	return ""
}

// seanceMember décrit le participant de la requête, pour les pages de chanson.
type seanceMember struct {
	Role  seance.Role
	Admin bool
}

func (s *Server) seanceMember(r *http.Request) *seanceMember {
	if s.seance == nil {
		return nil
	}
	m, ok := s.seance.Member(seanceToken(r))
	if !ok {
		return nil
	}
	return &seanceMember{Role: m.Role, Admin: m.Admin}
}

// --- Page de l'administrateur ----------------------------------------------------

type seancePage struct {
	Layout
	Title  string
	Status seance.Status
	Link   string        // lien d'invitation (avec le code après #)
	QR     template.HTML // QR code du lien, en SVG
	Here   *seanceMember // participation de cet appareil
}

func (s *Server) handleSeancePage(w http.ResponseWriter, r *http.Request) {
	p := &seancePage{Title: "Séance de défilement partagé", Status: s.seance.Status(), Here: s.seanceMember(r)}
	if p.Status.Open {
		p.Link = siteURL(r) + "/seance/rejoindre#" + p.Status.Code
		svg, err := qrSVG(p.Link)
		if err != nil {
			s.log.Error("QR code de la séance", "erreur", err)
		}
		p.QR = svg
	}
	s.render(w, r, http.StatusOK, "seance.html", p)
}

func (s *Server) handleSeanceOpen(w http.ResponseWriter, r *http.Request) {
	role := seance.Role(r.PostFormValue("role"))
	if !role.Valid() {
		http.Error(w, "Rôle inconnu.", http.StatusBadRequest)
		return
	}
	_, token, err := s.seance.Open(role)
	if err != nil {
		http.Error(w, "Séance impossible : le serveur s'arrête.", http.StatusServiceUnavailable)
		return
	}
	setSeanceCookie(w, r, token, s.seance.Status().Expires)
	s.log.Info("séance ouverte", "role", string(role))
	http.Redirect(w, r, "/seance", http.StatusSeeOther)
}

func (s *Server) handleSeanceEnd(w http.ResponseWriter, r *http.Request) {
	s.seance.End()
	clearSeanceCookie(w, r)
	s.log.Info("séance terminée")
	http.Redirect(w, r, "/seance", http.StatusSeeOther)
}

// siteURL renvoie l'adresse du site (schéma et hôte) telle que le navigateur
// la voit. Derrière le reverse proxy local, X-Forwarded-Proto donne le schéma.
func siteURL(r *http.Request) string {
	scheme := "http"
	if r.TLS != nil || forwardedProto(r) == "https" {
		scheme = "https"
	}
	return scheme + "://" + r.Host
}

// forwardedProto renvoie le schéma transmis par le reverse proxy local (vide
// si la requête ne vient pas de lui).
func forwardedProto(r *http.Request) string {
	if host, _, err := net.SplitHostPort(r.RemoteAddr); err == nil {
		if ip := net.ParseIP(host); ip != nil && ip.IsLoopback() {
			return r.Header.Get("X-Forwarded-Proto")
		}
	}
	return ""
}

// plainHTTP : le navigateur est venu en HTTP simple par le reverse proxy
// local, par exemple sur le réseau local à l'adresse IP du Pi. Les cookies
// n'y sont alors pas marqués Secure, sans quoi le navigateur les refuserait.
// Dans tous les autres cas ils le restent.
func plainHTTP(r *http.Request) bool {
	return r.TLS == nil && forwardedProto(r) == "http"
}

// qrSVG dessine le QR code d'un texte en SVG : un tracé par module noir,
// avec la marge blanche de 4 modules exigée par la norme.
func qrSVG(text string) (template.HTML, error) {
	c, err := qr.Encode(text, qr.M)
	if err != nil {
		return "", err
	}
	const quiet = 4
	n := c.Size + 2*quiet
	var path strings.Builder
	for y := 0; y < c.Size; y++ {
		for x := 0; x < c.Size; x++ {
			if c.Black(x, y) {
				fmt.Fprintf(&path, "M%d %dh1v1h-1z", x+quiet, y+quiet)
			}
		}
	}
	// Uniquement des nombres : aucun texte n'entre dans le SVG.
	return template.HTML(fmt.Sprintf(`<svg class="qr" xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %d %d" role="img" aria-label="QR code de la séance" shape-rendering="crispEdges"><rect width="%d" height="%d" fill="#fff"/><path fill="#000" d="%s"/></svg>`,
		n, n, n, n, path.String())), nil
}

// --- Rejoindre -----------------------------------------------------------------

type joinPage struct {
	Layout
	Title       string
	Open        bool
	DefaultRole seance.Role // l'inverse de celui de l'administrateur
}

func (s *Server) handleJoinPage(w http.ResponseWriter, r *http.Request) {
	st := s.seance.Status()
	p := &joinPage{Title: "Rejoindre la séance", Open: st.Open, DefaultRole: st.AdminRole.Opposite()}
	// La page ne contient aucun secret, mais ne doit pas rester en cache :
	// l'état de la séance change.
	w.Header().Set("Cache-Control", "no-store")
	s.render(w, r, http.StatusOK, "rejoindre.html", p)
}

func (s *Server) handleJoin(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Code string      `json:"code"`
		Role seance.Role `json:"role"`
	}
	if !readSeanceJSON(w, r, &req) {
		return
	}
	ip := auth.ClientIP(r)
	if ok, wait := s.seanceLimiter.Allowed(ip); !ok {
		jsonError(w, http.StatusTooManyRequests, fmt.Sprintf("Trop d'essais : réessayez dans %d minutes.", int(math.Ceil(wait.Minutes()))))
		return
	}
	token, err := s.seance.Join(req.Code, req.Role)
	switch {
	case errors.Is(err, seance.ErrInvalidCode):
		s.seanceLimiter.Fail(ip)
		jsonError(w, http.StatusForbidden, "Lien de séance invalide ou périmé : demandez un nouveau QR code.")
		return
	case errors.Is(err, seance.ErrNoSession):
		jsonError(w, http.StatusNotFound, "Cette séance n'existe plus : elle a été terminée ou a expiré.")
		return
	case errors.Is(err, seance.ErrFull):
		jsonError(w, http.StatusConflict, "Séance complète : 10 participants au plus.")
		return
	case err != nil:
		jsonError(w, http.StatusServiceUnavailable, "Séance indisponible.")
		return
	}
	s.seanceLimiter.Success(ip)
	setSeanceCookie(w, r, token, s.seance.Status().Expires)
	next := "/"
	if id := s.seance.Song(); id != "" {
		if _, ok := s.cat.Song(id); ok {
			next = "/" + id
		}
	}
	writeJSON(w, http.StatusOK, map[string]string{"suite": next})
}

// --- Envois des participants -------------------------------------------------------

// readSeanceJSON lit le corps JSON d'un envoi de séance. Il refuse les
// requêtes d'un autre site : type autre que JSON (un autre site ne peut pas
// l'envoyer sans autorisation CORS), origine étrangère, corps trop grand.
func readSeanceJSON(w http.ResponseWriter, r *http.Request, v any) bool {
	if mt, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type")); mt != "application/json" {
		jsonError(w, http.StatusUnsupportedMediaType, "Requête invalide.")
		return false
	}
	if o := r.Header.Get("Origin"); o != "" {
		if u, err := url.Parse(o); err != nil || u.Host != r.Host {
			jsonError(w, http.StatusForbidden, "Requête refusée.")
			return false
		}
	}
	if site := r.Header.Get("Sec-Fetch-Site"); site != "" && site != "same-origin" {
		jsonError(w, http.StatusForbidden, "Requête refusée.")
		return false
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxSeanceBytes)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		jsonError(w, http.StatusBadRequest, "Requête invalide.")
		return false
	}
	return true
}

func jsonError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"erreur": msg})
}

func (s *Server) handleSeancePosition(w http.ResponseWriter, r *http.Request) {
	var p seance.Position
	if !readSeanceJSON(w, r, &p) {
		return
	}
	if _, ok := s.cat.Song(p.Song); !ok || p.Line < 0 || p.Line >= s.anchors(p.Song) ||
		math.IsNaN(p.Part) || p.Part < 0 || p.Part > 1 {
		jsonError(w, http.StatusBadRequest, "Position invalide.")
		return
	}
	switch err := s.seance.Publish(seanceToken(r), p); {
	case errors.Is(err, seance.ErrNotMember):
		jsonError(w, http.StatusUnauthorized, "Vous ne participez à aucune séance.")
	case errors.Is(err, seance.ErrFollower):
		jsonError(w, http.StatusForbidden, "Un suiveur ne transmet pas de position.")
	case errors.Is(err, seance.ErrRate):
		jsonError(w, http.StatusTooManyRequests, "Trop de positions.")
	case err != nil:
		jsonError(w, http.StatusServiceUnavailable, "Séance indisponible.")
	default:
		w.WriteHeader(http.StatusNoContent)
	}
}

func (s *Server) handleSeanceRole(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Role seance.Role `json:"role"`
	}
	if !readSeanceJSON(w, r, &req) {
		return
	}
	if !req.Role.Valid() {
		jsonError(w, http.StatusBadRequest, "Rôle inconnu.")
		return
	}
	if err := s.seance.SetRole(seanceToken(r), req.Role); err != nil {
		jsonError(w, http.StatusUnauthorized, "Vous ne participez à aucune séance.")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handleSeanceLeave(w http.ResponseWriter, r *http.Request) {
	var req struct{}
	if !readSeanceJSON(w, r, &req) {
		return
	}
	s.seance.Leave(seanceToken(r))
	clearSeanceCookie(w, r)
	w.WriteHeader(http.StatusNoContent)
}

// --- Flux d'événements ---------------------------------------------------------

// pilotEvent décrit la chanson du pilote : {"chanson": id, "titre": titre},
// ou {"chanson": ""} quand aucun pilote n'a de chanson ouverte.
func (s *Server) pilotEvent(id string) string {
	ev := map[string]string{"chanson": ""}
	if song, ok := s.cat.Song(id); ok {
		ev["chanson"], ev["titre"] = id, song.Title
	}
	b, _ := json.Marshal(ev)
	return string(b)
}

// handleSeanceStream envoie au participant, pour la chanson qu'il a ouverte,
// les événements « position », « presence » et « fin ». Le flux reste ouvert
// longtemps : la limite d'écriture du serveur est levée pour lui seul.
func (s *Server) handleSeanceStream(w http.ResponseWriter, r *http.Request) {
	// chanson vide : page du site hors chanson (accueil, listes), qui ne
	// reçoit que la chanson du pilote et la fin de séance.
	id := r.URL.Query().Get("chanson")
	if _, ok := s.cat.Song(id); !ok && id != "" {
		http.Error(w, "Chanson introuvable.", http.StatusNotFound)
		return
	}
	st, err := s.seance.Subscribe(seanceToken(r), id)
	if err != nil {
		http.Error(w, "Vous ne participez à aucune séance.", http.StatusUnauthorized)
		return
	}
	defer s.seance.Unsubscribe(st)

	rc := http.NewResponseController(w)
	rc.SetWriteDeadline(time.Time{}) // pas de limite pour ce flux (sans effet en test)
	h := w.Header()
	h.Set("Content-Type", "text/event-stream; charset=utf-8")
	h.Set("Cache-Control", "no-cache, no-transform") // ni cache ni compression par le proxy
	h.Set("X-Accel-Buffering", "no")
	w.WriteHeader(http.StatusOK)

	send := func(event, data string) bool {
		rc.SetWriteDeadline(time.Now().Add(15 * time.Second))
		var err error
		if event == "" {
			_, err = fmt.Fprint(w, data)
		} else {
			_, err = fmt.Fprintf(w, "event: %s\ndata: %s\n\n", event, data)
		}
		if err == nil {
			err = rc.Flush()
		}
		rc.SetWriteDeadline(time.Time{})
		return err == nil
	}
	if !send("", "retry: 2000\n\n") {
		return
	}
	ping := time.NewTicker(s.seancePing)
	defer ping.Stop()
	for {
		select {
		case <-r.Context().Done():
			return
		case p := <-st.Positions:
			b, _ := json.Marshal(p)
			if !send("position", string(b)) {
				return
			}
		case n := <-st.Presence:
			if !send("presence", fmt.Sprint(n)) {
				return
			}
		case song := <-st.Pilot:
			if !send("pilote", s.pilotEvent(song)) {
				return
			}
		case why := <-st.End:
			send("fin", why)
			return
		case <-ping.C:
			if !send("", ": ping\n\n") {
				return
			}
		}
	}
}
