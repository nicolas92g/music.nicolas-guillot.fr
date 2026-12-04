# Tasks

## 1. Archive

- [x] 1.1 Écrire la sous-commande `partitions sauvegarde` (zip du dossier, `.corbeille` comprise, temporaires exclus, écriture atomique) ; vérifier par des tests (contenu exact, chemins, exclusion, dossier introuvable sans zip créé) et en ouvrant un zip produit avec `unzip`

## 2. Script et minuteur

- [x] 2.1 Écrire `deploy/sauvegarde.sh` (zip du jour, envoi rclone, conservation de 7 localement et à distance seulement après un envoi réussi) ; vérifier avec un `rclone` simulé sur un dossier local : première sauvegarde, huitième jour, autres fichiers préservés, échec d'envoi sans suppression
- [x] 2.2 Écrire `deploy/partitions-sauvegarde.service` et `.timer` ; vérifier avec `systemd-analyze verify` et `systemd-analyze calendar`

## 3. Documentation et vérification

- [x] 3.1 Documenter dans le README l'installation de rclone, la liaison à Google Drive, l'activation, la vérification et la restauration ; vérifier les commandes locales
- [x] 3.2 Vérification d'ensemble : `go test ./...`, `node --test`, `bash -n` sur le script

## Workflow follow-up

- Archiver le changement après relecture (`/openspec-archive-change`).
