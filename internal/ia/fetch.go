package ia

import (
	"context"
	"errors"
	"fmt"
	"io"
	"mime"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"strings"
	"syscall"
	"time"
	"unicode/utf8"
)

// Limites de lecture d'une page web.
const (
	maxPageBytes     = 2 << 20 // 2 Mio
	pageTimeout      = 15 * time.Second
	maxRedirects     = 5
	maxPageTextRunes = 60000
)

// ErrLocalAddress : la page demandée est sur le serveur lui-même ou sur le
// réseau local (protection contre la falsification de requêtes, SSRF).
var ErrLocalAddress = errors.New("adresse locale ou privée refusée")

// Page est le texte extrait d'une page web.
type Page struct {
	URL   string // adresse finale, après redirections
	Title string
	Text  string // titre, description et contenu, accords en [Accord]
}

// Fetcher lit des pages web publiques. Le contrôle des adresses porte sur
// l'adresse IP réellement contactée : il couvre les redirections et les noms
// DNS qui pointent vers le réseau local.
type Fetcher struct {
	client *http.Client
}

// NewFetcher renvoie un lecteur qui n'accepte que les adresses publiques.
func NewFetcher() *Fetcher { return newFetcher(publicAddr) }

// newFetcher permet aux tests d'autoriser leurs serveurs locaux.
func newFetcher(allowed func(netip.AddrPort) bool) *Fetcher {
	dialer := &net.Dialer{
		Timeout: 10 * time.Second,
		Control: func(_, address string, _ syscall.RawConn) error {
			ap, err := netip.ParseAddrPort(address)
			if err != nil || !allowed(ap) {
				return ErrLocalAddress
			}
			return nil
		},
	}
	transport := &http.Transport{
		Proxy:                 nil, // jamais de mandataire : l'adresse contrôlée est celle contactée
		DialContext:           dialer.DialContext,
		TLSHandshakeTimeout:   10 * time.Second,
		ResponseHeaderTimeout: pageTimeout,
		MaxIdleConns:          4,
		IdleConnTimeout:       30 * time.Second,
	}
	return &Fetcher{client: &http.Client{
		Transport: transport,
		Timeout:   pageTimeout,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= maxRedirects {
				return errors.New("trop de redirections")
			}
			return checkScheme(req.URL)
		},
	}}
}

// publicAddr refuse le bouclage, les réseaux privés et partagés (CGNAT), les
// adresses de lien local, non spécifiées et de multidiffusion.
func publicAddr(ap netip.AddrPort) bool {
	a := ap.Addr().Unmap()
	if !a.IsValid() || a.IsLoopback() || a.IsPrivate() || a.IsLinkLocalUnicast() || a.IsLinkLocalMulticast() ||
		a.IsInterfaceLocalMulticast() || a.IsMulticast() || a.IsUnspecified() {
		return false
	}
	for _, p := range blockedPrefixes {
		if p.Contains(a) {
			return false
		}
	}
	return true
}

var blockedPrefixes = []netip.Prefix{
	netip.MustParsePrefix("0.0.0.0/8"),
	netip.MustParsePrefix("100.64.0.0/10"), // réseau partagé des opérateurs
	netip.MustParsePrefix("192.0.0.0/24"),
	netip.MustParsePrefix("198.18.0.0/15"),
	netip.MustParsePrefix("240.0.0.0/4"),
	netip.MustParsePrefix("64:ff9b::/96"), // traduction NAT64
}

func checkScheme(u *url.URL) error {
	if u.Scheme != "http" && u.Scheme != "https" {
		return fmt.Errorf("adresse non prise en charge (%s) : http ou https seulement", u.Scheme)
	}
	if u.User != nil {
		return errors.New("adresse avec identifiants refusée")
	}
	return nil
}

// Fetch lit une page et en extrait le texte, accords compris.
func (f *Fetcher) Fetch(ctx context.Context, raw string) (*Page, error) {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.Host == "" {
		return nil, fmt.Errorf("adresse invalide : %q", raw)
	}
	if err := checkScheme(u); err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (compatible; Partitions/1.0)")
	req.Header.Set("Accept", "text/html,application/xhtml+xml,text/plain;q=0.9")
	req.Header.Set("Accept-Language", "fr,en;q=0.5")
	resp, err := f.client.Do(req)
	if err != nil {
		if errors.Is(err, ErrLocalAddress) {
			return nil, ErrLocalAddress
		}
		return nil, fmt.Errorf("lecture impossible : %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("la page répond %d", resp.StatusCode)
	}
	mediaType, params, _ := mime.ParseMediaType(resp.Header.Get("Content-Type"))
	if mediaType != "" && mediaType != "text/html" && mediaType != "application/xhtml+xml" && mediaType != "text/plain" {
		return nil, fmt.Errorf("type de contenu non pris en charge : %s", mediaType)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxPageBytes+1))
	if err != nil {
		return nil, fmt.Errorf("lecture impossible : %w", err)
	}
	if len(data) > maxPageBytes {
		return nil, fmt.Errorf("page trop volumineuse (%d Mio au maximum)", maxPageBytes>>20)
	}
	body := decode(data, params["charset"])
	page := &Page{URL: resp.Request.URL.String()}
	if mediaType == "text/plain" {
		page.Text = truncateRunes(body, maxPageTextRunes)
	} else {
		page.Title, page.Text = extractHTML(body)
	}
	return page, nil
}

// decode ramène le texte en UTF-8 (Latin-1 et Windows-1252 approchés).
func decode(data []byte, charset string) string {
	cs := strings.ToLower(charset)
	if (cs == "iso-8859-1" || cs == "windows-1252" || cs == "latin1") && !utf8.Valid(data) {
		r := make([]rune, len(data))
		for i, b := range data {
			r[i] = rune(b)
		}
		return string(r)
	}
	return strings.ToValidUTF8(string(data), "�")
}

func truncateRunes(s string, n int) string {
	if utf8.RuneCountInString(s) <= n {
		return s
	}
	r := []rune(s)
	return string(r[:n]) + "\n[… page tronquée]"
}
