package auth

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"sync"
	"time"
)

// SessionTTL est la durée de vie d'une session.
const SessionTTL = 30 * 24 * time.Hour

type session struct {
	expires time.Time
	csrf    string
}

// Sessions garde les sessions ouvertes en mémoire. Un redémarrage du serveur
// les efface toutes.
type Sessions struct {
	mu  sync.Mutex
	m   map[string]session
	now func() time.Time
}

// NewSessions crée un magasin de sessions vide.
func NewSessions() *Sessions {
	return &Sessions{m: map[string]session{}, now: time.Now}
}

// newToken renvoie 32 octets aléatoires encodés en base64url.
func newToken() string {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		panic("auth: générateur aléatoire indisponible : " + err.Error())
	}
	return base64.RawURLEncoding.EncodeToString(b)
}

// Create ouvre une session et renvoie son jeton, son jeton anti-falsification
// et sa date d'expiration. Les sessions expirées sont purgées au passage.
func (s *Sessions) Create() (token, csrf string, expires time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.now()
	for t, sess := range s.m {
		if !now.Before(sess.expires) {
			delete(s.m, t)
		}
	}
	token, csrf, expires = newToken(), newToken(), now.Add(SessionTTL)
	s.m[token] = session{expires: expires, csrf: csrf}
	return token, csrf, expires
}

// Get renvoie le jeton anti-falsification d'une session valide.
func (s *Sessions) Get(token string) (csrf string, ok bool) {
	if token == "" {
		return "", false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	sess, ok := s.m[token]
	if !ok {
		return "", false
	}
	if !s.now().Before(sess.expires) {
		delete(s.m, token)
		return "", false
	}
	return sess.csrf, true
}

// Delete invalide une session (déconnexion).
func (s *Sessions) Delete(token string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.m, token)
}

// SameToken compare deux jetons en temps constant.
func SameToken(a, b string) bool {
	return a != "" && subtle.ConstantTimeCompare([]byte(a), []byte(b)) == 1
}
