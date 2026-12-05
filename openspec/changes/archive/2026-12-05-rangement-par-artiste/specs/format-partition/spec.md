## MODIFIED Requirements

### Requirement: Une partition est un fichier ChordPro
Le système SHALL charger comme une chanson chaque fichier portant l'extension `.cho` placé dans un sous-dossier d'artiste du dossier des partitions. Les fichiers portant une autre extension, les sous-dossiers cachés (dont `.corbeille`) et les niveaux plus profonds MUST être ignorés.

#### Scenario: Chargement des fichiers .cho
- **WHEN** le dossier des partitions contient `moi/a.cho`, `moi/b.cho` et `moi/notes.txt`
- **THEN** le site expose exactement deux chansons, issues de `moi/a.cho` et `moi/b.cho`

#### Scenario: Dossiers ignorés
- **WHEN** le dossier des partitions contient `.corbeille/moi/c.cho` et `moi/archives/d.cho`
- **THEN** aucune de ces deux chansons n'est exposée

### Requirement: Identifiant stable d'une chanson
Le système SHALL dériver l'identifiant d'une chanson, utilisé dans son URL, du nom de son sous-dossier d'artiste et du nom de son fichier sans l'extension, sous la forme `<artiste>/<titre>`.

#### Scenario: URL dérivée du nom de fichier
- **WHEN** le fichier `gilles-vigneault/le-vent-du-nord.cho` existe
- **THEN** la chanson est accessible à l'URL `/gilles-vigneault/le-vent-du-nord`

## ADDED Requirements

### Requirement: Dossier d'artiste
Le nom du dossier d'une chanson SHALL être dérivé de son artiste comme l'adresse de la page de l'artiste (minuscules, sans accents, mots séparés par des tirets). Une chanson sans artiste MUST être rangée dans `_inconnu`. Si le nom obtenu est `artiste`, `style`, `chanson` ou `static`, `-2` lui est ajouté pour ne pas masquer une page du site.

#### Scenario: Artiste accentué
- **WHEN** une chanson a pour artiste « Guillaume de Machaut »
- **THEN** son fichier est rangé dans le dossier `guillaume-de-machaut`

#### Scenario: Sans artiste
- **WHEN** une chanson n'a pas de directive `artist`
- **THEN** son fichier est rangé dans le dossier `_inconnu`

#### Scenario: Nom réservé
- **WHEN** une chanson a pour artiste « Style »
- **THEN** son fichier est rangé dans le dossier `style-2`

### Requirement: Rangement automatique
Au démarrage, puis à chaque changement détecté dans le dossier des partitions, le système SHALL déplacer dans le dossier de son artiste tout fichier `.cho` mal placé : à la racine, ou dans un sous-dossier qui ne correspond pas à son artiste. Le contenu du fichier et son nom MUST être conservés ; en cas de nom déjà pris, un suffixe `-2`, `-3`… est ajouté. Un fichier illisible ou sans titre MUST rester en place.

#### Scenario: Migration au premier démarrage
- **WHEN** le serveur démarre et que `songs/` contient `ete-indien.cho`, d'artiste « Joe Dassin », à la racine
- **THEN** le fichier est déplacé en `joe-dassin/ete-indien.cho`, son contenu est identique, et la chanson est accessible à `/joe-dassin/ete-indien`

#### Scenario: Fichier dans le mauvais dossier
- **WHEN** `moi/exemple.cho` déclare l'artiste « Lui »
- **THEN** il est déplacé en `lui/exemple.cho`

#### Scenario: Nom déjà pris
- **WHEN** `ete-indien.cho` est posé à la racine alors que `joe-dassin/ete-indien.cho` existe et que les deux sont de Joe Dassin
- **THEN** le nouveau fichier devient `joe-dassin/ete-indien-2.cho` et le premier n'est pas modifié

#### Scenario: Fichier invalide
- **WHEN** un fichier `.cho` sans titre est posé à la racine
- **THEN** il reste à la racine, n'est pas exposé, et un avertissement est journalisé
