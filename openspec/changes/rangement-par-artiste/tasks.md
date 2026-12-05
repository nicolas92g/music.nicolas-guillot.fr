# Tasks

## 1. Catalogue

- [ ] 1.1 `catalog.ArtistDir(artiste)` (slug, `_inconnu`, noms réservés suffixés `-2`) avec tests
- [ ] 1.2 `Sync` à deux niveaux : identifiant `dossier/nom`, racine et dossiers cachés ignorés, niveaux profonds ignorés ; crochet optionnel `BeforeSync` appelé en tête de `Sync` ; tests du catalogue et de la synchronisation adaptés
- [ ] 1.3 inotify : surveillance de chaque sous-dossier après chaque `Sync`, repli seulement si la racine disparaît ; test d'un fichier ajouté dans un dossier d'artiste créé à chaud

## 2. Magasin

- [ ] 2.1 Identifiants `dossier/nom` (validation à deux segments, chemins) ; `Create` dans le dossier de l'artiste avec suffixe dans ce dossier
- [ ] 2.2 `Save` renvoie le nouvel identifiant et déplace le fichier si l'artiste a changé (lien + suppression, suffixe si pris, dossier vide retiré)
- [ ] 2.3 Corbeille `.corbeille/<dossier>/<nom>-<date>.cho`
- [ ] 2.4 `Tidy` : range les fichiers de la racine et des mauvais dossiers, laisse les invalides, retire les dossiers vides, renvoie déplacés et ignorés ; tests (migration, mauvais dossier, nom pris, invalide, contenu identique)

## 3. Site

- [ ] 3.1 Second routeur pour `/{artiste}/{titre}` et ses pages `modifier`, `supprimer`, `favori` ; redirection 301 de `/chanson/{id}` (unique) sinon 404
- [ ] 3.2 Templates et redirections : liens `/{{.ID}}`, retour après enregistrement vers le nouvel identifiant (catalogue mis à jour : ancien retiré, nouveau ajouté)
- [ ] 3.3 `main` : `Tidy` au démarrage (journal des déplacements et des fichiers ignorés), `BeforeSync` branché sur `Tidy`
- [ ] 3.4 Tests web adaptés (pages, édition, favoris, authentification) et nouveaux : changement d'artiste, ancienne URL

## 4. Déploiement et documentation

- [ ] 4.1 `deployer.sh` : comptage des partitions copiées sur deux niveaux
- [ ] 4.2 README : organisation de `songs/`, rangement automatique, retour à plat en cas de retour arrière

## 5. Vérification

- [ ] 5.1 `go test ./...` et `node --test`
- [ ] 5.2 Test réel sur une copie de `songs/` : démarrage, 142 chansons rangées, contenus identiques (sommes de contrôle), anciennes URL redirigées, changement d'artiste dans l'éditeur

## Workflow follow-up

- Faire une sauvegarde manuelle sur le Pi puis déployer.
- Archiver le changement après relecture (`/openspec-archive-change`).
