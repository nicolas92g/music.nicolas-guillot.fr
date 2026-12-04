# Design

## Context

Le site est un binaire Go unique, compilé de façon croisée en quelques secondes. Sur le Pi : `/opt/partitions` (binaire, `.env`, `songs/`, `sauvegardes/`, `sauvegarde.sh`), service systemd `partitions`, minuteur `partitions-sauvegarde`. Pas de dépôt git distant ; l'ordinateur de développement est sous Linux et accède au Pi par SSH.

## Goals / Non-Goals

**Goals:**
- Une commande, sans dépendance nouvelle (ssh, scp, tar, curl côté Pi).
- Jamais de site en panne après un déploiement raté ; jamais de donnée touchée.
- Script testable sans Pi ni droits root.

**Non-Goals:**
- Intégration continue, Docker, plusieurs serveurs.
- Déploiement sans coupure (environ une seconde d'interruption au redémarrage est acceptable).
- Mise à jour automatique des unités systemd hors `--installer`.

## Decisions

### D1. Script bash lancé depuis l'ordinateur
Compilation locale (`CGO_ENABLED=0`, `-trimpath`, `-ldflags "-s -w -X main.version=…"`), architecture déduite de `uname -m` sur le Pi (`aarch64` → arm64, `armv7l` → arm/7, `armv6l` → arm/6, `x86_64` → amd64). Version : `git describe --always --dirty`. Les tests lancés sont `go test -short ./...` : les tests du déploiement simulé (environ 45 s, dont 15 s d'attente du retour arrière) sont ignorés en mode court.

### D2. Envoi dans un dossier de transit, activation par un script distant
Les fichiers sont copiés dans `/opt/partitions/.deploiement/`, puis un seul script distant (généré localement, valeurs déjà substituées, envoyé à `bash -s`) : vérifie que le nouveau binaire s'exécute (`version`), copie l'actuel en `partitions.old`, renomme le nouveau (renommage atomique), installe `sauvegarde.sh`, redémarre le service, interroge `http://127.0.0.1:PORT/` jusqu'à 15 s. En cas d'échec : remise de `partitions.old`, redémarrage, affichage de `journalctl -u partitions -n 20`, sortie en erreur.

### D3. Privilèges minimaux
Seul le redémarrage et l'état du service exigent root. `--installer` (lancé avec `ssh -t`, mot de passe `sudo` demandé une fois) installe `/etc/sudoers.d/partitions`, validé par `visudo -cf` avant installation :
`<utilisateur> ALL=(root) NOPASSWD: /usr/bin/systemctl restart partitions, /usr/bin/systemctl is-active partitions`.
`/opt/partitions` appartient à l'utilisateur SSH : la copie des fichiers ne demande pas root.

### D4. Unités adaptées à l'utilisateur
Les unités du dépôt sont écrites pour l'utilisateur `pi` ; `--installer` remplace `User=pi` et `/home/pi` par l'utilisateur et le dossier personnel réels avant installation.

### D5. Testabilité
Les commandes et chemins sont surchargeables par variables d'environnement (`SSH`, `SCP`, `PREFIX`, `PORT`, `SUDO`, `SYSTEMCTL`, `UNIT_DIR`, `SUDOERS_DIR`, `VISUDO`, `JOURNALCTL`). Les tests (Go, `deploy/`) utilisent un faux `ssh` qui exécute localement, un faux `systemctl` qui lance réellement le binaire en arrière-plan, et des dossiers temporaires : vrai binaire, vrai serveur HTTP, vrai contrôle de santé, vrai retour arrière.

## Risks / Trade-offs

- [Unités systemd modifiées dans le dépôt après l'installation] → relancer `--installer` (idempotent ; ne recopie ni partitions ni `.env` existants).
- [Coupure d'environ une seconde] → acceptable pour un site personnel.
- [`partitions.old` d'une seule génération] → suffisant pour le retour arrière immédiat ; les versions antérieures se recompilent depuis git.

## Migration Plan

Première fois : `deploy/deployer.sh --installer [--avec-partitions] utilisateur@hôte`. Ensuite : `deploy/deployer.sh utilisateur@hôte`.

## Open Questions

Aucune.
