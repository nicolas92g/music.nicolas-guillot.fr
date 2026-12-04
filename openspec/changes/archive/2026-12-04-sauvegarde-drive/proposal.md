# Proposal

## Why

Les partitions ne sont plus suivies par git : le dossier `songs/` du Raspberry Pi est leur seul exemplaire. Une carte SD qui lâche ou une fausse manipulation suffirait à tout perdre. Il faut une sauvegarde automatique, régulière, sur un autre support : Google Drive.

## What Changes

- Nouvelle sous-commande `partitions sauvegarde` : crée un zip daté du dossier des partitions (corbeille comprise, fichiers temporaires exclus), de façon atomique, sans dépendre de l'outil `zip`.
- Nouveau script `deploy/sauvegarde.sh` : crée le zip du jour, l'envoie sur Google Drive avec `rclone`, et ne garde que les 7 zips les plus récents, sur le Pi comme sur Drive.
- Unités systemd `partitions-sauvegarde.service` et `.timer` : une sauvegarde chaque nuit, rattrapée au démarrage si le Pi était éteint.
- README : installation de rclone, liaison au compte Google (une fois), activation du minuteur, restauration.
- Pas de chiffrement (choix explicite).

## Capabilities

### New Capabilities
- `sauvegarde` : sauvegarde quotidienne des partitions dans un zip daté, envoi sur Google Drive, conservation des 7 derniers.

### Modified Capabilities

Aucune.

## Impact

- `cmd/partitions` : sous-commande `sauvegarde`.
- Nouveaux fichiers `deploy/sauvegarde.sh`, `deploy/partitions-sauvegarde.service`, `deploy/partitions-sauvegarde.timer`.
- Dépendance d'exploitation (sur le Pi uniquement) : `rclone`, configuré par l'utilisateur avec son compte Google. Aucune dépendance Go nouvelle.
