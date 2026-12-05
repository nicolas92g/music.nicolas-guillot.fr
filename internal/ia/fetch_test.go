package ia

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"net/url"
	"strings"
	"testing"
)

// Page synthétique au format courant des sites de partitions : accords dans des balises
// vides, alignements en espaces insécables, menus et scripts à ignorer.
const pageAccords = `<!doctype html><html><head><title>Ma chanson - Moi</title>
<meta name="description" content="Accords et paroles de Ma chanson">
<script>var pub = "à ignorer";</script><style>.x{}</style></head>
<body><header><nav><a href="/">Accueil du site</a></nav></header>
<div class="partition"><div class="paroles">
<div class="lyrics-line has-outline-chords">&nbsp;<span class="chords" data-chords="Ebmaj7" data-display-chords="Ebmaj7"></span>Il était une <span class="chords" data-chords="D4"></span>fois<span class="chords" data-chords="D7"></span></div>
<div class="lyrics-line">Sans   accord,
 sur deux espaces</div>
<div class="blank-line"></div>
<div class="lyrics-line"><span data-chord="Gm">Gm</span>&nbsp;&nbsp;&#x2000;<span data-chord="C">C</span></div>
<pre>  G     C
Alignés  ici</pre>
</div></div>
<footer>Mentions légales</footer><form><input name="q"></form></body></html>`

func TestExtraction(t *testing.T) {
	title, text := extractHTML(pageAccords)
	if title != "Ma chanson - Moi" {
		t.Errorf("titre : %q", title)
	}
	for _, want := range []string{
		"Titre de la page : Ma chanson - Moi\nDescription : Accords et paroles de Ma chanson\n",
		"[Ebmaj7]Il était une [D4]fois[D7]\n",
		"Sans accord, sur deux espaces",
		"[Gm]   [C]",
		"  G     C\nAlignés  ici",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("texte sans %q :\n%s", want, text)
		}
	}
	for _, bad := range []string{"à ignorer", "Accueil du site", "Mentions légales", ".x{}"} {
		if strings.Contains(text, bad) {
			t.Errorf("texte avec %q :\n%s", bad, text)
		}
	}
}

func TestExtractionTronquee(t *testing.T) {
	_, text := extractHTML("<p>" + strings.Repeat("é", maxPageTextRunes+10) + "</p>")
	if !strings.HasSuffix(text, "[… page tronquée]") {
		t.Error("texte non tronqué")
	}
}

// fetcherPour autorise seulement les ports donnés sur 127.0.0.1.
func fetcherPour(ports ...string) *Fetcher {
	return newFetcher(func(ap netip.AddrPort) bool {
		for _, p := range ports {
			if ap.Addr().String() == "127.0.0.1" && p == portOf(ap) {
				return true
			}
		}
		return publicAddr(ap)
	})
}

func portOf(ap netip.AddrPort) string { return strings.TrimPrefix(ap.String(), ap.Addr().String()+":") }

func port(t *testing.T, srv *httptest.Server) string {
	u, _ := url.Parse(srv.URL)
	return u.Port()
}

func TestLecturePage(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write([]byte(pageAccords))
	}))
	defer srv.Close()
	page, err := fetcherPour(port(t, srv)).Fetch(context.Background(), srv.URL+"/partition")
	if err != nil {
		t.Fatal(err)
	}
	if page.Title != "Ma chanson - Moi" || !strings.Contains(page.Text, "[D4]fois") || page.URL != srv.URL+"/partition" {
		t.Errorf("page : %+v", page)
	}
}

func TestAdressesLocalesRefusees(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("secret")) }))
	defer srv.Close()
	f := NewFetcher()
	for _, u := range []string{
		srv.URL, // bouclage
		strings.Replace(srv.URL, "127.0.0.1", "localhost", 1), // nom DNS local
		"http://192.168.1.1/", "http://10.0.0.1/", "http://169.254.169.254/latest/", "http://[::1]:8080/", "http://0.0.0.0:8080/",
	} {
		if _, err := f.Fetch(context.Background(), u); !errors.Is(err, ErrLocalAddress) {
			t.Errorf("%s : %v", u, err)
		}
	}
	for _, u := range []string{"file:///etc/passwd", "ftp://exemple.fr/", "http://moi:secret@exemple.fr/", "pas une adresse"} {
		if _, err := f.Fetch(context.Background(), u); err == nil {
			t.Errorf("%s accepté", u)
		}
	}
}

func TestRedirectionVersLocalRefusee(t *testing.T) {
	interne := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("secret")) }))
	defer interne.Close()
	public := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, interne.URL, http.StatusFound)
	}))
	defer public.Close()
	// Seul le serveur « public » est autorisé : la redirection vers l'autre est refusée.
	if _, err := fetcherPour(port(t, public)).Fetch(context.Background(), public.URL); !errors.Is(err, ErrLocalAddress) {
		t.Fatalf("redirection : %v", err)
	}
}

func TestPageTropGrosseEtType(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/image" {
			w.Header().Set("Content-Type", "image/png")
			w.Write([]byte("png"))
			return
		}
		w.Header().Set("Content-Type", "text/html")
		w.Write([]byte(strings.Repeat("a", maxPageBytes+1)))
	}))
	defer srv.Close()
	f := fetcherPour(port(t, srv))
	if _, err := f.Fetch(context.Background(), srv.URL); err == nil || !strings.Contains(err.Error(), "trop volumineuse") {
		t.Errorf("trop grosse : %v", err)
	}
	if _, err := f.Fetch(context.Background(), srv.URL+"/image"); err == nil || !strings.Contains(err.Error(), "type de contenu") {
		t.Errorf("image : %v", err)
	}
}

func TestAdressesPubliques(t *testing.T) {
	for _, a := range []string{"90.26.19.229:443", "[2a01:cb00::1]:443"} {
		if !publicAddr(netip.MustParseAddrPort(a)) {
			t.Errorf("%s refusée", a)
		}
	}
	for _, a := range []string{"100.64.1.1:80", "[::ffff:127.0.0.1]:80", "[fd00::1]:80", "[fe80::1]:80"} {
		if publicAddr(netip.MustParseAddrPort(a)) {
			t.Errorf("%s acceptée", a)
		}
	}
}
