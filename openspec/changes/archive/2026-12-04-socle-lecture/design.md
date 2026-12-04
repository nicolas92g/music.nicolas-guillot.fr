# Design

## Context

Le projet part de zéro (voir proposal.md, section Why). Contraintes qui orientent l'approche :

- **Matériel cible** : Raspberry Pi 3 (1 Go de RAM, CPU ARM modeste), qui doit servir le site sans effort.
- **Exposition sur Internet** prévue : le serveur sera placé derrière un reverse proxy HTTPS (Caddy). Ce changement ne configure pas cette partie.
- **Suite prévue** : le changement `edition-auth` ajoutera l'édition en ligne et l'authentification. Les choix faits ici doivent l'accueillir sans refonte, notamment le modèle de chanson réutilisé par l'éditeur et l'index mis à jour lors d'un enregistrement.
- Le comportement attendu est décrit dans les specs `format-partition`, `affichage-partition`, `transposition` et `navigation`.

## Goals / Non-Goals

**Goals:**
- Un binaire Go unique, sans dépendance d'exécution, qui contient templates, CSS et JS.
- Des pages rendues côté serveur, lisibles même sans JavaScript. Seule la transposition nécessite JS.
- Un modèle de chanson en mémoire assez riche pour servir à la fois au rendu HTML et, plus tard, à l'éditeur.
- Une empreinte mémoire de quelques dizaines de Mo au plus pour quelques centaines de chansons.

**Non-Goals:**
- Prise en charge complète de ChordPro : seul le sous-ensemble décrit dans `format-partition` est géré.
- Rechargement à chaud des fichiers modifiés à la main : un redémarrage suffit (voir la spec `navigation`).
- Export PDF, mode impression, recherche plein texte et défilement automatique.
- Configuration HTTPS, exposition réseau et sauvegardes.

## Decisions

### D1. Serveur HTTP : bibliothèque standard Go (`net/http`)
Le routeur de `net/http` (Go 1.22 et plus) gère les motifs avec paramètres (`GET /chanson/{id}`), ce qui suffit pour une dizaine de routes.
- *Alternatives* : Gin, Echo ou Chi. Ils sont rejetés car ils ajoutent des dépendances sans bénéfice à cette échelle.

### D2. Rendu côté serveur avec `html/template`, ressources embarquées avec `embed`
Les templates, le CSS et le JS sont embarqués dans le binaire via `//go:embed`. `html/template` échappe automatiquement le contenu, ce qui protège des injections HTML venant des fichiers `.cho`, un point qui comptera dès que l'édition en ligne existera.
- *Alternatives* : une SPA (React ou autre) avec une API JSON. Elle est rejetée parce qu'elle impose une étape de build, des pages plus lourdes et qu'elle ne fonctionne pas sans JS.

### D3. Les fichiers `.cho` sont la source de vérité, avec un index en mémoire
Au démarrage, le serveur lit tout le dossier `songs/`, parse chaque fichier et construit un catalogue en mémoire : chansons par identifiant, plus des index par artiste et par style. Les requêtes sont servies uniquement depuis la mémoire. Le catalogue est protégé par un `sync.RWMutex`, et il expose une opération « remplacer une chanson » que `edition-auth` utilisera après un enregistrement.
- *Alternatives* : SQLite, rejeté car il fait double emploi avec les fichiers et complique l'édition manuelle et la sauvegarde. Une relecture du disque à chaque requête est aussi rejetée : c'est plus lent sur la carte SD sans rien apporter.

### D4. Parseur ChordPro écrit à la main, ligne par ligne
Le parseur produit le modèle suivant :

```
Song
  ID, Title, Artist, Styles[], Capo, Key
  Blocks[]                       (dans l'ordre du fichier)
    Section { Kind: verse|chorus|bridge|none, Label, Lines[] }
      Line  { Segments[] }
        Segment { Chord (peut être vide), Text }
    Grid    { Label, Measures[] { Chords[] } }
    Comment { Text }
```

Une ligne `Quand le so[Em]leil` devient les segments `{"", "Quand le so"}` et `{"Em", "leil"}`. La directive `{chorus}` est résolue au moment du parsing, par une copie du dernier refrain, si bien que le rendu n'a pas à la connaître.
- *Alternatives* : une bibliothèque ChordPro existante. Rejetée parce qu'aucune n'est assez établie en Go, et que le sous-ensemble visé tient en quelques centaines de lignes faciles à tester.

### D5. Rendu « segments en blocs » pour l'alignement des accords
Chaque segment est rendu comme un bloc inline à deux étages, l'accord au-dessus et le texte en dessous :

```html
<span class="seg"><span class="ch" data-chord="Em">Em</span><span class="ly">leil</span></span>
```

L'alignement ne dépend donc ni d'une police à chasse fixe ni d'espaces. Pour éviter qu'un retour à la ligne coupe un mot entre deux segments (« so » / « leil »), les segments d'un même mot sont regroupés dans un conteneur insécable (`white-space: nowrap`). Un segment dont l'accord est plus large que son texte reçoit une largeur minimale, ce qui empêche les accords rapprochés de se chevaucher. Les grilles sont rendues comme une rangée de cellules de mesure.
- *Alternatives* : deux lignes en police à chasse fixe (accords, puis paroles). Rejetée parce qu'elle casse au retour à la ligne sur mobile et impose une police à chasse fixe.

### D6. Transposition en JavaScript, toujours recalculée depuis l'accord d'origine
Chaque accord affiché porte son nom d'origine dans `data-chord`, et la tonalité porte le sien dans `data-key`. À chaque changement de décalage, le script recalcule tous les accords **à partir de l'original** plutôt qu'à partir de l'affichage courant. Ainsi, aucune erreur ne s'accumule, et la préférence pour les bémols (spec `transposition`) reste fidèle au fichier. La logique pure (analyser un accord et le transposer) vit dans un module ES séparé (`transpose.js`), testable avec `node --test` sans outillage supplémentaire. Le capo n'a pas d'attribut `data-*` et n'est jamais touché.
La notation (française ou anglo-saxonne) est détectée **une fois par chanson** à partir de tous ses accords, et non accord par accord. Seul ce contexte permet de lever l'ambiguïté entre `Fa4` (Fa sus4 en français) et `Fadd9` (F add9 en anglais), ou entre `Do` et un D suivi d'un « o ». La basse française `(sol)` est reconnue comme `/G`, et son écriture est conservée.
- *Alternatives* : transposer côté serveur (`?t=2`). Rejetée parce qu'elle impose un rechargement de page, ce qu'exclut la spec.

### D7. Tri et regroupement insensibles aux accents sans dépendance externe
Le tri ignore casse et accents, et le regroupement ignore casse et espaces. Une petite fonction de normalisation suffit : passage en minuscules, suppression des espaces aux extrémités et table de correspondance des lettres accentuées du français (é→e, ç→c, etc.). Cela évite d'importer `golang.org/x/text` pour un besoin limité.

### D8. Organisation du code et configuration

```
cmd/partitions/main.go     point d'entrée, options, démarrage
internal/chordpro/         parseur + modèle (tests unitaires)
internal/catalog/          chargement du dossier, index, normalisation
internal/web/              handlers, templates/, static/ (embarqués)
songs/                     partitions (hors binaire)
```

La configuration passe par des options en ligne de commande : `-addr` (par défaut `127.0.0.1:8080`, pour une écoute locale derrière Caddy) et `-songs` (par défaut `./songs`).

## Risks / Trade-offs

- [Le parseur maison diverge de ChordPro sur des cas limites] → Tests unitaires couvrant chaque scénario de `format-partition`. Les directives inconnues sont ignorées plutôt que de provoquer une erreur.
- [Un mot très long avec accords dépasse la largeur d'un téléphone] → Cas rare. Le conteneur insécable autorise un débordement interne en dernier recours, sans défilement de la page entière.
- [L'index en mémoire n'est pas à jour après une modification manuelle] → C'est assumé (redémarrage requis, voir la spec `navigation`). `edition-auth` mettra l'index à jour à chaque enregistrement fait depuis le site.
- [La normalisation d'accents maison est incomplète pour d'autres langues] → Suffisante pour un usage français et anglais, et extensible en complétant la table.
- [Écritures sur carte SD] → Ce changement ne fait aucune écriture : il ne lit qu'au démarrage.

## Migration Plan

Premier déploiement, donc rien à migrer :
1. Compiler en croisé : `GOOS=linux GOARCH=arm64 go build ./cmd/partitions`, ou `GOARCH=arm GOARM=7` pour un OS 32 bits.
2. Copier le binaire et le dossier `songs/` sur le Pi.
3. Installer un service systemd qui lance le binaire au démarrage.
4. Retour arrière : arrêter le service. Aucune donnée n'est modifiée.

## Open Questions

- Le Pi tourne-t-il sous un OS 32 ou 64 bits ? Cela détermine seulement la commande de compilation, à vérifier au déploiement.
