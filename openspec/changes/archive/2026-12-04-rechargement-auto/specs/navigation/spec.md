## MODIFIED Requirements

### Requirement: Prise en compte des fichiers ajoutés
Les pages de navigation et les pages chanson SHALL refléter le contenu du dossier des partitions sans redémarrage du serveur : un fichier `.cho` ajouté, modifié, renommé ou supprimé MUST être pris en compte en quelques secondes au plus. Seuls les fichiers `.cho` placés directement dans le dossier sont concernés ; les sous-dossiers (dont `.corbeille`) et les autres fichiers sont ignorés.

#### Scenario: Ajout d'un fichier à la main
- **WHEN** un fichier `.cho` est copié dans le dossier des partitions pendant que le serveur tourne
- **THEN** la nouvelle chanson apparaît dans la liste et dans les regroupements correspondants, sans redémarrage

#### Scenario: Modification à la main
- **WHEN** l'artiste d'un fichier `.cho` est modifié dans un éditeur de texte puis enregistré
- **THEN** la page de la chanson et la navigation par artiste affichent le nouvel artiste, sans redémarrage

#### Scenario: Suppression à la main
- **WHEN** un fichier `.cho` est supprimé du dossier
- **THEN** sa page répond 404 et la chanson disparaît de la navigation

#### Scenario: Renommage
- **WHEN** le fichier `exemple.cho` est renommé en `autre.cho`
- **THEN** la chanson est accessible à `/chanson/autre` et `/chanson/exemple` répond 404

#### Scenario: Restauration depuis la corbeille
- **WHEN** un fichier de `.corbeille/` est replacé dans le dossier des partitions
- **THEN** la chanson réapparaît sur le site, sans redémarrage
