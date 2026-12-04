# Proposal

## Why

Aujourd'hui, ajouter ou corriger une partition oblige à éditer un fichier `.cho` sur le Raspberry Pi puis à redémarrer le serveur. Le site est destiné à être exposé sur Internet : il doit permettre de créer, modifier et supprimer des partitions depuis n'importe quel navigateur, tout en réservant ces actions à son propriétaire.

Ce changement est le premier d'une série de trois. Il pose l'authentification et le circuit d'enregistrement, avec un éditeur texte ChordPro provisoire. L'éditeur visuel (`editeur-visuel`) et l'import de partitions (`import-partitions`) viendront ensuite remplacer et compléter cet éditeur, en s'appuyant sur ce circuit.

## What Changes

- Connexion et déconnexion d'un compte administrateur unique, dont le mot de passe est stocké haché dans un fichier hors du dossier des partitions. Une commande permet de générer ce haché.
- Session par cookie, et protection contre la falsification de requêtes (CSRF) pour toutes les actions de modification.
- Limitation des tentatives de connexion par adresse IP, avec prise en compte du reverse proxy local.
- Sans fichier de mot de passe configuré, l'édition est entièrement désactivée et le site reste en lecture seule.
- Création d'une chanson : l'identifiant (et donc l'URL) est dérivé du titre à la création, puis ne change plus.
- Modification d'une chanson dans un éditeur texte ChordPro provisoire. La chanson est validée avant l'enregistrement : titre présent, accords et tonalité valides au sens de la spec `notation-accords`.
- Détection des conflits : l'enregistrement est refusé si le fichier a changé depuis l'ouverture de l'éditeur, sans perdre le texte saisi.
- Écriture atomique du fichier, et prise en compte immédiate par le site, sans redémarrage.
- Suppression d'une chanson, après confirmation, par déplacement du fichier dans une corbeille (`songs/.corbeille/`).
- Liens d'édition (nouvelle chanson, modifier, supprimer, déconnexion) visibles uniquement une fois connecté.

Hors périmètre : l'éditeur visuel et le pré-remplissage par syllabes (`editeur-visuel`), l'import de fichiers et de textes (`import-partitions`), le collage HTML, l'historique des versions, le renommage d'une chanson (changement d'identifiant), et les comptes multiples.

## Capabilities

### New Capabilities
- `authentification` : connexion et déconnexion de l'administrateur, sessions, limitation des tentatives, protection CSRF et désactivation de l'édition sans mot de passe configuré.
- `edition-partition` : création, modification et suppression d'une chanson depuis le site, avec validation, détection des conflits, écriture sûre et prise en compte immédiate.

### Modified Capabilities
<!-- Aucune : la lecture publique, l'affichage et la navigation restent inchangés. -->

## Impact

- Nouvelles routes de connexion, d'édition et de suppression dans `internal/web`, et nouveaux templates (connexion, éditeur, confirmation de suppression).
- Nouveau paquet pour l'authentification (sessions, limitation des tentatives, CSRF).
- `internal/catalog` : retrait d'une chanson de l'index, en plus de `Put`.
- Nouvelle option de lancement pour le fichier de mot de passe, et une sous-commande pour générer le haché.
- Première dépendance externe : `golang.org/x/crypto` (bcrypt).
- Déploiement : le service systemd doit pouvoir écrire dans `songs/`. Le README est à mettre à jour.
