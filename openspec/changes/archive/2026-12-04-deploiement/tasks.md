# Tasks

## 1. Version

- [x] 1.1 Ajouter la version au binaire (`-X main.version`, `partitions version`, journal au démarrage, `dev` par défaut) ; vérifier par un test et en compilant avec une version

## 2. Script

- [x] 2.1 Écrire `deploy/partitions.service` (unité du site) à partir du README
- [x] 2.2 Écrire `deploy/deployer.sh` (déploiement, retour arrière, `--installer`, `--avec-partitions`, `--sans-tests`) ; vérifier par des tests avec faux `ssh` et faux `systemctl` : installation neuve, redéploiement avec données et `.env` intacts, retour arrière, refus d'écraser des partitions, compilation en échec sans modification du Pi
- [x] 2.3 Vérifier les unités avec `systemd-analyze verify` et la règle sudo avec `visudo -c` si disponible

## 3. Documentation et vérification

- [x] 3.1 Réécrire la section déploiement du README autour du script
- [x] 3.2 Vérification d'ensemble : `go test ./...`, `node --test`, `bash -n`

## Workflow follow-up

- Archiver le changement après relecture (`/openspec-archive-change`).
