package catalog

import (
	"bytes"
	"log/slog"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"

	"partitions/internal/chordpro"
)

func writeFiles(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for name, content := range files {
		os.MkdirAll(filepath.Dir(filepath.Join(dir, name)), 0o755)
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func titles(songs []*chordpro.Song) []string {
	var out []string
	for _, s := range songs {
		out = append(out, s.Title)
	}
	return out
}

func load(t *testing.T, files map[string]string) (*Catalog, string) {
	t.Helper()
	var logs bytes.Buffer
	c, err := Load(writeFiles(t, files), slog.New(slog.NewTextHandler(&logs, nil)))
	if err != nil {
		t.Fatal(err)
	}
	return c, logs.String()
}

// --- 3.1 Chargement ---------------------------------------------------------

func TestChargementDesFichiersCho(t *testing.T) {
	c, logs := load(t, map[string]string{
		"d/a.cho":          "{title: A}",
		"d/b.cho":          "{title: B}",
		"notes.txt":        "{title: Pas une chanson}",
		"d/sans-titre.cho": "{artist: Moi}\n[G]La",
	})
	if c.Len() != 2 {
		t.Fatalf("%d chansons, attendu 2 : %v", c.Len(), titles(c.Songs()))
	}
	for _, id := range []string{"d/a", "d/b"} {
		if _, ok := c.Song(id); !ok {
			t.Errorf("chanson %q absente", id)
		}
	}
	if !strings.Contains(logs, "sans-titre.cho") {
		t.Errorf("le fichier invalide doit être nommé dans le journal : %q", logs)
	}
}

func TestIdentifiantDeriveDuNomDeFichier(t *testing.T) {
	c, _ := load(t, map[string]string{"d/le-vent-du-nord.cho": "{title: Le vent du nord}"})
	s, ok := c.Song("d/le-vent-du-nord")
	if !ok || s.ID != "d/le-vent-du-nord" {
		t.Errorf("identifiant inattendu : %+v", s)
	}
}

func TestDossierInexistant(t *testing.T) {
	if _, err := Load(filepath.Join(t.TempDir(), "absent"), nil); err == nil {
		t.Error("un dossier absent doit produire une erreur")
	}
}

// --- 3.2 Normalisation et tri -----------------------------------------------

func TestTriAlphabetique(t *testing.T) {
	c, _ := load(t, map[string]string{
		"d/1.cho": "{title: Été indien}",
		"d/2.cho": "{title: Avril}",
		"d/3.cho": "{title: ballade}",
	})
	want := []string{"Avril", "ballade", "Été indien"}
	if got := titles(c.Songs()); !reflect.DeepEqual(got, want) {
		t.Errorf("ordre = %q, attendu %q", got, want)
	}
}

func TestFoldEtSlug(t *testing.T) {
	cases := map[string][2]string{
		"  Chanson   Française ": {"chanson francaise", "chanson-francaise"},
		"Cœur d'Été":             {"coeur d'ete", "coeur-d-ete"},
		"AC/DC":                  {"ac/dc", "ac-dc"},
		"!!!":                    {"!!!", "groupe"},
	}
	for in, want := range cases {
		if got := Fold(in); got != want[0] {
			t.Errorf("Fold(%q) = %q, attendu %q", in, got, want[0])
		}
		if got := Slug(in); got != want[1] {
			t.Errorf("Slug(%q) = %q, attendu %q", in, got, want[1])
		}
	}
	names := []string{"Zoé", "élan", "Echo", "abri"}
	sort.Slice(names, func(i, j int) bool { return Less(names[i], names[j]) })
	if want := []string{"abri", "Echo", "élan", "Zoé"}; !reflect.DeepEqual(names, want) {
		t.Errorf("tri = %q, attendu %q", names, want)
	}
}

// --- 3.3 Regroupements ------------------------------------------------------

func groupSummary(groups []Group) map[string][]string {
	out := map[string][]string{}
	for _, g := range groups {
		out[g.Name] = titles(g.Songs)
	}
	return out
}

func TestChansonsDunArtiste(t *testing.T) {
	c, _ := load(t, map[string]string{
		"d/1.cho": "{title: Deux}\n{artist: Moi}",
		"d/2.cho": "{title: Un}\n{artist: Moi}",
		"d/3.cho": "{title: Autre}\n{artist: Lui}",
	})
	g, ok := c.Artist("moi")
	if !ok || g.Name != "Moi" || !reflect.DeepEqual(titles(g.Songs), []string{"Deux", "Un"}) {
		t.Errorf("groupe Moi inattendu : %+v", g)
	}
	var names []string
	for _, a := range c.Artists() {
		names = append(names, a.Name)
	}
	if !reflect.DeepEqual(names, []string{"Moi", "Lui"}) {
		t.Errorf("artistes = %q, attendu le plus fourni en tête", names)
	}
}

func TestArtistesParNombreDeChansons(t *testing.T) {
	c, _ := load(t, map[string]string{
		"d/1.cho": "{title: A}\n{artist: Zoé}",
		"d/2.cho": "{title: B}\n{artist: Zoé}",
		"d/3.cho": "{title: C}\n{artist: Bob}",
		"d/4.cho": "{title: D}\n{artist: Ana}",
		"d/5.cho": "{title: E}",
		"d/6.cho": "{title: F}",
		"d/7.cho": "{title: G}",
	})
	var names []string
	for _, a := range c.Artists() {
		names = append(names, a.Name)
	}
	if want := []string{"Zoé", "Ana", "Bob", UnknownArtistName}; !reflect.DeepEqual(names, want) {
		t.Errorf("artistes = %q, attendu %q", names, want)
	}
}

func TestChansonAPlusieursStyles(t *testing.T) {
	c, _ := load(t, map[string]string{
		"d/1.cho": "{title: Mixte}\n{meta: style folk}\n{meta: style rock}",
	})
	got := groupSummary(c.Styles())
	want := map[string][]string{"folk": {"Mixte"}, "rock": {"Mixte"}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("styles = %v, attendu %v", got, want)
	}
}

func TestGroupesSpeciaux(t *testing.T) {
	c, _ := load(t, map[string]string{
		"d/1.cho": "{title: Orpheline}",
		"d/2.cho": "{title: Rangée}\n{artist: Moi}\n{meta: style folk}",
	})
	artists, styles := c.Artists(), c.Styles()
	last := artists[len(artists)-1]
	if last.Name != UnknownArtistName || last.Slug != UnknownArtistSlug || !reflect.DeepEqual(titles(last.Songs), []string{"Orpheline"}) {
		t.Errorf("groupe artiste inconnu inattendu : %+v", last)
	}
	lastStyle := styles[len(styles)-1]
	if lastStyle.Name != NoStyleName || !reflect.DeepEqual(titles(lastStyle.Songs), []string{"Orpheline"}) {
		t.Errorf("groupe sans style inattendu : %+v", lastStyle)
	}
	if _, ok := c.Style(NoStyleSlug); !ok {
		t.Error("le groupe Sans style doit être accessible par son slug")
	}
}

func TestRegroupementInsensibleALaCasse(t *testing.T) {
	c, _ := load(t, map[string]string{
		"d/1.cho": "{title: A}\n{artist: moi}",
		"d/2.cho": "{title: B}\n{artist: Moi }",
	})
	artists := c.Artists()
	if len(artists) != 1 || len(artists[0].Songs) != 2 {
		t.Errorf("attendu un seul artiste avec deux chansons : %+v", groupSummary(artists))
	}
}

func TestPutMetAJourLesIndex(t *testing.T) {
	c, _ := load(t, map[string]string{"d/1.cho": "{title: A}\n{artist: Moi}"})
	c.Put(&chordpro.Song{ID: "2", Title: "B", Artist: "moi"})
	g, _ := c.Artist("moi")
	if c.Len() != 2 || len(g.Songs) != 2 {
		t.Errorf("Put n'a pas mis à jour les index : %d chansons, groupe %+v", c.Len(), g)
	}
}

// Toutes les partitions présentes doivent se charger : un fichier invalide
// ajouté dans songs/ fait échouer ce test. Les partitions ne sont pas suivies
// par git : sans dossier songs/ (clone neuf), le test est sauté.
func TestPartitionsDuDepot(t *testing.T) {
	dir := filepath.Join("..", "..", "songs")
	if _, err := os.Stat(dir); os.IsNotExist(err) {
		t.Skip("pas de dossier songs/")
	}
	files, err := filepath.Glob(filepath.Join(dir, "*", "*.cho"))
	if err != nil {
		t.Fatal(err)
	}
	var logs bytes.Buffer
	real, err := Load(dir, slog.New(slog.NewTextHandler(&logs, nil)))
	if err != nil {
		t.Fatal(err)
	}
	if real.Len() != len(files) {
		t.Errorf("%d fichiers .cho mais %d chansons chargées ; journal :\n%s", len(files), real.Len(), logs.String())
	}
	if strings.Contains(logs.String(), "invalide") {
		t.Errorf("les partitions du dépôt ne doivent produire aucun avertissement :\n%s", logs.String())
	}
}

// --- Accords invalides -------------------------------------------------------

func TestAccordsInvalidesJournalisesSansPerdreLaChanson(t *testing.T) {
	c, logs := load(t, map[string]string{
		"d/essai.cho": "{title: Essai}\n{key: Sol}\n[Gm]Un [Gx#]deux [Solm]trois [N.C.]quatre\n",
		"d/ok.cho":    "{title: Ok}\n[G]Un [C/E]deux\n",
	})
	if c.Len() != 2 {
		t.Fatalf("les deux chansons doivent rester chargées, obtenu %d", c.Len())
	}
	for _, want := range []string{"essai.cho", "Gx#", "Solm", "tonalité invalide"} {
		if !strings.Contains(logs, want) {
			t.Errorf("le journal devrait mentionner %q :\n%s", want, logs)
		}
	}
	if n := strings.Count(logs, "accord invalide"); n != 2 {
		t.Errorf("deux avertissements d'accord attendus, obtenu %d :\n%s", n, logs)
	}
	if strings.Contains(logs, "ok.cho") {
		t.Errorf("la chanson valide ne doit produire aucun avertissement :\n%s", logs)
	}
}

func TestRemoveRetireDesIndex(t *testing.T) {
	c, _ := load(t, map[string]string{
		"d/a.cho": "{title: A}\n{artist: Moi}\n{meta: style folk}",
		"d/b.cho": "{title: B}\n{artist: Moi}",
	})
	c.Remove("d/a")
	if _, ok := c.Song("d/a"); ok || c.Len() != 1 {
		t.Errorf("la chanson a doit avoir disparu : %v", titles(c.Songs()))
	}
	if g, _ := c.Artist("moi"); len(g.Songs) != 1 {
		t.Errorf("l'artiste ne doit plus compter qu'une chanson : %+v", g)
	}
	if _, ok := c.Style("folk"); ok {
		t.Error("un style vidé doit disparaître de la navigation")
	}
	c.Remove("d/inconnu") // sans effet
	if c.Len() != 1 {
		t.Error("retirer un identifiant inconnu ne doit rien changer")
	}
}

func TestFavoritesEnTete(t *testing.T) {
	c, _ := load(t, map[string]string{
		"d/1.cho": "{title: Avril}\n{artist: Moi}\n{meta: style folk}",
		"d/2.cho": "{title: ballade}\n{artist: Moi}\n{meta: style folk}",
		"d/3.cho": "{title: Été indien}\n{meta: favori}\n{artist: Moi}\n{meta: style folk}",
		"d/4.cho": "{title: Zèbre}\n{meta: favori}",
	})
	want := []string{"Été indien", "Zèbre", "Avril", "ballade"}
	if got := titles(c.Songs()); !reflect.DeepEqual(got, want) {
		t.Errorf("accueil : %q, attendu %q", got, want)
	}
	for name, get := range map[string]func(string) (Group, bool){"artiste": c.Artist, "style": c.Style} {
		slug := map[string]string{"artiste": "moi", "style": "folk"}[name]
		g, _ := get(slug)
		if got := titles(g.Songs); !reflect.DeepEqual(got, []string{"Été indien", "Avril", "ballade"}) {
			t.Errorf("%s : %q, favorite attendue en tête", name, got)
		}
	}
}

func TestRetraitEnFin(t *testing.T) {
	c, _ := load(t, map[string]string{
		"d/1.cho": "{title: Avril}\n{meta: retrait}\n{artist: Moi}",
		"d/2.cho": "{title: ballade}\n{artist: Moi}",
		"d/3.cho": "{title: Été indien}\n{meta: favori}\n{artist: Moi}",
		"d/4.cho": "{title: Zèbre}\n{artist: Moi}",
		"d/5.cho": "{title: Abricot}\n{meta: retrait}\n{artist: Moi}",
	})
	want := []string{"Été indien", "ballade", "Zèbre", "Abricot", "Avril"}
	if got := titles(c.Songs()); !reflect.DeepEqual(got, want) {
		t.Errorf("accueil : %q, attendu %q", got, want)
	}
	if g, _ := c.Artist("moi"); !reflect.DeepEqual(titles(g.Songs), want) {
		t.Errorf("artiste : %q, attendu %q", titles(g.Songs), want)
	}
}

func TestArtistDir(t *testing.T) {
	cases := map[string]string{
		"Guillaume de Machaut": "guillaume-de-machaut",
		"  ":                   UnknownArtistSlug,
		"":                     UnknownArtistSlug,
		"Style":                "style-2",
		"IA":                   "ia-2",
		"Séance":               "seance-2",
		"STATIC":               "static-2",
		"Artistes":             "artistes",
	}
	for in, want := range cases {
		if got := ArtistDir(in); got != want {
			t.Errorf("ArtistDir(%q) = %q, attendu %q", in, got, want)
		}
	}
}

func TestRacineEtNiveauxProfondsIgnores(t *testing.T) {
	c, _ := load(t, map[string]string{
		"racine.cho":           "{title: Racine}",
		"moi/a.cho":            "{title: A}",
		"moi/archives/d.cho":   "{title: D}",
		".corbeille/moi/c.cho": "{title: C}",
		"moi/.cache.cho":       "{title: Cachée}",
	})
	if c.Len() != 1 {
		t.Errorf("seule moi/a doit être chargée : %v", titles(c.Songs()))
	}
}

func TestBeforeSyncAppeleeEnTete(t *testing.T) {
	c, _ := load(t, nil)
	dir := c.Dir()
	c.SetBeforeSync(func() {
		os.MkdirAll(filepath.Join(dir, "moi"), 0o755)
		os.WriteFile(filepath.Join(dir, "moi", "rangee.cho"), []byte("{title: Rangée}"), 0o644)
	})
	if err := c.Sync(); err != nil {
		t.Fatal(err)
	}
	if _, ok := c.Song("moi/rangee"); !ok {
		t.Error("les fichiers rangés par BeforeSync doivent être lus dans la même synchronisation")
	}
}
