# Design

## Context

Aujourd'hui, `transpose.js` gère deux notations (américaine et française) et devine laquelle utiliser pour chaque chanson (`detectNotation`). Les fichiers de `songs/` ne sont pas homogènes : `o-clemens-maria.cho` est en français (`Solm`, `Rém`, `Dom(sol)`, `Fa4-3`), les trois autres en américain. Le modèle Go (`chordpro.Segment`, `chordpro.Beat`, `Song.Key`) transporte les accords sous forme de chaînes brutes, et les templates les exposent dans `data-chord` / `data-key`. Voir proposal.md pour la motivation et les specs `notation-accords`, `transposition` et `affichage-partition` pour le comportement.

## Goals / Non-Goals

**Goals:**
- Une notation unique dans les fichiers, donc aucune détection côté navigateur.
- Un pipeline clair dans le navigateur : analyser, transposer, traduire.
- Une validation au chargement qui signale toute écriture non conforme sans perdre la chanson.
- Un code de transposition et de traduction pur, testable avec `node --test`.

**Non-Goals:**
- Saisie ou import d'accords en français (l'éditeur du changement `edition-auth` produira la notation américaine).
- Notation des basses chiffrées et des polyaccords (`C6/9`), qui sont invalides pour l'instant.
- Réécriture automatique des fichiers : seule la migration de `o-clemens-maria.cho` est faite, une fois.

## Decisions

### D1. Les fichiers restent la notation américaine, l'analyse est écrite deux fois
Le serveur et le navigateur ont chacun besoin d'analyser un accord : le serveur pour valider et journaliser, le navigateur pour transposer et traduire. La grammaire est courte (une note, un suffixe en vocabulaire fermé, une basse), donc elle est implémentée dans les deux langages plutôt que partagée. La cohérence est assurée par un **jeu de cas commun** (un fichier JSON d'accords valides et invalides) lu par les tests Go et par les tests `node --test`.
- *Alternatives* : le serveur envoie l'accord déjà analysé en attributs (`data-root`, `data-suffix`, `data-bass`). Rejeté car le HTML devient plus lourd et que le navigateur doit de toute façon connaître la grammaire pour la tonalité.

### D2. Grammaire de l'accord : suffixe en vocabulaire fermé
Expression de référence : `^([A-G][#b]?)(suffixe)(/([A-G][#b]?))?$` où le suffixe n'est composé que des jetons `m`, `min`, `maj`, `M`, `dim`, `aug`, `sus`, `add`, `+`, `-`, `°`, `ø`, chiffres, `#`, `b`, parenthèses et virgules.
Un vocabulaire fermé est nécessaire pour rejeter les accords français : un suffixe libre lirait `Fa` comme F + « a » et `Dom` comme D + « om », et les transposerait silencieusement à tort. Avec ce vocabulaire, `Fa`, `Fam`, `Do`, `Dom`, `Sol`, `Mi`, `La`, `Si`, `Ré` sont tous invalides, sans aucune règle d'exception.
- *Alternatives* : suffixe libre. Rejeté pour la raison ci-dessus.

### D3. Pipeline d'affichage : analyser, transposer, traduire
Pour chaque élément portant `data-chord` (ou `data-key`) :

```
  canonique "Dm"   analyser     transposer(+2)   traduire(fr)
  data-chord  -->  (D, "m", -) -->  (E, "m", -) -->  "Mim"
```

La transposition travaille sur des hauteurs (0 à 11) et sur l'écriture finale choisie par la règle dièses/bémols. La traduction ne fait que remplacer le nom de note et recopier le suffixe. À chaque changement de décalage ou de notation, tout est recalculé depuis `data-chord` : aucune dérive n'est possible.

### D4. Règle dièses/bémols : famille de la tonalité d'arrivée, sinon table
- Avec `{key}` : la tonalité est transposée (hauteur + mode), la famille (dièses ou bémols) est lue dans une table de 12 + 12 entrées (spec `transposition`), puis appliquée à toutes les notes altérées, basses comprises.
- Sans `{key}` : table fixe par accord (majeurs Db Eb F# Ab Bb, mineurs C#m Ebm F#m G#m Bbm), la basse suivant la table des majeurs.
- Décalage nul : on affiche l'écriture du fichier telle quelle, sans normalisation.

La traduction en français ne touche jamais à ce choix : on transpose d'abord en notation américaine, on traduit ensuite.
- *Alternatives* : un bouton ♯/♭ manuel. Rejeté comme règle principale, mais il pourra s'ajouter plus tard par-dessus cette règle.

### D5. Validation côté serveur et marquage de l'accord invalide
Le chargement du catalogue valide chaque accord (segments, grilles) et la tonalité avec la grammaire de D2, et journalise un avertissement par accord invalide (fichier + accord). Le modèle ne perd rien : l'accord est conservé brut. Le template ajoute la classe `invalid` à l'élément correspondant et omet `data-chord`, ce qui le soustrait à la transposition et à la traduction côté navigateur. Le CSS le colore en rouge.
- *Alternatives* : refuser la chanson entière (comme pour un titre manquant). Rejeté, car une faute de frappe ne doit pas faire disparaître une partition.

### D6. Choix de la notation : `localStorage`, français par défaut
Deux boutons (FR / US) dans le bloc de transposition. Le choix est stocké sous une clé `localStorage` et lu au chargement de chaque page chanson ; en l'absence de valeur, le français est utilisé. Si `localStorage` est indisponible (navigation privée), le choix est conservé en mémoire pour la page. Le décalage n'est jamais mémorisé.
- *Alternatives* : un cookie ou un paramètre d'URL. Rejetés : le cookie est envoyé à chaque requête sans utilité, et le paramètre complique les liens.

### D7. Sans JavaScript : notation américaine
Le serveur n'écrit que les accords canoniques. Sans JavaScript, la page reste lisible en notation américaine (spec `notation-accords`). Le bloc de contrôle reste masqué (`hidden`) comme aujourd'hui.

### D8. Migration de `o-clemens-maria.cho`
La version d'origine est d'abord commitée dans git, qui sert de sauvegarde. Conversion par un script jetable, non conservé, puis relecture de `git diff` : Sol→G, Ré→D, Mi→E, Fa→F, La→A, Si→B, `Solm`→`Gm`, `Dom`→`Cm`, suffixes conservés (`Fa4-3`→`F4-3`, `Sib4-3`→`Bb4-3`, `Dom6`→`Cm6`), basse `(fa)`→`/F`, y compris dans les commentaires d'en-tête du fichier qui citent des accords (`Sib4`, `Sib`).

## Risks / Trade-offs

- [Vocabulaire de suffixes trop étroit : un suffixe légitime est rejeté] → L'accord s'affiche en rouge avec un avertissement précis, et le vocabulaire s'élargit en ajoutant un jeton dans les deux implémentations et dans le jeu de cas commun.
- [Deux analyseurs (Go et JS) qui divergent] → Jeu de cas partagé dans les tests des deux côtés (D1).
- [Sans JavaScript, les lecteurs francophones voient la notation américaine] → Accepté explicitement : la traduction se fait côté navigateur.
- [Transposer avec la table fixe peut donner un accord peu usuel dans une tonalité non déclarée] → Déclarer `{key}` dans la chanson corrige le choix. Documenté dans le README.
- [`C6/9`, `Cmaj7/9` et autres polyaccords sont invalides] → Hors périmètre, signalés en rouge ; à traiter si le besoin apparaît.

## Migration Plan

1. Migrer `songs/o-clemens-maria.cho` (D8), le valider avec le nouveau code, puis seulement après supprimer l'ancien code de détection.
2. Sur le Pi : remplacer le binaire et le dossier `songs/`. Aucune donnée externe n'est concernée.
3. Retour arrière : réinstaller l'ancien binaire et restaurer `o-clemens-maria.cho` avec `git checkout <commit> -- songs/o-clemens-maria.cho`, la migration étant dans un commit séparé.
