# Design

## Context

Le serveur tourne sur un Raspberry Pi (Raspberry Pi OS, systemd), dans `/opt/partitions`, avec les partitions dans `/opt/partitions/songs` (fichiers `.cho` et sous-dossier `.corbeille`). L'éditeur écrit des temporaires `.<id>-*.tmp` avant de les renommer. L'outil `zip` n'est pas toujours installé sur Raspberry Pi OS Lite.

## Goals / Non-Goals

**Goals:**
- Une sauvegarde quotidienne sans intervention, rattrapée si le Pi était éteint.
- Un historique court (7 jours), sur le Pi et sur Google Drive.
- Aucun secret dans le dépôt ; l'accès à Google reste sous le contrôle de l'utilisateur.

**Non-Goals:**
- Chiffrement des sauvegardes (refusé par l'utilisateur).
- Restauration automatique (elle se fait à la main, voir README).
- Sauvegarde du binaire ou de la configuration (reconstructibles depuis le dépôt).

## Decisions

### D1. Zip produit par le binaire (`partitions sauvegarde`)
`archive/zip` de la bibliothèque standard : aucune dépendance sur le Pi, comportement testable en Go. Écriture dans un temporaire du dossier de destination, `fsync`, puis renommage. Les fichiers sont parcourus avec `filepath.WalkDir` ; les liens symboliques et fichiers spéciaux sont ignorés ; les dates de modification sont conservées dans le zip.
- *Alternative* : la commande `zip`, rejetée (pas toujours installée, exclusion des temporaires moins lisible).

### D2. Envoi par rclone
`rclone` gère Google Drive (OAuth, reprise, quotas) et s'installe en un binaire sur le Pi. La liaison au compte Google se fait une fois par l'utilisateur (`rclone config`, autorisation depuis un ordinateur avec navigateur via `rclone authorize "drive"`). Le jeton reste dans la configuration rclone de l'utilisateur du service, hors du dépôt.

### D3. Script `deploy/sauvegarde.sh`
Bash, `set -euo pipefail`, paramétré par variables d'environnement avec valeurs par défaut :
`PARTITIONS_BIN` (`/opt/partitions/partitions`), `SONGS_DIR` (`/opt/partitions/songs`), `LOCAL_DIR` (`/opt/partitions/sauvegardes`), `REMOTE` (`gdrive:Partitions/sauvegardes`), `KEEP` (7).
1. Zip du jour dans `LOCAL_DIR` (`partitions-AAAA-MM-JJ.zip`, remplacé s'il existe).
2. `rclone copyto` vers `REMOTE`.
3. Seulement si l'envoi a réussi : suppression des zips en trop, localement puis sur Drive (`rclone lsf` + `rclone deletefile`), en ne considérant que les noms `partitions-AAAA-MM-JJ.zip`, triés par nom (donc par date).
Un échec d'envoi termine le script en erreur avant toute suppression : on ne supprime jamais d'ancienne sauvegarde tant que la nouvelle n'est pas en sécurité.
- Conservation par nombre plutôt que par âge : après une panne de plusieurs semaines, les 7 dernières sauvegardes restent disponibles.

### D4. Minuteur systemd
`partitions-sauvegarde.timer` : `OnCalendar=*-*-* 03:30`, `Persistent=true` (rattrapage), `RandomizedDelaySec=10min`. Le service est `Type=oneshot`, lancé sous l'utilisateur du site (`pi`), qui possède la configuration rclone.

## Risks / Trade-offs

- [Jeton Google expiré ou révoqué] → l'envoi échoue, visible dans `journalctl -u partitions-sauvegarde` ; les zips restent sur le Pi. Le README explique comment relier à nouveau le compte.
- [Partitions stockées en clair chez Google] → choix explicite de l'utilisateur.
- [Carte SD pleine] → 7 zips de quelques centaines de Ko : négligeable.

## Migration Plan

Installer rclone, le relier à Google Drive, copier le script et les unités, activer le minuteur (README). Retour arrière : `systemctl disable --now partitions-sauvegarde.timer`.

## Open Questions

Aucune.
