## MODIFIED Requirements

### Requirement: Prise en compte des fichiers ajoutés
Les pages de navigation et les pages chanson SHALL refléter le contenu du dossier des partitions sans redémarrage du serveur : un fichier `.cho` ajouté, modifié, renommé, déplacé ou supprimé MUST être pris en compte en quelques secondes au plus, y compris dans un sous-dossier d'artiste créé pendant que le serveur tourne. Un fichier mal placé est d'abord rangé (voir `format-partition`). Les sous-dossiers cachés (dont `.corbeille`) et les autres fichiers sont ignorés.

#### Scenario: Ajout d'un fichier à la main
- **WHEN** un fichier `.cho` est copié à la racine du dossier des partitions pendant que le serveur tourne
- **THEN** il est rangé dans le dossier de son artiste, et la nouvelle chanson apparaît dans la liste et dans les regroupements correspondants, sans redémarrage

#### Scenario: Nouveau dossier d'artiste
- **WHEN** un dossier `lui/` contenant `chanson.cho`, d'artiste « Lui », est copié dans le dossier des partitions pendant que le serveur tourne
- **THEN** la chanson est accessible à `/lui/chanson`, sans redémarrage

#### Scenario: Modification à la main
- **WHEN** l'artiste d'un fichier `.cho` est modifié dans un éditeur de texte puis enregistré
- **THEN** le fichier est déplacé dans le dossier du nouvel artiste, et la page de la chanson (à sa nouvelle adresse) et la navigation par artiste affichent le nouvel artiste, sans redémarrage

#### Scenario: Suppression à la main
- **WHEN** un fichier `.cho` est supprimé du dossier
- **THEN** sa page répond 404 et la chanson disparaît de la navigation

#### Scenario: Renommage
- **WHEN** le fichier `moi/exemple.cho` est renommé en `moi/autre.cho`
- **THEN** la chanson est accessible à `/moi/autre` et `/moi/exemple` répond 404

#### Scenario: Restauration depuis la corbeille
- **WHEN** un fichier de `.corbeille/` est replacé dans le dossier des partitions
- **THEN** il est rangé dans le dossier de son artiste et la chanson réapparaît sur le site, sans redémarrage
