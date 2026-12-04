# deploiement Specification

## Purpose

Permet de mettre en ligne une nouvelle version du site sur le Raspberry Pi en une seule commande, sans risque de laisser le site en panne ni de toucher aux partitions.

## Requirements

### Requirement: Déploiement en une commande
Le script de déploiement SHALL, en une seule commande lancée depuis l'ordinateur de développement : vérifier l'accès SSH au Pi, déterminer son architecture, lancer les tests (sauf option contraire), compiler le binaire pour cette architecture avec sa version, l'envoyer avec le script de sauvegarde, puis activer la nouvelle version. Si les tests ou la compilation échouent, rien MUST NOT être envoyé au Pi.

#### Scenario: Déploiement réussi
- **WHEN** l'utilisateur lance `deploy/deployer.sh pi@raspberrypi` avec des tests qui passent
- **THEN** le Pi exécute la nouvelle version, le site répond, et le script affiche la version déployée

#### Scenario: Tests en échec
- **WHEN** un test échoue
- **THEN** le script s'arrête en erreur et le Pi n'est pas modifié

### Requirement: Retour arrière automatique
Le script SHALL conserver le binaire précédent avant de le remplacer. Si, après redémarrage, le site ne répond pas sur le Pi dans un délai de 15 secondes, le script MUST remettre le binaire précédent, redémarrer le service, et se terminer en erreur en affichant les dernières lignes du journal.

#### Scenario: Nouvelle version qui ne répond pas
- **WHEN** la nouvelle version ne répond pas après redémarrage
- **THEN** l'ancienne version est remise en place et redémarrée, et le script signale l'échec

### Requirement: Données préservées
Un déploiement MUST NOT modifier, supprimer ni remplacer le dossier des partitions (corbeille comprise), le dossier des sauvegardes, ni un fichier `.env` déjà présent sur le Pi.

#### Scenario: Déploiement avec des partitions sur le Pi
- **WHEN** le Pi contient des partitions et un `.env`
- **THEN** après le déploiement, ils sont identiques à ce qu'ils étaient avant

### Requirement: Première installation
Avec l'option `--installer`, le script SHALL aussi préparer le Pi : dossiers de l'application, unités systemd du site et de la sauvegarde adaptées à l'utilisateur SSH, règle `sudo` n'autorisant sans mot de passe que le redémarrage et l'état du service, activation du service et du minuteur, et copie du `.env` local si le Pi n'en a pas.

#### Scenario: Installation sur un Pi neuf
- **WHEN** l'utilisateur lance `deploy/deployer.sh --installer pi@raspberrypi` sur un Pi sans installation
- **THEN** le site tourne sous systemd avec le `.env` de l'ordinateur, et le minuteur de sauvegarde est actif

### Requirement: Copie initiale des partitions
Avec l'option `--avec-partitions`, le script SHALL copier les partitions locales sur le Pi seulement si le dossier des partitions du Pi est vide ; sinon il MUST refuser et ne rien écraser.

#### Scenario: Pi vide
- **WHEN** `--avec-partitions` est demandé et le dossier des partitions du Pi est vide
- **THEN** les partitions locales sont copiées et apparaissent sur le site

#### Scenario: Partitions déjà présentes
- **WHEN** `--avec-partitions` est demandé alors que le Pi contient déjà des partitions
- **THEN** le script refuse la copie et les partitions du Pi sont inchangées

### Requirement: Version du binaire
Le binaire SHALL connaître sa version, fixée à la compilation (identifiant git, suivi de `-dirty` si des modifications ne sont pas commitées), l'afficher avec la commande `partitions version` et l'écrire dans le journal au démarrage. Un binaire compilé sans version MUST afficher `dev`.

#### Scenario: Version affichée
- **WHEN** l'utilisateur lance `partitions version` sur le Pi après un déploiement
- **THEN** la version déployée s'affiche
