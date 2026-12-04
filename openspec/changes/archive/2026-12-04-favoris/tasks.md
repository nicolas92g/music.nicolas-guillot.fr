# Tasks

## 1. Modèle et fichier

- [x] 1.1 Lire `{meta: favori}` (`Song.Favorite`) et écrire `chordpro.SetFavorite(text, fav)` ; vérifier par des tests (lecture, ajout après le titre, retrait, idempotence, autres lignes et commentaires inchangés, variantes de casse et d'espaces)
- [x] 1.2 Trier les favorites en tête dans le catalogue (liste et regroupements) ; vérifier par des tests reprenant les scénarios de la spec `navigation`
- [x] 1.3 Écrire `store.SetFavorite` (lecture sous verrou, aucune écriture si inchangé, écriture atomique) ; vérifier par des tests

## 2. Interface

- [x] 2.1 Ajouter la route `POST /chanson/{id}/favori` (session, jeton, état explicite, retour validé avec ancre, mise à jour du catalogue) ; vérifier par des tests `httptest` (ajout, retrait, 403 sans session ou sans jeton, 404 si édition désactivée ou chanson absente, retour vers un autre site refusé)
- [x] 2.2 Afficher les étoiles (bouton pour l'administrateur, étoile jaune décorative pour les visiteurs) dans les listes et sur la page chanson, avec leurs styles ; vérifier par des tests de rendu et dans le navigateur à 360 px (thèmes clair et sombre)

- [x] 2.3 Placer l'étoile à droite (listes et page chanson) et basculer le favori sans rechargement (`favorite.js`, réponse JSON, repli sans JavaScript) ; vérifier par des tests `httptest` (réponse JSON, redirection sans JavaScript) et dans le navigateur (aucune navigation, étoile mise à jour, état persistant après rechargement, fonctionnement JavaScript désactivé)

## 3. Documentation et vérification

- [x] 3.1 Documenter `{meta: favori}` et les étoiles dans le README ; vérifier l'exemple
- [x] 3.2 Vérification d'ensemble : `go test ./...`, `node --test`, parcours navigateur (ajout depuis la liste, ordre, retrait depuis la page chanson, vue visiteur)

## Workflow follow-up

- Archiver le changement après relecture (`/openspec-archive-change`).
