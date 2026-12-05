# Proposal

## Why

Les 142 partitions sont toutes à plat dans `songs/`. Le dossier devient difficile à parcourir à la main, et l'URL d'une chanson (`/chanson/amours-me-fait-desirer`) ne dit pas de qui elle est. Ranger les fichiers par artiste rend le dossier lisible et donne des URL parlantes (`/guillaume-de-machaut/amours-me-fait-desirer`).

## What Changes

- **BREAKING**, structure du dossier des partitions : chaque chanson est rangée dans le sous-dossier de son artiste, `songs/<artiste>/<titre>.cho`. Le nom du sous-dossier est dérivé de l'artiste (minuscules, sans accents, tirets), comme les adresses des pages d'artiste. Les chansons sans artiste vont dans `songs/_inconnu/`.
- **BREAKING**, URL des chansons : `/<artiste>/<titre>` au lieu de `/chanson/<titre>`. Les pages d'édition suivent : `/<artiste>/<titre>/modifier`, `/supprimer` et `/favori`.
- Les anciennes adresses `/chanson/<titre>` redirigent (301) vers la nouvelle quand elles désignent une seule chanson. Les liens enregistrés et les favoris du navigateur restent valables.
- Rangement automatique : au démarrage puis à chaque changement détecté dans le dossier, tout `.cho` mal placé est déplacé dans le dossier de son artiste. Sont concernés les fichiers posés à la racine de `songs/`, ceux d'un sous-dossier qui ne correspond pas à l'artiste et les fichiers restaurés depuis la corbeille. La migration des chansons existantes, en local comme sur le Pi, se fait donc toute seule au premier démarrage.
- Changer l'artiste dans l'éditeur déplace le fichier dans le dossier du nouvel artiste et redirige vers la nouvelle URL. Changer le titre ne renomme toujours rien.
- La corbeille garde la même organisation : `.corbeille/<artiste>/<titre>-<date>.cho`.
- Le chargement et la surveillance du dossier couvrent les sous-dossiers d'artiste, sur un seul niveau. Les dossiers cachés, dont `.corbeille`, restent ignorés.

## Capabilities

### New Capabilities
(aucune)

### Modified Capabilities
- `format-partition` : les partitions sont dans des sous-dossiers d'artiste, l'identifiant devient `<artiste>/<titre>`, et un rangement automatique est ajouté.
- `affichage-partition` : la page chanson est servie à `/<artiste>/<titre>`, et les anciennes URL sont redirigées.
- `navigation` : la prise en compte à chaud couvre les sous-dossiers, et le rangement s'applique aux fichiers ajoutés ou modifiés à la main.
- `edition-partition` : la création range dans le dossier de l'artiste, un changement d'artiste déplace le fichier, et la corbeille est organisée par artiste.
- `authentification` : seul le scénario de redirection change, avec la nouvelle URL d'édition.

## Impact

- Code :
  - `internal/catalog` : parcours des sous-dossiers, identifiant `artiste/titre`, surveillance inotify de chaque sous-dossier, fonction de nom de dossier d'artiste ;
  - `internal/store` : chemins à deux niveaux, création dans le dossier de l'artiste, déplacement à l'enregistrement, corbeille par artiste, rangement ;
  - `internal/web` : routes des chansons, redirection des anciennes URL, liens des templates ;
  - `cmd/partitions` : rangement avant le chargement.
- Données : au premier démarrage de la nouvelle version, les fichiers de `songs/` sont déplacés, en local comme sur le Pi. Leur contenu n'est pas modifié. La sauvegarde zip parcourt déjà les sous-dossiers.
- Déploiement : le comptage des partitions copiées par `deployer.sh --avec-partitions` doit descendre d'un niveau.
- Tests : catalogue, magasin et web passent à l'arborescence par artiste.
