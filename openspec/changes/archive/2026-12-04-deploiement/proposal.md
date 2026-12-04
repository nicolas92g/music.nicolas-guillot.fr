# Proposal

## Why

Déployer une nouvelle version sur le Raspberry Pi demande aujourd'hui une suite de commandes manuelles (compilation croisée, copie, redémarrage) décrites dans le README, faciles à oublier ou à mal enchaîner, sans filet si la nouvelle version ne démarre pas.

## What Changes

- Nouveau script `deploy/deployer.sh [utilisateur@hôte]`, lancé depuis l'ordinateur de développement : détecte l'architecture du Pi, lance les tests, compile, envoie, remplace le binaire en gardant l'ancien, redémarre le service, vérifie que le site répond et revient automatiquement à l'ancienne version sinon.
- Option `--installer` pour la première installation : dossiers, unités systemd (site et sauvegarde) adaptées à l'utilisateur du Pi, règle `sudo` limitée au redémarrage du service, copie du `.env` local s'il manque sur le Pi ; option `--avec-partitions` pour copier les partitions locales dans un dossier vide.
- Les données du Pi (partitions, corbeille, sauvegardes, `.env` existant) ne sont jamais modifiées par un déploiement.
- Le binaire connaît sa version (`partitions version`, affichée au démarrage), fixée à la compilation depuis git.
- L'unité systemd du site devient un fichier du dépôt (`deploy/partitions.service`) ; le README décrit le déploiement par le script.

## Capabilities

### New Capabilities
- `deploiement` : déploiement en une commande vers le Raspberry Pi, avec vérification et retour arrière automatique, et première installation.

### Modified Capabilities

Aucune.

## Impact

- Nouveaux fichiers `deploy/deployer.sh`, `deploy/partitions.service`, tests du script.
- `cmd/partitions` : variable de version et sous-commande `version`.
- Prérequis côté Pi : accès SSH par clé ; `sudo` (sans mot de passe pour le seul redémarrage du service, grâce à la règle installée).
