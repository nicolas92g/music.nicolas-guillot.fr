# Tasks

## 1. Synchronisation du catalogue

- [x] 1.1 Écrire `Catalog.Sync` (comparaison date et taille, relecture des seuls fichiers modifiés, retrait des disparus, application groupée avec un seul recalcul des index, dernière version valide conservée) et faire reposer `Load` dessus ; vérifier par des tests (ajout, modification, suppression, renommage, fichier devenu invalide puis corrigé, avertissement non répété, `.corbeille` et `.tmp` ignorés) et par les tests existants du catalogue

## 2. Surveillance du dossier

- [x] 2.1 Écrire `Catalog.Watch` : inotify sous Linux avec regroupement des événements (200 ms), repli sur une vérification toutes les 5 s, arrêt par contexte ; vérifier par des tests (ajout, modification par renommage atomique, suppression détectés en moins de 2 s ; repli périodique ; arrêt propre)
- [x] 2.2 Démarrer la surveillance avec le serveur dans `cmd/partitions` ; vérifier en lançant le serveur et en ajoutant, modifiant et supprimant un fichier à la main

## 3. Documentation et vérification

- [x] 3.1 Mettre à jour le README (plus de redémarrage après modification manuelle ou restauration, limite des partages réseau) ; vérifier que les commandes documentées sont exactes
- [x] 3.2 Vérification d'ensemble : `go test ./...`, `node --test`, et parcours avec le serveur réel (copie, modification dans un éditeur, renommage, suppression, restauration depuis la corbeille)

## Workflow follow-up

- Archiver le changement après relecture (`/openspec-archive-change`).
