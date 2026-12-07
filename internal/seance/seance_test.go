package seance

import (
	"errors"
	"sync"
	"testing"
	"time"
)

// clock est une horloge réglable pour les tests.
type clock struct {
	mu sync.Mutex
	t  time.Time
}

func (c *clock) Now() time.Time      { c.mu.Lock(); defer c.mu.Unlock(); return c.t }
func (c *clock) Add(d time.Duration) { c.mu.Lock(); c.t = c.t.Add(d); c.mu.Unlock() }

func newHub(t *testing.T) (*Hub, *clock) {
	t.Helper()
	c := &clock{t: time.Date(2026, 12, 6, 20, 0, 0, 0, time.UTC)}
	h := NewHub(Options{Now: c.Now})
	t.Cleanup(h.Shutdown)
	return h, c
}

func mustJoin(t *testing.T, h *Hub, code string, role Role) string {
	t.Helper()
	tok, err := h.Join(code, role)
	if err != nil {
		t.Fatal(err)
	}
	return tok
}

func pos(song string, line int) Position { return Position{Song: song, Line: line, Part: 0.5} }

func gotPosition(t *testing.T, s *Stream, want Position) {
	t.Helper()
	select {
	case p := <-s.Positions:
		if p != want {
			t.Errorf("position %+v, attendu %+v", p, want)
		}
	default:
		t.Errorf("aucune position reçue, attendu %+v", want)
	}
}

func noPosition(t *testing.T, s *Stream) {
	t.Helper()
	select {
	case p := <-s.Positions:
		t.Errorf("position inattendue %+v", p)
	default:
	}
}

func lastPresence(s *Stream) int {
	select {
	case n := <-s.Presence:
		return n
	default:
		return -1
	}
}

func TestOuvertureEtArrivee(t *testing.T) {
	h, _ := newHub(t)
	if st := h.Status(); st.Open {
		t.Fatal("séance ouverte au départ")
	}
	code, admin, err := h.Open(Follower)
	if err != nil || len(code) < 22 || len(admin) < 22 || code == admin {
		t.Fatalf("ouverture : %q %q %v", code, admin, err)
	}
	if m, ok := h.Member(admin); !ok || !m.Admin || m.Role != Follower {
		t.Fatalf("administrateur : %+v %v", m, ok)
	}
	if _, err := h.Join("faux", Pilot); !errors.Is(err, ErrInvalidCode) {
		t.Errorf("code faux : %v", err)
	}
	p := mustJoin(t, h, code, Pilot)
	if m, ok := h.Member(p); !ok || m.Admin || m.Role != Pilot || p == admin {
		t.Errorf("invité : %+v %v", m, ok)
	}
	st := h.Status()
	if !st.Open || st.Pilots != 1 || st.Followers != 1 || st.AdminRole != Follower || st.Code != code {
		t.Errorf("état : %+v", st)
	}
	if !h.CheckCode(code) || h.CheckCode("x") {
		t.Error("CheckCode")
	}
}

func TestSeanceUniqueEtPleine(t *testing.T) {
	h, _ := newHub(t)
	code, _, _ := h.Open(Pilot)
	tok := mustJoin(t, h, code, Follower)
	s, _ := h.Subscribe(tok, "a/b")
	code2, _, _ := h.Open(Follower)
	if end := <-s.End; end != EndClosed {
		t.Errorf("flux de l'ancienne séance : %q", end)
	}
	if _, ok := h.Member(tok); ok {
		t.Error("participant de l'ancienne séance encore reconnu")
	}
	if _, err := h.Join(code, Pilot); !errors.Is(err, ErrInvalidCode) {
		t.Errorf("ancien code : %v", err)
	}
	for i := 0; i < 9; i++ { // l'administrateur compte : 10 au total
		mustJoin(t, h, code2, Pilot)
	}
	if _, err := h.Join(code2, Pilot); !errors.Is(err, ErrFull) {
		t.Errorf("11ᵉ participant : %v", err)
	}
	h.End()
	if _, err := h.Join(code2, Pilot); !errors.Is(err, ErrNoSession) {
		t.Errorf("après la fin : %v", err)
	}
}

func TestRelaisParChanson(t *testing.T) {
	h, _ := newHub(t)
	code, admin, _ := h.Open(Follower)
	pilot := mustJoin(t, h, code, Pilot)
	other := mustJoin(t, h, code, Follower)

	sa, _ := h.Subscribe(admin, "moi/vent")
	sp, _ := h.Subscribe(pilot, "moi/vent")
	so, _ := h.Subscribe(other, "moi/autre")
	if n := lastPresence(sa); n != 2 {
		t.Errorf("présents pour l'administrateur : %d", n)
	}
	if n := lastPresence(so); n != 1 {
		t.Errorf("présents sur l'autre chanson : %d", n)
	}
	if err := h.Publish(pilot, pos("moi/vent", 4)); err != nil {
		t.Fatal(err)
	}
	gotPosition(t, sa, pos("moi/vent", 4))
	noPosition(t, sp) // jamais renvoyée à l'émetteur
	noPosition(t, so) // autre chanson
	if h.Song() != "moi/vent" {
		t.Errorf("chanson de la séance : %q", h.Song())
	}

	// Arrivée sur la chanson suivie : dernière position remise aussitôt.
	so2, _ := h.Subscribe(other, "moi/vent")
	if end := <-so.End; end != EndReplaced {
		t.Errorf("ancien flux : %q", end)
	}
	gotPosition(t, so2, pos("moi/vent", 4))
	if n := lastPresence(sa); n != 3 {
		t.Errorf("présents après l'arrivée : %d", n)
	}

	// Suiveur : refusé, rien relayé.
	if err := h.Publish(other, pos("moi/vent", 9)); !errors.Is(err, ErrFollower) {
		t.Errorf("suiveur : %v", err)
	}
	noPosition(t, sa)
	// Changement de rôle : il pilote.
	h.SetRole(other, Pilot)
	if err := h.Publish(other, pos("moi/vent", 9)); err != nil {
		t.Fatal(err)
	}
	gotPosition(t, sa, pos("moi/vent", 9))
	gotPosition(t, sp, pos("moi/vent", 9)) // un pilote suit aussi les autres

	// Départ : présence mise à jour.
	h.Unsubscribe(sp)
	if n := lastPresence(sa); n != 2 {
		t.Errorf("présents après un départ : %d", n)
	}
	h.Leave(other)
	if end := <-so2.End; end != EndClosed {
		t.Errorf("sortie : %q", end)
	}
	if _, ok := h.Member(other); ok {
		t.Error("participant sorti encore reconnu")
	}
	// Chanson de la séance : celle de l'administrateur.
	h.Subscribe(admin, "moi/troisieme")
	if h.Song() != "moi/troisieme" {
		t.Errorf("chanson de l'administrateur : %q", h.Song())
	}
}

func TestRafaleSansBlocage(t *testing.T) {
	h, c := newHub(t)
	code, admin, _ := h.Open(Follower)
	pilot := mustJoin(t, h, code, Pilot)
	sa, _ := h.Subscribe(admin, "s")
	// Personne ne lit le flux : les positions se remplacent, rien ne bloque.
	for i := 0; i < 15; i++ {
		c.Add(100 * time.Millisecond)
		if err := h.Publish(pilot, pos("s", i)); err != nil {
			t.Fatal(i, err)
		}
	}
	gotPosition(t, sa, pos("s", 14))
	noPosition(t, sa)
}

func TestDebitLimite(t *testing.T) {
	h, c := newHub(t)
	code, _, _ := h.Open(Follower)
	pilot := mustJoin(t, h, code, Pilot)
	n := 0
	for i := 0; i < 30; i++ {
		if h.Publish(pilot, pos("s", 1)) == nil {
			n++
		}
	}
	if n != 20 {
		t.Errorf("%d positions acceptées d'un coup, attendu 20", n)
	}
	if err := h.Publish(pilot, pos("s", 1)); !errors.Is(err, ErrRate) {
		t.Errorf("au-delà : %v", err)
	}
	c.Add(500 * time.Millisecond)
	n = 0
	for i := 0; i < 30; i++ {
		if h.Publish(pilot, pos("s", 1)) == nil {
			n++
		}
	}
	if n != 10 {
		t.Errorf("après 0,5 s : %d positions, attendu 10", n)
	}
}

func TestExpiration(t *testing.T) {
	h, c := newHub(t)
	code, admin, _ := h.Open(Pilot)
	// Un participant connecté garde la séance en vie.
	s, _ := h.Subscribe(admin, "s")
	c.Add(3 * time.Hour)
	h.Sweep()
	if !h.Status().Open {
		t.Fatal("séance terminée alors qu'un participant est connecté")
	}
	// Plus personne : 2 h sans activité.
	h.Unsubscribe(s)
	c.Add(2*time.Hour - time.Minute)
	h.Sweep()
	if !h.Status().Open {
		t.Fatal("séance terminée trop tôt")
	}
	c.Add(time.Minute)
	h.Sweep()
	if h.Status().Open {
		t.Fatal("séance oubliée non terminée")
	}
	if _, err := h.Join(code, Pilot); !errors.Is(err, ErrNoSession) {
		t.Errorf("lien d'une séance expirée : %v", err)
	}

	// 12 h au plus, même avec un participant connecté.
	_, admin, _ = h.Open(Pilot)
	s, _ = h.Subscribe(admin, "s")
	c.Add(12 * time.Hour)
	h.Sweep()
	if h.Status().Open {
		t.Fatal("séance de plus de 12 h non terminée")
	}
	if end := <-s.End; end != EndClosed {
		t.Errorf("flux à l'expiration : %q", end)
	}
}

func TestArret(t *testing.T) {
	h, _ := newHub(t)
	_, admin, _ := h.Open(Pilot)
	s, _ := h.Subscribe(admin, "s")
	h.Shutdown()
	if end := <-s.End; end != EndClosed {
		t.Errorf("flux à l'arrêt : %q", end)
	}
	if _, _, err := h.Open(Pilot); !errors.Is(err, ErrClosed) {
		t.Errorf("ouverture après l'arrêt : %v", err)
	}
	h.Shutdown() // deux fois sans erreur
}

func lastPilot(s *Stream) (string, bool) {
	select {
	case p := <-s.Pilot:
		return p, true
	default:
		return "", false
	}
}

func TestChansonDuPilote(t *testing.T) {
	h, c := newHub(t)
	code, admin, _ := h.Open(Follower)
	p1 := mustJoin(t, h, code, Pilot)
	p2 := mustJoin(t, h, code, Pilot)

	// Le suiveur est hors chanson (accueil) : flux sans chanson, sans présence.
	sa, err := h.Subscribe(admin, "")
	if err != nil {
		t.Fatal(err)
	}
	if got, ok := lastPilot(sa); !ok || got != "" {
		t.Errorf("aucun pilote : %q %v", got, ok)
	}
	if n := lastPresence(sa); n != -1 {
		t.Errorf("présence hors chanson : %d", n)
	}

	// Un pilote ouvre une chanson : annoncée au suiveur.
	c.Add(time.Second)
	s1, _ := h.Subscribe(p1, "a/vent")
	if got, _ := lastPilot(sa); got != "a/vent" {
		t.Errorf("chanson du pilote : %q", got)
	}
	if got, _ := lastPilot(s1); got != "a/vent" {
		t.Errorf("le pilote reçoit aussi l'annonce : %q", got)
	}
	// Un second pilote arrive ailleurs : il est le plus récent.
	c.Add(time.Second)
	s2, _ := h.Subscribe(p2, "a/autre")
	if got, _ := lastPilot(sa); got != "a/autre" || h.PilotSong() != "a/autre" {
		t.Errorf("pilote le plus récent : %q", got)
	}
	// Le premier fait défiler : il mène.
	h.Publish(p1, pos("a/vent", 1))
	if got, _ := lastPilot(sa); got != "a/vent" {
		t.Errorf("pilote qui a défilé en dernier : %q", got)
	}
	// Pas de nouvelle annonce tant que rien ne change.
	h.Publish(p1, pos("a/vent", 2))
	if got, ok := lastPilot(sa); ok {
		t.Errorf("annonce inutile : %q", got)
	}
	// Il change de chanson : le suiveur l'apprend.
	h.Subscribe(p1, "a/troisieme")
	if got, _ := lastPilot(sa); got != "a/troisieme" {
		t.Errorf("après changement de chanson : %q", got)
	}
	// Il devient suiveur : l'autre pilote reprend la main.
	h.SetRole(p1, Follower)
	if got, _ := lastPilot(sa); got != "a/autre" {
		t.Errorf("après changement de rôle : %q", got)
	}
	// Plus aucun pilote sur une chanson.
	h.Unsubscribe(s2)
	if got, ok := lastPilot(sa); !ok || got != "" {
		t.Errorf("plus de pilote : %q %v", got, ok)
	}
	_ = s1
}
