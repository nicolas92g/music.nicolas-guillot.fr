# Proposal

## Why

Les partitions de guitare (paroles + accords) n'ont aujourd'hui aucun lieu de consultation centralisé. Un site personnel léger, hébergeable sur un Raspberry Pi 3 et accessible depuis Internet, permettrait de les consulter partout. Ce premier changement pose le socle en lecture seule : le format de stockage, l'affichage, la transposition et la navigation. L'édition en ligne viendra dans un changement ultérieur (`edition-auth`).

## What Changes

- Nouveau serveur web en Go, distribué sous la forme d'un binaire unique. Templates, CSS et JS y sont embarqués. Il fonctionne sur un Raspberry Pi 3 sans autre dépendance d'exécution.
- Stockage des partitions sous forme de fichiers ChordPro (`.cho`), un fichier par chanson, dans un dossier `songs/`. Ces fichiers sont la source de vérité.
- Support d'un sous-ensemble de ChordPro : métadonnées (titre, artiste, style, capo, tonalité), sections (couplet, refrain, etc.), accords placés dans les paroles, sections de paroles seules et grilles d'accords seuls (intro, pont instrumental), rappel du refrain.
- Page chanson affichant les accords au-dessus des paroles, alignés sur la lettre où ils tombent, y compris sur mobile.
- Affichage du capo à titre informatif : il signale que les accords écrits sont des formes à jouer avec capo.
- Transposition des accords par demi-tons dans le navigateur, sans recharger la page. Le capo n'est jamais modifié par la transposition.
- Pages de navigation : liste des chansons, regroupement par artiste et par style.

Hors périmètre de ce changement : édition en ligne, authentification, pré-remplissage des accords par syllabes, configuration HTTPS et exposition sur Internet (Caddy, redirection de port).

## Capabilities

### New Capabilities
- `format-partition` : le format ChordPro accepté pour une partition, ce qui en est extrait (métadonnées, sections, accords) et le comportement face aux fichiers invalides.
- `affichage-partition` : le rendu d'une chanson à l'écran, avec les accords au-dessus des paroles, les sections, les grilles d'accords et l'indication du capo.
- `transposition` : la transposition des accords affichés par demi-tons, ses règles de notation (dièses/bémols) et son indépendance vis-à-vis du capo.
- `navigation` : la découverte des chansons via la liste complète et les regroupements par artiste et par style.

### Modified Capabilities
<!-- Aucune : premier changement du projet. -->

## Impact

- Nouveau projet Go (module, serveur HTTP, parseur ChordPro, templates HTML), limité à la bibliothèque standard de Go et donc sans dépendance externe.
- Front-end en HTML, CSS et JavaScript sans framework ni étape de build.
- Nouveau dossier `songs/` contenant les fichiers `.cho`.
- Déploiement : compilation croisée pour ARM, copie du binaire et du dossier `songs/` sur le Pi, et service systemd.
