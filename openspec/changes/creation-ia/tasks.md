# Tasks

## 1. Vérifications préalables de l'API (quelques centimes)

- [x] 1.1 Vérifier sur OpenRouter, avec le modèle par défaut, la forme exacte des appels : outils, image en `data:`, `usage.cost`, extension `web` (forme de la réponse et des citations), PDF par `file-parser` (moteur `mistral-ocr`). Ajuster le design si une forme diffère

## 2. Configuration et socle

- [x] 2.1 Lecture du `.env` généralisée à plusieurs clés (variable d'environnement prioritaire) ; `OPENROUTER_API_KEY` et `OPENROUTER_MODEL` (par défaut `deepseek/deepseek-v4.1-flash`) passés au serveur ; modèle journalisé, jamais la clé ; tests
- [x] 2.2 `catalog.ArtistDir` : nom réservé `ia` (→ `ia-2`) ; tests

## 3. Paquet `internal/ia`

- [x] 3.1 Lecture de pages web : client protégé (`http`/`https` seulement, adresses IP publiques seulement, contrôlées à la connexion, redirections, 2 Mio, 15 s) ; tests sur le bouclage, le réseau privé, une redirection vers une adresse locale, un nom DNS local, une page trop grosse
- [x] 3.2 Extraction du texte avec `golang.org/x/net/html` : blocs, `data-chord(s)` → `[Accord]`, `pre`, titre et description, limite de taille ; tests sur une page synthétique au format courant des sites de partitions (pas de page réelle copiée dans le dépôt)
- [x] 3.3 Client OpenRouter : `chat/completions`, outils, images, fichiers, `usage.cost`, délai, erreurs traduites (401, 402, 429, 5xx) ; tests avec un faux service (`httptest`)
- [x] 3.4 Agent : consignes système, premier message (sources dans l'ordre, lien lu par le serveur, option mélodie, consigne), outils `lire_page`, `rechercher` (extension `web`, 3 au plus) et `rendre_partition`, boucle de 10 tours au plus, validation par `chordpro.Check` avec 2 corrections au plus, bloc ChordPro accepté sans appel d'outil, coût cumulé ; tests de scénarios avec le faux service
- [x] 3.5 Complétion des couplets : ajout de `{meta: synchro couplets}` et d'une remarque quand des couplets sont sans accords ; tests
- [x] 3.6 Tâches : création, étapes, résultat ou erreur, annulation, 4 minutes au plus, appartenance à la session, 2 tâches simultanées au plus, expiration après une heure ; tests

## 4. Pages et routes

- [x] 4.1 `GET /ia` (formulaire, tâches récentes, page d'explication sans clé), `POST /ia` (jeton, limites de 12 pièces, 25 Mio et texte, délai de lecture de 2 minutes, réponse JSON ou redirection), `GET /ia/{id}` (HTML qui se rafraîchit seul, ou JSON), `POST /ia/{id}/annuler` ; accès administrateur seulement ; tests Go
- [x] 4.2 Lien « Créer avec l'IA » dans le menu de l'administrateur, seulement si une clé est configurée ; tests
- [x] 4.3 `GET /nouvelle?ia={id}` : éditeur pré-rempli, encadré des remarques, sources et coût, `data-unsaved` pris en compte par `editor/ui.js` (protection de sortie) ; « Ouvrir quand même dans l'éditeur » après un échec de validation ; tests
- [x] 4.4 `static/ia.js` : prise de photo et ajout de fichiers, vignettes, ▲▼ et ✕, réduction des images (2000 px, JPEG à 85 %), envoi dans l'ordre affiché, suivi des étapes, annulation, formulaire conservé en cas d'erreur, ouverture de l'éditeur à la fin
- [x] 4.5 Styles de la page (téléphone d'abord, vignettes en grille, grands boutons, aucun défilement horizontal à 375 px) et mention de l'envoi des sources à un service tiers

## 5. Vérification

- [x] 5.1 `go test ./...` et `node --test`
- [x] 5.2 Chrome sans affichage, avec un faux service OpenRouter, à 375 et 1280 px : ajout de photos par le champ fichier, réordonnancement, retrait, envoi, étapes, annulation, erreur du service puis nouvel essai, résultat ouvert dans l'éditeur avec ses remarques, protection de sortie, enregistrement ; sans JavaScript (page de suivi)
- [x] 5.3 Essais réels avec la clé :
  - un lien vers une page de partition en ligne (« Lettre à France ») : accords de tous les couplets, métadonnées complétées, coût affiché ;
  - une photo de partition imprimée, prise par Chrome ;
  - un PDF ;
  - noter la qualité et le coût, et changer de modèle par défaut si le résultat est inutilisable (avec l'accord de l'administrateur)
- [x] 5.4 README : configuration (clé, modèle), usage de la page, coûts, confidentialité, ajout de la clé au `.env` du Pi

## Workflow follow-up

- Ajouter la clé au `.env` du Pi (avec l'accord de l'administrateur), déployer, essayer avec une vraie partition photographiée au téléphone.
- Archiver le changement après relecture.
