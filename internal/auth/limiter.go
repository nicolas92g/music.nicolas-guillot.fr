package auth

import (
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
)

// Paramètres de la limitation des tentatives de connexion.
const (
	MaxFailures   = 5
	FailureWindow = 15 * time.Minute
	BlockDuration = 15 * time.Minute
	maxTracked    = 10000
)

type attempts struct {
	failures     []time.Time // échecs dans la fenêtre courante
	blockedUntil time.Time
}

// Limiter compte les échecs de connexion par adresse IP.
type Limiter struct {
	mu  sync.Mutex
	m   map[string]*attempts
	now func() time.Time
}

// NewLimiter crée un limiteur vide.
func NewLimiter() *Limiter {
	return &Limiter{m: map[string]*attempts{}, now: time.Now}
}

// Allowed indique si une tentative est permise depuis ip ; sinon, il renvoie
// le temps restant avant la levée du blocage.
func (l *Limiter) Allowed(ip string) (bool, time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()
	a, ok := l.m[ip]
	if !ok {
		return true, 0
	}
	if now := l.now(); now.Before(a.blockedUntil) {
		return false, a.blockedUntil.Sub(now)
	}
	return true, 0
}

// Fail enregistre un échec ; au cinquième dans la fenêtre, l'adresse est
// bloquée.
func (l *Limiter) Fail(ip string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.now()
	l.prune(now)
	a, ok := l.m[ip]
	if !ok {
		if len(l.m) >= maxTracked {
			return // table pleine : on ne suit pas cette adresse (bcrypt reste la défense)
		}
		a = &attempts{}
		l.m[ip] = a
	}
	a.failures = recent(a.failures, now)
	a.failures = append(a.failures, now)
	if len(a.failures) >= MaxFailures {
		a.blockedUntil = now.Add(BlockDuration)
		a.failures = nil
	}
}

// Success efface l'historique d'une adresse après une connexion réussie.
func (l *Limiter) Success(ip string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.m, ip)
}

func recent(failures []time.Time, now time.Time) []time.Time {
	kept := failures[:0]
	for _, t := range failures {
		if now.Sub(t) < FailureWindow {
			kept = append(kept, t)
		}
	}
	return kept
}

// prune retire les adresses sans échec récent ni blocage en cours.
func (l *Limiter) prune(now time.Time) {
	for ip, a := range l.m {
		a.failures = recent(a.failures, now)
		if len(a.failures) == 0 && !now.Before(a.blockedUntil) {
			delete(l.m, ip)
		}
	}
}

// ClientIP renvoie l'adresse du client. L'en-tête X-Forwarded-For n'est cru
// que si la connexion vient de la machine locale (le reverse proxy), et seule
// sa dernière valeur, ajoutée par ce proxy, est retenue.
func ClientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	if ip := net.ParseIP(host); ip != nil && ip.IsLoopback() {
		if xff := r.Header.Values("X-Forwarded-For"); len(xff) > 0 {
			parts := strings.Split(xff[len(xff)-1], ",")
			if last := strings.TrimSpace(parts[len(parts)-1]); net.ParseIP(last) != nil {
				return last
			}
		}
	}
	return host
}

// SafeNext renvoie next s'il désigne une page de ce site, sinon « / ».
func SafeNext(next string) string {
	// Les navigateurs ignorent tabulations et retours à la ligne dans une URL :
	// « /\t/exemple.org » deviendrait « //exemple.org ». On refuse donc tout
	// caractère de contrôle.
	if strings.ContainsFunc(next, func(r rune) bool { return r < 0x20 || r == 0x7f }) {
		return "/"
	}
	if !strings.HasPrefix(next, "/") || strings.HasPrefix(next, "//") || strings.HasPrefix(next, `/\`) {
		return "/"
	}
	return next
}
