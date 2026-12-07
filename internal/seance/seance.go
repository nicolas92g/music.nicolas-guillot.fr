// Package seance gère la séance de défilement partagé : une séance ouverte
// par l'administrateur, des participants pilotes ou suiveurs, et le relais
// des positions entre participants qui ont la même chanson ouverte.
//
// Tout est en mémoire : un redémarrage du serveur termine la séance. Ce
// paquet ne connaît pas HTTP ; les flux (Stream) sont lus par le serveur web.
package seance

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"sync"
	"time"
)

// Role d'un participant.
type Role string

const (
	Pilot    Role = "pilote"  // son défilement est transmis
	Follower Role = "suiveur" // son écran suit les pilotes
)

// Valid indique un rôle connu.
func (r Role) Valid() bool { return r == Pilot || r == Follower }

// Opposite renvoie l'autre rôle.
func (r Role) Opposite() Role {
	if r == Pilot {
		return Follower
	}
	return Pilot
}

// Position désigne un endroit d'une chanson : un repère (ligne, titre de
// section…) et la part de ce repère déjà passée en haut de l'écran.
type Position struct {
	Song string  `json:"chanson"`
	Line int     `json:"ligne"`
	Part float64 `json:"part"`
}

// Raisons de fin d'un flux.
const (
	EndClosed   = "fin"      // séance terminée, expirée, ou participant sorti
	EndReplaced = "remplace" // un flux plus récent du même participant l'a remplacé
)

// Erreurs.
var (
	ErrNoSession   = errors.New("aucune séance en cours")
	ErrInvalidCode = errors.New("code de séance invalide")
	ErrFull        = errors.New("séance complète")
	ErrNotMember   = errors.New("participant inconnu")
	ErrFollower    = errors.New("un suiveur ne transmet pas de position")
	ErrRate        = errors.New("trop de positions")
	ErrClosed      = errors.New("séances arrêtées")
)

// Options règle les limites d'une séance.
type Options struct {
	MaxParticipants int           // 10 par défaut
	Idle            time.Duration // fin sans activité : 2 h par défaut
	MaxAge          time.Duration // durée maximale : 12 h par défaut
	Rate            float64       // positions par seconde et par participant : 20 par défaut
	Now             func() time.Time
}

// Hub tient la séance en cours (une au plus).
type Hub struct {
	opts   Options
	mu     sync.Mutex
	room   *room
	closed bool
	stop   chan struct{}
}

type room struct {
	code      string
	opened    time.Time
	active    time.Time // dernière activité (position, connexion, déconnexion)
	members   map[string]*member
	last      map[string]Position // dernière position par chanson
	lastSong  string              // chanson de la dernière position
	lead      *member             // pilote qui a transmis la dernière position
	pilotSong string              // chanson du pilote, telle qu'annoncée aux flux
}

type member struct {
	token  string
	role   Role
	admin  bool
	stream *Stream
	since  time.Time // ouverture du flux courant
	// seau à jetons : débit des positions
	bucket float64
	filled time.Time
}

// Stream est le flux d'événements d'un participant sur une chanson (ou sur
// une autre page du site : Song vide, sans positions ni présence). Les
// canaux ont une place : le plus récent remplace celui qui n'a pas été lu,
// un téléphone lent ne retient donc jamais les autres.
type Stream struct {
	Song      string
	Positions chan Position // positions à appliquer
	Presence  chan int      // participants présents sur la chanson
	Pilot     chan string   // chanson du pilote (vide : aucun pilote sur une chanson)
	End       chan string   // EndClosed ou EndReplaced : le flux est terminé
	m         *member
}

// Member décrit un participant.
type Member struct {
	Role  Role
	Admin bool
}

// Status décrit la séance en cours pour la page de l'administrateur.
type Status struct {
	Open      bool
	Code      string
	Pilots    int
	Followers int
	Connected int // participants qui ont une chanson ouverte
	AdminRole Role
	Expires   time.Time
}

// NewHub renvoie un gestionnaire de séance et lance le balayage des séances
// expirées (arrêté par Shutdown).
func NewHub(opts Options) *Hub {
	if opts.MaxParticipants <= 0 {
		opts.MaxParticipants = 10
	}
	if opts.Idle <= 0 {
		opts.Idle = 2 * time.Hour
	}
	if opts.MaxAge <= 0 {
		opts.MaxAge = 12 * time.Hour
	}
	if opts.Rate <= 0 {
		opts.Rate = 20
	}
	if opts.Now == nil {
		opts.Now = time.Now
	}
	h := &Hub{opts: opts, stop: make(chan struct{})}
	go h.sweepLoop()
	return h
}

func (h *Hub) sweepLoop() {
	t := time.NewTicker(time.Minute)
	defer t.Stop()
	for {
		select {
		case <-h.stop:
			return
		case <-t.C:
			h.Sweep()
		}
	}
}

// newToken renvoie 128 bits aléatoires en base64url.
func newToken() string {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		panic("seance: aléa indisponible: " + err.Error())
	}
	return base64.RawURLEncoding.EncodeToString(b)
}

// offer dépose v dans un canal d'une place, en remplaçant la valeur non lue.
// Appelée sous h.mu : un seul expéditeur à la fois par canal.
func offer[T any](c chan T, v T) {
	for {
		select {
		case c <- v:
			return
		default:
			select {
			case <-c:
			default:
			}
		}
	}
}

// Open ouvre une séance (en terminant la précédente) et y inscrit
// l'administrateur avec le rôle choisi. Renvoie le code d'invitation et le
// jeton de participant de l'administrateur.
func (h *Hub) Open(role Role) (code, token string, err error) {
	if !role.Valid() {
		role = Follower
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.closed {
		return "", "", ErrClosed
	}
	h.endLocked()
	now := h.opts.Now()
	r := &room{code: newToken(), opened: now, active: now, members: map[string]*member{}, last: map[string]Position{}}
	m := &member{token: newToken(), role: role, admin: true, bucket: h.opts.Rate, filled: now}
	r.members[m.token] = m
	h.room = r
	return r.code, m.token, nil
}

// End termine la séance en cours : tous les flux reçoivent EndClosed.
func (h *Hub) End() {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.endLocked()
}

func (h *Hub) endLocked() {
	if h.room == nil {
		return
	}
	for _, m := range h.room.members {
		if m.stream != nil {
			offer(m.stream.End, EndClosed)
			m.stream = nil
		}
	}
	h.room = nil
}

// Shutdown termine la séance et refuse les suivantes (arrêt du serveur).
func (h *Hub) Shutdown() {
	h.mu.Lock()
	defer h.mu.Unlock()
	if !h.closed {
		h.closed = true
		close(h.stop)
	}
	h.endLocked()
}

// Sweep termine la séance si elle a expiré.
func (h *Hub) Sweep() {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.currentLocked()
}

// currentLocked renvoie la séance en cours, après l'avoir terminée si elle a
// expiré : 2 h sans activité et sans participant connecté, ou 12 h d'âge.
func (h *Hub) currentLocked() *room {
	r := h.room
	if r == nil {
		return nil
	}
	now := h.opts.Now()
	connected := false
	for _, m := range r.members {
		if m.stream != nil {
			connected = true
			break
		}
	}
	if now.Sub(r.opened) >= h.opts.MaxAge || (!connected && now.Sub(r.active) >= h.opts.Idle) {
		h.endLocked()
		return nil
	}
	return r
}

// Status renvoie l'état de la séance en cours.
func (h *Hub) Status() Status {
	h.mu.Lock()
	defer h.mu.Unlock()
	r := h.currentLocked()
	if r == nil {
		return Status{}
	}
	st := Status{Open: true, Code: r.code, Expires: r.opened.Add(h.opts.MaxAge)}
	for _, m := range r.members {
		if m.role == Pilot {
			st.Pilots++
		} else {
			st.Followers++
		}
		if m.stream != nil {
			st.Connected++
		}
		if m.admin {
			st.AdminRole = m.role
		}
	}
	return st
}

// Join inscrit un participant avec le code d'invitation. Renvoie son jeton.
func (h *Hub) Join(code string, role Role) (string, error) {
	if !role.Valid() {
		role = Pilot
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	r := h.currentLocked()
	if r == nil {
		return "", ErrNoSession
	}
	if subtle.ConstantTimeCompare([]byte(code), []byte(r.code)) != 1 {
		return "", ErrInvalidCode
	}
	if len(r.members) >= h.opts.MaxParticipants {
		return "", ErrFull
	}
	now := h.opts.Now()
	m := &member{token: newToken(), role: role, bucket: h.opts.Rate, filled: now}
	r.members[m.token] = m
	r.active = now
	return m.token, nil
}

// CheckCode indique si le code est celui de la séance en cours, sans y
// inscrire personne.
func (h *Hub) CheckCode(code string) bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	r := h.currentLocked()
	return r != nil && subtle.ConstantTimeCompare([]byte(code), []byte(r.code)) == 1
}

func (h *Hub) memberLocked(token string) (*room, *member) {
	r := h.currentLocked()
	if r == nil || token == "" {
		return nil, nil
	}
	m := r.members[token]
	if m == nil {
		return nil, nil
	}
	return r, m
}

// Member renvoie le participant d'un jeton.
func (h *Hub) Member(token string) (Member, bool) {
	h.mu.Lock()
	defer h.mu.Unlock()
	_, m := h.memberLocked(token)
	if m == nil {
		return Member{}, false
	}
	return Member{Role: m.role, Admin: m.admin}, true
}

// SetRole change le rôle d'un participant.
func (h *Hub) SetRole(token string, role Role) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	_, m := h.memberLocked(token)
	if m == nil {
		return ErrNotMember
	}
	if role.Valid() {
		m.role = role
	}
	h.pilotChangedLocked(h.room)
	return nil
}

// Leave fait sortir un participant ; son flux reçoit EndClosed. Si c'est
// l'administrateur, la séance continue pour les autres.
func (h *Hub) Leave(token string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	r, m := h.memberLocked(token)
	if m == nil {
		return
	}
	song := ""
	if m.stream != nil {
		song = m.stream.Song
		offer(m.stream.End, EndClosed)
		m.stream = nil
	}
	delete(r.members, token)
	r.active = h.opts.Now()
	h.presenceLocked(r, song)
	h.pilotChangedLocked(r)
}

// Song renvoie la chanson de la séance : celle ouverte par l'administrateur,
// sinon celle de la dernière position transmise.
func (h *Hub) Song() string {
	h.mu.Lock()
	defer h.mu.Unlock()
	r := h.currentLocked()
	if r == nil {
		return ""
	}
	for _, m := range r.members {
		if m.admin && m.stream != nil {
			return m.stream.Song
		}
	}
	return r.lastSong
}

// Subscribe ouvre le flux d'un participant sur une chanson. Un flux plus
// ancien du même participant est terminé (EndReplaced). La dernière position
// connue de la chanson est remise aussitôt.
func (h *Hub) Subscribe(token, song string) (*Stream, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	r, m := h.memberLocked(token)
	if m == nil {
		return nil, ErrNotMember
	}
	old := ""
	if m.stream != nil {
		old = m.stream.Song
		offer(m.stream.End, EndReplaced)
	}
	s := &Stream{Song: song, Positions: make(chan Position, 1), Presence: make(chan int, 1),
		Pilot: make(chan string, 1), End: make(chan string, 1), m: m}
	m.stream, m.since = s, h.opts.Now()
	r.active = m.since
	if p, ok := r.last[song]; ok && song != "" {
		offer(s.Positions, p)
	}
	if old != song {
		h.presenceLocked(r, old)
	}
	h.presenceLocked(r, song)
	h.pilotChangedLocked(r)
	offer(s.Pilot, r.pilotSong)
	return s, nil
}

// Unsubscribe ferme un flux (déconnexion du téléphone).
func (h *Hub) Unsubscribe(s *Stream) {
	h.mu.Lock()
	defer h.mu.Unlock()
	r := h.room
	if r == nil || s.m.stream != s {
		return // séance terminée ou flux déjà remplacé
	}
	s.m.stream = nil
	r.active = h.opts.Now()
	h.presenceLocked(r, s.Song)
	h.pilotChangedLocked(r)
}

// presenceLocked envoie à chaque flux de la chanson le nombre de présents.
func (h *Hub) presenceLocked(r *room, song string) {
	if song == "" {
		return
	}
	var streams []*Stream
	for _, m := range r.members {
		if m.stream != nil && m.stream.Song == song {
			streams = append(streams, m.stream)
		}
	}
	for _, s := range streams {
		offer(s.Presence, len(streams))
	}
}

// Publish relaie la position d'un pilote aux autres participants présents
// sur la même chanson. La position doit avoir été vérifiée par l'appelant
// (chanson existante, repère dans les limites).
func (h *Hub) Publish(token string, p Position) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	r, m := h.memberLocked(token)
	if m == nil {
		return ErrNotMember
	}
	if m.role != Pilot {
		return ErrFollower
	}
	now := h.opts.Now()
	m.bucket += now.Sub(m.filled).Seconds() * h.opts.Rate
	if m.bucket > h.opts.Rate {
		m.bucket = h.opts.Rate
	}
	m.filled = now
	if m.bucket < 1 {
		return ErrRate
	}
	m.bucket--
	r.last[p.Song], r.lastSong, r.active = p, p.Song, now
	for _, o := range r.members {
		if o != m && o.stream != nil && o.stream.Song == p.Song {
			offer(o.stream.Positions, p)
		}
	}
	if r.lead != m {
		r.lead = m
		h.pilotChangedLocked(r)
	}
	return nil
}

// PilotSong renvoie la chanson du pilote : celle du pilote qui a transmis
// la dernière position, s'il a encore une chanson ouverte ; sinon celle du
// pilote arrivé le plus récemment sur une chanson ; sinon "".
func (h *Hub) PilotSong() string {
	h.mu.Lock()
	defer h.mu.Unlock()
	r := h.currentLocked()
	if r == nil {
		return ""
	}
	return h.pilotSongLocked(r)
}

func (h *Hub) pilotSongLocked(r *room) string {
	onSong := func(m *member) bool { return m.role == Pilot && m.stream != nil && m.stream.Song != "" }
	if l := r.lead; l != nil && r.members[l.token] == l && onSong(l) {
		return l.stream.Song
	}
	var best *member
	for _, m := range r.members {
		if onSong(m) && (best == nil || m.since.After(best.since)) {
			best = m
		}
	}
	if best == nil {
		return ""
	}
	return best.stream.Song
}

// pilotChangedLocked annonce à tous les flux la chanson du pilote quand elle
// change.
func (h *Hub) pilotChangedLocked(r *room) {
	if r == nil {
		return
	}
	song := h.pilotSongLocked(r)
	if song == r.pilotSong {
		return
	}
	r.pilotSong = song
	for _, m := range r.members {
		if m.stream != nil {
			offer(m.stream.Pilot, song)
		}
	}
}
