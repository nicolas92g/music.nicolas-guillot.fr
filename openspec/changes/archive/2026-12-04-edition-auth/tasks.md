# Tasks

## 1. Mot de passe et configuration

- [x] 1.1 Ajouter les dépendances `golang.org/x/crypto` (bcrypt) et `golang.org/x/term` ; vérifier que `go mod tidy` et `go build ./...` réussissent
- [x] 1.2 Écrire la sous-commande `partitions hash-password` (lecture sans affichage, double saisie, refus sous 12 caractères, bcrypt coût 12) ; vérifier par un test unitaire de la fonction de validation et du haché produit (vérifiable par bcrypt)
- [x] 1.3 Ajouter l'option `-password-file` et le chargement du haché (absent, illisible ou invalide : édition désactivée et avertissement journalisé) ; vérifier par des tests sur un fichier valide, absent et corrompu

## 2. Authentification (`authentification`)

- [x] 2.1 Créer `internal/auth` : sessions en mémoire (jeton de 32 octets, expiration à 30 jours, jeton CSRF par session, invalidation, purge) ; vérifier par des tests unitaires (création, lecture, expiration simulée, déconnexion)
- [x] 2.2 Écrire la limitation des tentatives (5 échecs en 15 minutes, puis blocage de 15 minutes, plafond de 10 000 adresses) et la détermination de l'adresse IP (dernier `X-Forwarded-For` seulement depuis le bouclage) ; vérifier par des tests unitaires avec une horloge injectée, y compris l'en-tête falsifié
- [x] 2.3 Écrire la validation du paramètre `suivant` (chemins locaux uniquement) ; vérifier par un test refusant `//exemple.org`, `/\exemple.org` et `https://exemple.org`

## 3. Fichiers et catalogue (`edition-partition`)

- [x] 3.1 Ajouter `catalog.Remove(id)` ; vérifier par un test que la chanson disparaît de la liste et des regroupements
- [x] 3.2 Créer `internal/store` : `Read` (texte et version SHA-256) et `Save` atomique avec contrôle de version et option `forcer` ; vérifier par des tests (enregistrement normal, conflit refusé, conflit forcé, dossier en lecture seule laissant l'ancien fichier intact, aucun `.tmp` restant)
- [x] 3.3 Écrire `Create` (identifiant issu du titre, suffixes `-2`, `-3`, création `O_EXCL`) et `Trash` (déplacement vers `.corbeille/` horodaté) ; vérifier par des tests (« Été indien » donne `ete-indien` puis `ete-indien-2`, et le fichier se retrouve bien dans la corbeille)
- [x] 3.4 Écrire la validation d'un texte (titre, accords, tonalité, indication de notation américaine pour un accord français) ; vérifier par des tests sur `[Gx#]`, `[Solm]`, une tonalité invalide et un titre manquant

## 4. Pages et routes (`authentification`, `edition-partition`)

- [x] 4.1 Écrire les pages de connexion et de déconnexion, avec l'intergiciel `requireAdmin` (redirection pour les `GET`, 403 pour les `POST`), le contrôle CSRF et les réponses 404 quand l'édition est désactivée ; vérifier par des tests `httptest` couvrant chaque scénario de la spec `authentification`
- [x] 4.2 Écrire l'éditeur (`GET` et `POST /chanson/{id}/modifier`) : texte exact du fichier, validation, conflit avec « Enregistrer quand même », limite de 256 Kio, redirection et index à jour ; vérifier par des tests `httptest` couvrant les scénarios correspondants de `edition-partition`
- [x] 4.3 Écrire la création (`/nouvelle`, avec modèle pré-rempli) et la suppression (page de confirmation, puis corbeille et `Remove`) ; vérifier par des tests `httptest` (nouvel identifiant, suffixe, 404 après suppression)
- [x] 4.4 Afficher les liens selon la connexion (Modifier, Supprimer, Nouvelle chanson, Déconnexion, Connexion à droite de l'en-tête) et styliser l'éditeur ; vérifier par des tests (visiteur sans lien, administrateur avec liens) et dans le navigateur à 360 px

## 5. Déploiement et documentation

- [x] 5.1 Mettre à jour le README : génération du haché, fichier `.env` lu par défaut (option `-password-file`), unité systemd avec `ReadWritePaths`, corbeille et restauration ; vérifier que les commandes documentées fonctionnent en local

## 6. Vérification d'ensemble

- [x] 6.1 Parcours complet dans un navigateur sans fenêtre : connexion, création, modification visible immédiatement dans la navigation, conflit entre deux onglets, suppression, déconnexion, puis 403 avec l'ancien cookie ; `go test ./...` et `node --test` doivent passer

## Workflow follow-up

- Archiver le changement après relecture (`/openspec-archive-change`).
- Changements suivants prévus : `editeur-visuel`, puis `import-partitions`.
