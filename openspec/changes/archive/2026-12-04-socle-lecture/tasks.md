# Tasks

## 1. Mise en place du projet

- [x] 1.1 Initialiser le module Go (`go.mod`) et créer l'arborescence `cmd/partitions/`, `internal/chordpro/`, `internal/catalog/`, `internal/web/` et `songs/` ; vérifier que `go build ./...` réussit
- [x] 1.2 Ajouter dans `songs/` trois partitions d'exemple originales couvrant capo, grille, refrain rappelé, section sans accords, accords en bémol et chanson sans style ; vérifier qu'elles sont présentes et servent de jeu d'essai

## 2. Parseur ChordPro (`format-partition`)

- [x] 2.1 Définir le modèle (Song, Section, Line, Segment, Grid, Comment) dans `internal/chordpro` ; vérifier que `go build ./...` réussit
- [x] 2.2 Parser les métadonnées (`title`/`t`, `artist`, `capo`, `key`, `meta: style`, styles multiples) ; vérifier avec des tests unitaires couvrant les scénarios « Métadonnées complètes », « Plusieurs styles » et « Métadonnées facultatives absentes »
- [x] 2.3 Découper les lignes de paroles en segments accord + texte, y compris l'accord en fin de ligne et les lignes sans accord ; vérifier avec des tests unitaires sur `Quand le so[Em]leil` et `...[D]`
- [x] 2.4 Parser les sections (verse, chorus, bridge et leurs abréviations, avec libellé) et les lignes hors section ; vérifier avec des tests unitaires
- [x] 2.5 Parser les grilles (`sog`/`eog`, mesures `|`, prolongation `.`) ; vérifier avec un test unitaire sur `| G . . . | Em . . . |`
- [x] 2.6 Gérer `{chorus}` (copie du dernier refrain, ignoré s'il n'y en a pas), `{comment}`/`{c}`, les lignes `#` et les directives inconnues ; vérifier avec des tests unitaires
- [x] 2.7 Renvoyer une erreur pour un fichier sans titre ; vérifier avec un test unitaire et `go test ./internal/chordpro/...`

## 3. Catalogue en mémoire (`navigation`, `format-partition`)

- [x] 3.1 Charger tous les `.cho` du dossier (en ignorant les autres extensions), dériver l'identifiant du nom de fichier, et journaliser puis exclure les fichiers invalides ; vérifier avec un test sur un dossier temporaire contenant `a.cho`, `b.cho`, `notes.txt` et un fichier sans titre
- [x] 3.2 Écrire la normalisation (casse, espaces, accents français) et le tri ; vérifier avec un test unitaire donnant l'ordre « Avril », « ballade », « Été indien »
- [x] 3.3 Construire les index par artiste et par style (avec « Artiste inconnu » et « Sans style », regroupement insensible à la casse, styles multiples), le tout protégé par un `RWMutex` ; vérifier avec des tests unitaires reprenant les scénarios de la spec `navigation`

## 4. Serveur web et pages (`affichage-partition`, `navigation`)

- [x] 4.1 Écrire `main.go` : options `-addr` et `-songs`, chargement du catalogue, démarrage de `net/http`, ressources embarquées via `embed` ; vérifier que `go run ./cmd/partitions` démarre et journalise le nombre de chansons chargées
- [x] 4.2 Créer le layout HTML et le CSS de base (lisible sur mobile, sans framework) ; vérifier que `/static/style.css` est servi
- [x] 4.3 Écrire la page chanson `GET /chanson/{id}` (titre, artiste, styles, capo, tonalité, sections libellées, refrain distinct, grilles, commentaires) et la réponse 404 ; vérifier avec des tests `httptest` (présence de « Capo 2 », absence de capo, statut 404)
- [x] 4.4 Écrire le rendu des segments (bloc accord/texte, groupe insécable par mot, largeur minimale pour les accords rapprochés, attributs `data-chord` et `data-key`) ; vérifier dans un navigateur, à 360 px de large, que les accords restent au-dessus de leur lettre sans défilement horizontal ni chevauchement
- [x] 4.5 Écrire les pages `/` (toutes les chansons), `/artistes`, `/artiste/{nom}`, `/styles` et `/style/{nom}` avec les compteurs ; vérifier avec des tests `httptest` sur le jeu d'essai

## 5. Transposition (`transposition`)

- [x] 5.1 Écrire le module `static/transpose.js` (analyse d'un accord, transposition de la fondamentale et de la basse, règle bémols/dièses, accords non reconnus inchangés) ; vérifier avec `node --test` sur F#m7 +2 → G#m7, C/E +2 → D/F#, Bb +1 → B, Eb +3 → Gb, A +1 → A# et N.C. inchangé
- [x] 5.2 Ajouter à la page chanson les boutons -1, +1 et réinitialiser, avec l'affichage du décalage (ramené entre -11 et +11), le recalcul depuis `data-chord` et `data-key`, et le capo intact ; vérifier dans le navigateur que douze « +1 » ramènent au fichier d'origine, que le capo ne change pas et que le rechargement remet à zéro
- [x] 5.3 Vérifier que la page chanson reste entièrement lisible avec JavaScript désactivé (seules les commandes de transposition sont inactives)

## 6. Déploiement et vérification d'ensemble

- [x] 6.1 Rédiger un `README.md` (format des partitions, lancement local, compilation croisée arm64/arm, service systemd d'exemple) ; vérifier que la commande de compilation croisée documentée produit un binaire ARM (`file partitions`)
- [x] 6.2 Vérification d'ensemble : lancer le binaire sur le jeu d'essai, parcourir accueil → artiste → chanson → style, transposer, puis ajouter un `.cho`, redémarrer et vérifier que la nouvelle chanson apparaît ; `go test ./...` et `node --test` doivent passer

## 7. Notation française et première vraie chanson (`transposition`)

- [x] 7.1 Étendre `transpose.js` : notation française (Do à Si, # et b, basse `/Mi` ou `(mi)`), détection de la notation par chanson, rendu dans la notation d'origine ; vérifier avec `node --test` sur Solm +2 → Lam, Sib4-3 +1 → Si4-3, Mib +3 → Solb, Dom(sol) +2 → Rém(la), chanson [Solm, Fa4] +2 → [Lam, Sol4] et chanson [Fadd9, C] +2 → [Gadd9, D]
- [x] 7.2 Brancher la détection de notation dans `song.js` (accords et tonalité de la page) ; vérifier dans le navigateur qu'une chanson française transposée reste en notation française et que les chansons anglo-saxonnes sont inchangées
- [x] 7.3 Ajouter `songs/o-clemens-maria.cho` (refrain, 4 couplets avec rappel du refrain, coda) en reprenant fidèlement la partition PDF fournie ; vérifier que chaque accord tombe sur la même syllabe que dans le PDF et que la page s'affiche sans problème à 360 px

## Workflow follow-up

- Archiver le changement (`/openspec-archive-change`) une fois l'implémentation relue et validée.
- Enchaîner sur le changement `edition-auth`.
